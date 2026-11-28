// Package ctcli contains the German Cobra setup shared by the ChurchTools
// command-line tools: help/usage templates, translated parser errors, flag
// checks, Ctrl+C handling and the lookup of entities by ID or name.
package ctcli

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
)

// UsageTemplateDE is a German version of Cobra's usage template.
const UsageTemplateDE = `Verwendung:{{if .Runnable}}
  {{.UseLine}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [Befehl]{{end}}{{if gt (len .Aliases) 0}}

Aliase:
  {{.NameAndAliases}}{{end}}{{if .HasExample}}

Beispiel:
{{.Example}}{{end}}{{if .HasAvailableSubCommands}}

Verfügbare Befehle:{{$parent := .}}{{range .Commands}}{{if (and (eq .GroupID "") (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

Optionen:
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}

Globale Optionen:
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasHelpSubCommands}}

Zusätzliche Hilfe-Befehle:{{range .Commands}}{{if eq .GroupID "help"}}{{if .IsAvailableCommand}}
  {{rpad .CommandPath .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{end}}{{if .HasAvailableSubCommands}}

Weitere Hilfe: {{.CommandPath}} [Befehl] --help
{{end}}`

// HelpTemplateDE is a German version of Cobra's help template.
const HelpTemplateDE = `{{with (or .Long .Short)}}{{. | trimTrailingWhitespaces}}

{{end}}{{if or .Runnable .HasSubCommands}}{{.UsageString}}{{end}}`

// UsageError is an error after which the usage of Cmd is printed.
type UsageError struct {
	Cmd *cobra.Command
	Err error
}

func (e *UsageError) Error() string { return e.Err.Error() }
func (e *UsageError) Unwrap() error { return e.Err }

// UsageErrorf returns a UsageError for cmd.
func UsageErrorf(cmd *cobra.Command, format string, args ...any) error {
	return &UsageError{Cmd: cmd, Err: fmt.Errorf(format, args...)}
}

var (
	reUnknownFlag    = regexp.MustCompile(`^unknown flag: (.+)$`)
	reUnknownCommand = regexp.MustCompile(`^unknown command "(.+)" for "(.+)"$`)
	reRequiredFlag   = regexp.MustCompile(`^required flag\(s\) "(.+)" not set$`)
	reInvalidArg     = regexp.MustCompile(`^invalid argument "(.+)" for "(.+)" flag: (.+)$`)
)

// App bundles the root command with tool-specific display names of flags
// (e.g. "csv" → "--csv (-f)") used in translated error messages.
type App struct {
	Root             *cobra.Command
	FlagDisplayNames map[string]string
}

// Configure applies the German templates, silences Cobra's own error output
// and installs the translated flag error handler on all commands. Call it
// after all subcommands were added.
func (a *App) Configure() {
	a.Root.CompletionOptions.DisableDefaultCmd = true
	a.Root.SetUsageTemplate(UsageTemplateDE)
	a.Root.SetHelpTemplate(HelpTemplateDE)
	a.Root.SetVersionTemplate("{{.Name}} Version {{.Version}}\n")
	a.Root.InitDefaultHelpCmd()
	ApplyGermanFlagLabels(a.Root)
	a.configure(a.Root)
}

func (a *App) configure(cmd *cobra.Command) {
	cmd.SilenceErrors = true
	cmd.SilenceUsage = true
	cmd.SetFlagErrorFunc(func(c *cobra.Command, err error) error {
		ApplyGermanFlagLabels(c)
		_ = c.Usage()
		return a.TranslateError(err)
	})
	for _, sub := range cmd.Commands() {
		a.configure(sub)
	}
}

// TranslateError turns Cobra's English parser messages into German ones.
func (a *App) TranslateError(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if m := reUnknownFlag.FindStringSubmatch(msg); len(m) == 2 {
		return fmt.Errorf("unbekannte Option %s", m[1])
	}
	if m := reUnknownCommand.FindStringSubmatch(msg); len(m) == 3 {
		return fmt.Errorf("unbekannter Befehl %q (Programm %q)", m[1], m[2])
	}
	if m := reRequiredFlag.FindStringSubmatch(msg); len(m) == 2 {
		if label, ok := a.FlagDisplayNames[m[1]]; ok {
			return fmt.Errorf("Pflichtoption %s fehlt", label)
		}
		return fmt.Errorf("Pflichtoption --%s fehlt", m[1])
	}
	if m := reInvalidArg.FindStringSubmatch(msg); len(m) == 4 {
		return fmt.Errorf("ungültiger Wert %q für Option %s: %s", m[1], m[2], simplifyParseDetail(m[3]))
	}
	return err
}

