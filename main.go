package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	minRefreshInterval = 15 * time.Second
	autoRefreshEvery   = time.Minute
)

type viewState int

const (
	stateInput viewState = iota
	stateBoard
)

// --- messages ---

type boardMsg struct {
	board *departureBoard
	err   error
}

type tickMsg time.Time

// --- styles ---

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15")).Background(lipgloss.Color("27")).Padding(0, 1)
	headerStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	dimStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	errStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	okStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("46"))
	lateStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	msgStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Italic(true)
)

type model struct {
	cfg *Config

	state   viewState
	inputs  []textinput.Model
	focused int

	board     *departureBoard
	loading   bool
	lastFetch time.Time
	fetchErr  error
	status    string

	width int
}

func initialModel(cfg *Config) model {
	src := textinput.New()
	src.Placeholder = "UPM"
	src.CharLimit = 3
	src.Width = 6
	src.Prompt = "From: "
	src.SetValue(cfg.Source)

	dst := textinput.New()
	dst.Placeholder = "LHS"
	dst.CharLimit = 3
	dst.Width = 6
	dst.Prompt = "To:   "
	dst.SetValue(cfg.Dest)

	m := model{
		cfg:    cfg,
		inputs: []textinput.Model{src, dst},
	}

	// If we already have a journey, go straight to the board.
	if cfg.Source != "" && cfg.Dest != "" {
		m.state = stateBoard
		m.loading = true
	} else {
		m.state = stateInput
		m.inputs[0].Focus()
	}
	return m
}

func (m model) Init() tea.Cmd {
	if m.state == stateBoard {
		return tea.Batch(m.fetchCmd(), tickCmd())
	}
	return textinput.Blink
}

func tickCmd() tea.Cmd {
	return tea.Tick(autoRefreshEvery, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m model) fetchCmd() tea.Cmd {
	apiKey := m.cfg.APIKey
	source := m.cfg.Source
	dest := m.cfg.Dest
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		board, err := fetchBoard(ctx, apiKey, source, dest)
		return boardMsg{board: board, err: err}
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			if m.state == stateBoard {
				return m, tea.Quit
			}
		}
		if m.state == stateInput {
			return m.updateInput(msg)
		}
		return m.updateBoard(msg)

	case boardMsg:
		m.loading = false
		if msg.err != nil {
			m.fetchErr = msg.err
			m.status = ""
		} else {
			m.board = msg.board
			m.fetchErr = nil
			m.status = "updated " + time.Now().Format("15:04:05")
		}
		return m, nil

	case tickMsg:
		// Auto-refresh on each tick, then reschedule.
		if m.state == stateBoard && !m.loading {
			m.loading = true
			m.lastFetch = time.Now()
			return m, tea.Batch(m.fetchCmd(), tickCmd())
		}
		return m, tickCmd()
	}

	return m, nil
}

func (m model) updateInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		return m, tea.Quit
	case "tab", "down":
		m.focused = (m.focused + 1) % len(m.inputs)
		return m, m.refocus()
	case "shift+tab", "up":
		m.focused = (m.focused - 1 + len(m.inputs)) % len(m.inputs)
		return m, m.refocus()
	case "enter":
		src := strings.ToUpper(strings.TrimSpace(m.inputs[0].Value()))
		dst := strings.ToUpper(strings.TrimSpace(m.inputs[1].Value()))
		if len(src) != 3 || len(dst) != 3 {
			m.status = "enter 3-letter CRS codes for both stations"
			return m, nil
		}
		m.cfg.Source, m.cfg.Dest = src, dst
		if err := m.cfg.Save(); err != nil {
			m.status = "warning: could not save config: " + err.Error()
		}
		m.state = stateBoard
		m.loading = true
		m.lastFetch = time.Now()
		m.board = nil
		m.fetchErr = nil
		return m, tea.Batch(m.fetchCmd(), tickCmd())
	}

	// Force uppercase as the user types.
	var cmd tea.Cmd
	m.inputs[m.focused], cmd = m.inputs[m.focused].Update(msg)
	m.inputs[m.focused].SetValue(strings.ToUpper(m.inputs[m.focused].Value()))
	return m, cmd
}

func (m model) refocus() tea.Cmd {
	var cmd tea.Cmd
	for i := range m.inputs {
		if i == m.focused {
			cmd = m.inputs[i].Focus()
		} else {
			m.inputs[i].Blur()
		}
	}
	return cmd
}

func (m model) updateBoard(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "r":
		if m.loading {
			return m, nil
		}
		if wait := minRefreshInterval - time.Since(m.lastFetch); wait > 0 {
			m.status = fmt.Sprintf("please wait %ds before refreshing", int(wait.Seconds())+1)
			return m, nil
		}
		m.loading = true
		m.lastFetch = time.Now()
		return m, m.fetchCmd()
	case "e":
		// Edit the journey.
		m.state = stateInput
		m.focused = 0
		m.inputs[0].SetValue(m.cfg.Source)
		m.inputs[1].SetValue(m.cfg.Dest)
		return m, m.refocus()
	}
	return m, nil
}

func (m model) View() string {
	if m.state == stateInput {
		return m.inputView()
	}
	return m.boardView()
}

