package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"text/tabwriter"

	"golang.org/x/term"
)

func tty(f *os.File) bool { return term.IsTerminal(int(f.Fd())) }

func interactive() bool { return tty(os.Stdin) && tty(os.Stderr) }

func (a *app) ask(question, def string) (string, error) {
	t := terminal(os.Stderr)
	if t.color {
		fmt.Fprint(os.Stderr, "  "+t.bold("?", pink)+" ")
	}
	fmt.Fprint(os.Stderr, t.bold(question, ""))
	if def != "" {
		fmt.Fprint(os.Stderr, t.text(" ["+def+"]", sky))
	}
	fmt.Fprint(os.Stderr, t.bold(" > ", pink))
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

func (a *app) state(p profile, t theme) string {
	var labels []string
	if p.name == active() {
		labels = append(labels, t.bold("Active", mint))
	}
	if p.name == a.cfg.Default {
		labels = append(labels, t.text("Default", sky))
	}
	if a.cfg.Profiles[p.name].Protected {
		labels = append(labels, t.bold("Protected", amber))
	}
	return strings.Join(labels, t.text(" ", ""))
}

func (a *app) list() error {
	if t := terminal(os.Stdout); t.color {
		return a.profileList(t)
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 3, ' ', 0)
	fmt.Fprintln(w, "PROFILE\tDESTINATION\tREGION\tCOLOR\tSTATE")
	for _, name := range a.names() {
		p := a.profiles[name]
		c := a.cfg.Profiles[name].Color
		if c == "" {
			c = "-"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", name, p.destination(), p.regionText(), c, a.state(p, theme{}))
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
	t := terminal(os.Stdout)
	p, exists := a.profiles[active()]
	def := a.cfg.Default
	if def == "" {
		def = "(none)"
	} else if _, ok := a.profiles[def]; !ok {
		def += " (missing)"
	}
	if t.color {
		fmt.Println("\n  " + t.heading("This terminal") + "\n")
	}
	fmt.Println(t.field("Profile", t.bold(a.activeLabel(), pink)))
	fmt.Println(t.field("Startup default", t.text(def, sky)))
	if exists {
		fmt.Println(t.field("Destination", t.text(p.address(), sky)))
		fmt.Println(t.field("Region", t.text(p.regionText(), lilac)))
		fmt.Println(t.field("State", a.state(p, t)))
	} else {
		fmt.Println(t.notice("Profile missing. Native AWS credential resolution may still apply.", amber))
	}
	if t.color {
		fmt.Println()
	}
	if a.verified(p) {
		fmt.Println(t.notice("Verified at selection (session may expire)", mint))
	} else {
		fmt.Println(t.notice("Unverified", amber))
	}
	if names := a.conflicts(p); len(names) > 0 {
		fmt.Println(t.notice("Overrides (effective destination or identity may differ): "+strings.Join(names, ", "), amber))
	} else {
		fmt.Println(t.field("Overrides", "none detected"))
	}
	for _, k := range []string{"AWS_PROFILE", "AWS_CONFIG_FILE", "AWS_SHARED_CREDENTIALS_FILE"} {
		if os.Getenv(k) != "" {
			fmt.Println(t.field("Environment", t.text(k, silver)))
		}
	}
	if name := a.suggestion(); name != "" {
		fmt.Println(t.notice("Project suggestion: asx use "+name, pink))
	}
	if t.color {
		fmt.Println()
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
			text = terminal(os.Stderr).text(text, pref.Color)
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
