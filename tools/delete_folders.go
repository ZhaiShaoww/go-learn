package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	deletedCount int64
	errorCount   int64
	totalFolders int64 // 总文件夹数量
	wg           sync.WaitGroup
	logFile      *os.File
	logWriter    io.Writer
)

// logWriter 同时写入控制台和日志文件
type dualWriter struct {
	console io.Writer
	file    io.Writer
	mu      sync.Mutex
}

func (w *dualWriter) Write(p []byte) (n int, err error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	// 先写入控制台
	n1, err1 := w.console.Write(p)
	// 再写入文件
	n2, err2 := w.file.Write(p)

	// 返回较小的写入长度和错误
	if err1 != nil {
		return n1, err1
	}
	if err2 != nil {
		return n2, err2
	}
	if n1 < n2 {
		return n1, nil
	}
	return n2, nil
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("使用方法: delete_folders_linux <JSON文件路径> <日志文件路径>")
		fmt.Println("示例: delete_folders_linux delete_path.json delete_folders.log")
		fmt.Println()
		fmt.Println("JSON 文件格式必须是简单的字符串数组:")
		fmt.Println(`["/path/to/folder1", "/path/to/folder2", "/path/to/folder3"]`)
		os.Exit(1)
	}

	jsonFilePath := os.Args[1]
	logPath := os.Args[2]

	// 读取 JSON 文件
	jsonData, err := os.ReadFile(jsonFilePath)
	if err != nil {
		fmt.Printf("错误: 无法读取 JSON 文件 %s: %v\n", jsonFilePath, err)
		os.Exit(1)
	}

	// 解析 JSON - 只支持简单的字符串数组格式
	var folderPaths []string
	if err := json.Unmarshal(jsonData, &folderPaths); err != nil {
		fmt.Printf("错误: JSON 格式不正确: %v\n", err)
		fmt.Println("JSON 文件必须是简单的字符串数组格式: [\"path1\", \"path2\", ...]")
		os.Exit(1)
	}

	if len(folderPaths) == 0 {
		fmt.Println("错误: JSON 文件中的路径列表为空")
		os.Exit(1)
	}

	// 打开日志文件（追加模式）
	logFile, err = os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Printf("错误: 无法创建日志文件 %s: %v\n", logPath, err)
		os.Exit(1)
	}
	defer logFile.Close()

	// 创建双重写入器（同时写入控制台和文件）
	logWriter = &dualWriter{
		console: os.Stdout,
		file:    logFile,
	}

	// 设置总文件夹数量
	totalFolders = int64(len(folderPaths))

	// 写入日志头（只写入日志文件，不输出到控制台）
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Fprintf(logFile, "\n删除操作开始时间: %s\n", timestamp)
	fmt.Fprintf(logFile, "待删除文件夹数量: %d\n", len(folderPaths))
	fmt.Fprintf(logFile, "\n")

	// 获取 CPU 核心数，设置最大并发数
	maxWorkers := runtime.NumCPU() * 2 // 每个核心 2 个 goroutine

	// 控制台只显示简洁信息
	fmt.Printf("开始删除 %d 个文件夹...\n", len(folderPaths))

	// 创建任务通道
	taskChan := make(chan string, len(folderPaths))

	// 启动进度显示协程
	progressDone := make(chan bool)
	go showProgress(progressDone)

	// 启动工作协程
	for i := 0; i < maxWorkers; i++ {
		wg.Add(1)
		go worker(taskChan)
	}

	// 发送任务
	startTime := time.Now()
	for _, path := range folderPaths {
		taskChan <- path
	}
	close(taskChan)

	// 等待所有任务完成
	wg.Wait()

	// 停止进度显示
	close(progressDone)
	time.Sleep(100 * time.Millisecond) // 等待进度条最后一次更新

	duration := time.Since(startTime)

	// 控制台显示完成信息
	fmt.Printf("\n删除完成！\n")
	fmt.Printf("成功: %d/%d, 错误: %d, 耗时: %v\n", deletedCount, totalFolders, errorCount, duration)

	// 详细日志写入文件（只记录错误）
	if errorCount > 0 {
		fmt.Fprintf(logFile, "\n")
		fmt.Fprintf(logFile, "%s\n", strings.Repeat("=", 60))
		fmt.Fprintf(logFile, "删除完成！\n")
		fmt.Fprintf(logFile, "成功删除: %d 个文件夹\n", deletedCount)
		fmt.Fprintf(logFile, "错误数量: %d\n", errorCount)
		fmt.Fprintf(logFile, "总耗时: %v\n", duration)
		fmt.Fprintf(logFile, "结束时间: %s\n", time.Now().Format("2006-01-02 15:04:05"))
		fmt.Fprintf(logFile, "%s\n\n", strings.Repeat("=", 60))
	}

	if errorCount > 0 {
		fmt.Printf("详细日志已保存到: %s\n", logPath)
	}
}

func worker(taskChan <-chan string) {
	defer wg.Done()

	for path := range taskChan {
		// 执行 CPU 密集型操作（统计文件信息，但不记录）
		countFilesAndSize(path)

		// 删除文件夹（递归删除所有内容）
		if err := deleteFolder(path); err != nil {
			atomic.AddInt64(&errorCount, 1)
			// 只记录错误信息到日志文件
			fmt.Fprintf(logFile, "[错误] 删除 %s 失败 - %v\n", path, err)
		} else {
			atomic.AddInt64(&deletedCount, 1)
			// 成功删除不记录日志，减少日志量
		}
	}
}

// showProgress 显示进度条
func showProgress(done <-chan bool) {
	ticker := time.NewTicker(200 * time.Millisecond) // 每200ms更新一次
	defer ticker.Stop()

	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			current := atomic.LoadInt64(&deletedCount)
			total := atomic.LoadInt64(&totalFolders)
			errors := atomic.LoadInt64(&errorCount)

			if total > 0 {
				percentage := float64(current) / float64(total) * 100
				barWidth := 50
				filled := int(float64(barWidth) * percentage / 100)

				bar := strings.Repeat("=", filled) + strings.Repeat("-", barWidth-filled)
				fmt.Printf("\r进度: [%s] %d/%d (%.1f%%) 错误: %d", bar, current, total, percentage, errors)
			}
		}
	}
}

func deleteFolder(path string) error {
	// 直接使用 os.RemoveAll 递归删除整个文件夹
	// 这是最高效的方式，可以充分利用系统调用
	return os.RemoveAll(path)
}

// countFilesAndSize 统计文件夹中的文件信息（CPU 密集型操作，用于最大化 CPU 使用）
func countFilesAndSize(rootPath string) {
	filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // 忽略错误，继续遍历
		}
		// 遍历文件以增加 CPU 负载，但不记录结果
		return nil
	})
}
