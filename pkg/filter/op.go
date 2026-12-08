package filter

import (
	"github.com/lukasschwab/cork/pkg/event"
	"github.com/syncthing/notify"
)

// TODO: consider exposing to the CLI.
func ByFlags(f notify.Event) Func {
	return func(e event.Event) bool {
		return e.Flags&f == f
	}
}
