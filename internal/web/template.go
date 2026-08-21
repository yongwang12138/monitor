package web

// HTMLTemplate 返回完整的 Web 界面 HTML
const HTMLTemplate = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>系统监控仪表盘</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; background: #f0f2f5; padding: 20px; }
        .container { max-width: 1200px; margin: 0 auto; }
        h1 { color: #1a1a2e; margin-bottom: 10px; font-size: 28px; }
        .subtitle { color: #666; margin-bottom: 20px; font-size: 14px; }
        .metrics-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 16px; margin-bottom: 20px; }
        .metric-card { background: white; border-radius: 12px; padding: 20px; box-shadow: 0 2px 8px rgba(0,0,0,0.08); text-align: center; }
        .metric-card .label { font-size: 14px; color: #888; margin-bottom: 8px; }
        .metric-card .value { font-size: 32px; font-weight: 700; }
        .metric-card .unit { font-size: 14px; color: #888; margin-left: 4px; }
        .metric-card .value.cpu { color: #e74c3c; }
        .metric-card .value.mem { color: #3498db; }
        .metric-card .value.recv { color: #2ecc71; }
        .metric-card .value.sent { color: #f39c12; }
        .metric-card .time-label { font-size: 12px; color: #aaa; margin-top: 8px; }
        .table-container { background: white; border-radius: 12px; padding: 20px; box-shadow: 0 2px 8px rgba(0,0,0,0.08); overflow-x: auto; }
        .table-container h2 { font-size: 16px; color: #333; margin-bottom: 12px; }
        table { width: 100%; border-collapse: collapse; font-size: 14px; }
        thead { background: #f8f9fa; }
        th { padding: 10px 12px; text-align: left; font-weight: 600; color: #555; border-bottom: 2px solid #e9ecef; }
        td { padding: 8px 12px; border-bottom: 1px solid #f1f3f5; font-family: 'Courier New', monospace; }
        tr:hover { background: #f8f9fa; }
        .status-dot { display: inline-block; width: 8px; height: 8px; border-radius: 50%; background: #2ecc71; margin-right: 8px; animation: pulse 1.5s ease-in-out infinite; }
        @keyframes pulse { 0%, 100% { opacity: 1; } 50% { opacity: 0.3; } }
        .refresh-info { text-align: right; font-size: 12px; color: #999; margin-top: 10px; }
        .empty-state { text-align: center; padding: 40px; color: #aaa; }
    </style>
</head>
<body>
    <div class="container">
        <h1>📊 系统监控仪表盘</h1>
        <div class="subtitle">实时监控 CPU、内存、网络带宽使用情况</div>

        <div class="metrics-grid" id="metricsGrid">
            <div class="metric-card">
                <div class="label">🖥️ CPU 使用率</div>
                <div class="value cpu" id="latestCPU">--</div>
                <div class="time-label" id="latestTime">等待数据...</div>
            </div>
            <div class="metric-card">
                <div class="label">🧠 内存使用率</div>
                <div class="value mem" id="latestMEM">--</div>
                <div class="time-label">实时更新</div>
            </div>
            <div class="metric-card">
                <div class="label">📥 接收速率</div>
                <div class="value recv" id="latestRecv">--</div>
                <div class="time-label">KB/s</div>
            </div>
            <div class="metric-card">
                <div class="label">📤 发送速率</div>
                <div class="value sent" id="latestSent">--</div>
                <div class="time-label">KB/s</div>
            </div>
        </div>

        <div class="table-container">
            <h2><span class="status-dot"></span>历史数据记录</h2>
            <table>
                <thead>
                    <tr>
                        <th>时间</th>
                        <th>带宽 (KB/s)</th>
                        <th>带宽 (Mbps)</th>
                        <th>CPU 使用率</th>
                        <th>内存使用率</th>
                    </tr>
                </thead>
                <tbody id="tableBody">
                    <tr><td colspan="5" class="empty-state">⏳ 正在采集数据...</td></tr>
                </tbody>
            </table>
            <div class="refresh-info">🔄 每 2 秒自动更新 &nbsp;|&nbsp; 共 <span id="rowCount">0</span> 条记录</div>
        </div>
    </div>

    <script>
        function formatTime(t) {
            if (!t) return '--';
            if (t.includes(' ')) return t.split(' ')[1];
            return t;
        }

        function formatKBpsToMbps(kbps) {
            return (kbps / 1024).toFixed(2);
        }

        async function fetchLatest() {
            try {
                const resp = await fetch('/api/latest');
                const data = await resp.json();
                document.getElementById('latestCPU').textContent = data.cpu.toFixed(1) + '%';
                document.getElementById('latestMEM').textContent = data.mem.toFixed(1) + '%';
                document.getElementById('latestRecv').textContent = data.recv.toFixed(1);
                document.getElementById('latestSent').textContent = data.sent.toFixed(1);
                document.getElementById('latestTime').textContent = '⏱️ ' + formatTime(data.time);
            } catch (e) {
                console.error('获取最新数据失败:', e);
            }
        }

        async function fetchHistory() {
            try {
                const resp = await fetch('/api/stats');
                const data = await resp.json();
                const tbody = document.getElementById('tableBody');
                const rowCount = document.getElementById('rowCount');
                
                if (!data.time || data.time.length === 0) {
                    tbody.innerHTML = '<tr><td colspan="5" class="empty-state">暂无数据</td></tr>';
                    rowCount.textContent = '0';
                    return;
                }

                let html = '';
                for (let i = data.time.length - 1; i >= 0; i--) {
                    const recvMbps = formatKBpsToMbps(data.recv[i]);
                    const sentMbps = formatKBpsToMbps(data.sent[i]);
                    const totalBandwidth = (parseFloat(recvMbps) + parseFloat(sentMbps)).toFixed(2);
                    html += '<tr>';
                    html += '<td>' + formatTime(data.time[i]) + '</td>';
                    html += '<td>' + data.recv[i].toFixed(1) + ' / ' + data.sent[i].toFixed(1) + '</td>';
                    html += '<td>' + totalBandwidth + '</td>';
                    html += '<td>' + data.cpu[i].toFixed(1) + '%</td>';
                    html += '<td>' + data.mem[i].toFixed(1) + '%</td>';
                    html += '</tr>';
                }
                tbody.innerHTML = html;
                rowCount.textContent = data.time.length;
            } catch (e) {
                console.error('获取历史数据失败:', e);
            }
        }

        function refreshAll() {
            fetchLatest();
            fetchHistory();
        }

        refreshAll();
        setInterval(refreshAll, 2000);
    </script>
</body>
</html>`
