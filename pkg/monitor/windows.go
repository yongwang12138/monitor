//go:build windows

package monitor

import (
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

// WindowsCollector Windows 采集器
type WindowsCollector struct {
	*baseCollector
	prevRecv uint64
	prevSent uint64
	prevTime time.Time
}

// NewCollector 创建采集器（Windows）
func NewCollector(maxPoints int) Collector {
	return &WindowsCollector{
		baseCollector: newBaseCollector(maxPoints),
	}
}

func (c *WindowsCollector) Start(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			cpu, mem, recv, sent := c.collect()
			now := time.Now().Format("2006-01-02 15:04:05")
			c.push(cpu, mem, recv, sent, now)
		}
	}()
}

func (c *WindowsCollector) collect() (cpuPercent, memPercent, recv, sent float64) {
	cpuPercents, err := cpu.Percent(time.Second, false)
	if err == nil && len(cpuPercents) > 0 {
		cpuPercent = cpuPercents[0]
	}

	memInfo, err := mem.VirtualMemory()
	if err == nil {
		memPercent = memInfo.UsedPercent
	}

	ioCounters, err := net.IOCounters(true)
	if err == nil {
		var totalRecv, totalSent uint64
		for _, counter := range ioCounters {
			if !isVirtual(counter.Name) {
				totalRecv += counter.BytesRecv
				totalSent += counter.BytesSent
			}
		}
		now := time.Now()
		if !c.prevTime.IsZero() {
			delta := now.Sub(c.prevTime).Seconds()
			if delta > 0 {
				recv = float64(totalRecv-c.prevRecv) / delta / 1024.0
				sent = float64(totalSent-c.prevSent) / delta / 1024.0
			}
		}
		c.prevRecv = totalRecv
		c.prevSent = totalSent
		c.prevTime = now
	}
	return
}

func isVirtual(name string) bool {
	virtual := []string{"lo", "docker", "veth", "br-", "virbr", "vmnet", "vboxnet", "tun", "tap", "Virtual", "Loopback"}
	for _, v := range virtual {
		if len(name) >= len(v) && name[:len(v)] == v {
			return true
		}
	}
	return false
}
