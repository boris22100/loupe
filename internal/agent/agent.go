package agent

import (
	"github.com/boris22100/loupe/internal/version"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

type RapportAgent struct {
	AgentID       string  `json:"agent_id"`
	Hostname      string  `json:"hostname"`
	OS            string  `json:"os"`
	Arch          string  `json:"arch"`
	Version       string  `json:"version"`
	DateUnix      int64   `json:"date_unix"`
	UptimeSec     int64   `json:"uptime_sec"`
	CPUPct        float64 `json:"cpu_pct"`
	RAMPct        float64 `json:"ram_pct"`
	DisquePct     float64 `json:"disque_pct"`
	TempCPU       float64 `json:"temp_cpu,omitempty"`
	TempNVMe      float64 `json:"temp_nvme,omitempty"`
	DockerActifs  int     `json:"docker_actifs,omitempty"`
	DockerTotal   int     `json:"docker_total,omitempty"`
	DockerPresent bool    `json:"docker_present,omitempty"`
	NetRxBps      float64 `json:"net_rx_bps,omitempty"`
	NetTxBps      float64         `json:"net_tx_bps,omitempty"`
	Processus     map[string]bool `json:"processus,omitempty"`
}

type EntreeAgent struct {
	Rapport RapportAgent
	RecuLe  time.Time
}

type Registre struct {
	mu      sync.RWMutex
	entrees map[string]EntreeAgent
}

func NouveauRegistre() *Registre {
	return &Registre{entrees: make(map[string]EntreeAgent)}
}

var RegistreGlobal = NouveauRegistre()

func (r *Registre) Lister() map[string]EntreeAgent {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make(map[string]EntreeAgent, len(r.entrees))
	for k, v := range r.entrees {
		out[k] = v
	}
	return out
}

func (r *Registre) Enregistrer(rep RapportAgent) {
	r.EnregistrerA(rep, time.Now())
}

func (r *Registre) EnregistrerA(rep RapportAgent, horodatage time.Time) {
	id := strings.TrimSpace(rep.AgentID)
	if id == "" {
		return
	}
	r.mu.Lock()
	r.entrees[id] = EntreeAgent{Rapport: rep, RecuLe: horodatage}
	r.mu.Unlock()
}

func (r *Registre) Dernier(agentID string) (EntreeAgent, bool) {
	r.mu.RLock()
	e, ok := r.entrees[strings.TrimSpace(agentID)]
	r.mu.RUnlock()
	return e, ok
}

func (r *Registre) Vider() {
	r.mu.Lock()
	r.entrees = make(map[string]EntreeAgent)
	r.mu.Unlock()
}

func choisirChemin(envCle, conteneurPath, hotePath string) string {
	if v := strings.TrimSpace(os.Getenv(envCle)); v != "" {
		return v
	}
	if _, err := os.Stat(conteneurPath); err == nil {
		return conteneurPath
	}
	return hotePath
}

type collecteur struct {
	agentID    string
	procDir    string
	sysDir     string
	rootfsDir  string
	dockerSock string
	processus  []string
	prevTotal  uint64
	prevIdle   uint64
	hasPrevCPU bool
	prevNetRx  uint64
	prevNetTx  uint64
	prevNetAt  time.Time
	hasPrevNet bool
}

func (c *collecteur) lireCPUStat() (uint64, uint64, bool) {
	data, err := os.ReadFile(filepath.Join(c.procDir, "stat"))
	if err != nil {
		return 0, 0, false
	}
	for _, ligne := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(ligne, "cpu ") {
			continue
		}
		champs := strings.Fields(ligne)
		if len(champs) < 5 {
			return 0, 0, false
		}
		var total, idle uint64
		for i := 1; i < len(champs); i++ {
			v, err := strconv.ParseUint(champs[i], 10, 64)
			if err != nil {
				continue
			}
			total += v
			if i == 4 || i == 5 {
				idle += v
			}
		}
		return total, idle, true
	}
	return 0, 0, false
}