func (m model) inputView() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("UK Rail — Journey") + "\n\n")
	b.WriteString("Enter station CRS codes (e.g. UPM, LHS):\n\n")
	for i := range m.inputs {
		b.WriteString("  " + m.inputs[i].View() + "\n")
	}
	b.WriteString("\n")
	if m.status != "" {
		b.WriteString(msgStyle.Render(m.status) + "\n\n")
	}
	b.WriteString(dimStyle.Render("tab: switch field · enter: search · esc: quit"))
	return b.String()
}

func (m model) boardView() string {
	var b strings.Builder

	title := fmt.Sprintf("UK Rail — %s → %s", m.cfg.Source, m.cfg.Dest)
	b.WriteString(titleStyle.Render(title) + "\n")
	if m.board != nil && m.board.LocationName != "" {
		dest := m.board.FilterLocationName
		if dest == "" {
			dest = m.cfg.Dest
		}
		b.WriteString(dimStyle.Render(fmt.Sprintf("%s to %s", m.board.LocationName, dest)) + "\n")
	}
	b.WriteString("\n")

	switch {
	case m.loading && m.board == nil:
		b.WriteString("Loading departures…\n")
	case m.fetchErr != nil:
		b.WriteString(errStyle.Render("Error: "+m.fetchErr.Error()) + "\n")
		if m.board == nil {
			b.WriteString(dimStyle.Render("\nCheck your API key (NATRAIL_API) and station codes.\n"))
		}
	}

	if m.board != nil {
		b.WriteString(m.renderServices())
		b.WriteString(m.renderMessages())
	}

	b.WriteString("\n")
	b.WriteString(m.renderStatusLine())
	return b.String()
}

func (m model) renderServices() string {
	if len(m.board.TrainServices) == 0 {
		return dimStyle.Render("No direct services found for this journey.\n")
	}

	var b strings.Builder
	header := fmt.Sprintf("%-6s %-10s %-4s %-24s %-8s %s",
		"Dep", "Expected", "Plat", "Destination", "Arrives", "Operator")
	b.WriteString(headerStyle.Render(header) + "\n")

	for _, s := range m.board.TrainServices {
		etd := s.ETD
		etdStyled := etd
		switch {
		case s.Cancelled || strings.EqualFold(etd, "Cancelled"):
			etdStyled = errStyle.Render("Cancelled")
		case strings.EqualFold(etd, "On time"):
			etdStyled = okStyle.Render("On time")
		case etd != "":
			etdStyled = lateStyle.Render(etd)
		}

		plat := s.Platform
		if plat == "" {
			plat = "-"
		}

		sched, est := s.arrivalAt(m.cfg.Dest)
		arr := sched
		if est != "" && !strings.EqualFold(est, "On time") {
			arr = est
		}
		if arr == "" {
			arr = "-"
		}

		dest := truncate(destName(s), 24)
		op := truncate(s.Operator, 20)

		// Build with padding on unstyled text, then substitute styled etd.
		line := fmt.Sprintf("%-6s %-10s %-4s %-24s %-8s %s",
			s.STD, etd, plat, dest, arr, op)
		if etd != "" {
			line = strings.Replace(line, fmt.Sprintf("%-10s", etd), etdStyled+strings.Repeat(" ", max(0, 10-len(etd))), 1)
		}
		b.WriteString(line + "\n")
	}
	return b.String()
}

func (m model) renderMessages() string {
	if m.board == nil || len(m.board.NrccMessages) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n")
	for _, msg := range m.board.NrccMessages {
		text := stripTags(msg.Value)
		if text != "" {
			b.WriteString(msgStyle.Render("⚠ "+text) + "\n")
		}
	}
	return b.String()
}

func (m model) renderStatusLine() string {
	parts := []string{"r: refresh", "e: edit journey", "q: quit"}
	left := dimStyle.Render(strings.Join(parts, " · "))
	right := ""
	if m.loading {
		right = dimStyle.Render("refreshing…")
	} else if m.status != "" {
		right = dimStyle.Render(m.status)
	}
	if right == "" {
		return left
	}
	return left + "   " + right
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	if n <= 1 {
		return string(r[:n])
	}
	return string(r[:n-1]) + "…"
}

func stripTags(s string) string {
	for {
		start := strings.IndexByte(s, '<')
		if start < 0 {
			break
		}
		end := strings.IndexByte(s[start:], '>')
		if end < 0 {
			break
		}
		s = s[:start] + s[start+end+1:]
	}
	return strings.TrimSpace(s)
}

func main() {
	cfg, err := LoadConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error loading config:", err)
		os.Exit(1)
	}

	// Optional CLI args: ukrailtui SRC DST
	args := os.Args[1:]
	if len(args) >= 2 {
		cfg.Source = strings.ToUpper(strings.TrimSpace(args[0]))
		cfg.Dest = strings.ToUpper(strings.TrimSpace(args[1]))
		_ = cfg.Save()
	}

	if cfg.APIKey == "" {
		fmt.Fprintln(os.Stderr, "No API key found. Set NATRAIL_API or add \"api_key\" to", configPath())
		os.Exit(1)
	}

	p := tea.NewProgram(initialModel(cfg), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
