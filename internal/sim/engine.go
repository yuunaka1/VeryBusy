package sim

import (
	"fmt"
	"math/rand"
	"time"
)

type Engine struct {
	rnd         *rand.Rand
	seed        int64
	theme       string
	
	// internal state
	tickCount   int
	Assets      []*Asset
	Alerts      []Alert
	Logs        []LogEntry
	Metrics     map[string][]Metric
	
	lastTime    time.Time
}

func NewEngine(seed int64, theme string) *Engine {
	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	e := &Engine{
		rnd:      rand.New(rand.NewSource(seed)),
		seed:     seed,
		theme:    theme,
		Metrics:  make(map[string][]Metric),
		lastTime: time.Now(),
	}
	e.initAssets()
	e.initAlerts()
	return e
}

func (e *Engine) initAssets() {
	prefixes := []string{"WKSTN", "LAPTOP", "DESKTOP", "VDI"}

	// generate some fake assets
	for i := 0; i < 15; i++ {
		prefix := prefixes[e.rnd.Intn(len(prefixes))]
		e.Assets = append(e.Assets, &Asset{
			Hostname:    fmt.Sprintf("%s-%04d", prefix, e.rnd.Intn(9999)),
			Criticality: "Medium",
			RiskScore:   e.rnd.Intn(10),
			EDRState:    EDRActive,
			LastSeen:    time.Now().Add(-time.Duration(e.rnd.Intn(60)) * time.Second),
		})
	}

	criticalServers := []string{
		"SRV-DC-01",
		"SRV-DC-02",
		"SRV-DB-PROD",
		"WEB-PRD-01",
		"APP-PRD-01",
		"FS-01",
	}

	for _, srv := range criticalServers {
		e.Assets = append(e.Assets, &Asset{
			Hostname:    srv,
			Criticality: "Critical",
			RiskScore:   0,
			EDRState:    EDRActive,
			LastSeen:    time.Now(),
		})
	}
}

func (e *Engine) Tick() {
	e.tickCount++
	now := time.Now()
	
	e.generateAlerts(now)
	e.updateAssets(now)
	e.updateMetrics(now)
	
	e.lastTime = now
}

type logTemplate func(e *Engine) (category, processName, message, srcIP, dstIP string)

var infoTemplates = []logTemplate{
	func(e *Engine) (string, string, string, string, string) {
		return "Auth", "lsass.exe", "Successful interactive logon", e.generateInternalIP(), e.generateInternalIP()
	},
	func(e *Engine) (string, string, string, string, string) {
		return "Auth", "lsass.exe", "Kerberos authentication ticket requested", e.generateInternalIP(), e.generateInternalIP()
	},
	func(e *Engine) (string, string, string, string, string) {
		return "Auth", "sshd", fmt.Sprintf("Accepted publickey session from %s", e.generateInternalIP()), e.generateInternalIP(), e.generateInternalIP()
	},
	func(e *Engine) (string, string, string, string, string) {
		srcIP := e.generateExternalIP()
		return "Network", "svchost.exe", fmt.Sprintf("Network connection accepted from %s on port 443", srcIP), srcIP, e.generateInternalIP()
	},
	func(e *Engine) (string, string, string, string, string) {
		return "Network", "svchost.exe", "Session disconnected due to timeout", e.generateInternalIP(), e.generateExternalIP()
	},
	func(e *Engine) (string, string, string, string, string) {
		srcIP := e.generateExternalIP()
		return "Network", "firewalld", fmt.Sprintf("Connection dropped by default policy from %s", srcIP), srcIP, e.generateInternalIP()
	},
	func(e *Engine) (string, string, string, string, string) {
		return "OS", "services.exe", "Service state changed from STOPPED to RUNNING", "", ""
	},
	func(e *Engine) (string, string, string, string, string) {
		return "OS", "taskeng.exe", "Scheduled task completed successfully", "", ""
	},
	func(e *Engine) (string, string, string, string, string) {
		return "OS", "gpupdate.exe", "Group policy object updated", "", ""
	},
	func(e *Engine) (string, string, string, string, string) {
		return "OS", "wininit.exe", fmt.Sprintf("System time synchronized with NTP server %s", e.generateExternalIP()), e.generateInternalIP(), e.generateExternalIP()
	},
	func(e *Engine) (string, string, string, string, string) {
		return "App", "docker.exe", "Container stopped gracefully", "", ""
	},
	func(e *Engine) (string, string, string, string, string) {
		return "App", "nginx", "HTTP request proxied to internal upstream", e.generateExternalIP(), e.generateInternalIP()
	},
	func(e *Engine) (string, string, string, string, string) {
		return "DB", "postgres", "Connection authorized: user=app_service", e.generateInternalIP(), e.generateInternalIP()
	},
	func(e *Engine) (string, string, string, string, string) {
		return "EDR", "Defender", fmt.Sprintf("Real-time protection scan completed on %d files", e.rnd.Intn(5000)+1000), "", ""
	},
	func(e *Engine) (string, string, string, string, string) {
		return "Cloud", "aws-cli", "Successfully authenticated to AWS STS (AssumeRole)", e.generateInternalIP(), e.generateExternalIP()
	},
}

