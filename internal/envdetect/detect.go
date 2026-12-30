package envdetect

import (
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

var (
	javaVersionPattern = regexp.MustCompile(`version "([^"]+)"`)
	nodeVersionPattern = regexp.MustCompile(`v?(\d+)\.\d+\.\d+`)
)

// EnvInfo 描述本机探测到的开发运行环境。
type EnvInfo struct {
	JavaVersion    string // 主版本号，如 "17"、"21"、"8"，未检测到为空
	NodeVersion    string // 主版本号，如 "22"、"20"、"18"，未检测到为空
	PackageManager string // 优先顺序：pnpm > yarn > npm，未检测到为空
}

// Detect 探测当前终端可用的 JDK、Node.js 和前端包管理器。
func Detect() EnvInfo {
	return EnvInfo{
		JavaVersion:    detectJavaMajor(),
		NodeVersion:    detectNodeMajor(),
		PackageManager: detectPackageManager(),
	}
}

func detectJavaMajor() string {
	cmd := exec.Command("java", "-version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return ""
	}
	return parseJavaMajor(string(output))
}

func parseJavaMajor(output string) string {
	match := javaVersionPattern.FindStringSubmatch(output)
	if len(match) < 2 {
		return ""
	}
	version := strings.TrimSpace(match[1])
	parts := strings.Split(version, ".")
	if len(parts) == 0 {
		return ""
	}
	if parts[0] == "1" && len(parts) > 1 {
		return parts[1]
	}
	return parts[0]
}

func detectNodeMajor() string {
	cmd := exec.Command("node", "-v")
	output, err := cmd.Output()
	if err != nil {
		return ""
	}
	return parseNodeMajor(string(output))
}

func parseNodeMajor(output string) string {
	match := nodeVersionPattern.FindStringSubmatch(strings.TrimSpace(output))
	if len(match) < 2 {
		return ""
	}
	return match[1]
}

func detectPackageManager() string {
	for _, tool := range []string{"pnpm", "yarn", "npm"} {
		if _, err := exec.LookPath(tool); err == nil {
			return tool
		}
	}
	return ""
}

// RecommendViteVersion 根据 Node 主版本返回适配的 Vite 系列。
func RecommendViteVersion(nodeMajor string) string {
	major, err := strconv.Atoi(nodeMajor)
	if err != nil || major == 0 {
		return "6.x"
	}
	if major >= 20 {
		return "6.x"
	}
	return "5.x"
}
