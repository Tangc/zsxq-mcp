package zsxq

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	"github.com/sirupsen/logrus"

	"github.com/Tangc/zsxq-mcp/configs"
)

type fileCookie struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Domain string `json:"domain"`
	Path   string `json:"path"`
}

func loadFileCookies(path string) ([]*proto.NetworkCookie, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取 cookie 文件失败: %w", err)
	}
	var raw []fileCookie
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("解析 cookie 文件失败: %w", err)
	}
	out := make([]*proto.NetworkCookie, 0, len(raw))
	for _, c := range raw {
		out = append(out, &proto.NetworkCookie{
			Name:   c.Name,
			Value:  c.Value,
			Domain: c.Domain,
			Path:   c.Path,
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("cookie 文件为空")
	}
	return out, nil
}

func (t *TopicsAction) effectiveCookies() ([]*proto.NetworkCookie, error) {
	if path := configs.GetCookiesFromFile(); path != "" {
		return loadFileCookies(path)
	}
	currentURL := t.page.MustInfo().URL
	if !strings.Contains(currentURL, "zsxq.com") {
		if err := t.page.Navigate(ZsxqBaseURL); err != nil {
			return nil, fmt.Errorf("导航到知识星球失败: %w", err)
		}
		t.page.WaitLoad()
		time.Sleep(1 * time.Second)
	}
	return t.page.Cookies([]string{"https://api.zsxq.com"})
}

// API 基础 URL
const ZsxqAPIBaseURL = "https://api.zsxq.com/v2"

// APITopicsResponse API 主题列表响应
type APITopicsResponse struct {
	Succeeded bool `json:"succeeded"`
	RespData  struct {
		Topics []APITopic `json:"topics"`
	} `json:"resp_data"`
}

// APITopic API 返回的主题结构
type APITopic struct {
	TopicID       int64  `json:"topic_id"`
	TopicUID      string `json:"topic_uid,omitempty"`
	Type          string `json:"type"`
	CreateTime    string `json:"create_time"`
	LikesCount    int    `json:"likes_count"`
	CommentsCount int    `json:"comments_count"`
	RewardsCount  int    `json:"rewards_count"`
	Digested      bool   `json:"digested"`
	Talk          *struct {
		Owner struct {
			UserID    int64  `json:"user_id"`
			Name      string `json:"name"`
			AvatarURL string `json:"avatar_url"`
		} `json:"owner"`
		Text   string `json:"text"`
		Images []struct {
			ImageID   int64  `json:"image_id"`
			Type      string `json:"type"`
			Thumbnail struct {
				URL string `json:"url"`
			} `json:"thumbnail"`
			Large struct {
				URL string `json:"url"`
			} `json:"large"`
		} `json:"images"`
	} `json:"talk,omitempty"`
	Question *struct {
		Owner struct {
			UserID    int64  `json:"user_id"`
			Name      string `json:"name"`
			AvatarURL string `json:"avatar_url"`
		} `json:"owner"`
		Text string `json:"text"`
	} `json:"question,omitempty"`
	Answer *struct {
		Owner struct {
			UserID    int64  `json:"user_id"`
			Name      string `json:"name"`
			AvatarURL string `json:"avatar_url"`
		} `json:"owner"`
		Text string `json:"text"`
	} `json:"answer,omitempty"`
}

// TopicsAction 主题操作
type TopicsAction struct {
	page *rod.Page
}

// NewTopicsAction 创建主题操作实例
func NewTopicsAction(page *rod.Page) *TopicsAction {
	return &TopicsAction{page: page}
}

// GetTopicsList 获取星球内的主题列表
func (t *TopicsAction) GetTopicsList(ctx context.Context, groupID string) ([]Topic, error) {
	logrus.Infof("获取星球 %s 的主题列表", groupID)

	cookies, err := t.effectiveCookies()
	if err != nil {
		logrus.Warnf("获取 cookies 失败: %v，尝试回退到 DOM 解析", err)
		return t.getTopicsFromDOM(ctx, groupID)
	}

	// 使用 Go HTTP 客户端调用 API
	apiURL := fmt.Sprintf("%s/groups/%s/topics?scope=all&count=20", ZsxqAPIBaseURL, groupID)
	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		logrus.Warnf("创建请求失败: %v，尝试回退到 DOM 解析", err)
		return t.getTopicsFromDOM(ctx, groupID)
	}

	// 设置请求头
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")
	req.Header.Set("Referer", "https://wx.zsxq.com/")
	req.Header.Set("Origin", "https://wx.zsxq.com")

	// 添加 cookies
	for _, cookie := range cookies {
		req.AddCookie(&http.Cookie{
			Name:  cookie.Name,
			Value: cookie.Value,
		})
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		logrus.Warnf("API 请求失败: %v，尝试回退到 DOM 解析", err)
		return t.getTopicsFromDOM(ctx, groupID)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		logrus.Warnf("API 返回状态码 %d，尝试回退到 DOM 解析", resp.StatusCode)
		return t.getTopicsFromDOM(ctx, groupID)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logrus.Warnf("读取响应失败: %v，尝试回退到 DOM 解析", err)
		return t.getTopicsFromDOM(ctx, groupID)
	}

	// 解析 API 响应
	var apiResp APITopicsResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		logrus.Warnf("解析 API 响应失败: %v，尝试回退到 DOM 解析", err)
		return t.getTopicsFromDOM(ctx, groupID)
	}

	if !apiResp.Succeeded {
		logrus.Warn("API 请求未成功，尝试回退到 DOM 解析")
		return t.getTopicsFromDOM(ctx, groupID)
	}

	// 转换为 Topic 结构
	topics := make([]Topic, 0, len(apiResp.RespData.Topics))
	for _, apiTopic := range apiResp.RespData.Topics {
		topic := t.convertAPITopicToTopic(apiTopic, groupID)
		topics = append(topics, topic)
	}

	logrus.Infof("通过 API 获取到 %d 个主题", len(topics))
	return topics, nil
}

