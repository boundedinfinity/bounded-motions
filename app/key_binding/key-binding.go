package key_binding

import (
	"go-motions/event"
	"slices"
	"strings"
)

type KeyBinding struct {
	Keys  []string
	Event event.Event
}

func (this KeyBinding) Match(key string) bool {
	var ok bool

	if slices.Contains(this.Keys, strings.ToLower(key)) {
		ok = true
	}

	return ok
}
