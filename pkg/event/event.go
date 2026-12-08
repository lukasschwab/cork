// Package event defines the filesystem events delivered by Cork.
package event

import "github.com/syncthing/notify"

// Event describes changes to one path in a batch of filesystem notifications.
type Event struct {
	Path  string
	Flags notify.Event // Bitmask of the portable notify events seen for Path.
}
