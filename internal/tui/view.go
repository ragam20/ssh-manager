package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"sshm/internal/keys"
	"sshm/internal/sshconfig"
)

var (
	accent  = lipgloss.Color("75")
	sBold   = lipgloss.NewStyle().Bold(true)
	sTitle  = sBold.Foreground(accent)
	sDim    = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	sLine   = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	sGreen  = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	sRed    = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	sWarn   = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	sActive = sBold.Foreground(lipgloss.Color("0")).Background(accent)
)

const titleText = " sshm  "

func (m Model) tabLabel(s screen) string {
	if m.w < 48 && (s != m.sc || m.w < 27) {
		return fmt.Sprintf(" %d ", s+1)
	}
	return fmt.Sprintf(" %d %s ", s+1, screenNames[s])
}

func (m Model) tabAt(x int) (screen, bool) {
	pos := lipgloss.Width(titleText)
	for s := screen(0); s < nScreens; s++ {
		w := lipgloss.Width(m.tabLabel(s))
		if x >= pos && x < pos+w {
			return s, true
		}
		pos += w
	}
	return 0, false
}

func (m Model) header() string {
	tabs := sTitle.Render(titleText)
	for s := screen(0); s < nScreens; s++ {
		style := sDim
		if s == m.sc {
			style = sActive
		}
		tabs += style.Render(m.tabLabel(s))
	}
	agent := sRed.Render("○ Agent stopped")
	if m.agent.Running {
		agent = sGreen.Render("● Agent running")
	}
	room := m.w - lipgloss.Width(tabs) - 2
	if lipgloss.Width(agent) > room {
		return ansi.Truncate(tabs, m.w, "…")
	}
	if m.agent.Running {
		count := fmt.Sprintf("  ·  %d %s", m.agent.Count, plural(m.agent.Count, "key"))
		for _, extra := range []string{count, "  ·  Timeout " + lifetimeLabel(m.st.KeyLifetime)} {
			if lipgloss.Width(agent+extra) > room {
				break
			}
			agent += sDim.Render(extra)
		}
	}
	return padTo(tabs, m.w-lipgloss.Width(agent)-1) + agent
}

// The list and its input handlers share the same terminal coordinates.
type layout struct {
	left, right, inset, rows, preview int
}

func (m Model) layout() layout {
	l := layout{left: m.w}
	if m.w >= 80 {
		l.left = m.w * 2 / 5
		l.right = m.w - l.left - 1
	} else if m.h >= 16 {
		l.preview = 5
	}
	if m.h >= 22 {
		l.inset = 1
	}
	// Header, two footer lines and two borders.
	l.rows = max(1, m.h-5-l.inset-l.preview)
	return l
}

func panel(title, content string, width, height int) string {
	label := " " + ansi.Truncate(title, width-6, "…") + " "
	top := sLine.Render("╭─") + sTitle.Render(label) + sLine.Render(strings.Repeat("─", width-3-lipgloss.Width(label))+"╮")
	lines := []string{top}
	rows := strings.Split(content, "\n")
	edge := sLine.Render("│")
	for i := 0; i < height-2; i++ {
		line := ""
		if i < len(rows) {
			line = ansi.Truncate(rows[i], width-4, "…")
		}
		lines = append(lines, edge+" "+padTo(line, width-4)+" "+edge)
	}
	return strings.Join(append(lines, sLine.Render("╰"+strings.Repeat("─", width-2)+"╯")), "\n")
}

func (m Model) tooSmall() bool { return m.w < 20 || m.h < 6 }

func (m Model) View() string {
	if m.w <= 0 || m.h <= 0 {
		return ""
	}
	if m.tooSmall() {
		return ansi.Truncate("Resize terminal", m.w, "…")
	}
	switch m.mode {
	case mInspect:
		return m.inspectView()
	case mHelp:
		return m.helpView()
	case mForm:
		return m.formView()
	case mConfirm:
		return m.confirmView()
	}

	l := m.layout()
	pad := strings.Repeat("\n", l.inset)
	title := fmt.Sprintf("%s · %d", screenNames[m.sc], len(m.vis[m.sc]))
	body := panel(title, pad+m.listView(l.left-4), l.left, m.h-3-l.preview)
	detail := [...]string{"Host details", "Key details", "Tunnel details", "Known host details"}[m.sc]
	if l.right > 0 {
		right := panel(detail, pad+m.detailView(l.right-4), l.right, m.h-3)
		body = lipgloss.JoinHorizontal(lipgloss.Top, body, " ", right)
	} else if l.preview > 0 {
		body += "\n" + panel(detail, m.preview(), m.w, l.preview)
	}
	return strings.Join([]string{m.header(), body, ansi.Truncate(m.status(), m.w, "…"), m.helpBar()}, "\n")
}

