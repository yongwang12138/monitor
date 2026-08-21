# Monitor - Go 系统监控采集器

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![Platform](https://img.shields.io/badge/Platform-Linux%20%7C%20Windows-0078D6?style=flat&logo=windows)](https://github.com)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

> 轻量级、跨平台的系统监控采集器，提供 CPU、内存、网络带宽的实时监控数据。

## ✨ 特性

- 🚀 **高性能**：Linux 下直接读取 `/proc` 文件系统，零第三方依赖
- 🖥️ **跨平台**：支持 Linux（生产环境）和 Windows（开发测试）
- 📦 **轻量级**：环形缓冲区设计，固定内存占用（约 10KB）
- 🔌 **即插即用**：封装为独立包，3 行代码集成到任何 Go 项目
- 🎨 **开箱即用**：内置 Web 监控面板，打开浏览器即可查看
- 🔄 **实时更新**：每 2 秒自动采集并刷新数据

## 📊 功能预览

访问 `http://localhost:8080` 即可看到实时监控仪表盘：

- **实时数据卡片**：CPU 使用率、内存使用率、接收/发送速率
- **历史数据表格**：展示最近 1 分钟（30 个采样点）的完整记录
- **自动刷新**：每 2 秒更新一次数据

## 📁 项目结构

```tex
monitor/
├── cmd/
│ └── example/
│ └── main.go # 程序入口，演示如何使用
├── pkg/
│ └── monitor/
│ ├── monitor.go # 核心接口和数据结构
│ ├── linux.go # Linux 实现（读 /proc）
│ └── windows.go # Windows 实现（gopsutil）
├── internal/
│ └── web/
│ └── template.go # Web 界面 HTML 模板
├── go.mod # Go 模块依赖
├── go.sum # 依赖校验文件
└── README.md # 项目文档
```

## 🚀 快速开始

```bash
go run cmd/example/main.go