// convertAPITopicToTopic 将 API 主题转换为通用 Topic 结构
func (t *TopicsAction) convertAPITopicToTopic(apiTopic APITopic, groupID string) Topic {
	topic := Topic{
		TopicID:      strconv.FormatInt(apiTopic.TopicID, 10),
		GroupID:      groupID,
		Type:         apiTopic.Type,
		CreateTime:   apiTopic.CreateTime,
		LikeCount:    apiTopic.LikesCount,
		CommentCount: apiTopic.CommentsCount,
		RewardCount:  apiTopic.RewardsCount,
		Digested:     apiTopic.Digested,
	}

	// 根据类型获取内容和作者
	switch apiTopic.Type {
	case "talk":
		if apiTopic.Talk != nil {
			topic.Content = apiTopic.Talk.Text
			topic.Author = Author{
				UserID: strconv.FormatInt(apiTopic.Talk.Owner.UserID, 10),
				Name:   apiTopic.Talk.Owner.Name,
				Avatar: apiTopic.Talk.Owner.AvatarURL,
			}
			// 获取图片
			for _, img := range apiTopic.Talk.Images {
				if img.Large.URL != "" {
					topic.Images = append(topic.Images, img.Large.URL)
				} else if img.Thumbnail.URL != "" {
					topic.Images = append(topic.Images, img.Thumbnail.URL)
				}
			}
		}
	case "q&a":
		if apiTopic.Question != nil {
			topic.Content = apiTopic.Question.Text
			topic.Author = Author{
				UserID: strconv.FormatInt(apiTopic.Question.Owner.UserID, 10),
				Name:   apiTopic.Question.Owner.Name,
				Avatar: apiTopic.Question.Owner.AvatarURL,
			}
		}
	case "solution":
		if apiTopic.Question != nil {
			topic.Content = apiTopic.Question.Text
			topic.Author = Author{
				UserID: strconv.FormatInt(apiTopic.Question.Owner.UserID, 10),
				Name:   apiTopic.Question.Owner.Name,
				Avatar: apiTopic.Question.Owner.AvatarURL,
			}
		}
	}

	return topic
}

// getTopicsFromDOM 从 DOM 获取主题列表（回退方案）
func (t *TopicsAction) getTopicsFromDOM(ctx context.Context, groupID string) ([]Topic, error) {
	logrus.Info("使用 DOM 解析方式获取主题")

	// 导航到星球页面
	url := fmt.Sprintf("%s/group/%s", ZsxqBaseURL, groupID)
	err := t.page.Navigate(url)
	if err != nil {
		return nil, fmt.Errorf("导航到星球页面失败: %w", err)
	}

	// 等待页面加载
	err = t.page.WaitLoad()
	if err != nil {
		return nil, fmt.Errorf("等待页面加载失败: %w", err)
	}

	// 等待内容加载
	time.Sleep(3 * time.Second)

	var topics []Topic

	// 尝试找到主题列表
	topicSelectors := []string{
		".topic-item",
		".feed-item",
		"[class*='topic']",
		".post-item",
		".content-item",
	}

	for _, selector := range topicSelectors {
		elements, err := t.page.Elements(selector)
		if err != nil || len(elements) == 0 {
			continue
		}

		for _, elem := range elements {
			topic, err := t.parseTopicElement(elem, groupID)
			if err != nil {
				logrus.Warnf("解析主题元素失败: %v", err)
				continue
			}
			if topic != nil {
				topics = append(topics, *topic)
			}
		}

		if len(topics) > 0 {
			break
		}
	}

	logrus.Infof("通过 DOM 获取到 %d 个主题", len(topics))
	return topics, nil
}