func (m Model) status() string {
	n := len(m.vis[m.sc])
	if m.mode == mSearch {
		count := fmt.Sprintf("  %d %s", n, plural(n, "match"))
		return sTitle.Render(" / ") + tail(m.query, m.w-4-len(count)) + "█" + sDim.Render(count)
	}
	if m.notice != "" {
		return " " + strings.ReplaceAll(m.notice, "\n", " ")
	}
	if m.query != "" {
		return sTitle.Render(" Filter  ") + m.query + sDim.Render("   Esc Clear")
	}
	pos := min(n, m.lists[m.sc].cursor+1)
	info := fmt.Sprintf(" %d/%d", pos, n)
	if m.sc == scHosts {
		order := "last used"
		if m.sortAlpha {
			order = "name"
		}
		info += "  ·  Sorted by " + order
	}
	return sDim.Render(info)
}

func shortcut(key, label string) string {
	return sTitle.Render(key) + " " + label
}

func (m Model) helpBar() string {
	if m.mode == mSearch {
		return ansi.Truncate(" "+shortcut("Enter", "Apply")+"   "+shortcut("Esc", "Clear"), m.w, "")
	}
	actions := [][]string{
		{shortcut("Enter", "Connect"), shortcut("i", "Inspect"), shortcut("Space", "Load/unload"), shortcut("a", "Add"), shortcut("e", "Edit"), shortcut("f", "Favorite"), shortcut("t", "Tags")},
		{shortcut("Space", "Load/unload"), shortcut("n", "New key"), shortcut("c", "Copy"), shortcut("t", "Timeout")},
		{shortcut("Space", "Start/stop"), shortcut("a", "Add"), shortcut("e", "Edit"), shortcut("D", "Delete")},
		{shortcut("D", "Delete"), shortcut("r", "Reload")},
	}
	end := shortcut("?", "Help") + "   " + shortcut("q", "Quit")
	search := shortcut("/", "Search") + "   "
	if lipgloss.Width(search+end)+1 <= m.w {
		end = search + end
	}
	bar := " "
	for _, item := range actions[m.sc] {
		if lipgloss.Width(bar+item+"   "+end) > m.w {
			break
		}
		bar += item + "   "
	}
	return bar + end
}

func padTo(s string, w int) string {
	if n := ansi.StringWidth(s); n < w {
		return s + strings.Repeat(" ", w-n)
	}
	return s
}

func (m Model) listView(w int) string {
	vis := m.vis[m.sc]
	if len(vis) == 0 {
		if m.query != "" {
			return sDim.Render("No matches · Esc to clear")
		}
		return sDim.Render([...]string{"No hosts · a Add", "No keys · n Create", "No tunnels · a Add", "No known hosts"}[m.sc])
	}
	l := m.lists[m.sc]
	var lines []string
	end := min(len(vis), l.offset+m.layout().rows)
	for pos := l.offset; pos < end; pos++ {
		lines = append(lines, m.rowText(vis[pos], w, pos == l.cursor))
	}
	return strings.Join(lines, "\n")
}

func (m Model) rowText(i, w int, selected bool) string {
	prefix, name, extra := "  ", "", ""
	if selected {
		prefix = sTitle.Render("▸ ")
	}
	switch m.sc {
	case scHosts:
		h := m.hosts[i]
		meta := m.st.Meta(h.Alias)
		fav := " "
		if meta.Favorite {
			fav = sWarn.Render("★")
		}
		prefix += m.hostDot(h) + " " + fav + " "
		name, extra = h.Alias, h.HostName
		if extra == name {
			extra = ""
		}
		if len(meta.Tags) > 0 {
			extra += "  #" + strings.Join(meta.Tags, " #")
		}
	case scKeys:
		p := m.keyPaths[i]
		e := m.infos[p].info
		prefix += m.keyDot(p) + " "
		name, extra = baseName(p), e.Type
		if keys.Weak(e) != "" || keys.PermProblem(p) != "" {
			prefix += sWarn.Render("⚠ ")
		}
	case scTunnels:
		t := m.st.Tunnels[i]
		name, extra = t.Name, t.Host
		if m.tunUp[t.ID] {
			prefix += sGreen.Render("● ")
		} else {
			prefix += sDim.Render("○ ")
		}
	case scKnown:
		e := m.known[i]
		name, extra = e.Label(), e.Type
		if len(m.knownW[e.Line]) > 0 {
			prefix += sWarn.Render("⚠ ")
		}
	}
	if selected {
		name = sTitle.Render(name)
	}
	line := prefix + name
	if extra != "" && w >= 36 {
		line = padTo(line, w*2/5) + "  " + sDim.Render(strings.TrimSpace(extra))
	}
	return line
}