var suspiciousTemplates = []logTemplate{
	func(e *Engine) (string, string, string, string, string) {
		return "Process", "powershell.exe", "Suspicious encoded PowerShell command executed (-enc ...)", "", ""
	},
	func(e *Engine) (string, string, string, string, string) {
		dstIP := e.generateExternalIP()
		return "Network", "curl.exe", fmt.Sprintf("Outbound connection to known malicious IP %s (ThreatIntel)", dstIP), e.generateInternalIP(), dstIP
	},
	func(e *Engine) (string, string, string, string, string) {
		srcIP := e.generateExternalIP()
		return "Auth", "sshd", fmt.Sprintf("Multiple failed login attempts detected from %s (Brute-force)", srcIP), srcIP, e.generateInternalIP()
	},
	func(e *Engine) (string, string, string, string, string) {
		return "File", "explorer.exe", fmt.Sprintf("Mass file modification detected in C:\\Users\\Public\\Documents (Possible Ransomware) - %d files", e.rnd.Intn(500)+50), "", ""
	},
	func(e *Engine) (string, string, string, string, string) {
		return "OS", "vssadmin.exe", "Volume Shadow Copies deletion attempt (vssadmin delete shadows /all /quiet)", "", ""
	},
	func(e *Engine) (string, string, string, string, string) {
		return "Registry", "reg.exe", "Run keys modified for persistence (HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Run)", "", ""
	},
	func(e *Engine) (string, string, string, string, string) {
		return "EDR", "CrowdStrike", "Suspicious process injection detected (lsass.exe memory access)", "", ""
	},
	func(e *Engine) (string, string, string, string, string) {
		return "Identity", "AzureAD", "Impossible travel activity detected for user", e.generateExternalIP(), ""
	},
}

func (e *Engine) GenerateLogs(now time.Time) {
	// Add 1-3 noise logs per tick
	count := 1 + e.rnd.Intn(3)
	for i := 0; i < count; i++ {
		host := e.Assets[e.rnd.Intn(len(e.Assets))].Hostname
		user := e.generateUsername()
		
		tmpl := infoTemplates[e.rnd.Intn(len(infoTemplates))]
		category, processName, message, srcIP, dstIP := tmpl(e)
		
		log := LogEntry{
			Timestamp:   now,
			Severity:    Info,
			Hostname:    host,
			User:        user,
			SrcIP:       srcIP,
			DstIP:       dstIP,
			ProcessName: processName,
			Category:    category,
			Message:     message,
		}
		e.Logs = append(e.Logs, log)
	}
	
	// Randomly add a medium/high log
	if e.rnd.Float32() < 0.05 {
		host := e.Assets[e.rnd.Intn(len(e.Assets))].Hostname
		user := e.generateUsername()
		
		tmpl := suspiciousTemplates[e.rnd.Intn(len(suspiciousTemplates))]
		category, processName, message, srcIP, dstIP := tmpl(e)
		
		log := LogEntry{
			Timestamp:   now,
			Severity:    Medium,
			Hostname:    host,
			User:        user,
			SrcIP:       srcIP,
			DstIP:       dstIP,
			ProcessName: processName,
			Category:    category,
			Message:     message,
		}
		e.Logs = append(e.Logs, log)
	}
	
	// Keep log slice bounded
	if len(e.Logs) > 100 {
		e.Logs = e.Logs[len(e.Logs)-100:]
	}
}

