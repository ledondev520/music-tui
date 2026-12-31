package library

import "testing"

func TestFormatAudioInfo(t *testing.T) {
	cases := []struct {
		name string
		tr   *Track
		want string
	}{
		{"nil", nil, ""},
		{"empty", &Track{}, ""},
		{"cd", &Track{SampleRate: 44100, Channels: 2, BitsPerSample: 16}, "44.1 kHz · Stereo · 16-bit"},
		{"hi-res", &Track{SampleRate: 96000, Channels: 1, BitsPerSample: 24}, "96 kHz · Mono · 24-bit"},
		{"multi channel", &Track{SampleRate: 48000, Channels: 6, BitsPerSample: 32}, "48 kHz · 6 ch · 32-bit"},
	}
	for _, tc := range cases {
		if got := FormatAudioInfo(tc.tr); got != tc.want {
			t.Errorf("%s: FormatAudioInfo = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestFormatFileSize(t *testing.T) {
	cases := []struct {
		n    int64
		want string
	}{
		{0, ""},
		{-5, ""},
		{512, "512 B"},
		{1024, "1 KB"},
		{1536, "1.5 KB"},
		{1 << 20, "1 MB"},
		{3670016, "3.5 MB"},
		{1 << 30, "1 GB"},
		{1 << 40, "1 TB"},
		{2 << 40, "2 TB"},
	}
	for _, tc := range cases {
		if got := FormatFileSize(tc.n); got != tc.want {
			t.Errorf("FormatFileSize(%d) = %q, want %q", tc.n, got, tc.want)
		}
	}
}
