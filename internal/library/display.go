package library

import (
	"strconv"
	"strings"
)

// FormatAudioInfo renders a track's decoded audio properties as a compact
// "44.1 kHz · Stereo · 16-bit" summary.  Unknown (zero) attributes are
// omitted; an entirely unknown track yields "".
func FormatAudioInfo(t *Track) string {
	if t == nil {
		return ""
	}
	var parts []string
	if t.SampleRate > 0 {
		khz := float64(t.SampleRate) / 1000
		if khz == float64(int(khz)) {
			parts = append(parts, strconv.Itoa(int(khz))+" kHz")
		} else {
			parts = append(parts, strconv.FormatFloat(khz, 'f', 1, 64)+" kHz")
		}
	}
	switch t.Channels {
	case 0:
	case 1:
		parts = append(parts, "Mono")
	case 2:
		parts = append(parts, "Stereo")
	default:
		parts = append(parts, strconv.Itoa(t.Channels)+" ch")
	}
	if t.BitsPerSample > 0 {
		parts = append(parts, strconv.Itoa(t.BitsPerSample)+"-bit")
	}
	return strings.Join(parts, " · ")
}

// FormatFileSize renders n bytes in human-readable form: "<n> B" below 1 KiB,
// otherwise 1024-based KB/MB/GB/TB with one decimal and no trailing ".0"
// (e.g. "3.5 MB", "4 MB").  Sizes <= 0 render as "".
func FormatFileSize(n int64) string {
	if n <= 0 {
		return ""
	}
	if n < 1024 {
		return strconv.FormatInt(n, 10) + " B"
	}
	units := []string{"KB", "MB", "GB", "TB"}
	val := float64(n)
	ui := -1
	for val >= 1024 && ui < len(units)-1 {
		val /= 1024
		ui++
	}
	s := strconv.FormatFloat(val, 'f', 1, 64)
	s = strings.TrimSuffix(s, ".0")
	return s + " " + units[ui]
}
