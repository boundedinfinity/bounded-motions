package commands

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// https://wiki.hypr.land/Configuring/Using-hyprctl/#notify

var _ HyprCommand = &Notify{}

type Notify struct {
	Icon     NotifyIcon
	Duration time.Duration
	Color    NotifyColor
	Message  string
	Padding  int
}

func (this Notify) String() string {
	padding := strings.Repeat(" ", this.Padding)

	cmd := fmt.Sprintf(
		`notify %s %d "rgb(%s)" "%s%s%s"`,
		this.Icon,
		this.Duration.Milliseconds(),
		this.Color,
		padding, this.Message, padding,
	)
	return cmd
}

func (_ Notify) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Notify
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommandResult = &NotifyResult{}

type NotifyResult struct {
}

func (this NotifyResult) String() string {
	return "HyprCommandResult[NotifyResult]"
}

func (_ NotifyResult) hyprCommandResult() {}

func parseNotify(input string) (*NotifyResult, error) {
	var result NotifyResult
	var err error

	return &result, err
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

type NotifyIcon int

func (this NotifyIcon) String() string {
	return strconv.Itoa(int(this))
}

var NotifyIcons = notifyIcons{
	NONE:     -1,
	WARNING:  0,
	INFO:     1,
	HINT:     2,
	ERROR:    3,
	CONFUSED: 4,
	OK:       5,
}

type notifyIcons struct {
	NONE     NotifyIcon
	WARNING  NotifyIcon
	INFO     NotifyIcon
	HINT     NotifyIcon
	ERROR    NotifyIcon
	CONFUSED NotifyIcon
	OK       NotifyIcon
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// https://www.rapidtables.com/web/color/RGB_Color.html

type NotifyColor string

func (this NotifyColor) String() string {
	return string(this)
}

var NotifyColors = notifyColors{
	Black:   "000000",
	White:   "FFFFFF",
	Red:     "FF0000",
	Lime:    "00FF00",
	Blue:    "0000FF",
	Yellow:  "FFFF00",
	Cyan:    "00FFFF",
	Magenta: "FF00FF",
	Silver:  "C0C0C0",
	Gray:    "808080",
	Maroon:  "800000",
	Olive:   "808000",
	Green:   "008000",
	Purple:  "800080",
	Teal:    "008080",
	Navy:    "000080",
}

type notifyColors struct {
	Black   NotifyColor
	White   NotifyColor
	Red     NotifyColor
	Lime    NotifyColor
	Blue    NotifyColor
	Yellow  NotifyColor
	Cyan    NotifyColor
	Magenta NotifyColor
	Silver  NotifyColor
	Gray    NotifyColor
	Maroon  NotifyColor
	Olive   NotifyColor
	Green   NotifyColor
	Purple  NotifyColor
	Teal    NotifyColor
	Navy    NotifyColor
}

func (_ notifyColors) Rgb(color string) NotifyColor {
	return NotifyColor(color)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// https://wiki.hypr.land/Configuring/Using-hyprctl/#notify

var _ HyprCommand = &DismissNotify{}

type DismissNotify struct {
	Count int
}

func (this DismissNotify) String() string {
	return fmt.Sprintf("dismissnotify %d", this.Count)
}

func (_ DismissNotify) hyprCommand() HyprCommandType {
	return HyprCommandTypes.DismissNotify
}
