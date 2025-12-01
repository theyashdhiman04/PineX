package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"

	"github.com/theyashdhiman04/PineX/pkg/config"
	"github.com/theyashdhiman04/PineX/pkg/server"
)

var version = "dev"

func main() {
	root := &cobra.Command{
		Use:   "pinexctl",
		Short: "PineX CLI",
		Long:  "CLI for operating PineX: health checks, config utilities, and completions.",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("pinexctl %s\n\n", version)
			return cmd.Help()
		},
	}

	var addr string
	health := &cobra.Command{
		Use:   "health",
		Short: "Check gateway health",
		RunE: func(cmd *cobra.Command, args []string) error {
			if addr == "" {
				addr = "http://localhost:8080"
			}
			resp, err := http.Get(addr + "/healthz")
			if err != nil {
				return err
			}
			defer func() { _ = resp.Body.Close() }()
			b, _ := io.ReadAll(resp.Body)
			fmt.Printf("%s: %s\n", resp.Status, string(b))
			if resp.StatusCode != http.StatusOK {
				return fmt.Errorf("unhealthy: %s", resp.Status)
			}
			return nil
		},
	}
	health.Flags().StringVar(&addr, "addr", "http://localhost:8080", "gateway base address")
	root.AddCommand(health)

	root.AddCommand(&cobra.Command{Use: "version", Short: "Show CLI version", Run: func(cmd *cobra.Command, args []string) { fmt.Println(version) }})

	var cfgFile string
	cfgPrint := &cobra.Command{
		Use:   "config-print",
		Short: "Print effective config (file + env overrides)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if cfgFile == "" {
				cfgFile = "./configs/config.example.yaml"
			}
			cfg, err := config.Load(cfgFile)
			if err != nil {
				return err
			}
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(cfg)
		},
	}
	cfgPrint.Flags().StringVar(&cfgFile, "config", "", "path to config file")
	root.AddCommand(cfgPrint)

	comp := &cobra.Command{Use: "completions [bash|zsh|fish|powershell]", Short: "Generate shell completions", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			switch args[0] {
			case "bash":
				return root.GenBashCompletion(os.Stdout)
			case "zsh":
				return root.GenZshCompletion(os.Stdout)
			case "fish":
				return root.GenFishCompletion(os.Stdout, true)
			case "powershell":
				return root.GenPowerShellCompletionWithDesc(os.Stdout)
			default:
				return fmt.Errorf("unknown shell: %s", args[0])
			}
		},
	}
	root.AddCommand(comp)

	var serveCfg string
	var servePort int
	var otelEndpoint string
	var rateRPS int
	var burst int
	serve := &cobra.Command{
		Use:   "serve",
		Short: "Run the PineX server",
		RunE: func(cmd *cobra.Command, args []string) error {
			if serveCfg == "" {
				serveCfg = "./configs/config.example.yaml"
			}
			if servePort > 0 {
				if err := os.Setenv("PINEX_SERVER_PORT", fmt.Sprintf("%d", servePort)); err != nil {
					return err
				}
			}
			if otelEndpoint != "" {
				if err := os.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", otelEndpoint); err != nil {
					return err
				}
			}
			if rateRPS > 0 {
				if err := os.Setenv("PINEX_LIMITS_RATE_RPS", fmt.Sprintf("%d", rateRPS)); err != nil {
					return err
				}
			}
			if burst > 0 {
				if err := os.Setenv("PINEX_LIMITS_BURST", fmt.Sprintf("%d", burst)); err != nil {
					return err
				}
			}
			return server.Run(version, serveCfg)
		},
	}
	serve.Flags().StringVar(&serveCfg, "config", "", "path to config file")
	serve.Flags().IntVar(&servePort, "port", 0, "override server port")
	serve.Flags().StringVar(&otelEndpoint, "otel-endpoint", "", "OTLP collector endpoint (4317 gRPC or 4318 HTTP)")
	serve.Flags().IntVar(&rateRPS, "rate-rps", 0, "override rate limit RPS")
	serve.Flags().IntVar(&burst, "burst", 0, "override rate limit burst")
	root.AddCommand(serve)

	var tbAddr, tbAPIKey, tbModel, tbPrompt string
	var tbStream bool
	testBackend := &cobra.Command{
		Use:   "test-backend",
		Short: "Send a test prompt through the gateway to a backend",
		RunE: func(cmd *cobra.Command, args []string) error {
			if tbAddr == "" {
				tbAddr = "http://localhost:8080"
			}
			if tbAPIKey == "" {
				return fmt.Errorf("--api-key is required")
			}
			if tbModel == "" {
				return fmt.Errorf("--model is required")
			}
			if tbStream {
				url := fmt.Sprintf("%s/v1/stream?model=%s&prompt=%s", tbAddr, urlQuery(tbModel), urlQuery(tbPrompt))
				req, _ := http.NewRequest(http.MethodGet, url, nil)
				req.Header.Set("x-api-key", tbAPIKey)
				resp, err := http.DefaultClient.Do(req)
				if err != nil {
					return err
				}
				defer func() { _ = resp.Body.Close() }()
				if resp.StatusCode != 200 {
					b, _ := io.ReadAll(resp.Body)
					return fmt.Errorf("%s: %s", resp.Status, string(b))
				}
				buf := make([]byte, 1024)
				for {
					n, err := resp.Body.Read(buf)
					if n > 0 {
						if _, err := os.Stdout.Write(buf[:n]); err != nil {
							return err
						}
					}
					if err != nil {
						break
					}
				}
				return nil
			}
			payload := map[string]string{"model": tbModel, "prompt": tbPrompt}
			b, _ := json.Marshal(payload)
			req, _ := http.NewRequest(http.MethodPost, tbAddr+"/v1/completions", bytesReader(b))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("x-api-key", tbAPIKey)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				return err
			}
			defer func() { _ = resp.Body.Close() }()
			rb, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != 200 {
				return fmt.Errorf("%s: %s", resp.Status, string(rb))
			}
			fmt.Println(string(rb))
			return nil
		},
	}
	testBackend.Flags().StringVar(&tbAddr, "addr", "http://localhost:8080", "gateway base address")
	testBackend.Flags().StringVar(&tbAPIKey, "api-key", "", "gateway API key")
	testBackend.Flags().StringVar(&tbModel, "model", "", "model identifier (e.g., openai:gpt-4o-mini)")
	testBackend.Flags().StringVar(&tbPrompt, "prompt", "hello", "prompt text")
	testBackend.Flags().BoolVar(&tbStream, "stream", false, "use streaming endpoint")
	root.AddCommand(testBackend)

	routing := &cobra.Command{Use: "routing", Short: "Routing utilities"}
	rp := &cobra.Command{Use: "print", Short: "Print routing rules and canaries (from config)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if cfgFile == "" {
				cfgFile = "./configs/config.example.yaml"
			}
			cfg, err := config.Load(cfgFile)
			if err != nil {
				return err
			}
			out := struct {
				Rules    any
				Canaries any
			}{Rules: cfg.Router.Rules, Canaries: cfg.Router.Canaries}
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(out)
		},
	}
	rp.Flags().StringVar(&cfgFile, "config", "", "path to config file")
	routing.AddCommand(rp)
	root.AddCommand(routing)

	limits := &cobra.Command{Use: "limits", Short: "Rate limit utilities"}
	lg := &cobra.Command{Use: "get", Short: "Get rate limits (from config)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if cfgFile == "" {
				cfgFile = "./configs/config.example.yaml"
			}
			cfg, err := config.Load(cfgFile)
			if err != nil {
				return err
			}
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(cfg.Limits)
		},
	}
	lg.Flags().StringVar(&cfgFile, "config", "", "path to config file")
	limits.AddCommand(lg)
	root.AddCommand(limits)

	var tuiAddr string
	tuiCmd := &cobra.Command{Use: "tui", Short: "Open a live dashboard TUI", RunE: func(cmd *cobra.Command, args []string) error {
		if tuiAddr == "" {
			tuiAddr = "http://localhost:8080"
		}
		return runTUI(tuiAddr)
	}}
	tuiCmd.Flags().StringVar(&tuiAddr, "addr", "http://localhost:8080", "gateway base address")
	root.AddCommand(tuiCmd)

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func urlQuery(s string) string {
	r := make([]rune, 0, len(s))
	for _, c := range s {
		switch c {
		case ' ':
			r = append(r, '+')
		default:
			r = append(r, c)
		}
	}
	return string(r)
}

