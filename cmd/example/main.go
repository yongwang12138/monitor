package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"monitor/internal/web"
	"monitor/pkg/monitor"
)

func main() {
	// 创建采集器
	collector := monitor.NewCollector(30)

	// 启动采集（每2秒一次）
	collector.Start(2 * time.Second)

	// API 路由
	http.HandleFunc("/api/stats", func(w http.ResponseWriter, r *http.Request) {
		stats := collector.GetStats()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		json.NewEncoder(w).Encode(stats)
	})

	http.HandleFunc("/api/latest", func(w http.ResponseWriter, r *http.Request) {
		cpu, mem, recv, sent, t := collector.GetLatest()
		resp := map[string]interface{}{
			"cpu":  cpu,
			"mem":  mem,
			"recv": recv,
			"sent": sent,
			"time": t,
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		json.NewEncoder(w).Encode(resp)
	})

	// Web 界面（从独立模板文件加载）
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(web.HTMLTemplate))
	})

	log.Println("🚀 监控服务启动在 :8080")
	log.Println("🌐 打开浏览器访问: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
