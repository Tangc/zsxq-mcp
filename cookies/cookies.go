package cookies

import (
	"os"
	"path/filepath"
)

const (
	cookiesFileName = "zsxq_cookies.json"
	cookiesDir      = "data"
)

// LoadCookie Cookie 加载器
type LoadCookie struct {
	path string
}

// NewLoadCookie 创建 Cookie 加载器
func NewLoadCookie(path string) *LoadCookie {
	return &LoadCookie{path: path}
}

// GetCookiesFilePath 获取 cookies 文件路径
func GetCookiesFilePath() string {
	// 优先使用环境变量指定的路径
	if envPath := os.Getenv("ZSXQ_COOKIES_PATH"); envPath != "" {
		return envPath
	}

	// 使用当前工作目录
	cwd, err := os.Getwd()
	if err == nil {
		cwdPath := filepath.Join(cwd, cookiesDir, cookiesFileName)
		if _, err := os.Stat(cwdPath); err == nil {
			return cwdPath
		}
		// 如果文件不存在但目录存在，也使用这个路径
		cwdDir := filepath.Join(cwd, cookiesDir)
		if _, err := os.Stat(cwdDir); err == nil {
			return cwdPath
		}
	}

	// 回退到可执行文件所在目录
	execPath, err := os.Executable()
	if err != nil {
		// 最后回退
		return filepath.Join(cookiesDir, cookiesFileName)
	}
	execDir := filepath.Dir(execPath)
	return filepath.Join(execDir, cookiesDir, cookiesFileName)
}

// LoadCookies 加载 cookies
func (c *LoadCookie) LoadCookies() ([]byte, error) {
	return os.ReadFile(c.path)
}

// SaveCookies 保存 cookies
func (c *LoadCookie) SaveCookies(data []byte) error {
	// 确保目录存在
	dir := filepath.Dir(c.path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(c.path, data, 0644)
}

// DeleteCookies 删除 cookies 文件
func (c *LoadCookie) DeleteCookies() error {
	return os.Remove(c.path)
}
