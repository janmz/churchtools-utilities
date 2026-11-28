package ctcli

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

var (
	statusKind = LookupKind{Flag: "--status", Label: "Personenstatus", ListCmd: "list statuses"}
	groupKind  = LookupKind{Flag: "--group", Label: "Gruppe", ListCmd: "list groups"}
)

var testStatuses = []NamedItem{
	{ID: 1, Name: "Mitglied"},
	{ID: 2, Name: "Freund"},
	{ID: 3, Name: "Gast"},
	{ID: 7, Name: "Mitglied (ausgetreten)"},
}

func TestResolveNamedItemByIDAndName(t *testing.T) {
	cases := map[string]int{
		"3":        3,
		"gast":     3,
		"Mitglied": 1, // exact name wins over "Mitglied (ausgetreten)"
		"freu":     2, // unique substring
		"ausgetre": 7,
	}
	for value, want := range cases {
		got, err := ResolveNamedItem(statusKind, testStatuses, value)
		if err != nil || got != want {
			t.Errorf("%q: got %d, err %v; want %d", value, got, err, want)
		}
	}
}

func TestResolveNamedItemErrorsListCandidates(t *testing.T) {
	_, err := ResolveNamedItem(statusKind, testStatuses, "99")
	if err == nil || !strings.Contains(err.Error(), "3 = Gast") || !strings.Contains(err.Error(), "nicht gefunden") {
		t.Fatalf("unknown ID: err = %v", err)
	}
	_, err = ResolveNamedItem(statusKind, testStatuses, "Besucher")
	if err == nil || !strings.Contains(err.Error(), "1 = Mitglied") {
		t.Fatalf("unknown name: err = %v", err)
	}
	_, err = ResolveNamedItem(statusKind, []NamedItem{{ID: 1, Name: "Mitglied A"}, {ID: 2, Name: "Mitglied B"}}, "mitglied")
	if err == nil || !strings.Contains(err.Error(), "mehrdeutig") {
		t.Fatalf("ambiguous: err = %v", err)
	}
	if _, err := ResolveNamedItem(statusKind, testStatuses, "0"); err == nil {
		t.Fatal("ID 0 accepted")
	}
}

func TestResolveNamedItemManyCandidatesRefersToList(t *testing.T) {
	items := make([]NamedItem, maxListedInError+1)
	for i := range items {
		items[i] = NamedItem{ID: i + 1, Name: fmt.Sprintf("Gruppe %d", i+1)}
	}
	_, err := ResolveNamedItem(groupKind, items, "999")
	if err == nil || !strings.Contains(err.Error(), "list groups") {
		t.Fatalf("err = %v", err)
	}
}

func TestValidatePathFlagValue(t *testing.T) {
	tests := []struct {
		value   string
		wantErr bool
	}{
		{"", false}, {"-", false}, {"plan.html", false}, {"-i", true}, {"--invited", true},
	}
	for _, tt := range tests {
		if err := ValidatePathFlagValue("--output", tt.value); (err != nil) != tt.wantErr {
			t.Errorf("%q: err = %v, wantErr %v", tt.value, err, tt.wantErr)
		}
	}
}

func testApp() *App {
	root := &cobra.Command{Use: "tool"}
	sub := &cobra.Command{Use: "setup", RunE: SubcommandRequired}
	sub.AddCommand(&cobra.Command{Use: "init", Run: func(*cobra.Command, []string) {}})
	root.AddCommand(sub)
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	app := &App{Root: root, FlagDisplayNames: map[string]string{"csv": "--csv (-f)"}}
	app.Configure()
	return app
}

func TestTranslateError(t *testing.T) {
	app := testApp()
	tests := map[string]string{
		"unknown flag: --foo":               "unbekannte Option --foo",
		`unknown command "foo" for "tool"`:  `unbekannter Befehl "foo" (Programm "tool")`,
		`required flag(s) "csv" not set`:    "Pflichtoption --csv (-f) fehlt",
		`required flag(s) "output" not set`: "Pflichtoption --output fehlt",
		"datei fehlt":                       "datei fehlt",
		`invalid argument "abc" for "--n" flag: strconv.ParseInt: parsing "abc": invalid syntax`: `ungültiger Wert "abc" für Option --n: keine Zahl`,
	}
	for in, want := range tests {
		if got := app.TranslateError(errors.New(in)).Error(); got != want {
			t.Errorf("%q: got %q want %q", in, got, want)
		}
	}
}

func TestFinalizeUsageErrorAndSubcommands(t *testing.T) {
	app := testApp()
	setup, _, err := app.Root.Find([]string{"setup"})
	if err != nil {
		t.Fatal(err)
	}
	setup.SetOut(io.Discard)
	inner := errors.New("Pflichtoption fehlt")
	if got := app.Finalize(&UsageError{Cmd: setup, Err: inner}); got == nil || got.Error() != inner.Error() {
		t.Fatalf("Finalize = %v", got)
	}
	if err := SubcommandRequired(setup, nil); err == nil || !strings.Contains(err.Error(), "init") {
		t.Fatalf("SubcommandRequired = %v", err)
	}
	if err := NoSubcommandArgs(setup, []string{"foo"}); err == nil || !strings.Contains(err.Error(), "unbekannter Unterbefehl") {
		t.Fatalf("NoSubcommandArgs = %v", err)
	}
}

func TestInterruptedWithoutSignal(t *testing.T) {
	stop := InstallInterruptHandler("")
	defer stop()
	if err := Interrupted(); err != nil {
		t.Fatalf("Interrupted = %v", err)
	}
}
