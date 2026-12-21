package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

const (
	TempWarning       = 65.0
	TempCritical      = 85.0
	VibrationWarning  = 4.0
	VibrationCritical = 7.0
)

type MachineReading struct {
	MachineID   string    `json:"machine_id"`
	Temperature float64   `json:"temperature"`
	Vibration   float64   `json:"vibration"`
	RPM         int       `json:"rpm"`
	Current     float64   `json:"current"`
	Timestamp   time.Time `json:"timestamp"`
	Status      string    `json:"status"`
}

var (
	cycle int
	mu    sync.Mutex
)

func generateReading(machineID string, cycle int) MachineReading {
	temperature := 52 + rand.Float64()*8
	vibration := 1.5 + rand.Float64()*1.0
	rpm := 1450 + rand.Intn(101)
	current := 7 + rand.Float64()*2

	// Loops continuously: 0-4 Healthy, 5-7 Warning, 8-11 Critical
	stage := cycle % 12

	if stage >= 5 && stage < 8 {
		temperature += 18
		vibration += 2
	}

	if stage >= 8 {
		temperature += 35
		vibration += 6
	}

	return MachineReading{
		MachineID:   machineID,
		Temperature: temperature,
		Vibration:   vibration,
		RPM:         rpm,
		Current:     current,
		Timestamp:   time.Now(),
	}
}

func evaluateHealth(reading MachineReading) string {
	if reading.Temperature >= TempCritical ||
		reading.Vibration >= VibrationCritical {
		return "CRITICAL"
	}

	if reading.Temperature >= TempWarning ||
		reading.Vibration >= VibrationWarning {
		return "WARNING"
	}

	return "HEALTHY"
}

// API endpoint: generates and returns machine readings.
func readingHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	mu.Lock()
	cycle++
	currentCycle := cycle
	mu.Unlock()

	reading := generateReading("COMP-001", currentCycle)
	reading.Status = evaluateHealth(reading)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(reading); err != nil {
		fmt.Println("Encode error:", err)
	}
}

// Dashboard served by the Go server.
const dashboard = `
<!DOCTYPE html>
<html>
<head>
<title>LinePulse Monitoring</title>
<meta name="viewport" content="width=device-width, initial-scale=1">
<style>
* { box-sizing: border-box; }
body {
    margin: 0;
    padding: 30px;
    background: #101827;
    color: #f1f5f9;
    font-family: Arial, sans-serif;
}
h1 { color: #38bdf8; }
.subtitle { color: #94a3b8; }
.grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: 18px;
    margin-top: 30px;
}
.card {
    background: #1e293b;
    padding: 24px;
    border-radius: 12px;
}
.card h3 { color: #94a3b8; }
.value { font-size: 30px; font-weight: bold; }
.status {
    display: inline-block;
    padding: 10px 18px;
    border-radius: 8px;
    font-weight: bold;
}
.HEALTHY { background: #14532d; color: #86efac; }
.WARNING { background: #713f12; color: #fde68a; }
.CRITICAL { background: #7f1d1d; color: #fca5a5; }
</style>
</head>

<body>

<h1>LINEPULSE</h1>
<p class="subtitle">Industrial Equipment Monitoring System</p>

<h2 id="machine-id">Machine: Loading...</h2>

<div class="grid">

<div class="card">
<h3>Temperature</h3>
<div class="value" id="temperature">--</div>
</div>

<div class="card">
<h3>Vibration</h3>
<div class="value" id="vibration">--</div>
</div>

<div class="card">
<h3>RPM</h3>
<div class="value" id="rpm">--</div>
</div>

<div class="card">
<h3>Current</h3>
<div class="value" id="current">--</div>
</div>

<div class="card">
<h3>Machine Health</h3>
<div id="status" class="status">Loading...</div>
</div>

</div>

<p class="subtitle" id="timestamp">Waiting for readings...</p>
<p class="subtitle" id="connection">Connecting to server...</p>

<script>
async function updateDashboard() {
    try {
        const response = await fetch('/api/reading');

        if (!response.ok) {
            throw new Error('Server error');
        }

        const data = await response.json();

        document.getElementById('machine-id').textContent =
            'Machine: ' + data.machine_id;

        document.getElementById('temperature').textContent =
            data.temperature.toFixed(2) + ' °C';

        document.getElementById('vibration').textContent =
            data.vibration.toFixed(2) + ' mm/s';

        document.getElementById('rpm').textContent =
            data.rpm;

        document.getElementById('current').textContent =
            data.current.toFixed(2) + ' A';

        const status = document.getElementById('status');
        status.textContent = data.status;
        status.className = 'status ' + data.status;

        document.getElementById('timestamp').textContent =
            'Last updated: ' + new Date(data.timestamp).toLocaleTimeString();

        document.getElementById('connection').textContent =
            'Connected to LinePulse server';

    } catch (error) {
        document.getElementById('connection').textContent =
            'Connection failed: ' + error.message;
    }
}

updateDashboard();
setInterval(updateDashboard, 2000);
</script>

</body>
</html>
`

func dashboardHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, dashboard)
}

func main() {
	http.HandleFunc("/", dashboardHandler)
	http.HandleFunc("/api/reading", readingHandler)

	fmt.Println("================================")
	fmt.Println("       LINEPULSE SERVER")
	fmt.Println("================================")
	fmt.Println("Dashboard: http://localhost:2000")
	fmt.Println("API:       http://localhost:2000/api/reading")

	if err := http.ListenAndServe(":2000", nil); err != nil {
		fmt.Println("Server error:", err)
	}
}
