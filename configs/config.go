package configs

var (
	headless bool
	binPath  string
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
