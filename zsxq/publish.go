package zsxq

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	"github.com/sirupsen/logrus"
)

// PublishAction 发布操作
type PublishAction struct {
	page *rod.Page
}

// NewPublishAction 创建发布操作实例
func NewPublishAction(page *rod.Page) *PublishAction {
	return &PublishAction{page: page}
}

// Publish 发布内容到知识星球
func (p *PublishAction) Publish(ctx context.Context, content PublishContent) error {
	logrus.Infof("发布内容到星球: %s", content.GroupID)

	// 导航到星球页面
	url := fmt.Sprintf("%s/group/%s", ZsxqBaseURL, content.GroupID)
	err := p.page.Navigate(url)
	if err != nil {
		return fmt.Errorf("导航到星球页面失败: %w", err)
	}

	err = p.page.WaitLoad()
	if err != nil {
		return fmt.Errorf("等待页面加载失败: %w", err)
	}

	time.Sleep(2 * time.Second)

	// 找到并点击发布入口（"点击发表主题..."区域）
	// 知识星球使用特定的发布入口区域，优先通过文本内容查找
	var publishEntry *rod.Element

	// 方法1: 通过包含特定文本的元素查找
	textSelectors := []string{
		"//*[contains(text(), '发表主题')]",
		"//*[contains(text(), '写点什么')]",
		"//*[contains(text(), '发布')]",
	}
	for _, xpath := range textSelectors {
		elements, err := p.page.ElementsX(xpath)
		if err == nil && len(elements) > 0 {
			for _, elem := range elements {
				// 检查是否可点击（不是已经在编辑框内的元素）
				tagName, _ := elem.Eval(`() => this.tagName`)
				if tagName != nil && tagName.Value.Str() != "BUTTON" {
					publishEntry = elem
					break
				}
			}
			if publishEntry != nil {
				break
			}
		}
	}

	// 方法2: 通过 CSS 选择器查找
	if publishEntry == nil {
		cssSelectors := []string{
			".publish-entry",
			".write-entry",
			".topic-input-placeholder",
			"[class*='publish-placeholder']",
			"[class*='input-placeholder']",
		}
		for _, selector := range cssSelectors {
			btn, err := p.page.Timeout(3 * time.Second).Element(selector)
			if err == nil && btn != nil {
				publishEntry = btn
				break
			}
		}
	}

	if publishEntry != nil {
		err = publishEntry.Click(proto.InputMouseButtonLeft, 1)
		if err != nil {
			logrus.Warnf("点击发布入口失败: %v", err)
		}
		time.Sleep(2 * time.Second) // 等待编辑对话框弹出
	} else {
		logrus.Warn("未找到发布入口，尝试直接查找编辑区域")
	}

	// 找到内容输入框（知识星球使用 contenteditable 区域）
	inputSelectors := []string{
		"[contenteditable='true']",
		".ql-editor",         // Quill 编辑器
		".ProseMirror",       // ProseMirror 编辑器
		"[data-placeholder]", // 带 placeholder 的编辑区
		".editor-content",
		"textarea",
		"[class*='editor'][contenteditable]",
	}

	var inputArea *rod.Element
	for _, selector := range inputSelectors {
		elements, err := p.page.Timeout(5 * time.Second).Elements(selector)
		if err == nil && len(elements) > 0 {
			// 查找可见且可编辑的元素
			for _, elem := range elements {
				visible, _ := elem.Visible()
				if visible {
					inputArea = elem
					break
				}
			}
			if inputArea != nil {
				break
			}
		}
	}

	if inputArea == nil {
		return fmt.Errorf("未找到内容输入框")
	}

	// 点击并聚焦输入框
	err = inputArea.Click(proto.InputMouseButtonLeft, 1)
	if err != nil {
		logrus.Warnf("点击输入框失败: %v，尝试直接输入", err)
	}
	time.Sleep(500 * time.Millisecond)

	// 使用多种方式尝试输入内容
	// 方法1: 直接设置 innerText（对于 contenteditable）
	_, evalErr := inputArea.Eval(`(text) => {
		this.focus();
		this.innerText = text;
		// 触发 input 事件
		this.dispatchEvent(new Event('input', { bubbles: true }));
		this.dispatchEvent(new Event('change', { bubbles: true }));
	}`, content.Content)
	if evalErr != nil {
		// 方法2: 使用 Input 方法
		err = inputArea.Input(content.Content)
		if err != nil {
			return fmt.Errorf("输入内容失败: %w", err)
		}
	}

	time.Sleep(1 * time.Second)

	// 上传图片
	if len(content.ImagePaths) > 0 {
		err = p.uploadImages(content.ImagePaths)
		if err != nil {
			logrus.Warnf("上传图片失败: %v", err)
		}
	}

	// 点击发送/提交按钮
	// 知识星球的发布按钮通常是文本为"发布"的按钮
	var submitBtn *rod.Element

	// 方法1: 通过按钮文本查找
	buttonXpaths := []string{
		"//button[contains(text(), '发布')]",
		"//button[contains(text(), '发送')]",
		"//button[contains(text(), '提交')]",
		"//*[contains(@class, 'btn')][contains(text(), '发布')]",
	}
	for _, xpath := range buttonXpaths {
		elements, err := p.page.ElementsX(xpath)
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

	// 方法2: 通过 CSS 选择器查找
	if submitBtn == nil {
		submitSelectors := []string{
			"button[class*='publish']",
			"button[class*='submit']",
			".submit-btn",
			".send-btn",
			".publish-btn",
			"button[type='submit']",
		}
		for _, selector := range submitSelectors {
			btn, err := p.page.Timeout(3 * time.Second).Element(selector)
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
			logrus.Info("点击提交按钮成功")
		}
	} else {
		logrus.Warn("未找到提交按钮")
	}

	// 等待发布完成
	time.Sleep(3 * time.Second)

	logrus.Info("内容发布完成")
	return nil
}

// uploadImages 上传图片
func (p *PublishAction) uploadImages(imagePaths []string) error {
	// 找到图片上传按钮或input
	uploadSelectors := []string{
		"input[type='file']",
		".upload-btn",
		"[class*='upload']",
		".image-upload",
	}

	var uploadInput *rod.Element
	for _, selector := range uploadSelectors {
		elem, err := p.page.Timeout(5 * time.Second).Element(selector)
		if err == nil && elem != nil {
			uploadInput = elem
			break
		}
	}

	if uploadInput == nil {
		return fmt.Errorf("未找到图片上传入口")
	}

	// 验证图片文件存在
	for _, path := range imagePaths {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return fmt.Errorf("图片文件不存在: %s", path)
		}
	}

	// 设置文件
	err := uploadInput.SetFiles(imagePaths)
	if err != nil {
		return fmt.Errorf("设置上传文件失败: %w", err)
	}

	// 等待上传完成
	time.Sleep(2 * time.Second)

	return nil
}