// parseTopicElement 解析主题元素
func (t *TopicsAction) parseTopicElement(elem *rod.Element, groupID string) (*Topic, error) {
	topic := &Topic{
		GroupID: groupID,
	}

	// 获取主题 ID
	href, err := elem.Attribute("href")
	if err == nil && href != nil {
		re := regexp.MustCompile(`/topic/(\d+)`)
		matches := re.FindStringSubmatch(*href)
		if len(matches) > 1 {
			topic.TopicID = matches[1]
		}
	}

	if topic.TopicID == "" {
		dataID, err := elem.Attribute("data-topic-id")
		if err == nil && dataID != nil {
			topic.TopicID = *dataID
		}
	}

	// 获取内容
	contentElem, err := elem.Element(".content, .topic-content, [class*='content']")
	if err == nil && contentElem != nil {
		text, _ := contentElem.Text()
		topic.Content = strings.TrimSpace(text)
	}

	// 获取作者信息
	authorElem, err := elem.Element(".author, .user-name, [class*='author']")
	if err == nil && authorElem != nil {
		text, _ := authorElem.Text()
		topic.Author.Name = strings.TrimSpace(text)
	}

	// 获取时间
	timeElem, err := elem.Element(".time, .create-time, [class*='time']")
	if err == nil && timeElem != nil {
		text, _ := timeElem.Text()
		topic.CreateTime = strings.TrimSpace(text)
	}

	// 获取互动数据
	t.parseInteractionData(elem, topic)

	// 检查是否加精
	digestedElem, err := elem.Element(".digested, .essence, [class*='digest']")
	if err == nil && digestedElem != nil {
		topic.Digested = true
	}

	// 获取图片
	imgElements, err := elem.Elements("img[class*='content'], .images img")
	if err == nil {
		for _, img := range imgElements {
			src, _ := img.Attribute("src")
			if src != nil && *src != "" {
				topic.Images = append(topic.Images, *src)
			}
		}
	}

	if topic.Content == "" && topic.TopicID == "" {
		return nil, nil // 跳过无效元素
	}

	return topic, nil
}

// parseInteractionData 解析互动数据
func (t *TopicsAction) parseInteractionData(elem *rod.Element, topic *Topic) {
	// 点赞数
	likeElem, err := elem.Element(".like-count, [class*='like'] .count, [class*='like']")
	if err == nil && likeElem != nil {
		text, _ := likeElem.Text()
		re := regexp.MustCompile(`\d+`)
		numStr := re.FindString(text)
		if numStr != "" {
			topic.LikeCount, _ = strconv.Atoi(numStr)
		}
	}

	// 评论数
	commentElem, err := elem.Element(".comment-count, [class*='comment'] .count, [class*='comment']")
	if err == nil && commentElem != nil {
		text, _ := commentElem.Text()
		re := regexp.MustCompile(`\d+`)
		numStr := re.FindString(text)
		if numStr != "" {
			topic.CommentCount, _ = strconv.Atoi(numStr)
		}
	}
}

// APITopicInfoResponse API 主题详情响应
type APITopicInfoResponse struct {
	Succeeded bool `json:"succeeded"`
	RespData  struct {
		Topic APITopicInfo `json:"topic"`
	} `json:"resp_data"`
}

