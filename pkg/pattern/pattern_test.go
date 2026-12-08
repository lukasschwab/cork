package pattern_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lukasschwab/cork/pkg/pattern"
	"github.com/peterldowns/testy/assert"
)

func TestGetStaticPrefix(t *testing.T) {
	wd, err := os.Getwd()
	assert.Nil(t, err)

	cases := map[string]string{
		// ABSOLUTE CASES
		// Absolute, no wildcard
		"/":      "/",
		"/inter": "/inter",
		// Absolute wildcard
		"/*":       "/",
		"/pre*":    "/",
		"/pre*suf": "/",
		"/*suf":    "/",
		// Absolute wildcard with intermediates
		"/inter/*":       "/inter",
		"/inter/pre*":    "/inter",
		"/inter/pre*suf": "/inter",
		"/inter/*suf":    "/inter",
		"/inter/?.go":    "/inter",
		"/inter/[ab].go": "/inter",

		// Local, no wildcard
		"inter": filepath.Join(wd, "inter"),
		// Local wildcard
		"./*":       wd,
		"*":         wd,
		"./pre*":    wd,
		"pre*":      wd,
		"./pre*suf": wd,
		"pre*suf":   wd,
		"./*suf":    wd,
		"*suf":      wd,
		// Local wildcard with intermediates
		"./inter/*":       filepath.Join(wd, "inter"),
		"inter/*":         filepath.Join(wd, "inter"),
		"./inter/pre*":    filepath.Join(wd, "inter"),
		"inter/pre*":      filepath.Join(wd, "inter"),
		"./inter/pre*suf": filepath.Join(wd, "inter"),
		"inter/pre*suf":   filepath.Join(wd, "inter"),
		"./inter/*suf":    filepath.Join(wd, "inter"),
		"inter/*suf":      filepath.Join(wd, "inter"),
	}

	for input, expected := range cases {
		t.Run(input, func(t *testing.T) {
			if strings.HasPrefix(input, "/") {
				input = filepath.VolumeName(wd) + filepath.FromSlash(input)
				expected = filepath.VolumeName(wd) + filepath.FromSlash(expected)
			}
			p, err := pattern.FromString(input)
			assert.Nil(t, err)
			res := p.StaticPrefixPath()
			assert.Equal(t, expected, res)
		})
	}
}

func TestWatchRootUsesExistingAncestor(t *testing.T) {
	root := t.TempDir()
	for _, spec := range []string{"missing.txt", filepath.Join("missing", "*.go")} {
		p, err := pattern.FromString(filepath.Join(root, spec))
		if err != nil {
			t.Fatal(err)
		}
		got, err := p.WatchRoot()
		if err != nil || got != root {
			t.Fatalf("%s: WatchRoot() = %q, %v; want %q", spec, got, err, root)
		}
	}
}
