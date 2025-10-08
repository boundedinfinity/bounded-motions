package commands

import (
	"fmt"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &MoveCursor{}

type MoveCursor struct {
	X int
	Y int
}

func (this MoveCursor) String() string {
	text := fmt.Sprintf("dispatch movecursor %d %d", this.X, this.Y)
	return text
}

func (_ MoveCursor) hyprCommand() HyprCommandType {
	return HyprCommandTypes.MoveCursor
}