// APITopicInfo API 主题详情结构
type APITopicInfo struct {
	TopicID       int64  `json:"topic_id"`
	TopicUID      string `json:"topic_uid"`
	Type          string `json:"type"`
	CreateTime    string `json:"create_time"`
	LikesCount    int    `json:"likes_count"`
	CommentsCount int    `json:"comments_count"`
	RewardsCount  int    `json:"rewards_count"`
	ReadingCount  int    `json:"reading_count"`
	ReadersCount  int    `json:"readers_count"`
	Digested      bool   `json:"digested"`
	Sticky        bool   `json:"sticky"`
	Group         struct {
		GroupID int64  `json:"group_id"`
		Name    string `json:"name"`
	} `json:"group"`
	Talk *struct {
		Owner struct {
			UserID    int64  `json:"user_id"`
			Name      string `json:"name"`
			AvatarURL string `json:"avatar_url"`
		} `json:"owner"`
		Text   string `json:"text"`
		Images []struct {
			ImageID int64 `json:"image_id"`
			Large   struct {
				URL string `json:"url"`
			} `json:"large"`
			Thumbnail struct {
				URL string `json:"url"`
			} `json:"thumbnail"`
		} `json:"images"`
	} `json:"talk,omitempty"`
	Question *struct {
		Owner struct {
			UserID    int64  `json:"user_id"`
			Name      string `json:"name"`
			AvatarURL string `json:"avatar_url"`
		} `json:"owner"`
		Text string `json:"text"`
	} `json:"question,omitempty"`
	Answer *struct {
		Owner struct {
			UserID    int64  `json:"user_id"`
			Name      string `json:"name"`
			AvatarURL string `json:"avatar_url"`
		} `json:"owner"`
		Text string `json:"text"`
	} `json:"answer,omitempty"`
}

// APICommentsResponse API 评论列表响应
type APICommentsResponse struct {
	Succeeded bool `json:"succeeded"`
	RespData  struct {
		Comments []APIComment `json:"comments"`
	} `json:"resp_data"`
}

// APIComment API 评论结构
type APIComment struct {
	CommentID  int64  `json:"comment_id"`
	CreateTime string `json:"create_time"`
	Owner      struct {
		UserID    int64  `json:"user_id"`
		Name      string `json:"name"`
		AvatarURL string `json:"avatar_url"`
	} `json:"owner"`
	Text       string `json:"text"`
	LikesCount int    `json:"likes_count"`
	Repliee    *struct {
		UserID int64  `json:"user_id"`
		Name   string `json:"name"`
	} `json:"repliee,omitempty"`
}

// GetTopicDetail 获取主题详情
func (t *TopicsAction) GetTopicDetail(ctx context.Context, topicID string) (*TopicDetail, error) {
	logrus.Infof("获取主题详情: %s", topicID)

	cookies, err := t.effectiveCookies()
	if err != nil {
		return nil, fmt.Errorf("获取 cookies 失败: %w", err)
	}

	// 调用主题详情 API
	topicInfo, err := t.fetchTopicInfo(ctx, topicID, cookies)
	if err != nil {
		logrus.Warnf("API 获取主题详情失败: %v，尝试 DOM 解析", err)
		return t.getTopicDetailFromDOM(ctx, topicID)
	}

	// 调用评论列表 API
	comments, err := t.fetchComments(ctx, topicID, cookies)
	if err != nil {
		logrus.Warnf("API 获取评论失败: %v", err)
		comments = []Comment{}
	}

	// 构建返回结果
	detail := t.convertAPITopicInfoToDetail(topicInfo)
	detail.Comments = comments

	logrus.Infof("通过 API 获取主题详情成功")
	return detail, nil
}

// fetchTopicInfo 通过 API 获取主题信息
func (t *TopicsAction) fetchTopicInfo(ctx context.Context, topicID string, cookies []*proto.NetworkCookie) (*APITopicInfo, error) {
	apiURL := fmt.Sprintf("%s/topics/%s/info", ZsxqAPIBaseURL, topicID)
	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")
	req.Header.Set("Referer", "https://wx.zsxq.com/")
	req.Header.Set("Origin", "https://wx.zsxq.com")

	for _, cookie := range cookies {
		req.AddCookie(&http.Cookie{Name: cookie.Name, Value: cookie.Value})
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API 返回状态码 %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var apiResp APITopicInfoResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, err
	}

	if !apiResp.Succeeded {
		logrus.Warnf("API 响应内容: %s", string(body))
		return nil, fmt.Errorf("API 请求未成功")
	}

	return &apiResp.RespData.Topic, nil
}