func (m Model) hostDot(h sshconfig.Host) string {
	if len(h.IdentityFiles) == 0 {
		return sDim.Render("·")
	}
	for _, k := range h.IdentityFiles {
		if m.keyState(k) != ksLoaded {
			return sDim.Render("○")
		}
	}
	return sGreen.Render("●")
}

func (m Model) keyDot(p string) string {
	switch m.keyState(p) {
	case ksLoaded:
		return sGreen.Render("●")
	case ksNotLoaded:
		return sDim.Render("○")
	case ksNotFound:
		return sRed.Render("✗")
	}
	return sWarn.Render("?")
}

func baseName(p string) string {
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[i+1:]
	}
	return p
}

func kv(k, v string) string {
	return sDim.Render(padTo(k, 14)) + v
}

func (m Model) statusText(s keyStatus) string {
	switch s {
	case ksLoaded:
		return sGreen.Render("● Loaded")
	case ksNotLoaded:
		return sDim.Render("○ Not loaded")
	case ksNotFound:
		return sRed.Render("✗ Not found")
	}
	return sWarn.Render("? Unknown")
}

func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	if word == "match" {
		return "matches"
	}
	return word + "s"
}

func relTime(t time.Time) string {
	if t.IsZero() {
		return "Never"
	}
	d := time.Since(t)
	unit, label := time.Minute, "minute"
	switch {
	case d < time.Minute:
		return "Just now"
	case d >= 48*time.Hour:
		unit, label = 24*time.Hour, "day"
	case d >= time.Hour:
		unit, label = time.Hour, "hour"
	}
	n := int(d / unit)
	return fmt.Sprintf("%d %s ago", n, plural(n, label))
}

func hostPort(h sshconfig.Host) string {
	if h.Port == "" {
		return "22"
	}
	return h.Port
}

func endpoint(h sshconfig.Host) string {
	addr := h.Target()
	if strings.Contains(addr, ":") && !strings.HasPrefix(addr, "[") {
		addr = "[" + addr + "]"
	}
	if h.User != "" {
		addr = h.User + "@" + addr
	}
	return addr + ":" + hostPort(h)
}

func (m Model) preview() string {
	i, ok := m.selIndex(m.sc)
	if !ok {
		return ""
	}
	switch m.sc {
	case scHosts:
		h := m.hosts[i]
		return sBold.Render(h.Alias) + "\n" + endpoint(h) + "\n" + sDim.Render("Last used  "+relTime(m.st.Meta(h.Alias).LastUsed))
	case scKeys:
		p := m.keyPaths[i]
		e := m.infos[p].info
		return sBold.Render(baseName(p)) + "  " + m.statusText(m.keyState(p)) + "\n" + tilde(p) + "\n" + e.FP
	case scTunnels:
		t := m.st.Tunnels[i]
		return sBold.Render(t.Name) + "  " + m.tunnelStatus(t.ID) + "\n" + t.Host + "\n" + t.Describe()
	default:
		e := m.known[i]
		return sBold.Render(e.Label()) + "  " + e.Type + "\n" + e.FP + "\n" + sWarn.Render(strings.Join(m.knownW[e.Line], ", "))
	}
}

func (m Model) detailView(w int) string {
	i, ok := m.selIndex(m.sc)
	if !ok {
		return ""
	}
	switch m.sc {
	case scKeys:
		return m.keyDetail(m.keyPaths[i], w)
	case scTunnels:
		t := m.st.Tunnels[i]
		lines := []string{sBold.Render(t.Name) + "   " + m.tunnelStatus(t.ID), "",
			sTitle.Render("Forwarding"), kv("Host", t.Host), kv("Route", t.Describe())}
		if t.Bind != "" {
			lines = append(lines, kv("Bind", t.Bind))
		}
		return strings.Join(lines, "\n")
	case scKnown:
		e := m.known[i]
		lines := []string{sBold.Render(e.Label()), "", sTitle.Render("Host key"),
			kv("Line", fmt.Sprint(e.Line)), kv("Type", fmt.Sprintf("%s %d bit", e.Type, e.Bits)), fingerprint(e.FP, w)}
		if e.Marker != "" {
			lines = append(lines, kv("Marker", e.Marker))
		}
		return withWarnings(lines, w, m.knownW[e.Line]...)
	}
	return m.hostDetail(m.hosts[i])
}

