package zsxq

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	"github.com/sirupsen/logrus"
)

const (
	// ZSXQ URL
	ZsxqBaseURL  = "https://wx.zsxq.com"
	ZsxqLoginURL = "https://wx.zsxq.com"
)

// Login 登录操作
type Login struct {
	page *rod.Page
}

// NewLogin 创建登录操作实例
func NewLogin(page *rod.Page) *Login {
	return &Login{page: page}
}

// CheckLoginStatus 检查登录状态
func (l *Login) CheckLoginStatus(ctx context.Context) (bool, error) {
	logrus.Info("检查知识星球登录状态")

	// 导航到知识星球首页
	err := l.page.Navigate(ZsxqBaseURL)
	if err != nil {
		return false, fmt.Errorf("导航到知识星球失败: %w", err)
	}

	// 等待页面加载
	err = l.page.WaitLoad()
	if err != nil {
		return false, fmt.Errorf("等待页面加载失败: %w", err)
	}

	// 等待一段时间让页面完全渲染
	time.Sleep(2 * time.Second)

	// 获取当前 URL
	currentURL := l.page.MustInfo().URL

	// 如果 URL 是登录页面，说明未登录
	if currentURL == ZsxqBaseURL+"/login" || currentURL == ZsxqBaseURL+"/login/" {
		logrus.Info("当前在登录页面，未登录")
		return false, nil
	}

	// 检查是否存在登录后才有的元素（如：加入的星球、创建/管理的星球）
	loginIndicators := []string{
		"text=加入的星球",
		"text=创建/管理的星球",
		"[class*='group-list']",
		"[class*='sidebar']",
	}

	for _, selector := range loginIndicators {
		element, err := l.page.Timeout(3 * time.Second).Element(selector)
		if err == nil && element != nil {
			logrus.Info("已检测到登录状态（找到登录指示元素）")
			return true, nil
		}
	}

	// 尝试通过页面文本判断
	pageText, err := l.page.MustElement("body").Text()
	if err == nil {
		if strings.Contains(pageText, "加入的星球") || strings.Contains(pageText, "创建/管理的星球") || strings.Contains(pageText, "点击发表主题") {
			logrus.Info("已检测到登录状态（通过页面文本）")
			return true, nil
		}
	}

	// 检查是否有二维码（未登录状态的标志）
	qrcodeSelectors := []string{
		"text=获取登录二维码",
		"text=扫码登录",
		".qrcode-container",
	}

	for _, selector := range qrcodeSelectors {
		element, err := l.page.Timeout(2 * time.Second).Element(selector)
		if err == nil && element != nil {
			logrus.Info("检测到二维码元素，未登录")
			return false, nil
		}
	}

	// 如果 URL 不是登录页且没有明确的未登录标志，假定已登录
	if currentURL != ZsxqBaseURL && currentURL != ZsxqBaseURL+"/" {
		logrus.Infof("URL 不是首页/登录页 (%s)，假定已登录", currentURL)
		return true, nil
	}

	logrus.Info("未检测到登录状态")
	return false, nil
}

