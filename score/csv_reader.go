package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// LoadSchoolsFromCSV 从CSV文件加载学校信息
func LoadSchoolsFromCSV(filename string) ([]School, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("无法打开文件 %s: %v", filename, err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("读取CSV文件失败: %v", err)
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("CSV文件格式错误：至少需要标题行和一行数据")
	}

	// 验证标题行
	headers := records[0]
	expectedHeaders := []string{"学校名称", "学校类型", "统招生分数线", "统招位次", "平均分", "调剂线", "所在区域", "录取人数"}

	if len(headers) != len(expectedHeaders) {
		return nil, fmt.Errorf("CSV文件格式错误：期望%d列，实际%d列", len(expectedHeaders), len(headers))
	}

	for i, header := range headers {
		if strings.TrimSpace(header) != expectedHeaders[i] {
			return nil, fmt.Errorf("CSV文件格式错误：第%d列标题应为'%s'，实际为'%s'", i+1, expectedHeaders[i], header)
		}
	}

	var schools []School
	for i, record := range records[1:] {
		if len(record) != len(expectedHeaders) {
			return nil, fmt.Errorf("第%d行数据列数不正确", i+2)
		}

		// 解析统招生分数线
		unifiedScore, err := strconv.Atoi(strings.TrimSpace(record[2]))
		if err != nil {
			return nil, fmt.Errorf("第%d行统招生分数线格式错误: %s", i+2, record[2])
		}

		// 解析统招位次
		unifiedRank, err := strconv.Atoi(strings.TrimSpace(record[3]))
		if err != nil {
			return nil, fmt.Errorf("第%d行统招位次格式错误: %s", i+2, record[3])
		}

		// 解析平均分
		averageScore, err := strconv.ParseFloat(strings.TrimSpace(record[4]), 64)
		if err != nil {
			return nil, fmt.Errorf("第%d行平均分格式错误: %s", i+2, record[4])
		}

		// 解析调剂线
		adjustmentScore, err := strconv.Atoi(strings.TrimSpace(record[5]))
		if err != nil {
			return nil, fmt.Errorf("第%d行调剂线格式错误: %s", i+2, record[5])
		}

		// 解析录取人数
		studentCount, err := strconv.Atoi(strings.TrimSpace(record[7]))
		if err != nil {
			return nil, fmt.Errorf("第%d行录取人数格式错误: %s", i+2, record[7])
		}

		school := School{
			Name:            strings.TrimSpace(record[0]),
			SchoolType:      strings.TrimSpace(record[1]),
			UnifiedScore:    unifiedScore,
			UnifiedRank:     unifiedRank,
			AverageScore:    averageScore,
			AdjustmentScore: adjustmentScore,
			District:        strings.TrimSpace(record[6]),
			StudentCount:    studentCount,
		}

		schools = append(schools, school)
	}

	return schools, nil
}

// CreateTemplateFile 创建模板文件
func CreateTemplateFile(filename string) error {
	templateData := `学校名称,学校类型,统招生分数线,统招位次,平均分,调剂线,所在区域,录取人数
成都七中,公办,655,1,687.5,670,锦江区,800
成都四中,公办,645,2,680.2,660,青羊区,750
成都九中,公办,635,3,670.8,650,武侯区,700
成都外国语学校,民办,625,4,660.3,640,高新区,600
成都实验外国语学校,民办,615,5,650.7,630,高新区,550`

	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("无法创建模板文件: %v", err)
	}
	defer file.Close()

	_, err = file.WriteString(templateData)
	if err != nil {
		return fmt.Errorf("写入模板文件失败: %v", err)
	}

	return nil
}
