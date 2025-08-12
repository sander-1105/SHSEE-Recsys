# 中考推荐系统（SHSEE-Recsys）

## 项目简介

这是一个基于Go语言开发的成都中考录取分数分析系统，旨在帮助考生和家长根据中考分数和位次，智能推荐合适的学校。系统支持自定义数据源，可以读取CSV格式的学校信息文件。

## 数据结构

### School 学校信息结构体
```go
type School struct {
    Name            string  // 学校名称
    SchoolType      string  // 学校类型（公办/民办）
    UnifiedScore    int     // 统招生分数线
    UnifiedRank     int     // 统招位次
    AverageScore    float64 // 平均分
    AdjustmentScore int     // 调剂线
    District        string  // 所在区域
    StudentCount    int     // 录取人数
}
```

### SchoolRecommendation 学校推荐结构体
```go
type SchoolRecommendation struct {
    School          School
    RecommendType   string  // "保底", "稳妥", "推荐", "冲刺", "挑战"
    AdmissionChance float64 // 录取概率
    ScoreDiff       int     // 分数差距
    RankDiff        int     // 位次差距
}
```

## 程序功能

### 核心功能
- **智能推荐**: 基于分数和位次生成个性化学校推荐
- **录取概率预测**: 基于分数差距计算录取概率
- **分类推荐**: 将学校分为"保底"、"稳妥"、"推荐"、"冲刺"、"挑战"五类
- **位次分析**: 结合位次信息进行更精准的推荐

### 数据源支持
- **内置数据**: 包含19所成都重点高中的示例数据
- **自定义数据**: 支持读取CSV格式的学校信息文件
- **模板生成**: 可创建CSV模板文件供用户编辑

### 个性化推荐分类
- **保底学校**: 分数高出15分以上，录取概率很高
- **稳妥学校**: 分数高出5-14分，录取概率较高
- **推荐学校**: 分数达到或略超统招线
- **冲刺学校**: 分数略低于统招线，可以冲刺
- **挑战学校**: 分数低于统招线5-10分，难度较大

## 使用方法

### 快速开始
```bash
# 编译程序
go build -o main main.go analysis_tools.go real_data_example.go csv_reader.go

# 运行程序
./main
```

### 交互式使用
1. 运行程序后，系统会自动选择数据源（优先使用自定义CSV文件）
2. 输入您的中考分数（输入 'quit' 或 'q' 退出）
3. 输入您的中考位次（直接回车或输入0表示未知）
4. 系统将显示个性化的学校推荐
5. 选择是否继续查询其他分数，或创建CSV模板文件

### 自定义数据使用
1. 将CSV文件命名为 `schools.csv`、`schools_data.csv` 或 `schools_template.csv`
2. 放在程序同一目录下
3. 程序会自动读取自定义数据

### CSV文件格式
```csv
学校名称,学校类型,统招生分数线,统招位次,平均分,调剂线,所在区域,录取人数
成都七中,公办,655,1,687.5,670,锦江区,800
成都四中,公办,645,2,680.2,660,青羊区,750
```

### 示例输出

**有位次推荐**
```
=== 基于650分、位次100的学校推荐 ===

保底选择 (录取概率 分数高出15分以上):
  成都实验外国语学校 (民办) - 统招线: 615, 调剂线: 630, 录取概率: 95.0%, 分数差距: +35, 位次+95
  成都外国语学校 (民办) - 统招线: 625, 调剂线: 640, 录取概率: 90.0%, 分数差距: +25, 位次+96

稳妥选择 (录取概率 分数高出5-14分):
  成都四中 (公办) - 统招线: 645, 调剂线: 660, 录取概率: 70.0%, 分数差距: +5, 位次+98

冲刺选择 (录取概率 分数低于统招线0-5分):
  成都七中 (公办) - 统招线: 655, 调剂线: 670, 录取概率: 30.0%, 分数差距: -5, 位次+99
```

**无位次推荐**
```
=== 基于650分的学校推荐 (未提供位次) ===

保底选择 (录取概率 分数高出15分以上):
  成都实验外国语学校 (民办) - 统招线: 615, 调剂线: 630, 录取概率: 95.0%, 分数差距: +35
  成都外国语学校 (民办) - 统招线: 625, 调剂线: 640, 录取概率: 90.0%, 分数差距: +25
```

## 数据来源

### 内置示例数据
当前系统包含19所成都重点高中的示例数据，包括：
- 成都七中、四中、九中等顶尖学校
- 成都外国语学校、实验外国语学校等民办学校
- 各区重点中学

### 自定义数据支持
- 支持CSV格式的学校信息文件
- 自动检测和读取自定义数据文件
- 提供CSV模板生成功能

### 数据字段说明
- **学校名称**: 学校的完整名称
- **学校类型**: 公办或民办
- **统招生分数线**: 学校统招录取的最低分数线
- **统招位次**: 按统招线排序的位次
- **平均分**: 学校录取学生的平均分数
- **调剂线**: 调剂录取的最低分数线（通常低于统招线）
- **所在区域**: 学校所在的地理区域
- **录取人数**: 学校的录取人数

