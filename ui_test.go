package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func testPicker(t *testing.T) picker {
	t.Helper()
	t.Setenv("AWS_DEFAULT_PROFILE", "")
	t.Setenv("AWS_PROFILE", "prod")
	a := &app{profiles: map[string]profile{
		"dev":  {name: "dev", endpoint: localstack, region: "us-east-1"},
		"prod": {name: "prod", region: "ap-south-1"},
		"work": {name: "work", region: "eu-west-1"},
	}}
	a.cfg.Default = "dev"
	a.cfg.Profiles = map[string]preference{"prod": {Color: "#ff9500", Protected: true}}
	return picker{table: a.table(theme{width: 76, height: 24, color: true}), names: a.names(), cursor: 1}
}

func TestPickerMotion(t *testing.T) {
	m := testPicker(t)
	first := m.View().Content
	if m.Init() == nil || !strings.Contains(first, "38;2;255;79;163") || !strings.Contains(first, "38;2;255;149;0") {
		t.Fatal("missing animation, site accent or profile color")
	}
	model, _ := m.Update(pulseMsg{})
	next := model.(picker)
	frame := next.View().Content
	if frame == first || ansi.Strip(frame) != ansi.Strip(first) {
		t.Fatal("animation must change only color")
	}
	model, _ = next.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if model.(picker).selected != "work" || model.View().Content != "" {
		t.Fatal("selection did not finish during animation")
	}
	m.frame = lastFrame - 1
	_, cmd := m.Update(pulseMsg{})
	if cmd != nil {
		t.Fatal("animation did not stop")
	}
	m.frame = 0
	m.table.color = false
	if m.Init() != nil || strings.Contains(m.View().Content, "\x1b") {
		t.Fatal("plain picker should be static and unstyled")
	}
}

func TestPickerResize(t *testing.T) {
	m := testPicker(t)
	for _, size := range []tea.WindowSizeMsg{
		{Width: 100, Height: 30}, {Width: 80, Height: 24}, {Width: 60, Height: 16},
		{Width: 38, Height: 14}, {Width: 32, Height: 10}, {Width: 28, Height: 7}, {Width: 80, Height: 12},
	} {
		model, _ := m.Update(size)
		m = model.(picker)
		view := ansi.Strip(m.View().Content)
		lines := strings.Split(view, "\n")
		if len(lines) > size.Height {
			t.Errorf("%v too tall:\n%s", size, view)
		}
		for _, line := range lines {
			if ansi.StringWidth(line) > size.Width {
				t.Errorf("%v overflow: %q", size, line)
			}
		}
		for _, want := range []string{"› ● prod", "Protected", "ap-south-1"} {
			if !strings.Contains(view, want) {
				t.Errorf("%v lost %q:\n%s", size, want, view)
			}
		}
	}
}

func TestPickerLongProfile(t *testing.T) {
	m := testPicker(t)
	name := "production-operations-europe-customer-account"
	a := m.table.a
	a.profiles[name] = profile{name: name, region: "us-east-1"}
	m.names = a.names()
	m.cursor = 2
	model, _ := m.Update(tea.WindowSizeMsg{Width: 38, Height: 14})
	view := ansi.Strip(model.View().Content)
	body := strings.ReplaceAll(view, "▌", "")
	if !strings.Contains(strings.Join(strings.Fields(body), ""), name) {
		t.Fatalf("profile truncated:\n%s", view)
	}
}
