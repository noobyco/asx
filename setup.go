package main

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

//go:embed shells/*
var scripts embed.FS
var shellType, shellName, shellFile string
var functionName = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z_0-9-]*$`)

const begin = "# >>> asx >>>"
const end = "# <<< asx <<<"

func detectShell() string {
	if os.Getenv("PSModulePath") != "" && os.Getenv("SHELL") == "" {
		return "pwsh"
	}
	if runtime.GOOS == "linux" {
		if path, err := os.Readlink(fmt.Sprintf("/proc/%d/exe", os.Getppid())); err == nil {
			switch n := filepath.Base(path); n {
			case "bash", "zsh", "fish", "pwsh":
				return n
			}
		}
	}
	if runtime.GOOS == "windows" {
		return "pwsh"
	}
	return filepath.Base(envOr("SHELL", "bash"))
}

func (a *app) rc() (string, error) {
	if shellFile != "" {
		return shellFile, nil
	}
	home := a.files.home
	cfg := envOr("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	switch shellType {
	case "bash":
		return filepath.Join(home, ".bashrc"), nil
	case "zsh":
		return filepath.Join(envOr("ZDOTDIR", home), ".zshrc"), nil
	case "fish":
		return filepath.Join(cfg, "fish", "config.fish"), nil
	case "pwsh":
		if runtime.GOOS == "windows" {
			return filepath.Join(home, "Documents", "PowerShell", "Microsoft.PowerShell_profile.ps1"), nil
		}
		return filepath.Join(cfg, "powershell", "Microsoft.PowerShell_profile.ps1"), nil
	}
	return "", errors.New("choose --shell bash, zsh, fish or pwsh")
}

func hook(shell, name string) (string, error) {
	if !functionName.MatchString(name) || strings.HasPrefix(name, "_asx") {
		return "", errors.New("invalid shell function name")
	}
	script, err := scripts.ReadFile("shells/" + shell)
	if err != nil {
		return "", errors.New("unsupported shell")
	}
	bin, err := os.Executable()
	if err != nil {
		return "", err
	}
	if strings.ContainsAny(bin, "\r\n") {
		return "", errors.New("invalid binary path")
	}
	pass := "help|list|status|default|color|label|protect|expect|add|login|trust|project|prompt|check|shell|init|remove|migrate"
	quote := "'\\''"
	if shell == "pwsh" {
		quote = "''"
	}
	if shell == "fish" {
		quote = "\\'"
		bin = strings.ReplaceAll(bin, "\\", "\\\\")
		pass = strings.ReplaceAll(pass, "|", " ")
	}
	bin = "'" + strings.ReplaceAll(bin, "'", quote) + "'"
	return strings.NewReplacer("@NAME@", name, "@BIN@", bin, "@PASS@", pass).Replace(string(script)), nil
}

const joinedBegin = begin + " (joined)"

func replaceHook(b []byte, script string) ([]byte, error) {
	var out bytes.Buffer
	in := false
	malformed := errors.New("unbalanced ASX markers, inspect the startup file")
	for line := range strings.SplitAfterSeq(string(b), "\n") {
		switch strings.TrimRight(line, "\r\n") {
		case joinedBegin:
			if in || out.Len() == 0 || !bytes.HasSuffix(out.Bytes(), []byte("\n")) {
				return nil, malformed
			}
			out.Truncate(out.Len() - 1)
			in = true
		case begin:
			if in {
				return nil, malformed
			}
			in = true
		case end:
			if !in {
				return nil, malformed
			}
			in = false
		default:
			if !in {
				out.WriteString(line)
			}
		}
	}
	if in {
		return nil, malformed
	}
	if script != "" {
		marker := begin
		if out.Len() > 0 && !bytes.HasSuffix(out.Bytes(), []byte("\n")) {
			out.WriteByte('\n')
			marker = joinedBegin
		}
		out.WriteString(marker + "\n" + script + end + "\n")
	}
	return out.Bytes(), nil
}

func (a *app) remove() error {
	path, err := a.rc()
	if err != nil {
		return err
	}
	c, err := edit(path, func(b []byte) ([]byte, error) { return replaceHook(b, "") })
	if err != nil {
		return err
	}
	return apply(c)
}

func collision(name string, rc []byte) bool {
	if !functionName.MatchString(name) {
		return true
	}
	if path, e := exec.LookPath(name); e == nil {
		bin, _ := os.Executable()
		x, _ := os.Stat(bin)
		y, _ := os.Stat(path)
		if x == nil || y == nil || !os.SameFile(x, y) {
			return true
		}
	}
	return regexp.MustCompile(`(?mi)^\s*(?:(?:alias|function)\s+(?:global:)?` + regexp.QuoteMeta(name) + `(?:\s|=|$)|` + regexp.QuoteMeta(name) + `\s*\(\))`).Match(rc)
}

func (a *app) setup() error {
	t := terminal(os.Stdout)
	if t.color {
		fmt.Println("\n" + indent(t.banner(lastFrame)) + "\n")
	} else {
		fmt.Print(`ASX — AWS Switch Exchange
