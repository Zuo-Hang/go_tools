package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go_tools/pkg/video"
)

func main() {
	var listFilePath string
	flag.StringVar(&listFilePath, "f", "", "包含视频/图片路径列表的文件路径")
	flag.StringVar(&listFilePath, "file", "", "包含视频/图片路径列表的文件路径")
	flag.Parse()

	// 如果没有通过flag提供，尝试从命令行参数获取
	if listFilePath == "" {
		if len(flag.Args()) > 0 {
			listFilePath = flag.Args()[0]
		}
	}

	if listFilePath == "" {
		fmt.Fprintf(os.Stderr, "错误: 请指定包含文件路径列表的文件\n")
		fmt.Fprintf(os.Stderr, "用法: %s [-f|--file] <路径列表文件>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "说明: 路径列表文件中每行一个视频/图片文件路径\n")
		fmt.Fprintf(os.Stderr, "示例: %s file_list.txt\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "示例: %s -f /path/to/file_list.txt\n", os.Args[0])
		os.Exit(1)
	}

	// 将路径转换为绝对路径
	absListPath, err := filepath.Abs(listFilePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 无法解析文件路径: %v\n", err)
		os.Exit(1)
	}

	// 检查列表文件是否存在
	if _, err := os.Stat(absListPath); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "错误: 列表文件不存在: %s\n", absListPath)
		os.Exit(1)
	}

	// 检查ffprobe是否可用
	if err := video.CheckFFProbeAvailable(); err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}

	// 读取文件列表
	file, err := os.Open(absListPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 无法打开列表文件: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	// 获取列表文件所在目录，用于解析相对路径
	listFileDir := filepath.Dir(absListPath)

	// 统计信息
	var totalCount, successCount, failCount int

	// 逐行读取并处理
	scanner := bufio.NewScanner(file)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		
		// 跳过空行和注释行
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		totalCount++

		// 处理每个文件路径
		processFile(line, lineNum, listFileDir, &successCount, &failCount)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "错误: 读取文件时出错: %v\n", err)
		os.Exit(1)
	}

	// 打印统计信息
	fmt.Printf("\n=== 处理完成 ===\n")
	fmt.Printf("总计: %d 个文件\n", totalCount)
	fmt.Printf("成功: %d 个\n", successCount)
	fmt.Printf("失败: %d 个\n", failCount)
}

// processFile 处理单个文件
func processFile(filePath string, lineNum int, baseDir string, successCount, failCount *int) {
	// 去除首尾空格
	filePath = strings.TrimSpace(filePath)
	if filePath == "" {
		return
	}

	// 将路径转换为绝对路径（如果是相对路径）
	var absPath string
	var err error
	if filepath.IsAbs(filePath) {
		absPath = filePath
	} else {
		// 相对路径基于列表文件所在目录
		absPath = filepath.Join(baseDir, filePath)
		absPath, err = filepath.Abs(absPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[第%d行] 错误: 无法解析路径 %s: %v\n", lineNum, filePath, err)
			(*failCount)++
			return
		}
	}

	// 检查文件是否存在
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "[第%d行] 错误: 文件不存在: %s\n", lineNum, absPath)
		(*failCount)++
		return
	}

	// 获取视频/图片信息
	info, err := video.GetVideoInfo(absPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[第%d行] 错误: 处理文件失败 %s: %v\n", lineNum, absPath, err)
		(*failCount)++
		return
	}

	// 打印清晰度信息
	fmt.Printf("[%d] %s\n", lineNum, absPath)
	fmt.Printf("     分辨率: %dx%d\n", info.Width, info.Height)
	fmt.Printf("     清晰度: %s\n", info.Quality)
	fmt.Println()

	(*successCount)++
}

