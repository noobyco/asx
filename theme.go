package main

import (
	"fmt"
	"os"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"golang.org/x/term"
)

// Match the site accent and panels. Keep ordinary text on the terminal's
// own background, and give important states a label as well as a color.
const (
	pink   = "#ff4fa3"
	panel  = "#1c1c1c"
	muted  = "#9a9a9a"
	silver = "#c4c4c4"
	mint   = "#69e4b0"
	sky    = "#88caff"
	amber  = "#ffc46b"
	lilac  = "#c9adff"
)

type theme struct {
	width, height int
	color, focus  bool
}

func terminal(out *os.File) theme {
	w, h, _ := term.GetSize(int(out.Fd()))
	_, plain := os.LookupEnv("NO_COLOR")
	t := theme{color: !plain && os.Getenv("TERM") != "dumb" && tty(out)}
	t.resize(w, h)
	return t
}

func (t *theme) resize(w, h int) {
	if w <= 0 {
		w = 80
	}
	if h <= 0 {
		h = 24
	}
	t.width, t.height = min(84, max(1, w-4)), h
}

func (t theme) style(s, color string, bold bool) string {
	if !t.color || s == "" || (!t.focus && !bold && color == "") {
		return s
	}
	st := lipgloss.NewStyle().Bold(bold)
	if t.focus {
		st = st.Background(lipgloss.Color(panel))
		if color == "" {
			color = "#ffffff"
		}
	}
	if n, ok := colors[color]; ok {
		color = n
	}
	if color != "" {
		st = st.Foreground(lipgloss.Color(color))
	}
	return st.Render(s)
}

func (t theme) text(s, color string) string { return t.style(s, color, false) }
func (t theme) bold(s, color string) string { return t.style(s, color, true) }

func (t theme) heading(title string) string {
	return t.bold("ASX", pink) + t.text("  /  ", muted) + t.bold(title, "")
}

func pad(s string, width int) string {
	return s + strings.Repeat(" ", max(0, width-ansi.StringWidth(s)))
}

func indent(s string) string { return "  " + strings.ReplaceAll(s, "\n", "\n  ") }

// A short pulse travels from the X through the three rings, then settles.
// Only the picker advances the frames. Other commands render the final mark.
const lastFrame = 16

func (t theme) banner(frame int) string {
	glow := func(base string, delay int) string {
		shades := [...]string{"#ff7dbb", "#ffc3e0", "#ff93c7", "#ff68af", pink}
		if i := frame - delay; i >= 0 && i < len(shades) {
			return shades[i]
		}
		return base
	}
	if t.width < 46 || t.height < 16 {
		wordmark := t.bold("ASX", glow(pink, 0))
		if t.width < 27 {
			return wordmark
		}
		return wordmark + t.text("  ·  AWS Switch Exchange", muted)
	}
	letters := [...]string{"▄████▄  ▄█████", "██  ██  ▀█▄▄▄ ", "██████    ▀▀██", "██  ██  █████▀"}
	x := [...]string{"██   ██", " ▀███▀ ", " ▄███▄ ", "██   ██"}
	outer := [...]string{"▐█▘  ", "▟█  ", "▜█  ", "▐█▖  "}
	middle := [...]string{"▟▛   ", "▗█▌  ", "▝█▌  ", "▜▙   "}
	inner := [...]string{"▟█▀▀▀▀█▙ ", "▟█      █▙", "▜█      █▛", "▜█▄▄▄▄█▛ "}
	var lines [4]string
	for i := range lines {
		line := t.bold(letters[i], "") + "  " + t.text(x[i], glow(pink, 0))
		if t.width >= 75 {
			switch i {
			case 1:
				line += "   " + t.bold("AWS Switch Exchange", "") + t.text("  "+ansi.Truncate(version, 7, "…"), muted)
			case 2:
				line += t.text("   One shell. One ", silver) + t.bold("AWS", pink) + t.text(" profile.", silver)
			}
		}
		lines[i] = pad(line, t.width-19) + t.text(outer[i], glow(pink, 3)) +
			t.text(middle[i], glow("#d9438b", 6)) + t.text(inner[i], glow("#b33772", 9))
	}
	return strings.Join(lines[:], "\n")
}

func (t theme) field(label, value string) string {
	if !t.color {
		return label + ": " + value
	}
	if t.width < 36 {
		return t.notice(t.text(label+"  ", muted)+value, "")
	}
	lines := ansi.Wrap(value, t.width-17, "")
	return indent(t.text(pad(label, 17), muted) + strings.ReplaceAll(lines, "\n", "\n"+strings.Repeat(" ", 17)))
}

func (t theme) notice(s, color string) string {
	if !t.color {
		return s
	}
	return indent(t.text(ansi.Wrap(s, t.width, ""), color))
}

func (t theme) route(p profile) string {
	line := t.bold(p.name, pink) + t.text(" → ", muted) + t.text(p.address(), sky) +
		t.text(" · ", muted) + t.text(p.regionText(), lilac)
	return t.notice(line, "")
}

func reportError(err error) {
	t := terminal(os.Stderr)
	fmt.Fprintln(os.Stderr, t.bold("asx:", pink), err)
}
