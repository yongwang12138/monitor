package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"monitor/internal/web"
	"monitor/pkg/monitor"
)

// ============ 扩展响应结构（不修改 monitor 包） ============

// ExtendedStatsResponse 扩展监控响应，增加自定义字段
type ExtendedStatsResponse struct {
	// 嵌入 monitor 的标准响应
	monitor.StatsResponse

	// ========== 新增自定义字段（示例：用常量） ==========
	CustomField1 int     `json:"custom_field_1"` // 自定义字段1
	CustomField2 string  `json:"custom_field_2"` // 自定义字段2
	CustomField3 float64 `json:"custom_field_3"` // 自定义字段3
	// =====================================================
}

// ============ 主程序 ============

func main() {
	// 创建采集器
	collector := monitor.NewCollector(30)

	// 启动采集（每2秒一次）
	collector.Start(2 * time.Second)

	// ========== API：获取所有历史数据（含自定义字段） ==========
	http.HandleFunc("/api/stats", func(w http.ResponseWriter, r *http.Request) {
		// 1. 从 monitor 获取基础数据（CPU/内存/网络）
		baseStats := collector.GetStats()

		// 2. 合并自定义字段（这里用常量示例）
		resp := ExtendedStatsResponse{
			StatsResponse: baseStats,
			CustomField1:  100,           // 常量 int
			CustomField2:  "hello world", // 常量 string
			CustomField3:  3.14159,       // 常量 float64
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		json.NewEncoder(w).Encode(resp)
	})

	// ========== Web 界面 ==========
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(web.HTMLTemplate))
	})

	log.Println("🚀 监控服务启动在 :8080")
	log.Println("🌐 打开浏览器访问: http://localhost:8080")
	log.Println("📊 /api/stats  - 获取所有历史数据")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
