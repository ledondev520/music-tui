package library

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWriteM3UFormatAndOrder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mix.m3u")
	tracks := []Track{
		{Path: "/m/1.flac", Title: "Blue in Green", Artist: "Miles Davis", Duration: 5*time.Minute + 27*time.Second},
		{Path: "/m/2.mp3", Title: "No Artist", Duration: 0},
		{Path: "", Title: "Skipped"},
		{Path: "/m/3.ogg", Artist: "Only Artist", Duration: -time.Second},
	}
	if err := WriteM3U(path, tracks); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "#EXTM3U\n" +
		"#EXTINF:327,Miles Davis - Blue in Green\n/m/1.flac\n" +
		"#EXTINF:0,No Artist\n/m/2.mp3\n" +
		"#EXTINF:0,Only Artist - 3\n/m/3.ogg\n"
	if string(got) != want {
		t.Fatalf("m3u mismatch:\n got %q\nwant %q", string(got), want)
	}
}

func TestWriteM3UEmptyPlaylist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.m3u")
	if err := WriteM3U(path, nil); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if string(got) != "#EXTM3U\n" {
		t.Fatalf("empty m3u = %q, want just header", string(got))
	}
}

func TestWriteM3UOverwritesAndSanitizesNewlines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.m3u")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	tracks := []Track{{Path: "/m/a\nb.mp3", Title: "Line\nBreak", Artist: "Art\rist"}}
	if err := WriteM3U(path, tracks); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if strings.Contains(string(got), "\n\n") {
		t.Fatalf("newline leaked into entry: %q", string(got))
	}
	if !strings.Contains(string(got), "#EXTINF:0,Art ist - Line Break\n/m/a b.mp3\n") {
		t.Fatalf("unexpected content: %q", string(got))
	}
	if !strings.HasPrefix(string(got), "#EXTM3U\n") {
		t.Fatalf("missing header: %q", string(got))
	}
}

func TestSanitizeFilename(t *testing.T) {
	cases := map[string]string{
		"Miles / Kind":      "Miles _ Kind",
		`a\b:c?d*e"f<g>h|i`: "a_b_c_d_e_f_g_h_i",
		"  .hidden.  ":      "hidden",
		"":                  "playlist",
		"   ":               "playlist",
		"tab\tnew\nline":    "tab_new_line",
		"正常名字":              "正常名字",
	}
	for in, want := range cases {
		if got := SanitizeFilename(in); got != want {
			t.Errorf("SanitizeFilename(%q) = %q, want %q", in, got, want)
		}
	}
	long := strings.Repeat("字", 100)
	if got := []rune(SanitizeFilename(long)); len(got) != 80 {
		t.Errorf("long filename length = %d runes, want 80", len(got))
	}
}

func TestParseM3UReaderSkipsCommentsAndDedups(t *testing.T) {
	src := "#EXTM3U\n#EXTINF:12,Artist - Title\n\n/music/a.mp3\n# a comment\n/music/b.mp3\n/music/a.mp3\n   /music/c.mp3   \n"
	got, err := ParseM3UReader(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"/music/a.mp3", "/music/b.mp3", "/music/c.mp3"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("ParseM3UReader = %v, want %v", got, want)
	}
}

func TestParseM3UResolvesRelativePathsAndKeepsURLs(t *testing.T) {
	dir := t.TempDir()
	m3u := filepath.Join(dir, "list.m3u")
	content := "#EXTM3U\nrel/song.mp3\n../other/up.flac\nhttp://example.com/stream.mp3\n/abs/path.ogg\n"
	if err := os.WriteFile(m3u, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := ParseM3U(m3u)
	if err != nil {
		t.Fatal(err)
	}
	absDir, _ := filepath.Abs(dir)
	want := []string{
		filepath.Join(absDir, "rel", "song.mp3"),
		filepath.Clean(filepath.Join(absDir, "..", "other", "up.flac")),
		"http://example.com/stream.mp3",
		"/abs/path.ogg",
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("ParseM3U = %v, want %v", got, want)
	}
}

func TestParseM3UMissingAndEmpty(t *testing.T) {
	if _, err := ParseM3U(filepath.Join(t.TempDir(), "nope.m3u")); err == nil {
		t.Fatal("missing file should error")
	}
	dir := t.TempDir()
	empty := filepath.Join(dir, "empty.m3u")
	if err := os.WriteFile(empty, []byte("#EXTM3U\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := ParseM3U(empty)
	if err != nil || len(got) != 0 {
		t.Fatalf("empty m3u = %v, %v", got, err)
	}
}

func TestM3UImportName(t *testing.T) {
	cases := map[string]string{
		"/tmp/Mix.m3u":         "Mix",
		"/tmp/road.trip.m3u8":  "road.trip",
		"/tmp/.m3u":            "imported",
		"":                     "imported",
		"plain":                "plain",
		"  /tmp/ spaced .m3u ": "spaced",
	}
	for in, want := range cases {
		if got := M3UImportName(in); got != want {
			t.Errorf("M3UImportName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestExpandImportName(t *testing.T) {
	cases := []struct{ tmpl, base, want string }{
		{"", "Road", "Road"},
		{"   ", "Road", "Road"},
		{"Backup: {name}", "Late Night", "Backup: Late Night"},
		{"{name} - {name}", "Road", "Road - Road"},
		{"B - ", "Road", "B - Road"},
		{"Import ", "Road", "Import Road"},
		{"  x  ", "Road", "x  Road"},
	}
	for _, c := range cases {
		if got := ExpandImportName(c.tmpl, c.base); got != c.want {
			t.Errorf("ExpandImportName(%q, %q) = %q, want %q", c.tmpl, c.base, got, c.want)
		}
	}
}
