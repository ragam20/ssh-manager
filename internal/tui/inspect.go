package tui

import (
	"context"
	"errors"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"sshm/internal/sshcmd"
)

type inspectState struct {
	alias  string
	cancel context.CancelFunc
	result *inspectMsg
	offset int
}

type inspectMsg struct {
	request *inspectState
	config  sshcmd.EffectiveConfig
	err     error
}

func (m Model) inspectHost(alias string) (Model, tea.Cmd) {
	ctx, cancel := context.WithCancel(context.Background())
	request := &inspectState{alias: alias, cancel: cancel}
	m.mode, m.inspect = mInspect, request
	return m, func() tea.Msg {
		defer cancel()
		cfg, err := sshcmd.Inspect(ctx, alias)
		return inspectMsg{request, cfg, err}
	}
}

func (m Model) inspectKey(key string) Model {
	if key == "esc" || key == "q" {
		m.inspect.cancel()
		m.mode, m.inspect = mNormal, nil
		return m
	}
	m.inspect.offset = scroll(key, m.inspect.offset, len(m.inspectLines()), m.pageSize())
	return m
}

func (m Model) inspectLines() []string {
	result := m.inspect.result
	width := max(1, m.w-4)
	if result == nil {
		return []string{"Reading effective SSH configuration…"}
	}
	if result.err != nil {
		return strings.Split(sRed.Render(ansi.Hardwrap(ansi.Strip(result.err.Error()), width, false)), "\n")
	}
	cfg := result.config
	jump := cfg.ProxyJump
	if jump == "" {
		jump = "-"
	}
	lines := []string{kv("HostName", ansi.Strip(cfg.HostName)), kv("User", ansi.Strip(cfg.User)),
		kv("Port", ansi.Strip(cfg.Port)), kv("ProxyJump", ansi.Strip(jump)), "", sTitle.Render("IdentityFile")}
	for _, file := range cfg.IdentityFiles {
		path := "  " + file.Path
		switch {
		case errors.Is(file.CheckError, os.ErrNotExist):
			path = "  (not found) " + file.Path
		case file.CheckError != nil:
			path = "  (unable to check) " + file.Path
		}
		lines = append(lines, ansi.Strip(path))
	}
	return strings.Split(ansi.Hardwrap(strings.Join(lines, "\n"), width, false), "\n")
}

func (m Model) inspectView() string {
	lines := m.inspectLines()
	width := min(64, m.w-4)
	for _, line := range lines {
		width = max(width, ansi.StringWidth(line))
	}
	return m.scrollDialog("Inspect "+ansi.Strip(m.inspect.alias), lines, m.inspect.offset, width)
}
