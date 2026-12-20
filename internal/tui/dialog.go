package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func (m Model) pageSize() int {
	return max(1, m.h-5)
}

func scroll(key string, offset, total, page int) int {
	last := max(0, total-page)
	offset = min(offset, last)
	switch key {
	case "up", "k":
		offset--
	case "down", "j":
		offset++
	case "pgup":
		offset -= page
	case "pgdown":
		offset += page
	}
	return min(max(0, offset), last)
}

func (m Model) dialog(title string, lines []string, footer string, width int) string {
	content := "\n" + strings.Join(lines, "\n") + "\n\n" + footer
	box := panel(title, content, width+4, len(lines)+5)
	return lipgloss.Place(m.w, m.h, lipgloss.Center, lipgloss.Center, box)
}

func (m Model) scrollDialog(title string, lines []string, offset, width int) string {
	page := m.pageSize()
	offset = min(offset, max(0, len(lines)-page))
	foot := shortcut("Esc", "Back")
	if len(lines) > page {
		foot += "   " + shortcut("↑↓ PgUp PgDn", "Scroll")
	}
	return m.dialog(title, lines[offset:min(offset+page, len(lines))], foot, width)
}

func (m Model) confirmView() string {
	width := min(m.w-4, 64)
	lines := strings.Split(ansi.Wrap(m.confirm.text, width, ""), "\n")
	foot := sRed.Bold(true).Render("y Delete") + "   " + shortcut("n / Esc", "Cancel")
	return m.dialog("Confirm deletion", lines[:min(len(lines), m.pageSize())], foot, width)
}

func tail(s string, w int) string {
	n := ansi.StringWidth(s)
	if n <= w {
		return s
	}
	visible := ansi.TruncateLeft(s, n-w+1, "…")
	// The cut may land halfway through a double-width character.
	if ansi.StringWidth(visible) > w {
		return ansi.TruncateLeft(s, n-w+2, "…")
	}
	return visible
}

func (m Model) formView() string {
	f := m.form
	width := min(68, m.w-4)
	label := min(18, width/2)
	fields := width - label
	rows := m.pageSize()
	note := sDim.Render(f.fields[f.idx].hint)
	if f.err != "" {
		note = sRed.Render("✗ " + f.err)
	}
	// Keep fields in place as hints change.
	if rows > 1 {
		rows--
	}
	start := max(0, f.idx-rows+1)
	var lines []string
	for i := start; i < min(start+rows, len(f.fields)); i++ {
		fl := f.fields[i]
		key := padTo(ansi.Truncate(fl.label, label-1, "…"), label)
		if i != f.idx {
			lines = append(lines, sDim.Render(key)+string(fl.val))
			continue
		}
		cur, after := " ", ""
		if fl.pos < len(fl.val) {
			cur, after = string(fl.val[fl.pos]), string(fl.val[fl.pos+1:])
		}
		before := tail(string(fl.val[:fl.pos]), fields-ansi.StringWidth(cur))
		value := before + sActive.Render(cur)
		lines = append(lines, sTitle.Render(key)+value+ansi.Truncate(after, fields-ansi.StringWidth(value), "…"))
	}
	if m.pageSize() > 1 {
		lines = append(lines, note)
	}
	foot := shortcut("Esc", "Cancel") + "   " + shortcut("Ctrl+S", "Save") + "   " + shortcut("Tab", "Move") + "   " + shortcut("Enter", "Next/save")
	return m.dialog(f.title, lines, foot, width)
}

func (m Model) helpLines() []string {
	rows := [][2]string{
		{"Navigation", ""},
		{"Tab / Shift+Tab", "Next / previous screen"},
		{"1 2 3 4", "Hosts / Keys / Tunnels / Known"},
		{"↑ ↓ / j k", "Move selection or click and scroll"},
		{"g G / PgUp PgDn", "First, last / page up, page down"},
		{"/  Esc", "Search (#tag for hosts) / clear filter"},
		{"r", "Refresh status and known hosts"},
		{"?  q  Ctrl+C", "Help / quit / force quit"},
		{"Hosts", ""},
		{"Enter", "Connect and load required keys"},
		{"i", "Inspect effective SSH configuration"},
		{"Space", "Load / unload host keys"},
		{"a e D", "Add / edit / delete host"},
		{"f t s", "Favorite / edit tags / change sort order"},
		{"p c", "Deploy / copy public key"},
		{"Keys", ""},
		{"Space c", "Load or unload / copy public key"},
		{"n t", "New key / change agent timeout"},
		{"Tunnels", ""},
		{"Space", "Start / stop tunnel"},
		{"a e D", "Add / edit / delete tunnel"},
		{"Known", ""},
		{"D", "Delete known_hosts entry"},
	}
	var lines []string
	for _, r := range rows {
		if r[1] == "" {
			if len(lines) > 0 {
				lines = append(lines, "")
			}
			lines = append(lines, sTitle.Render(r[0]))
			continue
		}
		entry := sBold.Render(padTo(r[0], 18)) + r[1]
		lines = append(lines, strings.Split(ansi.Wrap(entry, max(1, min(64, m.w-4)), ""), "\n")...)
	}
	return lines
}

func (m Model) helpView() string {
	return m.scrollDialog("Keyboard shortcuts", m.helpLines(), m.helpOffset, min(64, m.w-4))
}
