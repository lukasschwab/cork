package cork

import (
	"github.com/lukasschwab/cork/pkg/event"
	"github.com/lukasschwab/cork/pkg/filter"
)

type Action struct {
	Filters  []filter.Func
	Callback func(e event.Event)
}

func (a *Action) handle(e event.Event) {
	if filter.All(a.Filters...)(e) {
		a.Callback(e)
	}
}
