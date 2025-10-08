package commands

import (
	"fmt"
	"strings"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

type HyprDirection string

func (this HyprDirection) String() string {
	return string(this)
}

var HyprDirections = hyprDirections{
	None:  "-",
	Up:    "u",
	Down:  "d",
	Left:  "l",
	Right: "r",
}

type hyprDirections struct {
	None  HyprDirection
	Up    HyprDirection
	Down  HyprDirection
	Left  HyprDirection
	Right HyprDirection
}

func (this hyprDirections) Parse(input string) (HyprDirection, error) {
	var found HyprDirection
	var err error

	switch strings.ToLower(input) {
	case "u":
		found = this.Up
	case "d":
		found = this.Down
	case "l":
		found = this.Left
	case "r":
		found = this.Right
	default:
		err = fmt.Errorf("%s is invalid direction", input)
	}

	return found, err
}

func (this hyprDirections) All() []HyprDirection {
	return []HyprDirection{this.Up, this.Down, this.Left, this.Right}
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

type ResizeParam interface {
	String() string
	isResizeParam() // descriminator
}

var ResizeParams = resizeParams{}

type resizeParams struct {
}

func (_ resizeParams) Relative(x, y int) ResizeParam {
	return &realativePixel{x, y}
}

func (_ resizeParams) Exact(x, y int) ResizeParam {
	return &exactPixel{x, y}
}

type realativePixel struct {
	x, y int
}

func (this realativePixel) String() string {
	return fmt.Sprintf("%d %d", this.x, this.y)
}

func (this realativePixel) isResizeParam() {}

type exactPixel struct {
	x, y int
}

func (this exactPixel) String() string {
	return fmt.Sprintf("exact %d %d", this.x, this.y)
}

func (this exactPixel) isResizeParam() {}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

type ModKey string

func (this ModKey) String() string {
	return string(this)
}

var ModKeys = modkeys{
	Super:    "SuperAll",
	SuperAlt: "SUPER_ALT",
}

type modkeys struct {
	Super    ModKey
	SuperAlt ModKey
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

type KeyState string

func (this KeyState) String() string {
	return string(this)
}

var KeyStates = keyStates{
	Up:     "up",
	Down:   "down",
	Repeat: "repeat",
}

type keyStates struct {
	Up     KeyState
	Down   KeyState
	Repeat KeyState
}
