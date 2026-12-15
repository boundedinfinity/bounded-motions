package machine

import (
	"go-motions/event"
	"go-motions/key_binding"
)

type State struct {
	Event       event.Event
	KeyBindings []key_binding.KeyBinding
	Next        map[event.Event]*State
	Actions     []Action
}

func (this *State) OnKeyPress(key string) (*State, bool) {
	for _, binding := range this.KeyBindings {
		if binding.Match(key) {
			if next, ok := this.Next[binding.Event]; ok {
				return next.OnEvent(binding.Event)
			}
		}
	}

	return this, false
}

func (this *State) OnEvent(event event.Event) (*State, bool) {
	var ok bool

	if next, ok := this.Next[event]; ok {
		return next, ok
	}

	return this, ok
}