A profile switcher for the Amazon Web Services Command Line Interface (AWS CLI).

Switch between local emulators and AWS accounts.

`)
	}
	path, err := a.rc()
	if err != nil {
		return err
	}
	fmt.Println(t.notice(fmt.Sprintf("AWS CLI %s · %s · %s", a.cli, t.bold(shellType, sky), path), ""))
	if vars := overrides(); len(vars) > 0 {
		fmt.Println(t.notice("Environment overrides: "+strings.Join(vars, ", "), amber))
	}
	if shellType == "bash" && os.Getenv("AWS_ENDPOINT_URL") == floci && a.profiles["floci"].name == "" {
		fmt.Println(t.notice("Global Floci settings detected. To migrate them, cancel setup and run asx migrate first.", amber))
	}
	if len(a.profiles) > 0 {
		if t.color && interactive() {
			fmt.Println(t.field("Profiles", strings.Join(a.names(), ", ")) + "\n")
		} else if err = a.list(); err != nil {
			return err
		}
	}
	if len(a.profiles) == 0 || a.yes("Add a new profile?") {
		name, e := a.ask("New profile name", "")
		if e != nil {
			return e
		}
		if e = a.add(name); e != nil {
			return e
		}
		if e = a.discover(true); e != nil {
			return e
		}
	}
	def := a.cfg.Default
	if def == "" {
		if _, ok := a.profiles["floci"]; ok {
			def = "floci"
		}
	}
	var name string
	if interactive() {
		name, err = a.pick(def, true)
	} else {
		name, err = a.ask("Startup profile", def)
	}
	if err != nil {
		return err
	}
	if _, err = a.lookup(name); err != nil {
		return err
	}
	a.cfg.Default = name
	for {
		pref := a.cfg.Profiles[name]
		color, e := a.ask("Color for "+name+" (name or #RRGGBB, blank to keep)", pref.Color)
		if e != nil {
			return e
		}
		if color != "" && !validColor(color) {
			return errors.New("invalid color")
		}
		pref.Color = color
		if !pref.Protected {
			pref.Protected = a.yes("Require confirmation before activating " + name + "?")
		}
		if a.profiles[name].endpoint == "" {
			id, e := a.ask("Expected AWS account ID (optional)", pref.Account)
			if e != nil {
				return e
			}
			if id != "" && !accountID.MatchString(id) {
				return errors.New("expected 12-digit AWS account ID")
			}
			pref.Account = id
		}
		a.cfg.Profiles[name] = pref
		if len(a.profiles) == 1 || !a.yes("Customize another profile?") {
			break
		}
		name, e = a.ask("Profile name", "")
		if e != nil {
			return e
		}
		if _, e = a.lookup(name); e != nil {
			return e
		}
	}
	if !a.cfg.Prompt {
		a.cfg.Prompt = a.yes("Show a colored prompt label?")
	}
	if err = a.save(); err != nil {
		return err
	}
	raw, err := readOptional(path)
	if err != nil {
		return err
	}
	clean, err := replaceHook(raw, "")
	if err != nil {
		return err
	}
	if collision(shellName, clean) {
		shellName, err = a.ask("Command already in use. Alternate name", "asxctl")
		if err != nil {
			return err
		}
		if collision(shellName, clean) {
			return errors.New("alternate command also in use or invalid")
		}
	}
	script, err := hook(shellType, shellName)
	if err != nil {
		return err
	}
	fmt.Printf("\n%s\n%s\n%s %s remove --shell %s", t.notice("Preview for "+path, pink), script, t.text("Remove with", muted), shellName, shellType)
	if shellFile != "" {
		fmt.Printf(" --rc %q", path)
	}
	fmt.Println()
	if a.yes("Install this hook?") {
		c, err := edit(path, func(b []byte) ([]byte, error) {
			if !bytes.Equal(raw, b) {
				return nil, errors.New("startup file changed, retry")
			}
			return replaceHook(b, script)
		})
		if err != nil {
			return err
		}
		if err = apply(c); err != nil {
			return err
		}
		fmt.Println(t.notice("Open a new interactive shell to start using "+shellName+".", mint))
	}
	a.status()
	if a.yes("Check " + a.cfg.Default + " now without switching?") {
		return a.check(a.profiles[a.cfg.Default], false)
	}
	return nil
}