type alertTemplate func(e *Engine) (ruleName, explanation string, severity Severity)

var alertTemplates = []alertTemplate{
	func(e *Engine) (string, string, Severity) {
		return "Suspicious Encoded Command", "A powershell.exe process was spawned with an abnormally long encoded command block (-enc), commonly used by post-exploitation frameworks to bypass traditional AV.", High
	},
	func(e *Engine) (string, string, Severity) {
		return "Multiple Failed Logins", fmt.Sprintf("User account experienced multiple authentication failures within a short time window from external IP %s, indicating a potential credential stuffing or brute-force attack.", e.generateExternalIP()), Medium
	},
	func(e *Engine) (string, string, Severity) {
		return "Malicious IP Communication", fmt.Sprintf("Outbound network connection established to known malicious IP %s. ThreatIntel identifies this IP as associated with an active C2 infrastructure.", e.generateExternalIP()), Critical
	},
	func(e *Engine) (string, string, Severity) {
		return "Possible Ransomware Activity", fmt.Sprintf("Mass file renaming (.encrypted extension) and high volume of file modifications detected within %s User Profile directories.", []string{"C:\\Users\\Public", "C:\\Users\\Administrator", "C:\\Users\\Default"}[e.rnd.Intn(3)]), Critical
	},
	func(e *Engine) (string, string, Severity) {
		return "Privilege Escalation Attempt", "Unexpected process (cmd.exe) spawned by a lower-privileged service, inheriting SYSTEM privileges. Potential token manipulation or unquoted service path exploitation.", High
	},
	func(e *Engine) (string, string, Severity) {
		return "EDR Evasion Detected", "Service tampering detected: A privileged process attempted to stop or disable the active EDR service via sc.exe.", High
	},
	func(e *Engine) (string, string, Severity) {
		return "Suspicious Lateral Movement", fmt.Sprintf("WMI process execution (WmiPrvSE.exe) originating from an unexpected internal subnet (%s) targeting critical infrastructure.", e.generateInternalIP()), Critical
	},
}

func (e *Engine) initAlerts() {
	count := 3 + e.rnd.Intn(3) // 3 to 5 initial alerts
	now := time.Now()
	
	for i := 0; i < count; i++ {
		host := e.Assets[e.rnd.Intn(len(e.Assets))].Hostname
		user := e.generateUsername()
		tmpl := alertTemplates[e.rnd.Intn(len(alertTemplates))]
		ruleName, explanation, severity := tmpl(e)

		alert := Alert{
			ID:          fmt.Sprintf("ALT-%05d", e.rnd.Intn(99999)),
			Timestamp:   now.Add(-time.Duration(e.rnd.Intn(3600)) * time.Second), // past hour
			Severity:    severity,
			RuleName:    ruleName,
			Host:        host,
			User:        user,
			Explanation: explanation,
			Status:      StatusNew,
		}
		
		r := e.rnd.Float32()
		if r < 0.2 {
			alert.Status = StatusInvestigating
		} else if r < 0.4 {
			alert.Status = StatusContained
		}
		
		e.Alerts = append(e.Alerts, alert)
		
		for _, a := range e.Assets {
			if a.Hostname == host {
				a.RiskScore += 15
				a.ActiveAlerts++
			}
		}
	}
}

