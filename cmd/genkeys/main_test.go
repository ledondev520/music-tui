package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

const sampleREADME = "# Title\n\nintro\n\n" + begin + "\n\nold table\n\n" + end + "\n\nfooter\n"

func TestReplaceGeneratedBlockUpdatesTable(t *testing.T) {
	out, err := replaceGeneratedBlock(sampleREADME, "### Section\n\n| a | b |\n")
	if err != nil {
		t.Fatalf("replaceGeneratedBlock: %v", err)
	}
	if !strings.Contains(out, "### Section") {
		t.Errorf("table not inserted: %q", out)
	}
	if strings.Contains(out, "old table") {
		t.Errorf("old table left behind: %q", out)
	}
	if !strings.HasPrefix(out, "# Title\n\nintro\n\n"+begin+"\n\n") {
		t.Errorf("prefix before marker changed: %q", out)
	}
	if !strings.HasSuffix(out, "\n\n"+end+"\n\nfooter\n") {
		t.Errorf("suffix after marker changed: %q", out)
	}
}

func TestReplaceGeneratedBlockIsIdempotent(t *testing.T) {
	table := "### S\n\n| k | v |\n"
	first, err := replaceGeneratedBlock(sampleREADME, table)
	if err != nil {
		t.Fatal(err)
	}
	second, err := replaceGeneratedBlock(first, table)
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatalf("not idempotent:\nfirst:  %q\nsecond: %q", first, second)
	}
}

func TestReplaceGeneratedBlockTrimsTrailingNewlines(t *testing.T) {
	out, err := replaceGeneratedBlock(sampleREADME, "row\n\n\n")
	if err != nil {
		t.Fatal(err)
	}
	want := begin + "\n\nrow\n\n" + end
	if !strings.Contains(out, want) {
		t.Fatalf("block = %q, want to contain %q", out, want)
	}
}

func TestReplaceGeneratedBlockPreservesEmptyTable(t *testing.T) {
	out, err := replaceGeneratedBlock(sampleREADME, "")
	if err != nil {
		t.Fatal(err)
	}
	want := begin + "\n\n\n\n" + end
	if !strings.Contains(out, want) {
		t.Fatalf("empty table block = %q, want %q", out, want)
	}
}

func TestReplaceGeneratedBlockErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{"no markers", "# README\n"},
		{"missing end", startOnly()},
		{"missing begin", endOnly()},
		{"end before begin", end + "\n" + begin},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := replaceGeneratedBlock(tc.src, "x"); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func startOnly() string { return "a\n" + begin + "\nb\n" }
func endOnly() string   { return "a\n" + end + "\nb\n" }

// validateChangelog checks the structural invariants of CHANGELOG.md:
// the title and Keep a Changelog intro line stay intact, every bullet sits
// under a known section heading, sections are not duplicated within a version
// block, and no stray blank lines split a bullet list.
func validateChangelog(src string) []string {
	var problems []string
	lines := strings.Split(src, "\n")
	if len(lines) == 0 || lines[0] != "# Changelog" {
		problems = append(problems, "first line must be # Changelog")
	}
	const keepPrefix = keepIntroPrefix
	const semverTail = "[Semantic Versioning](https://semver.org/lang/zh-CN/)。"
	foundIntro := false
	for i, l := range lines {
		if strings.HasPrefix(l, keepPrefix) {
			foundIntro = true
			if !strings.HasSuffix(l, semverTail) {
				problems = append(problems, fmt.Sprintf("line %d: intro line is truncated or split", i+1))
			}
		}
	}
	if !foundIntro {
		problems = append(problems, "missing Keep a Changelog intro line")
	}

	allowedSections := map[string]bool{
		"### Added": true, "### Changed": true, "### Removed": true,
		"### Fixed": true, "### Deprecated": true, "### Security": true,
	}
	section := ""
	seenSections := map[string]bool{}
	prevBlank := false
	for i, l := range lines {
		n := i + 1
		switch {
		case l == "":
			if prevBlank {
				problems = append(problems, fmt.Sprintf("line %d: consecutive blank lines", n))
			}
			prevBlank = true
			continue
		case l == "# Changelog":
			if i != 0 {
				problems = append(problems, fmt.Sprintf("line %d: duplicate title", n))
			}
		case strings.HasPrefix(l, "## "):
			section = ""
			seenSections = map[string]bool{}
		case strings.HasPrefix(l, "### "):
			if !allowedSections[l] {
				problems = append(problems, fmt.Sprintf("line %d: unknown section %q", n, l))
			}
			if seenSections[l] {
				problems = append(problems, fmt.Sprintf("line %d: duplicate section %q", n, l))
			}
			seenSections[l] = true
			section = l
		case strings.HasPrefix(l, "- "):
			if section == "" {
				problems = append(problems, fmt.Sprintf("line %d: bullet outside a section heading: %.3q", n, l))
			}
			if strings.HasPrefix(l, "- - ") {
				problems = append(problems, fmt.Sprintf("line %d: double list marker", n))
			}
		default:
			// The Keep a Changelog intro line is the only allowed non-bullet body line.
			if !strings.HasPrefix(l, keepPrefix) {
				problems = append(problems, fmt.Sprintf("line %d: unexpected body line: %.3q", n, l))
			}
		}
		prevBlank = false
	}
	// A blank line directly between two bullets means a list was split.
	for i := 1; i < len(lines)-1; i++ {
		if lines[i] == "" && strings.HasPrefix(lines[i-1], "- ") && strings.HasPrefix(lines[i+1], "- ") {
			problems = append(problems, fmt.Sprintf("line %d: blank line splits a bullet list", i+1))
		}
	}
	return problems
}

