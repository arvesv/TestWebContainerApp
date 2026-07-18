package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"runtime"
	"time"
)

func getServerInfo() map[string]interface{} {
	m := runtime.MemStats{}
	runtime.ReadMemStats(&m)

	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = "unknown"
	}

	t := time.Now()
	zone, offset := t.Zone()
	offsetHours := offset / 3600
	offsetMinutes := (offset % 3600) / 60
	if offsetMinutes < 0 {
		offsetMinutes = -offsetMinutes
	}
	timezone := fmt.Sprintf("%s (UTC%+03d:%02d)", zone, offsetHours, offsetMinutes)

	info := map[string]interface{}{
		"hostname":        hostname,
		"os":              runtime.GOOS,
		"arch":            runtime.GOARCH,
		"num_cpu":         runtime.NumCPU(),
		"go_version":      runtime.Version(),
		"memory_alloc_mb": fmt.Sprintf("%.2f", float64(m.Alloc)/1024/1024),
		"memory_total_mb": fmt.Sprintf("%.2f", float64(m.TotalAlloc)/1024/1024),
		"memory_sys_mb":   fmt.Sprintf("%.2f", float64(m.Sys)/1024/1024),
		"goroutines":      runtime.NumGoroutine(),
		"server_time":     t.Format("2006-01-02 15:04:05"),
		"timezone":        timezone,
	}

	return info
}

