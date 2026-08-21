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
        .custom-field {
            margin-top: 20px;
            padding: 16px 20px;
            background: #fff8e1;
            border-radius: 8px;
            border-left: 4px solid #ffa000;
            font-size: 14px;
            color: #555;
        }
        .custom-field strong {
            color: #333;
        }
        .custom-field .field-item {
            display: inline-block;
            margin-right: 24px;
        }
        .custom-field .field-item .key {
            color: #888;
        }
        .custom-field .field-item .val {
            color: #e67e22;
            font-weight: 600;
        }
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

        <!-- 显示自定义字段 -->
        <div class="custom-field" id="customFieldDisplay">
            <strong>📌 自定义字段（扩展示例）</strong>
            <span class="field-item"><span class="key">custom_field_1:</span> <span class="val" id="cf1">--</span></span>
            <span class="field-item"><span class="key">custom_field_2:</span> <span class="val" id="cf2">--</span></span>
            <span class="field-item"><span class="key">custom_field_3:</span> <span class="val" id="cf3">--</span></span>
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

        // 直接从 /api/stats 获取最新一条数据显示在卡片上
        function updateCardsFromStats(data) {
            if (!data.time || data.time.length === 0) {
                document.getElementById('latestCPU').textContent = '--';
                document.getElementById('latestMEM').textContent = '--';
                document.getElementById('latestRecv').textContent = '--';
                document.getElementById('latestSent').textContent = '--';
                document.getElementById('latestTime').textContent = '等待数据...';
                return;
            }

            const lastIdx = data.time.length - 1;
            document.getElementById('latestCPU').textContent = data.cpu[lastIdx].toFixed(1) + '%';
            document.getElementById('latestMEM').textContent = data.mem[lastIdx].toFixed(1) + '%';
            document.getElementById('latestRecv').textContent = data.recv[lastIdx].toFixed(1);
            document.getElementById('latestSent').textContent = data.sent[lastIdx].toFixed(1);
            document.getElementById('latestTime').textContent = '⏱️ ' + formatTime(data.time[lastIdx]);

            // 更新自定义字段
            document.getElementById('cf1').textContent = data.custom_field_1 ?? '--';
            document.getElementById('cf2').textContent = data.custom_field_2 ?? '--';
            document.getElementById('cf3').textContent = data.custom_field_3 ?? '--';
        }

        async function fetchHistory() {
            try {
                const resp = await fetch('/api/stats');
                const data = await resp.json();
                const tbody = document.getElementById('tableBody');
                const rowCount = document.getElementById('rowCount');

                // 更新卡片（从最新数据取）
                updateCardsFromStats(data);

                if (!data.time || data.time.length === 0) {
                    tbody.innerHTML = '<tr><td colspan="5" class="empty-state">暂无数据</td></tr>';
                    rowCount.textContent = '0';
                    return;
                }

                let html = '';
                // 从最新到最旧显示（倒序）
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
                console.error('获取数据失败:', e);
            }
        }

        // 只调用一个接口
        fetchHistory();
        setInterval(fetchHistory, 2000);
    </script>
</body>
</html>`