// FetchQrcodeImage 获取登录二维码图片
func (l *Login) FetchQrcodeImage(ctx context.Context) (string, bool, error) {
	logrus.Info("获取知识星球登录二维码")

	// 导航到知识星球登录页
	err := l.page.Navigate(ZsxqLoginURL + "/login")
	if err != nil {
		return "", false, fmt.Errorf("导航到知识星球失败: %w", err)
	}

	// 等待页面加载
	err = l.page.WaitLoad()
	if err != nil {
		return "", false, fmt.Errorf("等待页面加载失败: %w", err)
	}

	// 等待页面渲染
	time.Sleep(2 * time.Second)

	// 点击"获取登录二维码"按钮
	getQrcodeSelectors := []string{
		"button:has-text('获取登录二维码')",
		"button:contains('获取登录二维码')",
		".get-qrcode-btn",
	}

	for _, selector := range getQrcodeSelectors {
		btn, err := l.page.Timeout(3 * time.Second).Element(selector)
		if err == nil && btn != nil {
			logrus.Info("找到获取二维码按钮，点击...")
			_ = btn.Click(proto.InputMouseButtonLeft, 1)
			time.Sleep(1 * time.Second)
			break
		}
	}

	// 尝试通过文本内容查找按钮
	elements, err := l.page.Elements("button")
	if err == nil {
		for _, el := range elements {
			text, _ := el.Text()
			if text == "获取登录二维码" {
				logrus.Info("通过文本找到获取二维码按钮，点击...")
				_ = el.Click(proto.InputMouseButtonLeft, 1)
				time.Sleep(1 * time.Second)
				break
			}
		}
	}

	// 处理用户协议对话框 - 点击"同意"按钮
	agreeSelectors := []string{
		"button:has-text('同意')",
		".agree-btn",
	}

	for _, selector := range agreeSelectors {
		btn, err := l.page.Timeout(2 * time.Second).Element(selector)
		if err == nil && btn != nil {
			logrus.Info("找到同意按钮，点击...")
			_ = btn.Click(proto.InputMouseButtonLeft, 1)
			time.Sleep(1 * time.Second)
			break
		}
	}

	// 尝试通过文本内容查找同意按钮
	elements, err = l.page.Elements("button")
	if err == nil {
		for _, el := range elements {
			text, _ := el.Text()
			if text == "同意" {
				logrus.Info("通过文本找到同意按钮，点击...")
				_ = el.Click(proto.InputMouseButtonLeft, 1)
				time.Sleep(2 * time.Second)
				break
			}
		}
	}

	// 等待二维码加载
	time.Sleep(3 * time.Second)

	// 尝试找到二维码图片 - 知识星球使用 iframe 加载微信二维码
	qrcodeSelectors := []string{
		"iframe img",
		".qrcode-container img",
		".login-qrcode img",
		"[class*='qrcode'] img",
		".scan-qrcode img",
		"img[src*='qrcode']",
		"img[src*='login']",
		"img[alt*='二维码']",
	}

	var qrcodeImg *rod.Element
	for _, selector := range qrcodeSelectors {
		element, err := l.page.Timeout(3 * time.Second).Element(selector)
		if err == nil && element != nil {
			qrcodeImg = element
			logrus.Infof("找到二维码元素: %s", selector)
			break
		}
	}

	// 如果没找到二维码图片，截取整个页面
	if qrcodeImg == nil {
		logrus.Info("未找到二维码元素，截取整个页面")
		screenshot, err := l.page.Screenshot(true, &proto.PageCaptureScreenshot{
			Format: proto.PageCaptureScreenshotFormatPng,
		})
		if err != nil {
			return "", false, fmt.Errorf("获取二维码失败，也无法截图: %w", err)
		}
		base64Img := "data:image/png;base64," + base64.StdEncoding.EncodeToString(screenshot)
		return base64Img, false, nil
	}

	// 获取二维码图片的 src 或截图
	src, err := qrcodeImg.Attribute("src")
	if err == nil && src != nil && *src != "" {
		// 如果是 data URL，直接返回
		if len(*src) > 10 && (*src)[:10] == "data:image" {
			return *src, false, nil
		}
	}

	// 对二维码元素截图
	screenshot, err := qrcodeImg.Screenshot(proto.PageCaptureScreenshotFormatPng, 100)
	if err != nil {
		// 如果元素截图失败，截取整个页面
		logrus.Warnf("二维码元素截图失败: %v，尝试全页面截图", err)
		fullScreenshot, err := l.page.Screenshot(true, &proto.PageCaptureScreenshot{
			Format: proto.PageCaptureScreenshotFormatPng,
		})
		if err != nil {
			return "", false, fmt.Errorf("截图失败: %w", err)
		}
		base64Img := "data:image/png;base64," + base64.StdEncoding.EncodeToString(fullScreenshot)
		return base64Img, false, nil
	}

	base64Img := "data:image/png;base64," + base64.StdEncoding.EncodeToString(screenshot)
	return base64Img, false, nil
}

// WaitForLogin 等待用户扫码登录
func (l *Login) WaitForLogin(ctx context.Context) bool {
	logrus.Info("等待用户扫码登录...")

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logrus.Info("登录等待超时")
			return false
		case <-ticker.C:
			// 检查当前页面 URL 是否已经跳转（不导航到新页面）
			currentURL := l.page.MustInfo().URL
			logrus.Infof("当前 URL: %s", currentURL)

			// 如果 URL 不再是登录页，说明登录成功了
			if !strings.Contains(currentURL, "/login") && currentURL != ZsxqBaseURL && currentURL != ZsxqBaseURL+"/" {
				logrus.Info("URL 已跳转，用户已成功登录")
				return true
			}

			// 检查页面是否有登录成功的特征
			pageText, err := l.page.MustElement("body").Text()
			if err == nil {
				if strings.Contains(pageText, "加入的星球") || strings.Contains(pageText, "创建/管理的星球") || strings.Contains(pageText, "点击发表主题") {
					logrus.Info("检测到登录成功特征（通过页面文本）")
					return true
				}
			}
		}
	}
}
