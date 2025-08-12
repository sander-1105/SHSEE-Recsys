#!/bin/bash

echo "开始跨平台编译..."

# Windows
echo "编译 Windows 版本..."
GOOS=windows GOARCH=amd64 go build -o main_windows_amd64.exe main.go analysis_tools.go real_data_example.go csv_reader.go
GOOS=windows GOARCH=arm64 go build -o main_windows_arm64.exe main.go analysis_tools.go real_data_example.go csv_reader.go

# macOS
echo "编译 macOS 版本..."
GOOS=darwin GOARCH=amd64 go build -o main_macos_amd64 main.go analysis_tools.go real_data_example.go csv_reader.go
GOOS=darwin GOARCH=arm64 go build -o main_macos_arm64 main.go analysis_tools.go real_data_example.go csv_reader.go

# Linux
echo "编译 Linux 版本..."
GOOS=linux GOARCH=amd64 go build -o main_linux_amd64 main.go analysis_tools.go real_data_example.go csv_reader.go
GOOS=linux GOARCH=arm64 go build -o main_linux_arm64 main.go analysis_tools.go real_data_example.go csv_reader.go

echo "编译完成！生成的文件："
ls -la main_*

echo ""
echo "文件说明："
echo "- main_windows_*.exe: Windows 可执行文件"
echo "- main_macos_*: macOS 可执行文件"
echo "- main_linux_*: Linux 可执行文件"
echo "- *_amd64: 适用于 Intel/AMD x86_64 处理器"
echo "- *_arm64: 适用于 ARM64 处理器（如 Apple Silicon）"
