package runtime

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// Runtime abstracts container lifecycle. Handlers never run shell commands
// and never touch the Docker socket directly.
type Runtime interface {
	Name() string
	Deploy(ctx context.Context, spec Spec) (string, error)
	Start(ctx context.Context, runtimeID string) error
	Stop(ctx context.Context, runtimeID string) error
	Restart(ctx context.Context, runtimeID string) error
	Delete(ctx context.Context, runtimeID string) error
	Logs(ctx context.Context, runtimeID string) ([]string, error)
	Usage(ctx context.Context, runtimeID string) (cpuPct float64, memMB float64, err error)
}

type Spec struct {
	Name        string
	Image       string // e.g. nginx
	Tag         string
	CPULimit    float64 // cores, 0.1 - 4
	MemoryLimit int     // MB, 128 - 8192
	Port        string
	Env         map[string]string
}

var imageRe = regexp.MustCompile(`^[a-z0-9][a-z0-9._\-/]{0,200}(:[a-zA-Z0-9._\-]+)?$`)

func ValidateSpec(s Spec) error {
	if strings.TrimSpace(s.Name) == "" {
		return fmt.Errorf("container name is required")
	}
	if !imageRe.MatchString(s.Image) {
		return fmt.Errorf("invalid image name")
	}
	// Block privileged / host-path style images and tags that look like commands
	if strings.Contains(s.Image, "..") || strings.Contains(s.Image, " ") {
		return fmt.Errorf("invalid image name")
	}
	if s.CPULimit < 0.1 || s.CPULimit > 4 {
		return fmt.Errorf("cpu_limit must be between 0.1 and 4")
	}
	if s.MemoryLimit < 128 || s.MemoryLimit > 8192 {
		return fmt.Errorf("memory_limit must be between 128 and 8192 MB")
	}
	return nil
}

// ---------- Simulated runtime (used when no Docker socket is present) ----------
// Explicitly labelled SIMULATED in the API response. State lives in the DB.
type Simulated struct{}

func (Simulated) Name() string { return "simulated" }
func (Simulated) Deploy(ctx context.Context, spec Spec) (string, error) {
	if err := ValidateSpec(spec); err != nil {
		return "", err
	}
	return "sim-" + spec.Name + "-" + fmt.Sprintf("%d", time.Now().UnixNano()%100000), nil
}
func (Simulated) Start(ctx context.Context, id string) error   { return nil }
func (Simulated) Stop(ctx context.Context, id string) error    { return nil }
func (Simulated) Restart(ctx context.Context, id string) error { return nil }
func (Simulated) Delete(ctx context.Context, id string) error  { return nil }
func (Simulated) Logs(ctx context.Context, id string) ([]string, error) {
	return []string{
		time.Now().Format(time.RFC3339) + " [simulated] container " + id + " starting",
		"[simulated] listening on assigned port",
		"[simulated] health check passed",
	}, nil
}
func (Simulated) Usage(ctx context.Context, id string) (float64, float64, error) {
	r := rand.New(rand.NewSource(int64(len(id)) + time.Now().Unix()/30))
	return 5 + r.Float64()*25, 80 + r.Float64()*200, nil
}

// ---------- Docker runtime (Docker Engine API over HTTP, no shell) ----------
type Docker struct {
	client *http.Client
	host   string // unix socket path or tcp host
}

func NewDocker(dockerHost string) (*Docker, error) {
	// dockerHost: unix:///var/run/docker.sock or tcp://host:2375
	transport := &http.Transport{}
	if strings.HasPrefix(dockerHost, "unix://") {
		sock := strings.TrimPrefix(dockerHost, "unix://")
		transport.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
			return net.Dial("unix", sock)
		}
		return &Docker{client: &http.Client{Transport: transport, Timeout: 30 * time.Second}, host: "http://localhost"}, nil
	}
	if strings.HasPrefix(dockerHost, "tcp://") {
		return &Docker{client: &http.Client{Timeout: 30 * time.Second}, host: "http://" + strings.TrimPrefix(dockerHost, "tcp://")}, nil
	}
	return nil, fmt.Errorf("unsupported DOCKER_HOST %q", dockerHost)
}
func (d *Docker) Name() string { return "docker" }

func (d *Docker) do(ctx context.Context, method, path string, body interface{}) (int, []byte, error) {
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, d.host+path, r)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := d.client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw, nil
}

