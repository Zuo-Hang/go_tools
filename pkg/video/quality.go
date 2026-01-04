package video

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// VideoInfo 视频信息
type VideoInfo struct {
	Width   int    `json:"width"`
	Height  int    `json:"height"`
	Quality string `json:"quality"`
}

// GetVideoQuality 获取视频清晰度
// videoPath: 视频文件路径
// 返回: 清晰度字符串（如 480p, 720p, 1080p, 2K, 4K等）
func GetVideoQuality(videoPath string) (string, error) {
	info, err := GetVideoInfo(videoPath)
	if err != nil {
		return "", err
	}
	return info.Quality, nil
}

// GetVideoInfo 获取视频/图片详细信息
// 支持视频文件（mp4, avi, mov等）和图片文件（jpg, png, jpeg等）
func GetVideoInfo(videoPath string) (*VideoInfo, error) {
	// 使用 ffprobe 获取视频/图片信息
	// ffprobe 可以将图片识别为视频流，所以使用相同的命令即可
	ffprobePath := getFFProbePath()
	cmd := exec.Command(ffprobePath,
		"-v", "quiet",
		"-print_format", "json",
		"-show_streams",
		"-select_streams", "v:0",
		videoPath,
	)

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("执行ffprobe失败: %w", err)
	}

	// 解析JSON输出
	var probeOutput struct {
		Streams []struct {
			Width  int `json:"width"`
			Height int `json:"height"`
		} `json:"streams"`
	}

	if err := json.Unmarshal(output, &probeOutput); err != nil {
		return nil, fmt.Errorf("解析ffprobe输出失败: %w", err)
	}

	if len(probeOutput.Streams) == 0 {
		return nil, fmt.Errorf("未找到视频流或图片流")
	}

	width := probeOutput.Streams[0].Width
	height := probeOutput.Streams[0].Height

	quality := determineQuality(width, height)

	return &VideoInfo{
		Width:   width,
		Height:  height,
		Quality: quality,
	}, nil
}

// determineQuality 根据分辨率判断清晰度
//
// 行业标准说明：
// 视频清晰度等级（如1080p、720p）在行业标准中通常指的是视频的"短边"分辨率：
//   - 横屏视频（宽度 > 高度）：短边 = 高度（垂直分辨率）
//   - 竖屏视频（高度 > 宽度）：短边 = 宽度（水平分辨率）
//
// 这是因为清晰度等级反映的是视频在显示时的"有效分辨率"：
//   - 横屏：1920x1080 = 1080p（短边=高度1080）
//   - 竖屏：1080x1920 = 1080p（短边=宽度1080）
//
// 注意：传统行业标准（如ITU-R BT.709）主要基于横屏视频定义，以垂直分辨率为准。
// 但对于竖屏视频（特别是手机录屏），按短边判断更符合实际显示效果和用户认知。
// 实际应用中，YouTube、Netflix等平台对竖屏视频也采用短边判断方法。
//
// 标准清晰度等级（按短边分辨率）：
//   - 240p: 短边 >= 240 像素（低清）
//   - 360p: 短边 >= 360 像素（低清）
//   - 480p: 短边 >= 480 像素（SD - Standard Definition，标清）
//   - 720p: 短边 >= 720 像素（HD - High Definition，高清）
//   - 1080p: 短边 >= 1080 像素（Full HD，全高清）
//   - 1440p: 短边 >= 1440 像素（2K/QHD - Quad HD，2K高清）
//   - 2160p: 短边 >= 2160 像素（4K/UHD - Ultra HD，超高清）
//
// 判断示例：
//   - 1920x1080（横屏）= 1080p（短边=高度1080）
//   - 1080x1920（竖屏）= 1080p（短边=宽度1080）
//   - 1280x720（横屏）= 720p（短边=高度720）
//   - 720x1280（竖屏）= 720p（短边=宽度720）
//
// 参考标准：
//   - ITU-R BT.709（HDTV标准）
//   - ITU-R BT.2020（UHDTV标准）
//   - SMPTE（电影电视工程师协会）标准
func determineQuality(width, height int) string {
	// 根据视频方向确定判断基准
	// 横屏（w > h）：以高度判断；竖屏（h > w）：以宽度判断
	// 即：以短边为准
	var resolution int
	if width > height {
		// 横屏：以高度（短边）判断
		resolution = height
	} else {
		// 竖屏：以宽度（短边）判断
		resolution = width
	}

	// 4K (2160p) - Ultra HD / UHD
	// 行业标准：短边 >= 2160 像素
	// 常见分辨率：3840x2160（横屏），2160x3840（竖屏）
	if resolution >= 2160 {
		return "4K (2160p)"
	}

	// 2K (1440p) - Quad HD / QHD
	// 行业标准：短边 >= 1440 像素
	// 常见分辨率：2560x1440（横屏），1440x2560（竖屏）
	if resolution >= 1440 {
		return "2K (1440p)"
	}

	// 1080p - Full HD
	// 行业标准：短边 >= 1080 像素
	// 常见分辨率：1920x1080（横屏），1080x1920（竖屏）
	if resolution >= 1080 {
		return "1080p"
	}

	// 720p - HD (High Definition)
	// 行业标准：短边 >= 720 像素
	// 常见分辨率：1280x720（横屏），720x1280（竖屏）
	if resolution >= 720 {
		return "720p"
	}

	// 480p - SD (Standard Definition)
	// 行业标准：短边 >= 480 像素
	// 常见分辨率：854x480（横屏），480x854（竖屏）
	if resolution >= 480 {
		return "480p"
	}

	// 360p - 低清
	// 行业标准：短边 >= 360 像素
	// 常见分辨率：640x360（横屏），360x640（竖屏）
	if resolution >= 360 {
		return "360p"
	}

	// 240p - 低清
	// 行业标准：短边 >= 240 像素
	// 常见分辨率：426x240（横屏），240x426（竖屏）
	if resolution >= 240 {
		return "240p"
	}

	// 低于240p - 超低清
	return fmt.Sprintf("%dx%d (低清)", width, height)
}