## 技术特点

### 算法优势
- **多维度分析**: 综合考虑分数、位次等因素
- **智能分类**: 自动将学校分为保底、稳妥、推荐、冲刺、挑战五类
- **概率预测**: 基于分数差距预测录取概率
- **位次结合**: 结合位次信息提供更精准的推荐
- **灵活数据源**: 支持内置数据和自定义CSV文件

### 代码结构
- **模块化设计**: 功能分离，便于维护和扩展
  - `main.go`: 主程序和用户交互
  - `analysis_tools.go`: 数据分析核心逻辑
  - `csv_reader.go`: CSV文件读取功能
  - `real_data_example.go`: 内置示例数据
- **类型安全**: 使用Go的强类型系统确保数据安全
- **错误处理**: 完善的输入验证和错误处理机制
- **跨平台支持**: 支持Windows、macOS、Linux多平台

## 安装说明

### 系统要求
- Go 1.16 或更高版本
- macOS/Linux/Windows

### 安装步骤
1. 克隆项目到本地
2. 进入项目目录
3. 编译程序：`go build -o main main.go analysis_tools.go real_data_example.go csv_reader.go`
4. 运行程序：`./main`

### 快速安装
```bash
git clone <repository-url>
cd score
go build -o main main.go analysis_tools.go real_data_example.go csv_reader.go
./main
```

### 跨平台编译

本项目支持跨平台编译，可以为不同操作系统和架构生成可执行文件。

#### 编译命令

**Windows 平台**
```bash
# Windows AMD64 (64位)
GOOS=windows GOARCH=amd64 go build -o main_windows_amd64.exe main.go analysis_tools.go real_data_example.go csv_reader.go

# Windows ARM64 (64位ARM)
GOOS=windows GOARCH=arm64 go build -o main_windows_arm64.exe main.go analysis_tools.go real_data_example.go csv_reader.go
```

**macOS 平台**
```bash
# macOS AMD64 (Intel芯片)
GOOS=darwin GOARCH=amd64 go build -o main_macos_amd64 main.go analysis_tools.go real_data_example.go csv_reader.go

# macOS ARM64 (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o main_macos_arm64 main.go analysis_tools.go real_data_example.go csv_reader.go
```

**Linux 平台**
```bash
# Linux AMD64 (64位)
GOOS=linux GOARCH=amd64 go build -o main_linux_amd64 main.go analysis_tools.go real_data_example.go csv_reader.go

# Linux ARM64 (64位ARM)
GOOS=linux GOARCH=arm64 go build -o main_linux_arm64 main.go analysis_tools.go real_data_example.go csv_reader.go
```

#### 一键编译所有平台

创建一个编译脚本 `build_all.sh`：
```bash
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
```

#### 使用说明

1. **Windows用户**：使用 `.exe` 结尾的文件
2. **macOS用户**：使用 `main_macos_*` 文件
3. **Linux用户**：使用 `main_linux_*` 文件
4. **ARM64架构**：适用于Apple Silicon Mac、ARM服务器等
5. **AMD64架构**：适用于Intel/AMD x86_64处理器

#### 注意事项

- 确保Go环境已正确安装
- 交叉编译需要Go 1.16+版本
- 某些平台可能需要额外的依赖库
- 建议在目标平台上测试编译的程序

## 使用示例

### 基本使用
```bash
# 运行程序
./main

# 输入分数和位次
# 650 (分数)
# 100 (位次)
```

### 批量测试
```bash
# 测试不同分数
echo -e "700\n10\nn" | ./main
echo -e "650\n50\nn" | ./main
echo -e "600\n200\nn" | ./main
```

## 更新日志

### v3.0.0 (当前版本)
- ✅ 支持自定义CSV数据源
- ✅ 优化推荐算法，分为五类：保底、稳妥、推荐、冲刺、挑战
- ✅ 支持无位次推荐（直接回车或输入0）
- ✅ 添加CSV模板生成功能
- ✅ 支持多种退出方式（quit/q）
- ✅ 跨平台编译支持
- ✅ 代码结构优化，删除无用代码

### v2.0.0
- ✅ 重新设计数据结构，支持统招线、调剂线、位次等信息
- ✅ 新增基于分数和位次的智能推荐算法
- ✅ 实现保底、推荐、冲刺三类学校分类
- ✅ 优化录取概率预测算法
- ✅ 改进用户界面和交互体验

### v1.0.0
- ✅ 基础数据分析和统计功能
- ✅ 简单的学校推荐系统
- ✅ 交互式用户界面

## 贡献指南

欢迎提交Issue和Pull Request来改进这个项目！

## 许可证

本项目采用MIT许可证，详见LICENSE文件。

## 联系方式

如有问题或建议，请通过GitHub Issues联系我们。
