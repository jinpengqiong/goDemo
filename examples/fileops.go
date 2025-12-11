package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	fmt.Println("=== Go文件操作示例 ===\n")

	// 1. 写入文件
	fmt.Println("1. 写入文件")
	writeFileExample()

	// 2. 读取文件
	fmt.Println("\n2. 读取文件")
	readFileExample()

	// 3. 追加内容到文件
	fmt.Println("\n3. 追加内容到文件")
	appendFileExample()

	// 4. 逐行读取文件
	fmt.Println("\n4. 逐行读取文件")
	readLinesExample()

	// 5. 文件信息
	fmt.Println("\n5. 获取文件信息")
	fileInfoExample()

	// 6. 目录操作
	fmt.Println("\n6. 目录操作")
	dirExample()

	// 7. 清理临时文件
	fmt.Println("\n7. 清理临时文件")
	cleanup()

	fmt.Println("\n=== 完成 ===")
}

// writeFileExample 写入文件
func writeFileExample() {
	content := []byte("这是第一行\n这是第二行\n这是第三行\n")
	err := os.WriteFile("test.txt", content, 0644)
	if err != nil {
		fmt.Printf("写入文件失败: %v\n", err)
		return
	}
	fmt.Println("✓ 成功写入 test.txt")
}

// readFileExample 读取整个文件
func readFileExample() {
	content, err := os.ReadFile("test.txt")
	if err != nil {
		fmt.Printf("读取文件失败: %v\n", err)
		return
	}
	fmt.Printf("文件内容:\n%s", string(content))
}

// appendFileExample 追加内容到文件
func appendFileExample() {
	file, err := os.OpenFile("test.txt", os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Printf("打开文件失败: %v\n", err)
		return
	}
	defer file.Close()

	_, err = file.WriteString("这是追加的一行\n")
	if err != nil {
		fmt.Printf("追加内容失败: %v\n", err)
		return
	}
	fmt.Println("✓ 成功追加内容")
}

// readLinesExample 逐行读取文件
func readLinesExample() {
	file, err := os.Open("test.txt")
	if err != nil {
		fmt.Printf("打开文件失败: %v\n", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNum := 1
	for scanner.Scan() {
		fmt.Printf("第%d行: %s\n", lineNum, scanner.Text())
		lineNum++
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("读取失败: %v\n", err)
	}
}

// fileInfoExample 获取文件信息
func fileInfoExample() {
	info, err := os.Stat("test.txt")
	if err != nil {
		fmt.Printf("获取文件信息失败: %v\n", err)
		return
	}

	fmt.Printf("文件名: %s\n", info.Name())
	fmt.Printf("大小: %d bytes\n", info.Size())
	fmt.Printf("权限: %s\n", info.Mode())
	fmt.Printf("修改时间: %s\n", info.ModTime().Format("2006-01-02 15:04:05"))
	fmt.Printf("是否为目录: %v\n", info.IsDir())
}

// dirExample 目录操作
func dirExample() {
	// 创建目录
	dirName := "test_dir"
	err := os.Mkdir(dirName, 0755)
	if err != nil && !os.IsExist(err) {
		fmt.Printf("创建目录失败: %v\n", err)
		return
	}
	fmt.Printf("✓ 创建目录: %s\n", dirName)

	// 在目录中创建文件
	filePath := filepath.Join(dirName, "file1.txt")
	err = os.WriteFile(filePath, []byte("测试文件内容"), 0644)
	if err != nil {
		fmt.Printf("创建文件失败: %v\n", err)
		return
	}
	fmt.Printf("✓ 创建文件: %s\n", filePath)

	// 列出目录内容
	entries, err := os.ReadDir(dirName)
	if err != nil {
		fmt.Printf("读取目录失败: %v\n", err)
		return
	}

	fmt.Printf("目录 %s 的内容:\n", dirName)
	for _, entry := range entries {
		fmt.Printf("  - %s (目录: %v)\n", entry.Name(), entry.IsDir())
	}
}

// cleanup 清理临时文件
func cleanup() {
	// 删除文件
	files := []string{"test.txt", "test_dir/file1.txt"}
	for _, file := range files {
		err := os.Remove(file)
		if err != nil {
			fmt.Printf("删除 %s 失败: %v\n", file, err)
		} else {
			fmt.Printf("✓ 删除文件: %s\n", file)
		}
	}

	// 删除目录
	err := os.Remove("test_dir")
	if err != nil {
		fmt.Printf("删除目录失败: %v\n", err)
	} else {
		fmt.Println("✓ 删除目录: test_dir")
	}
}

// 复制文件示例
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}
