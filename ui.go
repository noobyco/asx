package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"text/tabwriter"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"golang.org/x/term"
)

func tty(f *os.File) bool { return term.IsTerminal(int(f.Fd())) }

func interactive() bool { return tty(os.Stdin) && tty(os.Stderr) }

func paint(text, color string, out *os.File) string {
	if _, off := os.LookupEnv("NO_COLOR"); off || !tty(out) || color == "" || os.Getenv("TERM") == "dumb" {
		return text
	}
	if n, ok := colors[color]; ok {
		color = n
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(text)
}

func (a *app) ask(question, def string) (string, error) {
	fmt.Fprint(os.Stderr, question)
	if def != "" {
		fmt.Fprintf(os.Stderr, " [%s]", def)
	}
	fmt.Fprint(os.Stderr, " > ")
	s, err := a.input.ReadString('\n')
	if err != nil {
		return "", errors.New("input cancelled")
	}
	if s = strings.TrimSpace(s); s == "" {
		s = def
	}
	return s, nil
}

func (a *app) yes(question string) bool {
	s, e := a.ask(question+" (y/N)", "")
	return e == nil && (strings.EqualFold(s, "y") || strings.EqualFold(s, "yes"))
}

func (a *app) state(p profile) string {
	var labels []string
	if p.name == active() {
		labels = append(labels, "Active")
	}
	if p.name == a.cfg.Default {
		labels = append(labels, "Default")
	}
	if a.cfg.Profiles[p.name].Protected {
		labels = append(labels, "Protected")
	}
	return strings.Join(labels, " ")
}

func (a *app) list() error {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 3, ' ', 0)
	fmt.Fprintln(w, "PROFILE\tDESTINATION\tREGION\tCOLOR\tSTATE")
	for _, name := range a.names() {
		p := a.profiles[name]
		c := a.cfg.Profiles[name].Color
		if c == "" {
			c = "-"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", name, p.destination(), p.regionText(), c, a.state(p))
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if len(a.profiles) == 0 {
		fmt.Println("No profiles. Run asx init or asx add <name>.")
	}
	return nil
}

func (a *app) activeLabel() string {
	if os.Getenv("AWS_DEFAULT_PROFILE") != "" && a.profiles[active()].name == "" {
		return "(unknown AWS_DEFAULT_PROFILE)"
	}
	return active()
}

func (a *app) status() {
	p, exists := a.profiles[active()]
	def := a.cfg.Default
	if def == "" {
		def = "(none)"
	} else if _, ok := a.profiles[def]; !ok {
		def += " (missing)"
	}
	fmt.Printf("Profile: %s\nStartup default: %s\n", a.activeLabel(), def)
	if exists {
		fmt.Printf("Destination: %s\nRegion: %s\nState: %s\n", p.address(), p.regionText(), a.state(p))
	} else {
		fmt.Println("Profile missing. Native AWS credential resolution may still apply.")
	}
	if a.verified(p) {
		fmt.Println("Verified at selection (session may expire)")
	} else {
		fmt.Println("Unverified")
	}
	if names := a.conflicts(p); len(names) > 0 {
		fmt.Println("Overrides (effective destination or identity may differ):", strings.Join(names, ", "))
	} else {
		fmt.Println("Overrides: none detected")
	}
	for _, k := range []string{"AWS_PROFILE", "AWS_CONFIG_FILE", "AWS_SHARED_CREDENTIALS_FILE"} {
		if os.Getenv(k) != "" {
			fmt.Println("Environment:", k)
		}
	}
	if name := a.suggestion(); name != "" {
		fmt.Println("Project suggestion: asx use", name)
	}
}

func (a *app) suggestion() string {
	if len(a.cfg.Projects) == 0 {
		return ""
	}
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	path, err := filepath.EvalSymlinks(cwd)
	if err != nil {
		return ""
	}
	for {
		if name := a.cfg.Projects[path]; name != "" {
			if name != active() {
				return name
			}
			return ""
		}
		parent := filepath.Dir(path)
		if parent == path {
			return ""
		}
		path = parent
	}
}

func (a *app) prompt(shell []string) {
	if a.cfg.Prompt {
		p := a.profiles[active()]
		pref := a.cfg.Profiles[active()]
		label := "AWS"
		if p.name == "" {
			label = "UNKNOWN"
		} else if p.endpoint != "" {
			label = "LOCAL"
			if p.destination() == "Custom" {
				label = "CUSTOM"
			}
		}
		if pref.Label != "" {
			label = pref.Label
		}
		if pref.Protected {
			label = "PROD"
		}
		text := "[" + label + " " + a.activeLabel()
		if !a.verified(p) {
			text += " unverified"
		}
		text += "]"
		if len(shell) > 0 {
			text = paint(text, pref.Color, os.Stderr)
			ansi := regexp.MustCompile("\x1b\\[[0-9;]*m")
			switch shell[0] {
			case "bash":
				text = ansi.ReplaceAllString(text, `\[$0\]`)
			case "zsh":
				text = ansi.ReplaceAllString(text, "%{$0%}")
			}
		}
		fmt.Print(text, " ")
	}
	if name := a.suggestion(); name != "" {
		fmt.Printf("[try asx use %s] ", name)
	}
}

type picker struct {
	a              *app
	names          []string
	cursor, height int
	selected       string
}

func (m picker) Init() tea.Cmd { return nil }

func (m picker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch k := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = max(1, k.Height-5)
	case tea.KeyPressMsg:
		switch k.String() {
		case "esc", "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			m.cursor = max(0, m.cursor-1)
		case "down", "j":
			m.cursor = min(len(m.names)-1, m.cursor+1)
		case "enter":
			m.selected = m.names[m.cursor]
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m picker) View() tea.View {
	var b strings.Builder
	fmt.Fprintln(&b, "Choose a profile")
	start := max(0, m.cursor-m.height+1)
	for i := start; i < min(len(m.names), start+m.height); i++ {
		n := m.names[i]
		p := m.a.profiles[n]
		prefix := "  "
		if i == m.cursor {
			prefix = "› "
		}
		c := m.a.cfg.Profiles[n].Color
		row := fmt.Sprintf("%s%-16s %-17s %-16s %-9s %s", prefix, n, p.destination(), p.regionText(), c, m.a.state(p))
		fmt.Fprintln(&b, paint(row, c, os.Stderr))
	}
	fmt.Fprint(&b, "↑ ↓  Move    Enter  Select    Esc  Cancel")
	return tea.NewView(b.String())
}

func (a *app) pick(initial string) (string, error) {
	if len(a.profiles) == 0 {
		return "", errors.New("no profiles, run asx init")
	}
	if !interactive() {
		return "", errors.New("picker needs a terminal, use asx use <profile>")
	}
	m := picker{a: a, names: a.names(), height: 12}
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