type rdr struct{ b []byte }

func bytesReader(b []byte) *rdr { return &rdr{b: b} }
func (r *rdr) Read(p []byte) (int, error) {
	n := copy(p, r.b)
	r.b = r.b[n:]
	if n == 0 {
		return 0, io.EOF
	}
	return n, nil
}

type dashModel struct {
	addr       string
	totals     map[string]float64
	lastTotals map[string]float64
	qps        map[string]float64
	lastTick   time.Time
	err        error
}

type tickMsg time.Time
type metricsMsg struct {
	totals map[string]float64
	err    error
}

func runTUI(addr string) error {
	m := dashModel{addr: addr, totals: map[string]float64{}, lastTotals: map[string]float64{}, qps: map[string]float64{}, lastTick: time.Now()}
	p := tea.NewProgram(m)
	_, err := p.Run()
	return err
}

func (m dashModel) Init() tea.Cmd {
	return tea.Batch(tick(), fetchMetricsCmd(m.addr))
}

func tick() tea.Cmd { return tea.Tick(time.Second*2, func(t time.Time) tea.Msg { return tickMsg(t) }) }

func fetchMetricsCmd(addr string) tea.Cmd {
	return func() tea.Msg {
		resp, err := http.Get(strings.TrimRight(addr, "/") + "/metrics")
		if err != nil {
			return metricsMsg{nil, err}
		}
		defer func() { _ = resp.Body.Close() }()
		b, _ := io.ReadAll(resp.Body)
		totals := parseGatewayTotals(string(b))
		return metricsMsg{totals: totals, err: nil}
	}
}

