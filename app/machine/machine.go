package machine

import (
	"go-motions/event"
	"go-motions/window_manager"
)

func NewStateMachine(root *State, config StateMachineConfig, wm window_manager.WindowManager) *StateMachine {
	return &StateMachine{
		config:  config,
		root:    root,
		current: root,
		wm:      wm,
	}
}

type StateMachineConfig struct {
}

type StateMachine struct {
	config        StateMachineConfig
	root, current *State
	wm            window_manager.WindowManager
}

func (this *StateMachine) OnKeyPress(key string) error {
	for _, state := range this.current.Next {
		if next, ok := state.OnKeyPress(key); ok {
			this.current = next
			break
		}
	}

	return nil
}

func (this *StateMachine) OnEvent(event event.Event) error {
	for _, state := range this.current.Next {
		if next, ok := state.OnEvent(event); ok {
			this.current = next
			break
		}
	}

	return nil
}
