package zsxq

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/sirupsen/logrus"
)

// GroupsAction 星球列表操作
type GroupsAction struct {
	page *rod.Page
}

// NewGroupsAction 创建星球列表操作实例
func NewGroupsAction(page *rod.Page) *GroupsAction {
	return &GroupsAction{page: page}
}

// GetGroupsList 获取我加入的星球列表
func (g *GroupsAction) GetGroupsList(ctx context.Context) ([]Group, error) {
	logrus.Info("获取知识星球列表")

	// 导航到知识星球首页
	err := g.page.Navigate(ZsxqBaseURL)
	if err != nil {
		return nil, fmt.Errorf("导航到知识星球失败: %w", err)
	}

	// 等待页面加载
	err = g.page.WaitLoad()
	if err != nil {
		return nil, fmt.Errorf("等待页面加载失败: %w", err)
	}

	// 等待页面渲染
	time.Sleep(3 * time.Second)

	var groups []Group

	// 从页面链接中解析星球列表 - 知识星球的链接格式是 /group/{group_id}
	links, err := g.page.Elements("a[href*='/group/']")
	if err == nil && len(links) > 0 {
		seen := make(map[string]bool) // 去重
		re := regexp.MustCompile(`/group/(\d+)`)

		for _, link := range links {
			href, err := link.Attribute("href")
			if err != nil || href == nil {
				continue
			}

			matches := re.FindStringSubmatch(*href)
			if len(matches) < 2 {
				continue
			}

			groupID := matches[1]
			if seen[groupID] {
				continue
			}

			// 获取星球名称
			name, err := link.Text()
			if err != nil || strings.TrimSpace(name) == "" {
				continue
			}
			name = strings.TrimSpace(name)

			// 过滤掉一些非星球的链接（如按钮文本等）
			if strings.Contains(name, "查看") || strings.Contains(name, "更多") || len(name) > 50 {
				continue
			}

			seen[groupID] = true
			groups = append(groups, Group{
				GroupID: groupID,
				Name:    name,
			})
		}
	}

	logrus.Infof("获取到 %d 个星球", len(groups))
	return groups, nil
}

// parseGroupElement 解析星球元素
func (g *GroupsAction) parseGroupElement(elem *rod.Element) (*Group, error) {
	group := &Group{}

	// 获取星球名称
	nameSelectors := []string{".group-name", ".name", "[class*='name']", "span", "div"}
	for _, sel := range nameSelectors {
		nameElem, err := elem.Element(sel)
		if err == nil && nameElem != nil {
			text, _ := nameElem.Text()
			if text != "" {
				group.Name = strings.TrimSpace(text)
				break
			}
		}
	}

	if group.Name == "" {
		return nil, nil // 跳过没有名称的元素
	}

	// 获取星球 ID（从链接或属性中提取）
	href, err := elem.Attribute("href")
	if err == nil && href != nil {
		// 从 URL 中提取 group_id
		re := regexp.MustCompile(`/group/(\d+)`)
		matches := re.FindStringSubmatch(*href)
		if len(matches) > 1 {
			group.GroupID = matches[1]
		}
	}

	// 如果没有从链接获取，尝试从 data 属性获取
	if group.GroupID == "" {
		dataID, err := elem.Attribute("data-group-id")
		if err == nil && dataID != nil {
			group.GroupID = *dataID
		}
	}

	// 获取头像
	avatarElem, err := elem.Element("img")
	if err == nil && avatarElem != nil {
		src, _ := avatarElem.Attribute("src")
		if src != nil {
			group.Avatar = *src
		}
	}

	return group, nil
}

// parseGroupsFromPage 从页面脚本数据解析星球列表
func (g *GroupsAction) parseGroupsFromPage() ([]Group, error) {
	// 尝试从页面中的 JavaScript 数据获取星球列表
	// 知识星球可能在 window.__INITIAL_STATE__ 或类似变量中存储数据
	scripts := []string{
		`JSON.stringify(window.__INITIAL_STATE__ && window.__INITIAL_STATE__.groups)`,
		`JSON.stringify(window.__DATA__ && window.__DATA__.groups)`,
	}

	for _, script := range scripts {
		result, err := g.page.Eval(script)
		if err != nil {
			continue
		}

		resultStr := result.Value.String()
		if resultStr != "" && resultStr != "null" && resultStr != "undefined" {
			// TODO: 解析 JSON 数据
			logrus.Debugf("从页面获取到数据: %s", resultStr[:min(100, len(resultStr))])
		}
	}

	return nil, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// GetGroupDetail 获取星球详情
func (g *GroupsAction) GetGroupDetail(ctx context.Context, groupID string) (*Group, error) {
	logrus.Infof("获取星球详情: %s", groupID)

	// 导航到星球页面
	url := fmt.Sprintf("%s/group/%s", ZsxqBaseURL, groupID)
	err := g.page.Navigate(url)
	if err != nil {
		return nil, fmt.Errorf("导航到星球页面失败: %w", err)
	}

	// 等待页面加载
	err = g.page.WaitLoad()
	if err != nil {
		return nil, fmt.Errorf("等待页面加载失败: %w", err)
	}

	time.Sleep(2 * time.Second)

	group := &Group{
		GroupID: groupID,
	}

	// 获取星球名称
	nameElem, err := g.page.Element(".group-name, .planet-name, h1")
	if err == nil && nameElem != nil {
		text, _ := nameElem.Text()
		group.Name = strings.TrimSpace(text)
	}

	// 获取描述
	descElem, err := g.page.Element(".group-desc, .description")
	if err == nil && descElem != nil {
		text, _ := descElem.Text()
		group.Description = strings.TrimSpace(text)
	}

	// 获取成员数
	memberElem, err := g.page.Element("[class*='member-count'], .member-num")
	if err == nil && memberElem != nil {
		text, _ := memberElem.Text()
		// 提取数字
		re := regexp.MustCompile(`\d+`)
		numStr := re.FindString(text)
		if numStr != "" {
			group.MemberCount, _ = strconv.Atoi(numStr)
		}
	}

	return group, nil
}
