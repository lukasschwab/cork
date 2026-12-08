package cork_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lukasschwab/cork/pkg/cork"
	"github.com/lukasschwab/cork/pkg/event"
	"github.com/lukasschwab/cork/pkg/filter"
	"github.com/lukasschwab/cork/pkg/pattern"
)

func TestWatchRoutesRecursiveChangesAndAtomicReplacement(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "nested")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(path string) {
		t.Helper()
		if err := os.WriteFile(path, []byte("content"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	literal := filepath.Join(root, "README.md")
	write(literal)

	watchPattern := func(path string) pattern.Pattern {
		t.Helper()
		p, err := pattern.FromString(path)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	glob := watchPattern(filepath.Join(root, "*", "*.go"))
	readme := watchPattern(literal)
	got := make(chan event.Event, 16)
	w := cork.Watcher{Paths: []pattern.Pattern{glob, readme}}
	for _, p := range w.Paths {
		w.Actions = append(w.Actions, cork.Action{
			Filters:  []filter.Func{p.Filter()},
			Callback: func(e event.Event) { got <- e },
		})
	}
	if err := w.Watch(); err != nil {
		t.Fatal(err)
	}
	defer w.Stop()

	goFile := filepath.Join(dir, "main.go")
	write(goFile)
	staging := filepath.Join(root, "staging")
	write(staging)
	if err := os.Rename(staging, literal); err != nil {
		t.Fatal(err)
	}

	pending := map[string]bool{filepath.Base(goFile): true, filepath.Base(literal): true}
	timeout := time.NewTimer(10 * time.Second)
	defer timeout.Stop()
	for len(pending) > 0 {
		select {
		case e := <-got:
			base := filepath.Base(e.Path)
			if (base != "main.go" && base != "README.md") || e.Flags == 0 {
				t.Fatalf("unexpected event: %+v", e)
			}
			delete(pending, base)
		case <-timeout.C:
			t.Fatalf("missing events: %v", pending)
		}
	}
}
