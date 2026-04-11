package discovery

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// PrintURLList writes a human-readable numbered list of URLs.
func PrintURLList(w io.Writer, urls []string) {
	for i, u := range urls {
		fmt.Fprintf(w, "%4d  %s\n", i+1, u)
	}
}

// ConfirmReadLine prompts on stdout and reads one line from r; true for y/yes (case-insensitive).
func ConfirmReadLine(r io.Reader, prompt string) (bool, error) {
	fmt.Fprint(os.Stdout, prompt)
	br := bufio.NewReader(r)
	line, err := br.ReadString('\n')
	if err != nil && err != io.EOF {
		return false, err
	}
	s := strings.ToLower(strings.TrimSpace(line))
	return s == "y" || s == "yes", nil
}