// fetchComments 通过 API 获取评论列表
func (t *TopicsAction) fetchComments(ctx context.Context, topicID string, cookies []*proto.NetworkCookie) ([]Comment, error) {
	apiURL := fmt.Sprintf("%s/topics/%s/comments?sort=asc&count=30", ZsxqAPIBaseURL, topicID)
	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")
	req.Header.Set("Referer", "https://wx.zsxq.com/")
	req.Header.Set("Origin", "https://wx.zsxq.com")

	for _, cookie := range cookies {
		req.AddCookie(&http.Cookie{Name: cookie.Name, Value: cookie.Value})
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API 返回状态码 %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var apiResp APICommentsResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, err
	}

	// 转换为 Comment 结构
	comments := make([]Comment, 0, len(apiResp.RespData.Comments))
	for _, c := range apiResp.RespData.Comments {
		comment := Comment{
			CommentID:  strconv.FormatInt(c.CommentID, 10),
			Content:    c.Text,
			CreateTime: c.CreateTime,
			LikeCount:  c.LikesCount,
			Author: Author{
				UserID: strconv.FormatInt(c.Owner.UserID, 10),
				Name:   c.Owner.Name,
				Avatar: c.Owner.AvatarURL,
			},
		}
		if c.Repliee != nil {
			comment.ReplyTo = &Author{
				UserID: strconv.FormatInt(c.Repliee.UserID, 10),
				Name:   c.Repliee.Name,
			}
		}
		comments = append(comments, comment)
	}

	return comments, nil
}

// convertAPITopicInfoToDetail 将 API 主题信息转换为 TopicDetail
func (t *TopicsAction) convertAPITopicInfoToDetail(info *APITopicInfo) *TopicDetail {
	detail := &TopicDetail{
		Topic: Topic{
			TopicID:      strconv.FormatInt(info.TopicID, 10),
			GroupID:      strconv.FormatInt(info.Group.GroupID, 10),
			Type:         info.Type,
			CreateTime:   info.CreateTime,
			LikeCount:    info.LikesCount,
			CommentCount: info.CommentsCount,
			RewardCount:  info.RewardsCount,
			Digested:     info.Digested,
		},
		ReadingCount: info.ReadingCount,
		ReadersCount: info.ReadersCount,
		Sticky:       info.Sticky,
	}

	// 根据类型获取内容和作者
	switch info.Type {
	case "talk":
		if info.Talk != nil {
			detail.Topic.Content = info.Talk.Text
			detail.Topic.Author = Author{
				UserID: strconv.FormatInt(info.Talk.Owner.UserID, 10),
				Name:   info.Talk.Owner.Name,
				Avatar: info.Talk.Owner.AvatarURL,
			}
			for _, img := range info.Talk.Images {
				if img.Large.URL != "" {
					detail.Topic.Images = append(detail.Topic.Images, img.Large.URL)
				} else if img.Thumbnail.URL != "" {
					detail.Topic.Images = append(detail.Topic.Images, img.Thumbnail.URL)
				}
			}
		}
	case "q&a", "solution":
		if info.Question != nil {
			detail.Topic.Content = info.Question.Text
			detail.Topic.Author = Author{
				UserID: strconv.FormatInt(info.Question.Owner.UserID, 10),
				Name:   info.Question.Owner.Name,
				Avatar: info.Question.Owner.AvatarURL,
			}
		}
		if info.Answer != nil {
			detail.AnswerContent = info.Answer.Text
			detail.AnswerAuthor = Author{
				UserID: strconv.FormatInt(info.Answer.Owner.UserID, 10),
				Name:   info.Answer.Owner.Name,
				Avatar: info.Answer.Owner.AvatarURL,
			}
		}
	}

	return detail
}

// getTopicDetailFromDOM 从 DOM 获取主题详情（回退方案）
func (t *TopicsAction) getTopicDetailFromDOM(ctx context.Context, topicID string) (*TopicDetail, error) {
	logrus.Info("使用 DOM 解析方式获取主题详情")

	url := fmt.Sprintf("%s/topic/%s", ZsxqBaseURL, topicID)
	if err := t.page.Navigate(url); err != nil {
		return nil, fmt.Errorf("导航到主题页面失败: %w", err)
	}

	if err := t.page.WaitLoad(); err != nil {
		return nil, fmt.Errorf("等待页面加载失败: %w", err)
	}

	time.Sleep(3 * time.Second)

	detail := &TopicDetail{
		Topic: Topic{TopicID: topicID},
	}

	contentElem, err := t.page.Element(".topic-content, .content, .post-content")
	if err == nil && contentElem != nil {
		text, _ := contentElem.Text()
		detail.Topic.Content = strings.TrimSpace(text)
	}

	authorElem, err := t.page.Element(".author-name, .user-name")
	if err == nil && authorElem != nil {
		text, _ := authorElem.Text()
		detail.Topic.Author.Name = strings.TrimSpace(text)
	}

	detail.Comments, _ = t.getComments()

	return detail, nil
}

