package zsxq

import (
	"context"
	"fmt"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	"github.com/sirupsen/logrus"
)

// CommentAction 评论操作
type CommentAction struct {
	page *rod.Page
}

// NewCommentAction 创建评论操作实例
func NewCommentAction(page *rod.Page) *CommentAction {
	return &CommentAction{page: page}
}

// PostComment 发表评论到主题
func (c *CommentAction) PostComment(ctx context.Context, topicID, content string) error {
	logrus.Infof("发表评论到主题: %s", topicID)

	// 导航到主题页面
	url := fmt.Sprintf("%s/topic/%s", ZsxqBaseURL, topicID)
	err := c.page.Navigate(url)
	if err != nil {
		return fmt.Errorf("导航到主题页面失败: %w", err)
	}

	err = c.page.WaitLoad()
	if err != nil {
		return fmt.Errorf("等待页面加载失败: %w", err)
	}

	time.Sleep(2 * time.Second)

	// 步骤1: 点击"评论"图标/按钮来打开评论输入框
	// 知识星球页面上有 "点赞"、"评论"、"收藏"、"分享" 等按钮
	var commentTrigger *rod.Element

	// 方法1: 通过 XPath 查找包含"评论"文本的元素
	commentTriggerXpaths := []string{
		"//*[@description='评论']",
		"//*[contains(text(), '评论')]",
		"//*[contains(@class, 'comment')]",
	}
	for _, xpath := range commentTriggerXpaths {
		elements, err := c.page.ElementsX(xpath)
		if err == nil && len(elements) > 0 {
			for _, elem := range elements {
				visible, _ := elem.Visible()
				if visible {
					// 排除已经是输入框的元素
					tagName, _ := elem.Eval(`() => this.tagName`)
					if tagName != nil && tagName.Value.Str() != "TEXTAREA" && tagName.Value.Str() != "INPUT" {
						commentTrigger = elem
						break
					}
				}
			}
			if commentTrigger != nil {
				break
			}
		}
	}

	if commentTrigger != nil {
		err = commentTrigger.Click(proto.InputMouseButtonLeft, 1)
		if err != nil {
			logrus.Warnf("点击评论按钮失败: %v", err)
		}
		time.Sleep(1 * time.Second)
	}

	// 步骤2: 找到评论输入框（contenteditable 区域）
	commentInputSelectors := []string{
		"[contenteditable='true']",
		".ql-editor",
		".ProseMirror",
		"[data-placeholder*='评论']",
		"textarea[placeholder*='评论']",
		"textarea",
	}

	var commentInput *rod.Element
	for _, selector := range commentInputSelectors {
		elements, err := c.page.Timeout(5 * time.Second).Elements(selector)
		if err == nil && len(elements) > 0 {
			for _, elem := range elements {
				visible, _ := elem.Visible()
				if visible {
					commentInput = elem
					break
				}
			}
			if commentInput != nil {
				break
			}
		}
	}

	if commentInput == nil {
		return fmt.Errorf("未找到评论输入框")
	}

	// 点击并聚焦输入框
	err = commentInput.Click(proto.InputMouseButtonLeft, 1)
	if err != nil {
		logrus.Warnf("点击评论输入框失败: %v，尝试直接输入", err)
	}
	time.Sleep(500 * time.Millisecond)

	// 使用多种方式尝试输入内容
	_, evalErr := commentInput.Eval(`(text) => {
		this.focus();
		this.innerText = text;
		this.dispatchEvent(new Event('input', { bubbles: true }));
		this.dispatchEvent(new Event('change', { bubbles: true }));
	}`, content)
	if evalErr != nil {
		err = commentInput.Input(content)
		if err != nil {
			return fmt.Errorf("输入评论内容失败: %w", err)
		}
	}

	time.Sleep(500 * time.Millisecond)

	// 步骤3: 点击发送/提交按钮
	var submitBtn *rod.Element

	// 方法1: 通过 XPath 查找"评论"按钮（提交按钮通常也叫"评论"）
	submitXpaths := []string{
		"//button[contains(text(), '评论')]",
		"//button[contains(text(), '发送')]",
		"//button[contains(text(), '提交')]",
		"//*[contains(@class, 'send')][contains(@class, 'btn')]",
	}
	for _, xpath := range submitXpaths {
		elements, err := c.page.ElementsX(xpath)
		if err == nil && len(elements) > 0 {
			for _, elem := range elements {
				visible, _ := elem.Visible()
				if visible {
					submitBtn = elem
					break
				}
			}
			if submitBtn != nil {
				break
			}
		}
	}

	// 方法2: 通过 CSS 选择器
	if submitBtn == nil {
		sendBtnSelectors := []string{
			"button[class*='submit']",
			"button[class*='send']",
			".comment-send",
			".send-comment",
		}
		for _, selector := range sendBtnSelectors {
			btn, err := c.page.Timeout(3 * time.Second).Element(selector)
			if err == nil && btn != nil {
				visible, _ := btn.Visible()
				if visible {
					submitBtn = btn
					break
				}
			}
		}
	}

	if submitBtn != nil {
		err = submitBtn.Click(proto.InputMouseButtonLeft, 1)
		if err != nil {
			logrus.Warnf("点击提交按钮失败: %v", err)
		} else {
			logrus.Info("评论提交成功")
		}
	} else {
		logrus.Warn("未找到评论提交按钮")
	}

	// 等待评论发送完成
	time.Sleep(2 * time.Second)

	return nil
}

// LikeTopic 点赞主题
func (c *CommentAction) LikeTopic(ctx context.Context, topicID string) error {
	logrus.Infof("点赞主题: %s", topicID)

	// 导航到主题页面
	url := fmt.Sprintf("%s/topic/%s", ZsxqBaseURL, topicID)
	err := c.page.Navigate(url)
	if err != nil {
		return fmt.Errorf("导航到主题页面失败: %w", err)
	}

	err = c.page.WaitLoad()
	if err != nil {
		return fmt.Errorf("等待页面加载失败: %w", err)
	}

	time.Sleep(2 * time.Second)

	// 找到点赞按钮
	// 知识星球页面上有 description="点赞" 的元素
	var likeBtn *rod.Element

	// 方法1: 通过 XPath 查找 description 属性或文本
	likeXpaths := []string{
		"//*[@description='点赞']",
		"//*[contains(text(), '点赞')]",
		"//*[contains(text(), '赞')]",
	}
	for _, xpath := range likeXpaths {
		elements, err := c.page.ElementsX(xpath)
		if err == nil && len(elements) > 0 {
			for _, elem := range elements {
				visible, _ := elem.Visible()
				if visible {
					likeBtn = elem
					break
				}
			}
			if likeBtn != nil {
				break
			}
		}
	}

	// 方法2: 通过 CSS 选择器
	if likeBtn == nil {
		likeBtnSelectors := []string{
			"[class*='like']",
			"[class*='zan']",
			".thumb-up",
			".like-btn",
		}
		for _, selector := range likeBtnSelectors {
			btn, err := c.page.Timeout(3 * time.Second).Element(selector)
			if err == nil && btn != nil {
				visible, _ := btn.Visible()
				if visible {
					likeBtn = btn
					break
				}
			}
		}
	}

	if likeBtn == nil {
		return fmt.Errorf("未找到点赞按钮")
	}

	err = likeBtn.Click(proto.InputMouseButtonLeft, 1)
	if err != nil {
		return fmt.Errorf("点击点赞按钮失败: %w", err)
	}

	logrus.Info("点赞成功")
	time.Sleep(1 * time.Second)

	return nil
}
