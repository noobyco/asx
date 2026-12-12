package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// The picker and list share column sizes so navigating never moves a column.
// Stack metadata below the name when the table won't fit in a split pane.
type profileTable struct {
	theme
	a                                     *app
	name, destination, region, colorWidth int
	stacked                               bool
}

func (a *app) table(t theme) profileTable {
	tab := profileTable{theme: t, a: a, name: 10, destination: 11, region: 10}
	state := 5
	for name, p := range a.profiles {
		tab.name = max(tab.name, len(name))
		tab.region = max(tab.region, len(p.regionText()))
		if c := a.cfg.Profiles[name].Color; c != "" {
			tab.colorWidth = max(tab.colorWidth, len(c), 5)
		}
		state = max(state, len(a.state(p, theme{})))
	}
	tab.name += 3
	tab.destination += 3
	tab.region += 3
	if tab.colorWidth > 0 {
		tab.colorWidth += 3
	}
	tab.stacked = 4+tab.name+tab.destination+tab.region+tab.colorWidth+state+1 > t.width
	return tab
}

func (tab profileTable) labels() string {
	if tab.stacked {
		return ""
	}
	line := "    " + pad("PROFILE", tab.name) + pad("DESTINATION", tab.destination) + pad("REGION", tab.region)
	if tab.colorWidth > 0 {
		line += pad("COLOR", tab.colorWidth)
	}
	return tab.text(line+"STATE", muted)
}

func (tab profileTable) row(name string, focus bool) string {
	t := tab.theme
	t.focus = focus
	row := tab.content(t, name)
	if !focus || !t.color {
		return row
	}
	lines := strings.Split(row, "\n")
	for i, line := range lines {
		space := max(0, t.width-ansi.StringWidth(line)-1)
		lines[i] += t.text(strings.Repeat(" ", space), "") + t.text("▌", pink)
	}
	return strings.Join(lines, "\n")
}

func (tab profileTable) content(t theme, name string) string {
	p := tab.a.profiles[name]
	destination := strings.TrimPrefix(p.destination(), "Local ")
	color := tab.a.cfg.Profiles[name].Color
	swatch := color
	if swatch == "" {
		swatch = muted
	}
	prefix := "  "
	if t.focus {
		prefix = "› "
	}
	prefix = t.bold(prefix, pink) + t.text("● ", swatch)
	state := tab.a.state(p, t)
	if tab.stacked {
		width := max(1, t.width-5)
		line := t.bold(name, "")
		if state != "" {
			line += t.text("  ", "") + state
		}
		detail := t.text(destination, sky) + t.text(" · ", muted) + t.text(p.regionText(), lilac)
		if color != "" {
			detail += t.text(" · "+color, silver)
		}
		body := ansi.Wrap(line+"\n"+detail, width, "")
		return prefix + strings.ReplaceAll(body, "\n", "\n"+t.text("    ", ""))
	}
	line := prefix + t.bold(pad(name, tab.name), "") +
		t.text(pad(destination, tab.destination), sky) + t.text(pad(p.regionText(), tab.region), lilac)
	if tab.colorWidth > 0 {
		if color == "" {
			color = "–"
		}
		line += t.text(pad(color, tab.colorWidth), silver)
	}
	return line + state
}

func (a *app) profileList(t theme) error {
	tab := a.table(t)
	lines := []string{t.heading("Profiles"), ""}
	if len(a.profiles) == 0 {
		lines = append(lines, ansi.Wrap("No profiles. Run "+t.bold("asx init", pink)+" or "+t.bold("asx add <name>", pink)+".", t.width, ""))
	} else {
		if labels := tab.labels(); labels != "" {
			lines = append(lines, labels)
		}
		for i, name := range a.names() {
			if tab.stacked && i > 0 {
				lines = append(lines, "")
			}
			lines = append(lines, tab.row(name, false))
		}
	}
	_, err := fmt.Fprint(os.Stdout, "\n"+indent(strings.Join(lines, "\n"))+"\n\n")
	return err
}
