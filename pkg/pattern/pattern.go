package pattern

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/lukasschwab/cork/pkg/event"
	"github.com/lukasschwab/cork/pkg/filter"
)

type Pattern string

func FromString(p string) (Pattern, error) {
	abs, err := filepath.Abs(string(p))
	if err != nil {
		return "", fmt.Errorf("can't make pattern absolute: %w", err)
	} else if _, err := filepath.Match(abs, ""); err != nil {
		return "", fmt.Errorf("absolute pattern isn't usable: %w", err)
	}
	return Pattern(abs), nil
}

func (p Pattern) Filter() filter.Func {
	pattern, err := filepath.Abs(string(p))
	if err != nil {
		panic(err)
	} else if _, err := filepath.Match(pattern, ""); err != nil {
		panic(fmt.Errorf("invalid pattern: %w", err))
	}

	// Notify reports real paths, whereas patterns can be relative to a symlink
	// (including macOS's /tmp and /var aliases).
	root, _ := p.WatchRoot()
	realRoot, _ := filepath.EvalSymlinks(root)
	return func(e event.Event) bool {
		// Pattern is valid: checked above.
		match, _ := filepath.Match(pattern, e.Path)
		if !match && realRoot != "" && realRoot != root {
			rel, err := filepath.Rel(realRoot, e.Path)
			if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				match, _ = filepath.Match(pattern, filepath.Join(root, rel))
			}
		}
		return match
	}
}

// StaticPrefixPath makes a best effort at getting a low, non-wildcard path to
// watch. The lower it is, the fewer superfluous events it'll receive.
func (p Pattern) StaticPrefixPath() string {
	if i := globIndex(string(p)); i != -1 {
		prefix, _ := filepath.Split(string(p)[:i])
		return filepath.Clean(prefix)
	}
	return string(p)
}

func globIndex(p string) int {
	// An escaped glob character is not a wildcard, but the escaped string is
	// not a literal directory name either. Watch its parent.
	meta := "*?["
	if filepath.Separator != '\\' {
		meta += `\`
	}
	return strings.IndexAny(p, meta)
}

// WatchRoot returns an existing directory from which to watch this pattern.
// Watch literal files through their parent to pick up deletion and replacement.
func (p Pattern) WatchRoot() (string, error) {
	dir := p.StaticPrefixPath()
	if globIndex(string(p)) == -1 {
		dir = filepath.Dir(dir)
	}
	for {
		info, err := os.Stat(dir)
		if err == nil && info.IsDir() {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if err != nil && (!os.IsNotExist(err) || parent == dir) {
			return "", err
		}
		if err == nil && parent == dir {
			return "", fmt.Errorf("%q is not a directory", dir)
		}
		dir = parent
	}
}
