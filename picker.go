package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

type picker struct {
	table         profileTable
	names         []string
	selected      string
	cursor, frame int
	startup, done bool
}

type pulseMsg struct{}

func (m picker) Init() tea.Cmd {
	if m.startup || !m.table.color || m.frame >= lastFrame {
		return nil
	}
	return tea.Tick(85*time.Millisecond, func(time.Time) tea.Msg { return pulseMsg{} })
}

func (m picker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.done {
		return m, nil
	}
	switch k := msg.(type) {
	case tea.WindowSizeMsg:
		t := m.table.theme
		t.resize(k.Width, k.Height)
		m.table = m.table.a.table(t)
	case pulseMsg:
		m.frame++
		return m, m.Init()
	case tea.KeyPressMsg:
		switch k.String() {
		case "esc", "ctrl+c", "q":
			m.done = true
			return m, tea.Quit
		case "up", "k":
			m.cursor = max(0, m.cursor-1)
		case "down", "j":
			m.cursor = min(len(m.names)-1, m.cursor+1)
		case "enter":
			m.selected = m.names[m.cursor]
			m.done = true
			return m, tea.Quit
		}
	}
	return m, nil
}

// Fit complete rows around the cursor, even when long names or states wrap.
func (m picker) viewport(height int) string {
	row := m.table.row(m.names[m.cursor], true)
	lines := strings.Split(row, "\n")
	if len(lines) >= height {
		return strings.Join(lines[:height], "\n")
	}
	space := height - len(lines)
	rows := []string{row}
	above, below := m.cursor-1, m.cursor+1
	for space > 0 && (above >= 0 || below < len(m.names)) {
		before := above >= 0 && (below == len(m.names) || m.cursor-above <= below-m.cursor)
		index := below
		if before {
			index = above
		}
		line := m.table.row(m.names[index], false)
		size := 1 + strings.Count(line, "\n")
		if size > space {
			if before {
				above = -1
			} else {
				below = len(m.names)
			}
			continue
		}
		if before {
			rows = append([]string{line}, rows...)
			above--
		} else {
			rows = append(rows, line)
			below++
		}
		space -= size
	}
	if len(rows) == len(m.names) && space >= len(rows)-1 {
		return strings.Join(rows, "\n\n")
	}
	return strings.Join(rows, "\n")
}

func (m picker) View() tea.View {
	if m.done {
		return tea.NewView("")
	}
	t := m.table.theme
	var top, bottom []string
	label := "Choose a profile"
	if m.startup {
		if t.height >= 10 {
			top = append(top, "")
		}
		label = "Choose the startup profile"
	} else if t.color && t.height >= 10 {
		top = strings.Split("\n"+t.banner(m.frame)+"\n", "\n")
	}
	if t.height >= 3 {
		title := t.bold(label, "")
		count := fmt.Sprintf("%d / %d", m.cursor+1, len(m.names))
		if t.width >= len(label)+len(count)+2 {
			title = pad(title, t.width-len(count)) + t.text(count, muted)
		}
		top = append(top, title)
	}
	if t.height >= 10 {
		top = append(top, "")
		if labels := m.table.labels(); labels != "" {
			top = append(top, labels)
		}
		bottom = append(bottom, "")
	}
	if t.height >= 4 {
		keys := t.bold("↑ ↓", pink) + t.text("  Move    ", silver) + t.bold("Enter", pink) + t.text("  Select    ", silver) + t.bold("Esc", pink) + t.text("  Cancel", silver)
		if t.width < ansi.StringWidth(keys) {
			keys = t.bold("↑↓", pink) + t.text(" Move  ", silver) + t.bold("↵", pink) + t.text(" Pick  ", silver) + t.bold("Esc", pink) + t.text(" Back", silver)
		}
		bottom = append(bottom, keys)
	}
	height := max(1, t.height-len(top)-len(bottom)-1)
	rows := strings.Split(m.viewport(height), "\n")
	lines := append(append(top, rows...), bottom...)
	for i := range lines {
		lines[i] = ansi.Truncate(lines[i], t.width, "…")
	}
	return tea.NewView(indent(strings.Join(lines, "\n")))
}

func (a *app) pick(initial string, startup bool) (string, error) {
	if len(a.profiles) == 0 {
		if t := terminal(os.Stderr); t.color && interactive() {
			fmt.Fprintln(os.Stderr, "\n"+indent(t.banner(lastFrame))+"\n")
		}
		return "", errors.New("no profiles, run asx init")
	}
	if !interactive() {
		return "", errors.New("picker needs a terminal, use asx use <profile>")
	}
	m := picker{table: a.table(terminal(os.Stderr)), names: a.names(), startup: startup}
	for i, n := range m.names {
		if n == initial {
			m.cursor = i
		}
	}
	result, err := tea.NewProgram(m, tea.WithOutput(os.Stderr), tea.WithInput(os.Stdin)).Run()
	if err != nil {
		return "", err
	}
	name := result.(picker).selected
	if name == "" {
		return "", errors.New("selection cancelled")
	}
	return name, nil
}
