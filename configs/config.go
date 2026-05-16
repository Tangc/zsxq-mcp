package configs

var (
	headless        bool
	binPath         string
	cookiesFromFile string // 若非空，HTTP 调用使用文件中的 cookies 而非 rod 浏览器实例
)

// Username 默认用户名（用于显示）
const Username = "zsxq-mcp"

// InitHeadless 初始化无头模式配置
func InitHeadless(h bool) {
	headless = h
}

// IsHeadless 返回是否无头模式
func IsHeadless() bool {
	return headless
}

// SetBinPath 设置浏览器二进制文件路径
func SetBinPath(path string) {
	binPath = path
}

// GetBinPath 获取浏览器二进制文件路径
func GetBinPath() string {
	return binPath
}

// SetCookiesFromFile 设置 cookie 文件路径。
// 非空时，所有 zsxq HTTP API 调用将使用文件中的 cookies 而不是 rod 浏览器实例。
// 主要用于：(1) 规避 zsxq 反爬限流（code=1059）(2) 减少 rod 浏览器开销。
func SetCookiesFromFile(path string) {
	cookiesFromFile = path
}

// GetCookiesFromFile 获取 cookie 文件路径，空字符串表示走 rod 浏览器实例。
func GetCookiesFromFile() string {
	return cookiesFromFile
}