func (d *Docker) Deploy(ctx context.Context, spec Spec) (string, error) {
	if err := ValidateSpec(spec); err != nil {
		return "", err
	}
	image := spec.Image
	if spec.Tag != "" {
		image += ":" + spec.Tag
	}
	// Pull (best effort; if image is cached this is fast)
	_, _, _ = d.do(ctx, http.MethodPost, "/images/create?fromImage="+image, nil)
	env := []string{}
	for k, v := range spec.Env {
		env = append(env, k+"="+v)
	}
	// No privileged, no host mounts, PID limit, CPU/mem limits.
	payload := map[string]interface{}{
		"Image": image,
		"Env":   env,
		"HostConfig": map[string]interface{}{
			"Privileged": false,
			"Binds":      []string{},
			"NanoCpus":   int64(spec.CPULimit * 1e9),
			"Memory":     int64(spec.MemoryLimit) * 1024 * 1024,
			"PidsLimit":  100,
		},
	}
	code, raw, err := d.do(ctx, http.MethodPost, "/containers/create?name="+spec.Name, payload)
	if err != nil {
		return "", err
	}
	if code < 200 || code >= 300 {
		return "", fmt.Errorf("docker create failed %d: %s", code, string(raw))
	}
	var out struct {
		ID string `json:"Id"`
	}
	_ = json.Unmarshal(raw, &out)
	if _, _, err := d.do(ctx, http.MethodPost, "/containers/"+out.ID+"/start", nil); err != nil {
		return "", err
	}
	return out.ID, nil
}
func (d *Docker) Start(ctx context.Context, id string) error {
	code, raw, err := d.do(ctx, http.MethodPost, "/containers/"+id+"/start", nil)
	if err != nil {
		return err
	}
	if code >= 300 && code != 304 {
		return fmt.Errorf("docker start failed %d: %s", code, string(raw))
	}
	return nil
}
func (d *Docker) Stop(ctx context.Context, id string) error {
	code, raw, err := d.do(ctx, http.MethodPost, "/containers/"+id+"/stop?t=5", nil)
	if err != nil {
		return err
	}
	if code >= 300 && code != 304 {
		return fmt.Errorf("docker stop failed %d: %s", code, string(raw))
	}
	return nil
}
func (d *Docker) Restart(ctx context.Context, id string) error {
	code, raw, err := d.do(ctx, http.MethodPost, "/containers/"+id+"/restart?t=5", nil)
	if err != nil {
		return err
	}
	if code >= 300 {
		return fmt.Errorf("docker restart failed %d: %s", code, string(raw))
	}
	return nil
}
func (d *Docker) Delete(ctx context.Context, id string) error {
	code, raw, err := d.do(ctx, http.MethodDelete, "/containers/"+id+"?force=true", nil)
	if err != nil {
		return err
	}
	if code >= 300 && code != 404 {
		return fmt.Errorf("docker delete failed %d: %s", code, string(raw))
	}
	return nil
}
func (d *Docker) Logs(ctx context.Context, id string) ([]string, error) {
	code, raw, err := d.do(ctx, http.MethodGet, "/containers/"+id+"/logs?stdout=true&stderr=true&tail=100", nil)
	if err != nil {
		return nil, err
	}
	if code >= 300 {
		return nil, fmt.Errorf("docker logs failed %d: %s", code, string(raw))
	}
	// Docker log stream has an 8-byte header per frame; strip crudely.
	text := string(raw)
	lines := strings.Split(text, "\n")
	var out []string
	for _, l := range lines {
		l = strings.Trim(l, "\x00\r ")
		if l != "" {
			out = append(out, l)
		}
	}
	return out, nil
}
func (d *Docker) Usage(ctx context.Context, id string) (float64, float64, error) {
	code, raw, err := d.do(ctx, http.MethodGet, "/containers/"+id+"/stats?stream=false", nil)
	if err != nil {
		return 0, 0, err
	}
	if code >= 300 {
		return 0, 0, fmt.Errorf("docker stats failed %d", code)
	}
	var s struct {
		CPUStats struct {
			CPUUsage struct {
				TotalUsage uint64 `json:"total_usage"`
			} `json:"cpu_usage"`
			SystemCPUUsage uint64 `json:"system_cpu_usage"`
		} `json:"cpu_stats"`
		MemoryStats struct {
			Usage uint64 `json:"usage"`
		} `json:"memory_stats"`
	}
	_ = json.Unmarshal(raw, &s)
	cpu := 0.0
	if s.CPUStats.SystemCPUUsage > 0 {
		cpu = float64(s.CPUStats.CPUUsage.TotalUsage) / float64(s.CPUStats.SystemCPUUsage) * 100
	}
	return cpu, float64(s.MemoryStats.Usage) / 1024 / 1024, nil
}

// New picks Docker when DOCKER_HOST is set and reachable, otherwise Simulated.
func New(dockerHost string) Runtime {
	if dockerHost != "" {
		if d, err := NewDocker(dockerHost); err == nil {
			// Probe: if the daemon does not answer, fall back to simulated.
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if _, _, err := d.do(ctx, http.MethodGet, "/_ping", nil); err == nil {
				return d
			}
		}
	}
	// Also try the default socket
	if d, err := NewDocker("unix:///var/run/docker.sock"); err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if _, _, err := d.do(ctx, http.MethodGet, "/_ping", nil); err == nil {
			return d
		}
	}
	return Simulated{}
}

// Templates are approved images with sensible limits.
type Template struct {
	Name        string  `json:"name"`
	Image       string  `json:"image"`
	Tag         string  `json:"tag"`
	Description string  `json:"description"`
	CPULimit    float64 `json:"cpu_limit"`
	MemoryLimit int     `json:"memory_limit_mb"`
	Port        string  `json:"port"`
}

func Templates() []Template {
	return []Template{
		{"nginx", "nginx", "alpine", "Static web server (nginx)", 0.25, 128, "80"},
		{"node", "node", "20-alpine", "Node.js application", 0.5, 256, "3000"},
		{"python", "python", "3.12-alpine", "Python application", 0.5, 256, "8000"},
		{"postgres", "postgres", "16-alpine", "PostgreSQL (isolated dev template)", 0.5, 512, "5432"},
		{"redis", "redis", "7-alpine", "Redis (isolated dev template)", 0.25, 256, "6379"},
		{"static", "nginx", "alpine", "Static site server", 0.25, 128, "80"},
	}
}
func FindTemplate(name string) (Template, bool) {
	for _, t := range Templates() {
		if t.Name == name {
			return t, true
		}
	}
	return Template{}, false
}