func (c *collecteur) cpuPct() float64 {
	if !c.hasPrevCPU {
		t1, i1, ok := c.lireCPUStat()
		if !ok {
			return 0
		}
		time.Sleep(350 * time.Millisecond)
		t2, i2, ok := c.lireCPUStat()
		if !ok {
			return 0
		}
		c.prevTotal, c.prevIdle, c.hasPrevCPU = t2, i2, true
		if t2 <= t1 {
			return 0
		}
		dt := float64(t2 - t1)
		di := float64(i2 - i1)
		return math.Round(((dt-di)/dt)*1000) / 10
	}

	t2, i2, ok := c.lireCPUStat()
	if !ok {
		return 0
	}
	t1, i1 := c.prevTotal, c.prevIdle
	c.prevTotal, c.prevIdle = t2, i2
	if t2 <= t1 {
		return 0
	}
	dt := float64(t2 - t1)
	di := float64(i2 - i1)
	return math.Round(((dt-di)/dt)*1000) / 10
}

func (c *collecteur) ramPct() float64 {
	data, err := os.ReadFile(filepath.Join(c.procDir, "meminfo"))
	if err != nil {
		return 0
	}
	var total, avail uint64
	for _, ligne := range strings.Split(string(data), "\n") {
		champs := strings.Fields(ligne)
		if len(champs) < 2 {
			continue
		}
		v, err := strconv.ParseUint(champs[1], 10, 64)
		if err != nil {
			continue
		}
		switch champs[0] {
		case "MemTotal:":
			total = v
		case "MemAvailable:":
			avail = v
		}
	}
	if total == 0 {
		return 0
	}
	used := float64(total-avail) / float64(total) * 100
	return math.Round(used*10) / 10
}

func (c *collecteur) uptimeSec() int64 {
	data, err := os.ReadFile(filepath.Join(c.procDir, "uptime"))
	if err != nil {
		return 0
	}
	champs := strings.Fields(string(data))
	if len(champs) == 0 {
		return 0
	}
	f, err := strconv.ParseFloat(champs[0], 64)
	if err != nil {
		return 0
	}
	return int64(f)
}

func (c *collecteur) disquePct() float64 {
	var fs syscall.Statfs_t
	if err := syscall.Statfs(c.rootfsDir, &fs); err != nil || fs.Blocks == 0 {
		return 0
	}
	total := float64(fs.Blocks) * float64(fs.Bsize)
	dispo := float64(fs.Bavail) * float64(fs.Bsize)
	if total <= 0 {
		return 0
	}
	used := (total - dispo) / total * 100
	return math.Round(used*10) / 10
}

func lireMaxTempHwmon(dir string) (float64, bool) {
	fichiers, err := filepath.Glob(filepath.Join(dir, "temp*_input"))
	if err != nil || len(fichiers) == 0 {
		return 0, false
	}
	var maxT float64
	var trouve bool
	for _, f := range fichiers {
		raw, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		mv, err := strconv.ParseFloat(strings.TrimSpace(string(raw)), 64)
		if err != nil || mv <= 0 || mv > 150000 {
			continue
		}
		deg := mv / 1000.0
		if !trouve || deg > maxT {
			maxT = deg
			trouve = true
		}
	}
	return math.Round(maxT*10) / 10, trouve
}

func (c *collecteur) temperatures() (float64, float64) {
	var cpuTemp, nvmeTemp, acpiTemp float64
	var hasCPU, hasNVMe, hasACPI bool

	hwmons, _ := filepath.Glob(filepath.Join(c.sysDir, "class", "hwmon", "hwmon*"))
	for _, h := range hwmons {
		nomBytes, err := os.ReadFile(filepath.Join(h, "name"))
		if err != nil {
			continue
		}
		nom := strings.ToLower(strings.TrimSpace(string(nomBytes)))
		t, ok := lireMaxTempHwmon(h)
		if !ok {
			continue
		}
		switch {
		case strings.Contains(nom, "coretemp") || strings.Contains(nom, "k10temp") ||
			strings.Contains(nom, "zenpower") || strings.Contains(nom, "cpu_thermal") ||
			strings.Contains(nom, "soc_thermal") || strings.Contains(nom, "bcm2835"):
			if !hasCPU || t > cpuTemp {
				cpuTemp, hasCPU = t, true
			}
		case strings.Contains(nom, "nvme"):
			if !hasNVMe || t > nvmeTemp {
				nvmeTemp, hasNVMe = t, true
			}
		case strings.Contains(nom, "acpitz"):
			if !hasACPI || t > acpiTemp {
				acpiTemp, hasACPI = t, true
			}
		}
	}

	if !hasCPU {
		if raw, err := os.ReadFile(filepath.Join(c.sysDir, "class", "thermal", "thermal_zone0", "temp")); err == nil {
			if mv, err := strconv.ParseFloat(strings.TrimSpace(string(raw)), 64); err == nil && mv > 0 && mv < 150000 {
				cpuTemp = math.Round((mv/1000.0)*10) / 10
				hasCPU = true
			}
		}
	}
	if !hasCPU && hasACPI {
		cpuTemp = acpiTemp
	}
	return cpuTemp, nvmeTemp
}

