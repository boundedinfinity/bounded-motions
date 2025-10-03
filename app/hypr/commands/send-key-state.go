package commands

import (
	"fmt"
	"go-motions/hypr/model"
)

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &SendKeyState{}

type SendKeyState struct {
	ModKey model.ModKey
	Key    string
	State  model.KeyState
	Window model.HyprWindowId
}

func (this SendKeyState) String() string {
	return fmt.Sprintf("dispatch sendkeystate %s, %s, %s, %s", this.ModKey, this.Key, this.State, this.Window)
}

func (_ SendKeyState) hyprCommand() HyprCommandType {
	return HyprCommandTypes.SendKeyState
}