func TestChangelogStructure(t *testing.T) {
	data, err := os.ReadFile("../../CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	if problems := validateChangelog(string(data)); len(problems) > 0 {
		t.Fatalf("CHANGELOG.md structure problems:\n%s", strings.Join(problems, "\n"))
	}
}

func TestValidateChangelogReportsProblems(t *testing.T) {
	good := "# Changelog\n\n" + keepPrefixAGood + "\n\n## [Unreleased]\n\n### Added\n- one\n- two\n\n### Fixed\n\n- three\n"
	if problems := validateChangelog(good); len(problems) > 0 {
		t.Fatalf("good changelog rejected: %v", problems)
	}
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"split intro", "# Changelog\n\n本文件遵循 [Keep - **x**\na Changelog](https://keepachangelog.com/zh-CN/1.1.0/) 格式\n\n## [Unreleased]\n\n### Added\n- one\n", "missing Keep a Changelog intro line"},
		{"truncated intro", "# Changelog\n\n" + keepPrefixAGood[:len(keepIntroPrefix)+10] + "\n\n## [Unreleased]\n\n### Added\n- one\n", "truncated or split"},
		{"bullets before version", "# Changelog\n\n" + keepPrefixAGood + "\n- leaked\n\n## [Unreleased]\n\n### Added\n- one\n", "bullet outside a section heading"},
		{"unknown section", "# Changelog\n\n" + keepPrefixAGood + "\n\n## [Unreleased]\n\n### Misc\n- one\n", "unknown section"},
		{"duplicate section", "# Changelog\n\n" + keepPrefixAGood + "\n\n## [Unreleased]\n\n### Added\n- one\n\n### Added\n- two\n", "duplicate section"},
		{"blank splits bullets", "# Changelog\n\n" + keepPrefixAGood + "\n\n## [Unreleased]\n\n### Added\n- one\n\n- two\n", "blank line splits a bullet list"},
		{"double marker", "# Changelog\n\n" + keepPrefixAGood + "\n\n## [Unreleased]\n\n### Added\n- - one\n", "double list marker"},
		{"consecutive blanks", "# Changelog\n\n\n" + keepPrefixAGood + "\n\n## [Unreleased]\n\n### Added\n- one\n", "consecutive blank lines"},
		{"stray body line", "# Changelog\n\n" + keepPrefixAGood + "\n\n## [Unreleased]\n\n### Added\n- one\nstray\n", "unexpected body line"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			problems := validateChangelog(tc.src)
			if len(problems) == 0 {
				t.Fatalf("expected problem containing %q, got none", tc.want)
			}
			for _, p := range problems {
				if strings.Contains(p, tc.want) {
					return
				}
			}
			t.Fatalf("problems %v do not contain %q", problems, tc.want)
		})
	}
}

const (
	keepIntroPrefix = "本文件遵循 [Keep a Changelog](https://keepachangelog.com/"
	keepPrefixAGood = keepIntroPrefix + "zh-CN/1.1.0/) 格式，版本号遵循 [Semantic Versioning](https://semver.org/lang/zh-CN/)。"
)
