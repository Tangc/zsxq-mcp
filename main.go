package main

import (
	"flag"
	"os"

	"github.com/sirupsen/logrus"
	"github.com/Tangc/zsxq-mcp/configs"
)

func main() {
	var (
		headless        bool
		binPath         string
		port            string
		cookiesFromFile string
	)
	flag.BoolVar(&headless, "headless", true, "是否无头模式")
	flag.StringVar(&binPath, "bin", "", "浏览器二进制文件路径")
	flag.StringVar(&port, "port", ":18061", "服务端口")
	flag.StringVar(&cookiesFromFile, "cookies-from-file", "",
		"使用文件中的 cookies 而不是 rod 浏览器实例（路径，如 data/zsxq_cookies.json）。"+
			"用于规避 zsxq 反爬限流（code=1059）和减少浏览器开销。")
	flag.Parse()

	if len(binPath) == 0 {
		binPath = os.Getenv("ROD_BROWSER_BIN")
	}
	if cookiesFromFile == "" {
		cookiesFromFile = os.Getenv("ZSXQ_COOKIES_FROM_FILE")
	}

	configs.InitHeadless(headless)
	configs.SetBinPath(binPath)
	configs.SetCookiesFromFile(cookiesFromFile)
	if cookiesFromFile != "" {
		logrus.Infof("使用文件 cookies: %s", cookiesFromFile)
	}

	// 初始化服务
	zsxqService := NewZsxqService()

	// 创建并启动应用服务器
	appServer := NewAppServer(zsxqService)
	if err := appServer.Start(port); err != nil {
		logrus.Fatalf("failed to run server: %v", err)
	}
}
