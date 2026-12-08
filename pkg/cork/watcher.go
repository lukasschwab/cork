// Package cork is a file event handler.
package cork

import (
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"github.com/lukasschwab/cork/pkg/event"
	"github.com/lukasschwab/cork/pkg/filter"
	"github.com/lukasschwab/cork/pkg/pattern"
	"github.com/syncthing/notify"
)

// DefaultLatency is the window for coalescing changes to the same path.
const DefaultLatency = 200 * time.Millisecond

// Watcher for filesystem events. Configure it before calling Watch and do not
// modify its configuration while it is running.
type Watcher struct {
	Paths   []pattern.Pattern
	Filters []filter.Func
	Actions []Action

	mu     sync.Mutex
	events chan notify.EventInfo
	stop   chan struct{}
}

// Watch recursively watches the roots of w.Paths, filters events with w.Filters,
// and runs w.Actions in a background goroutine. Call Stop to release the watches.
func (w *Watcher) Watch() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.events != nil {
		return fmt.Errorf("watcher already running")
	}

	roots := make(map[string]bool)
	for _, p := range w.Paths {
		root, err := p.WatchRoot()
		if err != nil {
			return fmt.Errorf("find watch root for %q: %w", p, err)
		}
		roots[root] = true
	}

	// Notify uses non-blocking sends, so leave room for bursts during callbacks.
	events := make(chan notify.EventInfo, 1024)
	for root := range roots {
		if err := notify.Watch(filepath.Join(root, "..."), events, notify.All); err != nil {
			notify.Stop(events)
			return fmt.Errorf("watch %q: %w", root, err)
		}
	}

	w.events = events
	w.stop = make(chan struct{})
	go w.loop(events, w.stop)
	return nil
}

// Stop releases the watches and discards pending events. It does not wait for a
// callback already running. It is safe to call Stop more than once.
func (w *Watcher) Stop() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.events == nil {
		return
	}
	close(w.stop)
	notify.Stop(w.events)
	w.events = nil
}

func (w *Watcher) loop(events <-chan notify.EventInfo, stop <-chan struct{}) {
	for {
		select {
		case <-stop:
			return
		case first := <-events:
			if !w.batch(first, events, stop) {
				return
			}
		}
	}
}

func (w *Watcher) batch(first notify.EventInfo, events <-chan notify.EventInfo, stop <-chan struct{}) bool {
	timer := time.NewTimer(DefaultLatency)
	defer timer.Stop()

	paths := []string{first.Path()}
	flags := map[string]notify.Event{first.Path(): first.Event()}
	for {
		select {
		case <-stop:
			return false
		case e := <-events:
			path := e.Path()
			if _, seen := flags[path]; !seen {
				paths = append(paths, path)
			}
			flags[path] |= e.Event()
		case <-timer.C:
			for _, path := range paths {
				select {
				case <-stop:
					return false
				default:
					w.handle(event.Event{Path: path, Flags: flags[path]})
				}
			}
			return true
		}
	}
}

func (w *Watcher) handle(e event.Event) {
	if filter.All(w.Filters...)(e) {
		for _, a := range w.Actions {
			a.handle(e)
		}
	}
}