var tmpl = template.Must(template.New("index").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Server Dashboard - Info</title>
    <link rel="preconnect" href="https://fonts.googleapis.com">
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
    <link href="https://fonts.googleapis.com/css2?family=Plus+Jakarta+Sans:wght@400;500;600;700&family=JetBrains+Mono:wght@400;600&display=swap" rel="stylesheet">
    <style>
        :root {
            --bg-gradient: linear-gradient(135deg, #090d16 0%, #111827 100%);
            --card-bg: rgba(17, 24, 39, 0.45);
            --card-border: rgba(255, 255, 255, 0.08);
            --text-primary: #f3f4f6;
            --text-secondary: #9ca3af;
            --accent: #6366f1;
            --accent-glow: rgba(99, 102, 241, 0.15);
            --success: #10b981;
            --success-glow: rgba(16, 185, 129, 0.2);
        }

        * {
            box-sizing: border-box;
            margin: 0;
            padding: 0;
        }

        body {
            font-family: 'Plus Jakarta Sans', -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
            background: var(--bg-gradient);
            color: var(--text-primary);
            min-height: 100vh;
            padding: 3rem 1.5rem;
            display: flex;
            flex-direction: column;
            align-items: center;
        }

        .container {
            width: 100%;
            max-width: 900px;
            margin: auto;
        }

        header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 2.5rem;
            padding: 0 0.5rem;
            width: 100%;
        }

        h1 {
            font-size: 1.75rem;
            font-weight: 700;
            background: linear-gradient(to right, #ffffff, #a5b4fc);
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            display: flex;
            align-items: center;
            gap: 0.75rem;
        }

        .header-actions {
            display: flex;
            align-items: center;
            gap: 1rem;
        }

        .status-badge {
            display: flex;
            align-items: center;
            gap: 0.5rem;
            background: rgba(16, 185, 129, 0.08);
            border: 1px solid rgba(16, 185, 129, 0.2);
            padding: 0.5rem 1rem;
            border-radius: 9999px;
            font-size: 0.85rem;
            font-weight: 600;
            color: #34d399;
        }

        .status-dot {
            width: 8px;
            height: 8px;
            background-color: var(--success);
            border-radius: 50%;
            box-shadow: 0 0 0 0 var(--success-glow);
            animation: pulse 2s infinite;
        }

        @keyframes pulse {
            0% {
                transform: scale(0.95);
                box-shadow: 0 0 0 0 rgba(16, 185, 129, 0.7);
            }
            70% {
                transform: scale(1);
                box-shadow: 0 0 0 6px rgba(16, 185, 129, 0);
            }
            100% {
                transform: scale(0.95);
                box-shadow: 0 0 0 0 rgba(16, 185, 129, 0);
            }
        }

        .grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
            gap: 1.5rem;
            margin-bottom: 2rem;
            width: 100%;
        }

        .card {
            background: var(--card-bg);
            border: 1px solid var(--card-border);
            border-radius: 16px;
            padding: 1.75rem;
            backdrop-filter: blur(16px);
            -webkit-backdrop-filter: blur(16px);
            transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
            box-shadow: 0 8px 32px rgba(0, 0, 0, 0.25);
            position: relative;
            overflow: hidden;
            display: flex;
            flex-direction: column;
        }

        .card::before {
            content: '';
            position: absolute;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            background: radial-gradient(circle at top right, rgba(99, 102, 241, 0.04), transparent 50%);
            pointer-events: none;
        }

        .card:hover {
            transform: translateY(-4px);
            border-color: rgba(99, 102, 241, 0.25);
            box-shadow: 0 12px 30px rgba(99, 102, 241, 0.08);
        }

        .card-title {
            font-size: 1.1rem;
            font-weight: 600;
            margin-bottom: 1.25rem;
            display: flex;
            align-items: center;
            gap: 0.625rem;
            color: #f3f4f6;
            border-bottom: 1px solid rgba(255, 255, 255, 0.06);
            padding-bottom: 0.75rem;
        }

        .card-title svg {
            color: var(--accent);
            flex-shrink: 0;
        }

        .metric-list {
            display: flex;
            flex-direction: column;
            gap: 0.875rem;
            flex-grow: 1;
        }

        .metric-row {
            display: flex;
            justify-content: space-between;
            align-items: center;
            padding-bottom: 0.5rem;
            border-bottom: 1px solid rgba(255, 255, 255, 0.02);
        }

        .metric-row:last-child {
            border-bottom: none;
            padding-bottom: 0;
        }

        .metric-label {
            font-size: 0.875rem;
            color: var(--text-secondary);
        }

        .metric-value {
            font-size: 0.925rem;
            font-weight: 600;
            color: var(--text-primary);
            font-family: 'JetBrains Mono', monospace;
        }

        .memory-progress-wrapper {
            margin-top: 1rem;
            background: rgba(255, 255, 255, 0.02);
            border: 1px solid rgba(255, 255, 255, 0.04);
            border-radius: 12px;
            padding: 1rem;
        }

        .memory-bar-label {
            display: flex;
            justify-content: space-between;
            font-size: 0.8rem;
            color: var(--text-secondary);
            margin-bottom: 0.5rem;
        }

        .progress-bar-bg {
            width: 100%;
            height: 6px;
            background: rgba(255, 255, 255, 0.05);
            border-radius: 3px;
            overflow: hidden;
        }

        .progress-bar-fill {
            height: 100%;
            background: linear-gradient(90deg, #6366f1 0%, #a855f7 100%);
            border-radius: 3px;
            width: 0%;
            transition: width 0.8s cubic-bezier(0.4, 0, 0.2, 1);
        }

        footer {
            text-align: center;
            font-size: 0.8rem;
            color: var(--text-secondary);
            margin-top: 3rem;
            display: flex;
            flex-direction: column;
            gap: 0.5rem;
            align-items: center;
        }

        .refresh-btn {
            background: rgba(255, 255, 255, 0.03);
            border: 1px solid rgba(255, 255, 255, 0.06);
            color: var(--text-primary);
            padding: 0.5rem 1rem;
            border-radius: 8px;
            cursor: pointer;
            font-size: 0.8rem;
            display: flex;
            align-items: center;
            gap: 0.5rem;
            transition: all 0.2s ease;
            font-family: inherit;
        }

        .refresh-btn:hover {
            background: rgba(99, 102, 241, 0.15);
            border-color: rgba(99, 102, 241, 0.4);
            color: #ffffff;
        }

        .refresh-btn svg {
            transition: transform 0.5s cubic-bezier(0.4, 0, 0.2, 1);
        }

        .refresh-btn.spinning svg {
            transform: rotate(360deg);
        }

        @media (max-width: 640px) {
            body {
                padding: 1.5rem 1rem;
            }
            header {
                flex-direction: column;
                align-items: flex-start;
                gap: 1rem;
                margin-bottom: 2rem;
            }
            .header-actions {
                width: 100%;
                justify-content: space-between;
            }
        }
    </style>
</head>
<body>
    <div class="container">
        <header>
            <h1>
                <svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" style="color: var(--accent);"><rect x="2" y="2" width="20" height="8" rx="2" ry="2"></rect><rect x="2" y="14" width="20" height="8" rx="2" ry="2"></rect><line x1="6" y1="6" x2="6.01" y2="6"></line><line x1="6" y1="18" x2="6.01" y2="18"></line><line x1="10" y1="6" x2="10.01" y2="6"></line><line x1="10" y1="18" x2="10.01" y2="18"></line></svg>
                Server Dashboard
            </h1>
            <div class="header-actions">
                <div class="status-badge">
                    <div class="status-dot"></div>
                    Live Info
                </div>
                <button id="refresh-btn" class="refresh-btn" onclick="updateStats()">
                    <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="23 4 23 10 17 10"></polyline><polyline points="1 20 1 14 7 14"></polyline><path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"></path></svg>
                    Refresh
                </button>
            </div>
        </header>

        <div class="grid">
            <!-- System details card -->
            <div class="card">
                <div class="card-title">
                    <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="4" y="4" width="16" height="16" rx="2" ry="2"></rect><rect x="9" y="9" width="6" height="6"></rect><line x1="9" y1="1" x2="9" y2="4"></line><line x1="15" y1="1" x2="15" y2="4"></line><line x1="9" y1="20" x2="9" y2="23"></line><line x1="15" y1="20" x2="15" y2="23"></line><line x1="20" y1="9" x2="23" y2="9"></line><line x1="20" y1="15" x2="23" y2="15"></line><line x1="1" y1="9" x2="4" y2="9"></line><line x1="1" y1="15" x2="4" y2="15"></line></svg>
                    System Details
                </div>
                <div class="metric-list">
                    <div class="metric-row">
                        <span class="metric-label">Hostname</span>
                        <span class="metric-value" id="val-hostname">{{.hostname}}</span>
                    </div>
                    <div class="metric-row">
                        <span class="metric-label">Operating System</span>
                        <span class="metric-value" id="val-os">{{.os}}</span>
                    </div>
                    <div class="metric-row">
                        <span class="metric-label">CPU Architecture</span>
                        <span class="metric-value" id="val-arch">{{.arch}}</span>
                    </div>
                    <div class="metric-row">
                        <span class="metric-label">Number of CPUs</span>
                        <span class="metric-value" id="val-num-cpu">{{.num_cpu}}</span>
                    </div>
                    <div class="metric-row">
                        <span class="metric-label">Go Version</span>
                        <span class="metric-value" id="val-go-version">{{.go_version}}</span>
                    </div>
                </div>
            </div>

            <!-- Memory card -->
            <div class="card">
                <div class="card-title">
                    <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 19v-3h12v3c0 1.1-.9 2-2 2H8c-1.1 0-2-.9-2-2z"></path><path d="M6 5v3h12V5c0-1.1-.9-2-2-2H8c-1.1 0-2 .9-2 2z"></path><rect x="2" y="9" width="20" height="6" rx="1"></rect><path d="M6 12h.01"></path><path d="M10 12h.01"></path><path d="M14 12h.01"></path><path d="M18 12h.01"></path></svg>
                    Memory Usage
                </div>
                <div class="metric-list">
                    <div class="metric-row">
                        <span class="metric-label">Allocated Memory</span>
                        <span class="metric-value" id="val-mem-alloc">{{.memory_alloc_mb}} MB</span>
                    </div>
                    <div class="metric-row">
                        <span class="metric-label">Total Allocated</span>
                        <span class="metric-value" id="val-mem-total">{{.memory_total_mb}} MB</span>
                    </div>
                    <div class="metric-row">
                        <span class="metric-label">System Memory</span>
                        <span class="metric-value" id="val-mem-sys">{{.memory_sys_mb}} MB</span>
                    </div>
                </div>
                <div class="memory-progress-wrapper">
                    <div class="memory-bar-label">
                        <span>Allocated / System</span>
                        <span id="mem-percent-text">0.0%</span>
                    </div>
                    <div class="progress-bar-bg">
                        <div id="mem-progress-bar" class="progress-bar-fill"></div>
                    </div>
                </div>
            </div>

            <!-- Runtime stats -->
            <div class="card">
                <div class="card-title">
                    <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="22 12 18 12 15 21 9 3 6 12 2 12"></polyline></svg>
                    Runtime & Clock
                </div>
                <div class="metric-list">
                    <div class="metric-row">
                        <span class="metric-label">Active Goroutines</span>
                        <span class="metric-value" id="val-goroutines">{{.goroutines}}</span>
                    </div>
                    <div class="metric-row">
                        <span class="metric-label">Server Time</span>
                        <span class="metric-value" id="val-server-time">{{.server_time}}</span>
                    </div>
                    <div class="metric-row">
                        <span class="metric-label">Timezone</span>
                        <span class="metric-value" id="val-timezone">{{.timezone}}</span>
                    </div>
                </div>
            </div>
        </div>

        <footer>
            <div>Go Server Information App</div>
            <div style="font-size: 0.75rem; opacity: 0.5;">Auto-updates in real-time</div>
        </footer>
    </div>

    <script>
        async function updateStats() {
            const btn = document.getElementById('refresh-btn');
            if (btn) btn.classList.add('spinning');
            try {
                const res = await fetch('/api/stats');
                const data = await res.json();
                
                document.getElementById('val-hostname').textContent = data.hostname;
                document.getElementById('val-os').textContent = data.os;
                document.getElementById('val-arch').textContent = data.arch;
                document.getElementById('val-num-cpu').textContent = data.num_cpu;
                document.getElementById('val-go-version').textContent = data.go_version;
                
                document.getElementById('val-mem-alloc').textContent = data.memory_alloc_mb + ' MB';
                document.getElementById('val-mem-total').textContent = data.memory_total_mb + ' MB';
                document.getElementById('val-mem-sys').textContent = data.memory_sys_mb + ' MB';
                
                document.getElementById('val-goroutines').textContent = data.goroutines;
                document.getElementById('val-server-time').textContent = data.server_time;
                document.getElementById('val-timezone').textContent = data.timezone;
                
                const alloc = parseFloat(data.memory_alloc_mb);
                const sys = parseFloat(data.memory_sys_mb);
                if (sys > 0) {
                    const percent = Math.min((alloc / sys) * 100, 100).toFixed(1);
                    document.getElementById('mem-percent-text').textContent = percent + '%';
                    document.getElementById('mem-progress-bar').style.width = percent + '%';
                }
            } catch (err) {
                console.error('Error fetching server stats:', err);
            } finally {
                if (btn) {
                    setTimeout(() => {
                        btn.classList.remove('spinning');
                    }, 500);
                }
            }
        }

        setInterval(updateStats, 2000);

        window.addEventListener('DOMContentLoaded', () => {
            const alloc = parseFloat('{{.memory_alloc_mb}}');
            const sys = parseFloat('{{.memory_sys_mb}}');
            if (sys > 0) {
                const percent = Math.min((alloc / sys) * 100, 100).toFixed(1);
                document.getElementById('mem-percent-text').textContent = percent + '%';
                document.getElementById('mem-progress-bar').style.width = percent + '%';
            }
        });
    </script>
</body>
</html>`))

func indexHandler(w http.ResponseWriter, r *http.Request) {
	info := getServerInfo()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, info); err != nil {
		log.Printf("Error executing template: %v", err)
	}
}

func apiHandler(w http.ResponseWriter, r *http.Request) {
	info := getServerInfo()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(info); err != nil {
		log.Printf("Error encoding stats JSON: %v", err)
	}
}

func main() {
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/api/stats", apiHandler)

	port := ":8080"
	log.Printf("Starting server on http://localhost%s\n", port)
	log.Printf("Press Ctrl+C to stop the server\n")

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server error: %v\n", err)
	}
}