// getComments 获取评论列表
func (t *TopicsAction) getComments() ([]Comment, error) {
	var comments []Comment

	commentElements, err := t.page.Elements(".comment-item, [class*='comment-item']")
	if err != nil {
		return comments, nil
	}

	for _, elem := range commentElements {
		comment := Comment{}

		// 内容
		contentElem, err := elem.Element(".comment-content, .content")
		if err == nil && contentElem != nil {
			text, _ := contentElem.Text()
			comment.Content = strings.TrimSpace(text)
		}

		// 作者
		authorElem, err := elem.Element(".comment-author, .user-name")
		if err == nil && authorElem != nil {
			text, _ := authorElem.Text()
			comment.Author.Name = strings.TrimSpace(text)
		}

		// 时间
		timeElem, err := elem.Element(".comment-time, .time")
		if err == nil && timeElem != nil {
			text, _ := timeElem.Text()
			comment.CreateTime = strings.TrimSpace(text)
		}

		if comment.Content != "" {
			comments = append(comments, comment)
		}
	}

	return comments, nil
}

// SearchTopics 搜索主题
func (t *TopicsAction) SearchTopics(ctx context.Context, groupID, keyword string) ([]Topic, error) {
	logrus.Infof("搜索星球 %s 中的主题: %s", groupID, keyword)

	cookies, err := t.effectiveCookies()
	if err != nil {
		logrus.Warnf("获取 cookies 失败: %v，尝试 DOM 解析", err)
		return t.searchTopicsFromDOM(ctx, groupID, keyword)
	}

	// 调用搜索 API
	topics, err := t.fetchSearchTopics(ctx, groupID, keyword, cookies)
	if err != nil {
		logrus.Warnf("API 搜索失败: %v，尝试 DOM 解析", err)
		return t.searchTopicsFromDOM(ctx, groupID, keyword)
	}

	logrus.Infof("通过 API 搜索到 %d 个主题", len(topics))
	return topics, nil
}

// fetchSearchTopics 通过 API 搜索主题
func (t *TopicsAction) fetchSearchTopics(ctx context.Context, groupID, keyword string, cookies []*proto.NetworkCookie) ([]Topic, error) {
	apiURL := fmt.Sprintf("%s/search/groups/%s/topics?keyword=%s&count=20", ZsxqAPIBaseURL, groupID, keyword)
	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")
	req.Header.Set("Referer", "https://wx.zsxq.com/")
	req.Header.Set("Origin", "https://wx.zsxq.com")

	for _, cookie := range cookies {
		req.AddCookie(&http.Cookie{Name: cookie.Name, Value: cookie.Value})
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API 返回状态码 %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var apiResp APITopicsResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, err
	}

	if !apiResp.Succeeded {
		return nil, fmt.Errorf("API 请求未成功")
	}

	// 转换为 Topic 结构
	topics := make([]Topic, 0, len(apiResp.RespData.Topics))
	for _, apiTopic := range apiResp.RespData.Topics {
		topic := t.convertAPITopicToTopic(apiTopic, groupID)
		topics = append(topics, topic)
	}

	return topics, nil
}

// searchTopicsFromDOM 从 DOM 搜索主题（回退方案）
func (t *TopicsAction) searchTopicsFromDOM(ctx context.Context, groupID, keyword string) ([]Topic, error) {
	logrus.Info("使用 DOM 解析方式搜索主题")

	url := fmt.Sprintf("%s/group/%s/search?keyword=%s", ZsxqBaseURL, groupID, keyword)
	if err := t.page.Navigate(url); err != nil {
		return nil, fmt.Errorf("导航到搜索页面失败: %w", err)
	}

	if err := t.page.WaitLoad(); err != nil {
		return nil, fmt.Errorf("等待页面加载失败: %w", err)
	}

	time.Sleep(3 * time.Second)

	var topics []Topic
	topicSelectors := []string{
		".search-result-item",
		".topic-item",
		"[class*='result']",
	}

	for _, selector := range topicSelectors {
		elements, err := t.page.Elements(selector)
		if err != nil || len(elements) == 0 {
			continue
		}

		for _, elem := range elements {
			topic, err := t.parseTopicElement(elem, groupID)
			if err != nil {
				continue
			}
			if topic != nil {
				topics = append(topics, *topic)
			}
		}

		if len(topics) > 0 {
			break
		}
	}

	return topics, nil
}
