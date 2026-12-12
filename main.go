package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var version = "dev"

type app struct {
	files    paths
	cfg      preferences
	profiles map[string]profile
	cli      cliVersion
	input    *bufio.Reader
}

func main() {
	if err := root().Execute(); err != nil {
		reportError(err)
		os.Exit(1)
	}
}

func root() *cobra.Command {
	a := &app{input: bufio.NewReader(os.Stdin)}
	root := &cobra.Command{Use: "asx [profile]", Short: "AWS Switch Exchange · switch AWS CLI profiles in this terminal", Version: version,
		Long: `ASX — AWS Switch Exchange

Run asx init once, then open a new interactive shell. Run asx to pick,
asx work to switch, or asx use list for a profile named like a command.
AWS --profile, --region and --endpoint-url still apply to one command.
Run asx status to diagnose overrides. Review global AWS exports before
retrying a blocked switch. ASX never clears them. Refresh expired SSO
sessions with asx login <profile>. Protection applies only to ASX switches.`,
		Args: cobra.MaximumNArgs(1), SilenceErrors: true, SilenceUsage: true}
	root.CompletionOptions.DisableDefaultCmd = true
	installHelp(root)
	root.PersistentPreRunE = func(c *cobra.Command, args []string) error {
		var err error
		a.files, err = locations()
		if err != nil {
			return err
		}
		if c.Name() == "remove" || c.Name() == "shell" {
			return nil
		}
		a.cfg, err = a.files.load()
		if err != nil {
			return err
		}
		if c.Name() == "__select" && len(args) == 1 && args[0] == "startup" && (a.cfg.Default == "" || os.Getenv("AWS_PROFILE") != "" || os.Getenv("AWS_DEFAULT_PROFILE") != "") {
			return nil
		}
		switch c.Name() {
		case "__prompt", "status", "project", "default", "color", "protect", "expect", "label", "prompt", "trust":
			return a.discover(false)
		}
		err = a.discover(true)
		if err != nil && c.Name() == "__select" {
			return a.unchanged(err)
		}
		return err
	}
	add := func(use, desc string, min, max int, fn func([]string) error) *cobra.Command {
		c := &cobra.Command{Use: use, Short: desc, Args: cobra.RangeArgs(min, max), RunE: func(_ *cobra.Command, args []string) error { return fn(args) }}
		root.AddCommand(c)
		return c
	}
	selectArgs := func(args []string, apply bool) error {
		if len(args) == 0 {
			name, err := a.pick(active(), false)
			if err != nil {
				return a.unchanged(err)
			}
			args = []string{name}
		}
		return a.selectProfile(args[0], apply)
	}
	root.RunE = func(_ *cobra.Command, args []string) error { return selectArgs(args, false) }
	add("use <profile>", "Activate a profile, including reserved names", 1, 1, func(s []string) error { return selectArgs(s, false) })
	add("reset", "Return to the startup profile", 0, 0, func([]string) error { return a.reset(false) })
	add("__select", "Shell protocol", 1, 2, func(s []string) error {
		switch s[0] {
		case "startup":
			if a.cfg.Default == "" || os.Getenv("AWS_PROFILE") != "" || os.Getenv("AWS_DEFAULT_PROFILE") != "" {
				return nil
			}
			return a.reset(true)
		case "reset":
			return a.reset(true)
		case "use":
			return selectArgs(s[1:], true)
		}
		return errors.New("invalid shell request")
	}).Hidden = true
	add("__prompt [shell]", "Prompt label", 0, 1, func(s []string) error { a.prompt(s); return nil }).Hidden = true
	add("list", "List profiles and markers", 0, 0, func([]string) error { return a.list() })
	add("status", "Show selection, overrides and last verification", 0, 0, func([]string) error { a.status(); return nil })
	add("default [profile]", "Show or save the startup profile", 0, 1, func(s []string) error {
		if len(s) == 0 {
			fmt.Println(a.cfg.Default)
			return nil
		}
		if _, e := a.lookup(s[0]); e != nil {
			return e
		}
		a.cfg.Default = s[0]
		return a.save()
	})
	add("prompt <on|off>", "Toggle the prompt label", 1, 1, func(s []string) error {
		if s[0] != "on" && s[0] != "off" {
			return errors.New("use on or off")
		}
		a.cfg.Prompt = s[0] == "on"
		return a.save()
	})
	for _, spec := range [][2]string{{"color <profile> <color>", "Set a named color or #RRGGBB"}, {"protect <profile> <on|off>", "Require confirmation on activation"}, {"expect <profile> <account|off>", "Pin a 12-digit AWS account ID"}, {"label <profile> <label|off>", "Set a short prompt label"}} {
		key := strings.Fields(spec[0])[0]
		add(spec[0], spec[1], 2, 2, func(s []string) error { return a.set(key, s[0], s[1]) })
	}
	add("trust <profile>", "Approve the current custom endpoint", 1, 1, func(s []string) error { return a.trust(s[0]) })
	add("project <profile|off>", "Suggest a profile in this trusted directory and children", 1, 1, func(s []string) error {
		dir, e := os.Getwd()
		if e != nil {
			return e
		}
		dir, e = filepath.EvalSymlinks(dir)
		if e != nil {
			return e
		}
		if s[0] == "off" {
			delete(a.cfg.Projects, dir)
		} else {
			if _, e = a.lookup(s[0]); e != nil {
				return e
			}
			a.cfg.Projects[dir] = s[0]
		}
		return a.save()
	})
	add("check [profile]", "Check identity or endpoint without switching", 0, 1, func(s []string) error {
		name := active()
		if len(s) > 0 {
			name = s[0]
		}
		p, e := a.lookup(name)
		if e != nil {
			return e
		}
		return a.check(p, false)
	})
	add("add <profile>", "Configure AWS, SSO, Floci, LocalStack or a custom emulator", 1, 1, func(s []string) error { return a.add(s[0]) })
	add("login <profile>", "Start a native AWS CLI v2 SSO login", 1, 1, func(s []string) error { return a.login(s[0]) })
	shell := add("shell <bash|zsh|fish|pwsh>", "Print the integration for manual setup", 1, 1, func(s []string) error {
		script, err := hook(s[0], shellName)
		if err == nil {
			fmt.Print(script)
		}
		return err
	})
	shell.Flags().StringVar(&shellName, "name", "asx", "alternate shell function name")
	init := add("init", "Review profiles and install a shell hook with consent", 0, 0, func([]string) error { return a.setup() })
	init.Flags().StringVar(&shellName, "name", "asx", "alternate shell function name")
	for _, c := range []*cobra.Command{init, add("remove", "Remove only the ASX shell hook", 0, 0, func([]string) error { return a.remove() })} {
		c.Flags().StringVar(&shellType, "shell", detectShell(), "bash, zsh, fish or pwsh")
		c.Flags().StringVar(&shellFile, "rc", "", "custom shell startup file")
	}
	add("migrate", "Preview and migrate Bash Floci exports", 0, 0, func([]string) error { return a.migrate() })
	return root
}

func (a *app) reset(apply bool) error {
	if a.cfg.Default == "" {
		return a.unchanged(errors.New("no startup default, run asx default <profile>"))
	}
	return a.selectProfile(a.cfg.Default, apply)
}

func (a *app) set(key, name, v string) error {
	p, err := a.lookup(name)
	if err != nil {
		return err
	}
	pref := a.cfg.Profiles[name]
	switch key {
	case "color":
		if !validColor(v) {
			return errors.New("use black, red, green, yellow, blue, magenta, cyan, white or #RRGGBB")
		}
		pref.Color = v
	case "label":
		if v == "off" {
			v = ""
		} else if !validName.MatchString(v) {
			return errors.New("use a short label without spaces or shell characters")
		}
		pref.Label = v
	case "expect":
		if v == "off" {
			v = ""
		} else if p.endpoint != "" || !accountID.MatchString(v) {
			return errors.New("expected a 12-digit account for an AWS profile")
		}
		pref.Account = v
	case "protect":
		if v != "on" && v != "off" {
			return errors.New("use on or off")
		}
		pref.Protected = v == "on"
	}
	a.cfg.Profiles[name] = pref
	return a.save()
}