func (m dashModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	case tickMsg:
		return m, tea.Batch(tick(), fetchMetricsCmd(m.addr))
	case metricsMsg:
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		now := time.Now()
		elapsed := now.Sub(m.lastTick).Seconds()
		if elapsed <= 0 {
			elapsed = 1
		}
		m.qps = map[string]float64{}
		for k, v := range msg.totals {
			last := m.lastTotals[k]
			dv := v - last
			if dv < 0 {
				dv = 0
			}
			m.qps[k] = dv / elapsed
		}
		m.lastTotals = msg.totals
		m.totals = msg.totals
		m.lastTick = now
		return m, nil
	}
	return m, nil
}

var titleStyle = lipgloss.NewStyle().Bold(true)

func (m dashModel) View() string {
	if m.err != nil {
		return fmt.Sprintf("PineX TUI\naddr: %s\nerror: %v\n(q to quit)", m.addr, m.err)
	}
	b := &strings.Builder{}
	fmt.Fprintf(b, "%s\n", titleStyle.Render("PineX Dashboard"))
	fmt.Fprintf(b, "addr: %s\n\n", m.addr)
	fmt.Fprintf(b, "Backend           Total         QPS\n")
	fmt.Fprintf(b, "-------------------------------------\n")
	keys := []string{"echo", "openai", "openrouter", "anthropic", "vllm", "ollama"}
	seen := map[string]bool{}
	for _, k := range keys {
		if v, ok := m.totals[k]; ok {
			fmt.Fprintf(b, "%-16s %10.0f %10.2f\n", k, v, m.qps[k])
			seen[k] = true
		}
	}
	for k, v := range m.totals {
		if seen[k] {
			continue
		}
		fmt.Fprintf(b, "%-16s %10.0f %10.2f\n", k, v, m.qps[k])
	}
	fmt.Fprintf(b, "\n(q to quit)\n")
	return b.String()
}

func parseGatewayTotals(s string) map[string]float64 {
	out := map[string]float64{}
	for _, line := range strings.Split(s, "\n") {
		if !strings.HasPrefix(line, "gateway_requests_total") {
			continue
		}
		if idx := strings.Index(line, "backend=\""); idx != -1 {
			rest := line[idx+len("backend=\""):]
			end := strings.Index(rest, "\"")
			if end == -1 {
				continue
			}
			be := rest[:end]
			parts := strings.Fields(line)
			if len(parts) == 0 {
				continue
			}
			valStr := parts[len(parts)-1]
			out[be] += atof(valStr)
		}
	}
	return out
}

func atof(s string) float64 {
	var sign float64 = 1
	i := 0
	if len(s) > 0 && s[0] == '-' {
		sign = -1
		i++
	}
	var intp float64
	for ; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			break
		}
		intp = intp*10 + float64(c-'0')
	}
	if i < len(s) && s[i] == '.' {
		i++
		var frac, base float64 = 0, 1
		for ; i < len(s); i++ {
			c := s[i]
			if c < '0' || c > '9' {
				break
			}
			frac = frac*10 + float64(c-'0')
			base *= 10
		}
		intp += frac / base
	}
	return sign * intp
}
