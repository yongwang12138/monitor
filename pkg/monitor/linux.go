//go:build linux

package monitor

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// LinuxCollector Linux 采集器
type LinuxCollector struct {
	*baseCollector
	prevRecv  uint64
	prevSent  uint64
	prevTime  time.Time
	lastIdle  uint64
	lastTotal uint64
}

// NewCollector 创建采集器（Linux）
func NewCollector(maxPoints int) Collector {
	return &LinuxCollector{
		baseCollector: newBaseCollector(maxPoints),
	}
}

func (c *LinuxCollector) Start(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			cpu, mem, recv, sent := c.collect()
			now := time.Now().Format("2006-01-02 15:04:05")
			c.push(cpu, mem, recv, sent, now)
		}
	}()
}

func (c *LinuxCollector) collect() (cpu, mem, recv, sent float64) {
	cpu = c.getCPU()
	mem = c.getMEM()
	recv, sent = c.getNet()
	return
}

func (c *LinuxCollector) getCPU() float64 {
	data, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if !strings.HasPrefix(line, "cpu ") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 8 {
			continue
		}

		user, _ := strconv.ParseUint(fields[1], 10, 64)
		nice, _ := strconv.ParseUint(fields[2], 10, 64)
		system, _ := strconv.ParseUint(fields[3], 10, 64)
		idle, _ := strconv.ParseUint(fields[4], 10, 64)
		iowait, _ := strconv.ParseUint(fields[5], 10, 64)
		irq, _ := strconv.ParseUint(fields[6], 10, 64)
		softirq, _ := strconv.ParseUint(fields[7], 10, 64)

		total := user + nice + system + idle + iowait + irq + softirq
		idleAll := idle + iowait

		if c.lastTotal > 0 {
			deltaTotal := total - c.lastTotal
			deltaIdle := idleAll - c.lastIdle
			if deltaTotal > 0 {
				c.lastTotal = total
				c.lastIdle = idleAll
				return 100.0 * (1.0 - float64(deltaIdle)/float64(deltaTotal))
			}
		}

		c.lastTotal = total
		c.lastIdle = idleAll
		return 0
	}
	return 0
}

func (c *LinuxCollector) getMEM() float64 {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}

	var total, available uint64
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "MemTotal:") {
			fields := strings.Fields(line)
			total, _ = strconv.ParseUint(fields[1], 10, 64)
		} else if strings.HasPrefix(line, "MemAvailable:") {
			fields := strings.Fields(line)
			available, _ = strconv.ParseUint(fields[1], 10, 64)
		}
	}

	if total > 0 {
		return 100.0 * (1.0 - float64(available)/float64(total))
	}
	return 0
}

func (c *LinuxCollector) getNet() (recv, sent float64) {
	data, err := os.ReadFile("/proc/net/dev")
	if err != nil {
		return 0, 0
	}

	var totalRecv, totalSent uint64
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if !strings.Contains(line, "eth") && !strings.Contains(line, "ens") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 17 {
			continue
		}
		if strings.Contains(fields[0], ":") {
			fields[0] = strings.TrimSuffix(fields[0], ":")
		}
		recvBytes, _ := strconv.ParseUint(fields[1], 10, 64)
		sentBytes, _ := strconv.ParseUint(fields[9], 10, 64)
		totalRecv += recvBytes
		totalSent += sentBytes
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
	return
}
