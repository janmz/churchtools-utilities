package ctcli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/janmz/churchtools-utilities/termio"
)

// stdinReader is the single buffered reader for all interactive input, so
// lines buffered by one prompt are not lost for the next (piped input).
var stdinReader = bufio.NewReader(os.Stdin)

// ReadLine prints prompt to stderr (stdout may carry export data) and
// returns the next stdin line without the line break. A last line without
// line break is accepted. Ctrl+C ends the wait with ErrInterrupted.
func ReadLine(prompt string) (string, error) {
	if err := Interrupted(); err != nil {
		return "", err
	}
	fmt.Fprint(os.Stderr, prompt)

	type lineResult struct {
		line string
		err  error
	}
	ch := make(chan lineResult, 1)
	go func() {
		line, err := termio.ReadLine(stdinReader, termio.MaxLineBytes)
		ch <- lineResult{line, err}
	}()
	select {
	case res := <-ch:
		return res.line, res.err
	case <-Context().Done():
		return "", ErrInterrupted
	}
}

// ReadPassword reads a password without echo on a terminal (or a line from
// piped input). The value is returned verbatim, never trimmed.
func ReadPassword(prompt string) (string, error) {
	if err := Interrupted(); err != nil {
		return "", err
	}
	return termio.ReadPassword(prompt, stdinReader)
}

// Confirm asks a yes/no question; only "j" or "ja" count as yes.
func Confirm(prompt string) (bool, error) {
	line, err := ReadLine(prompt)
	if err != nil {
		return false, err
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "j" || answer == "ja", nil
}