func simplifyParseDetail(detail string) string {
	if idx := strings.Index(detail, ": "); idx >= 0 {
		detail = detail[idx+2:]
	}
	switch {
	case strings.Contains(detail, "invalid syntax"):
		return "keine Zahl"
	case strings.Contains(detail, "ParseBool"):
		return "kein Wahrheitswert (true/false)"
	default:
		return detail
	}
}

// Finalize prints the usage for usage errors and unknown commands and
// returns the (translated) error for the caller to print.
func (a *App) Finalize(err error) error {
	if err == nil {
		return nil
	}
	var uErr *UsageError
	if errors.As(err, &uErr) {
		ApplyGermanFlagLabels(uErr.Cmd)
		_ = uErr.Cmd.Usage()
		return uErr.Err
	}
	if reUnknownCommand.MatchString(err.Error()) {
		ApplyGermanFlagLabels(a.Root)
		_ = a.Root.Usage()
	}
	return a.TranslateError(err)
}

// ApplyGermanFlagLabels translates the built-in help/version flags and the
// help command of cmd and all subcommands.
func ApplyGermanFlagLabels(cmd *cobra.Command) {
	cmd.InitDefaultHelpFlag()
	cmd.InitDefaultVersionFlag()
	if f := cmd.Flags().Lookup("help"); f != nil {
		f.Usage = "Hilfe anzeigen"
	}
	if f := cmd.Flags().Lookup("version"); f != nil {
		f.Usage = "Version anzeigen"
	}
	for _, sub := range cmd.Commands() {
		if sub.Name() == "help" {
			sub.Short = "Hilfe zu einem Befehl anzeigen"
			sub.Long = fmt.Sprintf("Hilfe zu einem Befehl anzeigen.\n\nAufruf: %s help [Befehl]", cmd.DisplayName())
		}
		ApplyGermanFlagLabels(sub)
	}
}

// ValidatePathFlagValue rejects values that look like another CLI flag
// instead of a file path. "-" alone is allowed (stdout).
func ValidatePathFlagValue(flagName, value string) error {
	if value == "" || value == "-" {
		return nil
	}
	if strings.HasPrefix(value, "-") {
		return fmt.Errorf("%s: %q sieht nach einer Option aus, nicht nach einem Dateinamen (fehlender Dateiname?)", flagName, value)
	}
	return nil
}

// ValidatePathFlag is ValidatePathFlagValue as a UsageError of cmd.
func ValidatePathFlag(cmd *cobra.Command, flagName, value string) error {
	if err := ValidatePathFlagValue(flagName, value); err != nil {
		return UsageErrorf(cmd, "%s", err.Error())
	}
	return nil
}

// RequireNonEmptyFlag returns a UsageError when value is empty.
func RequireNonEmptyFlag(cmd *cobra.Command, flagLabel, value string) error {
	if value == "" {
		return UsageErrorf(cmd, "Pflichtoption %s fehlt", flagLabel)
	}
	return nil
}

// NoSubcommandArgs is the Args check of commands without positional args
// that reports an unknown subcommand in German.
func NoSubcommandArgs(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		ApplyGermanFlagLabels(cmd)
		_ = cmd.Usage()
		return fmt.Errorf("unbekannter Unterbefehl %q", args[0])
	}
	return nil
}

// SubcommandRequired is the RunE of commands that only group subcommands:
// it shows the usage and names the subcommands.
func SubcommandRequired(cmd *cobra.Command, _ []string) error {
	ApplyGermanFlagLabels(cmd)
	_ = cmd.Usage()
	var names []string
	for _, sub := range cmd.Commands() {
		if sub.IsAvailableCommand() {
			names = append(names, sub.Name())
		}
	}
	return fmt.Errorf("bitte einen Unterbefehl angeben: %s", strings.Join(names, ", "))
}
