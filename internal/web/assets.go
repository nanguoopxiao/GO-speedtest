package web

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"time"
)

//go:embed templates/*.html static/*
var files embed.FS

// StaticFS 返回嵌入的静态资源文件系统。
func StaticFS() fs.FS {
	static, err := fs.Sub(files, "static")
	if err != nil {
		panic(err)
	}
	return static
}

// Templates 解析嵌入的 HTML 模板，并注册页面展示用的格式化函数。
func Templates() (*template.Template, error) {
	funcs := template.FuncMap{
		"formatSpeed": formatSpeed,
		"formatMS":    formatMS,
		"formatTime":  formatTime,
		"percent":     percent,
	}
	return template.New("").Funcs(funcs).ParseFS(files, "templates/*.html")
}

// formatSpeed 根据速度大小选择更易读的小数位。
func formatSpeed(value float64) string {
	if value < 10 {
		return valueString(value, 2)
	}
	if value < 100 {
		return valueString(value, 1)
	}
	return valueString(value, 0)
}

// formatMS 固定用两位小数展示延迟类指标。
func formatMS(value float64) string {
	return valueString(value, 2)
}

// formatTime 使用本地时区展示数据库时间。
func formatTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.Local().Format("2006-01-02 15:04:05")
}

// percent 将排行计数转换为百分比文案。
func percent(rank, total int64) string {
	if total <= 0 {
		return "-"
	}
	return valueString(float64(rank)*100/float64(total), 2) + "%"
}

// valueString 是模板格式化函数的统一浮点数出口，便于测试替换 sprintf。
func valueString(value float64, precision int) string {
	format := "%.0f"
	if precision == 1 {
		format = "%.1f"
	}
	if precision == 2 {
		format = "%.2f"
	}
	return sprintf(format, value)
}

// sprintf 作为变量暴露，方便单元测试在必要时替换格式化行为。
var sprintf = func(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}
