package commands

import (
	"fmt"
	"strconv"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &MoveCursorToCorner{}

type MoveCursorToCorner struct {
	Target MoveCursorToCornerTarget
}

func (this MoveCursorToCorner) String() string {
	text := fmt.Sprintf("dispatch movecursortocorner %s", this.Target)

	return text
}

func (_ MoveCursorToCorner) hyprCommand() HyprCommandType {
	return HyprCommandTypes.MoveCursorToCorner
}

type MoveCursorToCornerTarget int

func (this MoveCursorToCornerTarget) String() string {
	return strconv.Itoa(int(this))
}

var MoveCursorToCornerTargets = moveCursorToCornerTargets{
	BottomLeft:  0,
	BottomRight: 1,
	TopRight:    2,
	TopLeft:     3,
}

type moveCursorToCornerTargets struct {
	BottomLeft  MoveCursorToCornerTarget
	BottomRight MoveCursorToCornerTarget
	TopRight    MoveCursorToCornerTarget
	TopLeft     MoveCursorToCornerTarget
}
