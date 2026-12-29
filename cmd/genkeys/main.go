// Command genkeys regenerates the keyboard-shortcut tables in README.md from
// the TUI key registry. Run it with: go generate ./...
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/lonsty/music-tui/internal/tui"
)

const (
	begin = "<!-- BEGIN GENERATED KEYS -->"
	end   = "<!-- END GENERATED KEYS -->"
)

// replaceGeneratedBlock replaces the content between the generated-key markers
// in src with table. The markers themselves and all content outside them are
// preserved byte-for-byte. It returns an error when either marker is missing or
// the end marker appears before the begin marker.
func replaceGeneratedBlock(src, table string) (string, error) {
	i := strings.Index(src, begin)
	j := strings.Index(src, end)
	if i < 0 || j < 0 || j < i {
		return "", fmt.Errorf("README missing generated-key markers")
	}
	return src[:i+len(begin)] + "\n\n" + strings.TrimRight(table, "\n") + "\n\n" + src[j:], nil
}

func main() {
	path := flag.String("readme", "../../README.md", "path to the README file to update")
	flag.Parse()

	tui.SetLang(tui.LangZH)
	table := tui.ReadmeKeyTables()

	data, err := os.ReadFile(*path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "read README:", err)
		os.Exit(1)
	}
	out, err := replaceGeneratedBlock(string(data), table)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile(*path, []byte(out), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "write README:", err)
		os.Exit(1)
	}
}
