package csvutil

import "testing"

func TestEscapeFormulaRoundTrip(t *testing.T) {
	cases := map[string]string{
		"=SUMME(A1)": "'=SUMME(A1)",
		"+49 170":    "'+49 170",
		"-x":         "'-x",
		"@cmd":       "'@cmd",
		"\tTab":      "'\tTab",
		"Anna":       "Anna",
		"":           "",
		"'normal":    "'normal",
	}
	for in, want := range cases {
		got := EscapeFormula(in)
		if got != want {
			t.Errorf("EscapeFormula(%q) = %q, want %q", in, got, want)
		}
		if back := UnescapeFormula(got); back != in {
			t.Errorf("UnescapeFormula(%q) = %q, want %q", got, back, in)
		}
	}
}