// findFFProbePath 查找ffprobe的路径
// 优先级：环境变量 > PATH > 常见安装路径
func findFFProbePath() string {
	// 1. 检查环境变量
	if path := os.Getenv("FFPROBE_PATH"); path != "" {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}

	// 2. 检查PATH中是否有ffprobe
	if path, err := exec.LookPath("ffprobe"); err == nil {
		return path
	}

	// 3. 尝试常见的安装路径
	commonPaths := []string{
		"/opt/homebrew/bin/ffprobe",                   // macOS Homebrew (Apple Silicon)
		"/usr/local/bin/ffprobe",                      // macOS Homebrew (Intel) / Linux
		"/usr/bin/ffprobe",                            // Linux 系统路径
		"/opt/homebrew/Cellar/ffmpeg/*/bin/ffprobe",   // Homebrew Cellar (需要通配符处理)
		"C:\\ffmpeg\\bin\\ffprobe.exe",                // Windows 常见路径
		"C:\\Program Files\\ffmpeg\\bin\\ffprobe.exe", // Windows 程序目录
	}

	for _, path := range commonPaths {
		// 处理通配符路径
		if matched, err := filepath.Glob(path); err == nil && len(matched) > 0 {
			return matched[0]
		}
		// 直接检查文件是否存在
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}

	return "ffprobe" // 如果都找不到，返回默认值，让系统尝试
}

// getFFProbePath 获取ffprobe路径（带缓存）
var ffprobePathCache string

func getFFProbePath() string {
	if ffprobePathCache == "" {
		ffprobePathCache = findFFProbePath()
	}
	return ffprobePathCache
}

// resetFFProbePathCache 重置路径缓存（主要用于测试）
func resetFFProbePathCache() {
	ffprobePathCache = ""
}

// CheckFFProbeAvailable 检查ffprobe是否可用
func CheckFFProbeAvailable() error {
	path := getFFProbePath()
	cmd := exec.Command(path, "-version")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ffprobe未找到或不可用 (路径: %s)，请先安装ffmpeg或设置FFPROBE_PATH环境变量", path)
	}
	return nil
}