func (c *collecteur) dockerStats(ctx context.Context) (int, int, bool) {
	if c.dockerSock == "" {
		return 0, 0, false
	}
	if _, err := os.Stat(c.dockerSock); err != nil {
		return 0, 0, false
	}
	tr := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{Timeout: 3 * time.Second}).DialContext(ctx, "unix", c.dockerSock)
		},
	}
	defer tr.CloseIdleConnections()

	client := &http.Client{Timeout: 4 * time.Second, Transport: tr}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://docker/containers/json?all=1", nil)
	if err != nil {
		return 0, 0, false
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, 0, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, 0, false
	}
	var items []struct {
		State string `json:"State"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		return 0, 0, false
	}
	actifs := 0
	for _, it := range items {
		if strings.EqualFold(it.State, "running") {
			actifs++
		}
	}
	return actifs, len(items), true
}

func (c *collecteur) collecter(ctx context.Context) RapportAgent {
	host, _ := os.Hostname()
	if envHost := strings.TrimSpace(os.Getenv("AGENT_HOSTNAME")); envHost != "" {
		host = envHost
	}
	tempCPU, tempNVMe := c.temperatures()
	dActifs, dTotal, dPresent := c.dockerStats(ctx)
	netRx, netTx := c.debitReseau()

	return RapportAgent{
		AgentID:       c.agentID,
		Hostname:      host,
		OS:            runtime.GOOS,
		Arch:          runtime.GOARCH,
		Version:       version.Version,
		DateUnix:      time.Now().Unix(),
		UptimeSec:     c.uptimeSec(),
		CPUPct:        c.cpuPct(),
		RAMPct:        c.ramPct(),
		DisquePct:     c.disquePct(),
		TempCPU:       tempCPU,
		TempNVMe:      tempNVMe,
		DockerActifs:  dActifs,
		DockerTotal:   dTotal,
		DockerPresent: dPresent,
		NetRxBps:      netRx,
		NetTxBps:      netTx,
		Processus:     verifierProcessus(c.procDir, c.processus),
	}
}

func Demarrer(ctx context.Context) error {
	endpoint := strings.TrimRight(strings.TrimSpace(os.Getenv("LOUPE_ENDPOINT")), "/")
	agentID := strings.TrimSpace(os.Getenv("AGENT_ID"))
	secret := strings.TrimSpace(os.Getenv("AGENT_SECRET"))
	if endpoint == "" || agentID == "" || secret == "" {
		return fmt.Errorf("variables obligatoires manquantes : LOUPE_ENDPOINT, AGENT_ID et AGENT_SECRET")
	}

	intervalle := 30 * time.Second
	if raw := strings.TrimSpace(os.Getenv("AGENT_INTERVAL")); raw != "" {
		if d, err := time.ParseDuration(raw); err == nil && d >= 10*time.Second {
			intervalle = d
		}
	}

	col := &collecteur{
		agentID:    agentID,
		procDir:    choisirChemin("AGENT_PROC", "/host/proc", "/proc"),
		sysDir:     choisirChemin("AGENT_SYS", "/host/sys", "/sys"),
		rootfsDir:  choisirChemin("AGENT_ROOTFS", "/host/rootfs", "/"),
		dockerSock: strings.TrimSpace(os.Getenv("AGENT_DOCKER_SOCK")),
		processus:  parseListeProcessus(os.Getenv("AGENT_PROCESSUS")),
	}
	if col.dockerSock == "" {
		col.dockerSock = "/var/run/docker.sock"
	}

	pushURL := endpoint + "/api/agent/push"
	client := &http.Client{Timeout: 10 * time.Second}

	tailleTampon := TailleTamponDefaut
	if raw := strings.TrimSpace(os.Getenv("AGENT_BUFFER_MAX")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 1000 {
			tailleTampon = n
		}
	}
	tampon := NouveauTampon(tailleTampon)

	pousserRapport := func(rep RapportAgent) error {
		body, err := json.Marshal(rep)
		if err != nil {
			return fmt.Errorf("encodage JSON : %w", err)
		}
		pCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()

		req, err := http.NewRequestWithContext(pCtx, http.MethodPost, pushURL, bytes.NewReader(body))
		if err != nil {
			return fmt.Errorf("requête : %w", err)
		}
		req.Header.Set("Content-Type", "application/json")
		ts := time.Now().Unix()
		req.Header.Set("X-Agent-Timestamp", strconv.FormatInt(ts, 10))
		req.Header.Set("X-Agent-Signature", SignerRequete(secret, ts, body))
		req.Header.Set("X-Agent-Id", agentID)
		req.Header.Set("User-Agent", "Loupe-Agent/"+version.Version)

		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("HTTP %d", resp.StatusCode)
		}
		return nil
	}

	envoyer := func() {
		rep := col.collecter(ctx)
		if tampon.Len() > 0 {
			rejoues := tampon.ViderAvec(pousserRapport)
			if rejoues > 0 {
				log.Printf("agent : %d rapport(s) rejoué(s) depuis le tampon (%d restant)", rejoues, tampon.Len())
			}
			if tampon.Len() > 0 {
				tampon.Ajouter(rep)
				return
			}
		}
		if err := pousserRapport(rep); err != nil {
			tampon.Ajouter(rep)
			log.Printf("agent push vers %s échoué (%v) — mis en tampon (%d/%d)", pushURL, err, tampon.Len(), tailleTampon)
		}
	}

	log.Printf("Loupe Agent v%s démarré (id=%s, cible=%s, intervalle=%s)", version.Version, agentID, pushURL, intervalle)
	envoyer()

	ticker := time.NewTicker(intervalle)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("Arrêt de Loupe Agent...")
			return nil
		case <-ticker.C:
			envoyer()
		}
	}
}

func estInterfaceVirtuelleAgent(nom string) bool {
	if nom == "lo" {
		return true
	}
	for _, p := range []string{"br-", "docker", "veth", "virbr", "tun", "tap", "wg", "tailscale", "cni", "flannel", "cali", "kube"} {
		if strings.HasPrefix(nom, p) {
			return true
		}
	}
	return false
}

func (c *collecteur) debitReseau() (float64, float64) {
	data, err := os.ReadFile(filepath.Join(c.procDir, "1", "net", "dev"))
	if err != nil {
		data, err = os.ReadFile(filepath.Join(c.procDir, "net", "dev"))
		if err != nil {
			return 0, 0
		}
	}
	var rx, tx uint64
	for i, ligne := range strings.Split(string(data), "\n") {
		if i < 2 {
			continue
		}
		parts := strings.SplitN(ligne, ":", 2)
		if len(parts) != 2 {
			continue
		}
		iface := strings.TrimSpace(parts[0])
		if iface == "" || estInterfaceVirtuelleAgent(iface) {
			continue
		}
		champs := strings.Fields(parts[1])
		if len(champs) < 9 {
			continue
		}
		r, err1 := strconv.ParseUint(champs[0], 10, 64)
		t, err2 := strconv.ParseUint(champs[8], 10, 64)
		if err1 != nil || err2 != nil {
			continue
		}
		rx += r
		tx += t
	}
	now := time.Now()
	if !c.hasPrevNet {
		c.prevNetRx, c.prevNetTx, c.prevNetAt, c.hasPrevNet = rx, tx, now, true
		return 0, 0
	}
	dt := now.Sub(c.prevNetAt).Seconds()
	prevRx, prevTx := c.prevNetRx, c.prevNetTx
	c.prevNetRx, c.prevNetTx, c.prevNetAt = rx, tx, now
	if dt <= 0 || rx < prevRx || tx < prevTx {
		return 0, 0
	}
	return float64(rx-prevRx) / dt, float64(tx-prevTx) / dt
}
