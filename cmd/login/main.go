package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/Tangc/zsxq-mcp/browser"
	"github.com/Tangc/zsxq-mcp/configs"
	"github.com/Tangc/zsxq-mcp/cookies"
	"github.com/Tangc/zsxq-mcp/zsxq"
)

func main() {
	var (
		headless bool
		binPath  string
	)
	flag.BoolVar(&headless, "headless", false, "是否无头模式（登录时建议使用非无头模式）")
	flag.StringVar(&binPath, "bin", "", "浏览器二进制文件路径")
	flag.Parse()

	if len(binPath) == 0 {
		binPath = os.Getenv("ROD_BROWSER_BIN")
	}

	configs.InitHeadless(headless)
	configs.SetBinPath(binPath)

	fmt.Println("========================================")
	fmt.Println("  知识星球登录工具")
	fmt.Println("========================================")
	fmt.Println()

	// 创建浏览器实例
	b := browser.NewBrowser(configs.IsHeadless(), browser.WithBinPath(configs.GetBinPath()))
	defer b.Close()

	page := b.NewPage()
	defer page.Close()

	loginAction := zsxq.NewLogin(page)

	ctx := context.Background()

	// 检查是否已登录
	isLoggedIn, err := loginAction.CheckLoginStatus(ctx)
	if err != nil {
		logrus.Errorf("检查登录状态失败: %v", err)
	}

	if isLoggedIn {
		fmt.Println("✅ 你已经处于登录状态！")
		fmt.Println()
		fmt.Println("如需重新登录，请先删除 cookies 文件：")
		fmt.Printf("  rm %s\n", cookies.GetCookiesFilePath())
		return
	}

	fmt.Println("正在打开知识星球登录页面...")
	fmt.Println("请在浏览器中扫码登录。")
	fmt.Println()

	// 获取二维码
	_, _, err = loginAction.FetchQrcodeImage(ctx)
	if err != nil {
		logrus.Errorf("获取登录页面失败: %v", err)
		return
	}

	fmt.Println("等待扫码登录...")
	fmt.Println("（超时时间: 4 分钟）")
	fmt.Println()

	// 等待登录
	ctxTimeout, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()

	if loginAction.WaitForLogin(ctxTimeout) {
		// 保存 cookies
		cks, err := page.Browser().GetCookies()
		if err != nil {
			logrus.Errorf("获取 cookies 失败: %v", err)
			return
		}

		data, err := json.Marshal(cks)
		if err != nil {
			logrus.Errorf("序列化 cookies 失败: %v", err)
			return
		}

		cookieLoader := cookies.NewLoadCookie(cookies.GetCookiesFilePath())
		if err := cookieLoader.SaveCookies(data); err != nil {
			logrus.Errorf("保存 cookies 失败: %v", err)
			return
		}

		fmt.Println()
		fmt.Println("========================================")
		fmt.Println("  ✅ 登录成功！")
		fmt.Println("========================================")
		fmt.Println()
		fmt.Printf("Cookies 已保存到: %s\n", cookies.GetCookiesFilePath())
		fmt.Println()
		fmt.Println("你现在可以启动 zsxq-mcp 服务了：")
		fmt.Println("  go run .")
	} else {
		fmt.Println()
		fmt.Println("❌ 登录超时或失败")
		fmt.Println("请重新运行此程序进行登录。")
	}
}