func (m Model) hostDetail(h sshconfig.Host) string {
	meta := m.st.Meta(h.Alias)
	title := sBold.Render(h.Alias)
	if meta.Favorite {
		title += sWarn.Render(" ★")
	}
	lines := []string{title, endpoint(h), "", sTitle.Render("Connection"), kv("Hostname", h.Target())}
	if h.User != "" {
		lines = append(lines, kv("User", h.User))
	}
	lines = append(lines, kv("Port", hostPort(h)))
	if h.ProxyJump != "" {
		lines = append(lines, kv("ProxyJump", h.ProxyJump))
	}
	lines = append(lines, "", sTitle.Render("Identity keys"))
	if len(h.IdentityFiles) == 0 {
		lines = append(lines, sDim.Render("No IdentityFile configured"))
	}
	for _, k := range h.IdentityFiles {
		lines = append(lines, padTo(m.statusText(m.keyState(k)), 14)+tilde(k))
		if why := weakKey(m.infos[k].info); why != "" {
			lines = append(lines, sWarn.Render("⚠ "+why))
		}
	}
	lines = append(lines, "", sTitle.Render("Metadata"))
	if len(meta.Tags) > 0 {
		lines = append(lines, kv("Tags", "#"+strings.Join(meta.Tags, "  #")))
	}
	lines = append(lines, kv("Last used", relTime(meta.LastUsed)))
	if h.Source != m.p.Config {
		lines = append(lines, kv("Source", tilde(h.Source)))
	}
	return strings.Join(lines, "\n")
}

func fingerprint(fp string, w int) string {
	if fp == "" {
		return kv("Fingerprint", "Unavailable")
	}
	if len(fp)+14 > w {
		return sDim.Render("Fingerprint") + "\n" + ansi.Hardwrap(fp, w, false)
	}
	return kv("Fingerprint", fp)
}

func weakKey(e keys.Info) string {
	why := keys.Weak(e)
	if why != "" && strings.EqualFold(e.Type, "RSA") {
		return fmt.Sprintf("RSA %d bit (at least 3072 recommended)", e.Bits)
	}
	return why
}

func withWarnings(lines []string, w int, warnings ...string) string {
	heading := false
	for _, why := range warnings {
		if why == "" {
			continue
		}
		if !heading {
			lines = append(lines, "", sWarn.Bold(true).Render("Warnings"))
			heading = true
		}
		lines = append(lines, sWarn.Render(ansi.Wrap("⚠ "+why, w, "")))
	}
	return strings.Join(lines, "\n")
}

func (m Model) keyDetail(p string, w int) string {
	e := m.infos[p].info
	lines := []string{sBold.Render(baseName(p)) + "   " + m.statusText(m.keyState(p)), "",
		sTitle.Render("Identity"), kv("Path", tilde(p))}
	if e.Type != "" {
		lines = append(lines, kv("Type", fmt.Sprintf("%s %d bit", e.Type, e.Bits)))
	}
	lines = append(lines, fingerprint(e.FP, w), kv("Public key", map[bool]string{true: "Available", false: "Missing"}[e.HasPub]))
	if e.Comment != "" {
		lines = append(lines, kv("Comment", e.Comment))
	}
	if hosts := m.hostsUsing(p); len(hosts) > 0 {
		lines = append(lines, "", sTitle.Render("Used by"), strings.Join(hosts, ", "))
	}
	return withWarnings(lines, w, weakKey(e), keys.PermProblem(p))
}

func (m Model) tunnelStatus(id string) string {
	if m.tunUp[id] {
		return sGreen.Render("● Running")
	}
	return sDim.Render("○ Stopped")
}

func success(text string) string { return sGreen.Render("✓ ") + text }
func warning(text string) string { return sWarn.Render("⚠ ") + text }
func failure(text string) string { return sRed.Render("✗ ") + text }