func (e *Engine) generateAlerts(now time.Time) {
	if e.rnd.Float32() < 0.02 { // 2% chance per tick for an alert
		host := e.Assets[e.rnd.Intn(len(e.Assets))].Hostname
		user := e.generateUsername()
		tmpl := alertTemplates[e.rnd.Intn(len(alertTemplates))]
		ruleName, explanation, severity := tmpl(e)

		alert := Alert{
			ID:          fmt.Sprintf("ALT-%05d", e.rnd.Intn(99999)),
			Timestamp:   now,
			Severity:    severity,
			RuleName:    ruleName,
			Host:        host,
			User:        user,
			Explanation: explanation,
			Status:      StatusNew,
		}
		e.Alerts = append(e.Alerts, alert)
		
		// Map it to asset
		for _, a := range e.Assets {
			if a.Hostname == host {
				a.RiskScore += 15
				a.ActiveAlerts++
			}
		}
	}
	
	if len(e.Alerts) > 50 {
		e.Alerts = e.Alerts[len(e.Alerts)-50:]
	}
}

func (e *Engine) updateAssets(now time.Time) {
	for _, a := range e.Assets {
		a.LastSeen = now.Add(-time.Duration(e.rnd.Intn(10)) * time.Second)
		if a.RiskScore > 0 && e.rnd.Float32() < 0.05 {
			a.RiskScore-- // naturally decay risk score
		}
	}
}

func (e *Engine) updateMetrics(now time.Time) {
	mName := "Network Traffic (Anomaly Score)"
	baseValue := 50.0 + e.rnd.Float64()*10.0
	// Spike randomly
	if e.rnd.Float32() < 0.1 {
		baseValue += 30.0 + e.rnd.Float64()*20.0
	}
	
	e.Metrics[mName] = append(e.Metrics[mName], Metric{Timestamp: now, Name: mName, Value: baseValue})
	if len(e.Metrics[mName]) > 60 {
		e.Metrics[mName] = e.Metrics[mName][len(e.Metrics[mName])-60:]
	}
}

func (e *Engine) Theme() string {
	return e.theme
}

var firstNames = []string{"j", "m", "a", "c", "d", "e", "t", "r", "s", "k", "alice", "bob", "charlie", "david", "eve"}
var lastNames = []string{"smith", "doe", "johnson", "williams", "brown", "jones", "garcia", "miller", "davis", "rodriguez"}

func (e *Engine) generateUsername() string {
	r := e.rnd.Float32()
	if r < 0.05 {
		return "SYSTEM"
	} else if r < 0.10 {
		return "admin"
	} else if r < 0.20 {
		return fmt.Sprintf("svc_%s", []string{"sql", "app", "web", "backup", "deploy"}[e.rnd.Intn(5)])
	} else if r < 0.30 {
		fn := firstNames[e.rnd.Intn(len(firstNames))]
		ln := lastNames[e.rnd.Intn(len(lastNames))]
		return fmt.Sprintf("%s.%s@company.local", fn, ln)
	}

	fn := firstNames[e.rnd.Intn(len(firstNames))]
	ln := lastNames[e.rnd.Intn(len(lastNames))]
	return fmt.Sprintf("%s.%s", fn, ln)
}

func (e *Engine) generateInternalIP() string {
	if e.rnd.Float32() < 0.5 {
		return fmt.Sprintf("10.0.%d.%d", e.rnd.Intn(256), e.rnd.Intn(254)+1)
	}
	return fmt.Sprintf("192.168.%d.%d", e.rnd.Intn(256), e.rnd.Intn(254)+1)
}

func (e *Engine) generateExternalIP() string {
	return fmt.Sprintf("%d.%d.%d.%d", e.rnd.Intn(223)+1, e.rnd.Intn(256), e.rnd.Intn(256), e.rnd.Intn(254)+1)
}
