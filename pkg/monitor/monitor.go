package monitor

import (
	"sync"
	"time"
)

// StatsResponse 监控数据响应
type StatsResponse struct {
	CPU  []float64 `json:"cpu"`
	MEM  []float64 `json:"mem"`
	Recv []float64 `json:"recv"`
	Sent []float64 `json:"sent"`
	Time []string  `json:"time"`
}

// ringBuffer 环形缓冲区
type ringBuffer struct {
	mu     sync.RWMutex
	cpu    []float64
	mem    []float64
	recv   []float64
	sent   []float64
	time   []string
	maxLen int
	idx    int
	count  int
}

func newRingBuffer(maxLen int) *ringBuffer {
	return &ringBuffer{
		cpu:    make([]float64, maxLen),
		mem:    make([]float64, maxLen),
		recv:   make([]float64, maxLen),
		sent:   make([]float64, maxLen),
		time:   make([]string, maxLen),
		maxLen: maxLen,
	}
}

func (rb *ringBuffer) Push(cpu, mem, recv, sent float64, t string) {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	rb.cpu[rb.idx] = cpu
	rb.mem[rb.idx] = mem
	rb.recv[rb.idx] = recv
	rb.sent[rb.idx] = sent
	rb.time[rb.idx] = t
	rb.idx = (rb.idx + 1) % rb.maxLen
	if rb.count < rb.maxLen {
		rb.count++
	}
}

func (rb *ringBuffer) GetAll() ([]float64, []float64, []float64, []float64, []string) {
	rb.mu.RLock()
	defer rb.mu.RUnlock()
	n := rb.count
	cpu := make([]float64, n)
	mem := make([]float64, n)
	recv := make([]float64, n)
	sent := make([]float64, n)
	time := make([]string, n)
	start := rb.idx - rb.count
	if start < 0 {
		start += rb.maxLen
	}
	for i := 0; i < n; i++ {
		pos := (start + i) % rb.maxLen
		cpu[i] = rb.cpu[pos]
		mem[i] = rb.mem[pos]
		recv[i] = rb.recv[pos]
		sent[i] = rb.sent[pos]
		time[i] = rb.time[pos]
	}
	return cpu, mem, recv, sent, time
}

// Collector 接口
type Collector interface {
	Start(interval time.Duration)
	GetStats() StatsResponse
	GetLatest() (cpu, mem, recv, sent float64, t string)
}

// baseCollector 基础采集器
type baseCollector struct {
	rb        *ringBuffer
	maxPoints int
}

func newBaseCollector(maxPoints int) *baseCollector {
	if maxPoints <= 0 {
		maxPoints = 30
	}
	return &baseCollector{
		rb:        newRingBuffer(maxPoints),
		maxPoints: maxPoints,
	}
}

func (b *baseCollector) GetStats() StatsResponse {
	cpu, mem, recv, sent, time := b.rb.GetAll()
	return StatsResponse{
		CPU:  cpu,
		MEM:  mem,
		Recv: recv,
		Sent: sent,
		Time: time,
	}
}

func (b *baseCollector) GetLatest() (cpu, mem, recv, sent float64, t string) {
	b.rb.mu.RLock()
	defer b.rb.mu.RUnlock()

	if b.rb.count == 0 {
		return 0, 0, 0, 0, ""
	}

	idx := (b.rb.idx - 1 + b.rb.maxLen) % b.rb.maxLen
	return b.rb.cpu[idx], b.rb.mem[idx], b.rb.recv[idx], b.rb.sent[idx], b.rb.time[idx]
}

func (b *baseCollector) push(cpu, mem, recv, sent float64, t string) {
	b.rb.Push(cpu, mem, recv, sent, t)
}
