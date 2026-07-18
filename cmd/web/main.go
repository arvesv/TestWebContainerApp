package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"runtime"
	"time"
)

//go:embed index.html
var indexHTML string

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

var tmpl = template.Must(template.New("index").Parse(indexHTML))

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
