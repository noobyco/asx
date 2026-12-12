package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/spf13/cobra"
)

func installHelp(root *cobra.Command) {
	plain := root.HelpFunc()
	root.SetHelpFunc(func(c *cobra.Command, args []string) {
		out, ok := c.OutOrStdout().(*os.File)
		if ok {
			if t := terminal(out); t.color {
				fmt.Fprint(out, t.help(c))
				return
			}
		}
		plain(c, args)
	})
}

func (t theme) help(c *cobra.Command) string {
	var lines []string
	if c.HasParent() {
		lines = append(lines, t.heading(c.Name()), "", t.bold(c.UseLine(), sky), c.Short)
	} else {
		lines = append(lines, t.banner(lastFrame), "", t.bold(c.UseLine(), sky),
			"Run "+t.bold("asx init", pink)+" once, then open a new terminal.",
			"Use "+t.bold("asx", pink)+" to pick a profile or "+t.bold("asx work", pink)+" to switch directly.",
			"For a profile named like a command, use "+t.bold("asx use list", pink)+".")

		var groups [3][]string
		for _, cmd := range c.Commands() {
			if !cmd.IsAvailableCommand() && cmd.Name() != "help" {
				continue
			}
			group := 0
			switch cmd.Name() {
			case "color", "label", "prompt", "protect", "expect", "trust", "project":
				group = 1
			case "init", "remove", "shell", "migrate", "help":
				group = 2
			}
			desc := ansi.Wrap(cmd.Short, max(1, t.width-12), "")
			entry := t.bold(pad(cmd.Name(), 12), sky) + strings.ReplaceAll(desc, "\n", "\n            ")
			if t.width < 40 {
				entry = t.bold(cmd.Name(), sky) + "  " + cmd.Short
			}
			groups[group] = append(groups[group], entry)
		}
		for i, title := range []string{"Profiles", "Preferences and protection", "Shell and setup"} {
			lines = append(lines, "", t.bold(title, pink))
			lines = append(lines, groups[i]...)
		}
		lines = append(lines, "", t.bold("Switching safely", pink),
			"ASX keeps your AWS exports. Check "+t.bold("asx status", sky)+" if a switch is blocked.",
			"Protection applies only to ASX switches. AWS flags like --profile,",
			"--region and --endpoint-url still apply to individual commands.")
	}
	if c.HasAvailableFlags() {
		lines = append(lines, "", t.bold("Flags", pink), strings.TrimRight(c.Flags().FlagUsagesWrapped(t.width), "\n"))
	}
	if !c.HasParent() {
		lines = append(lines, "", t.text("More details   ", muted)+t.bold("asx <command> --help", sky))
	}
	return "\n" + indent(ansi.Wrap(strings.Join(lines, "\n"), t.width, "")) + "\n\n"
}
