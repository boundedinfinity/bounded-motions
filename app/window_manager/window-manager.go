package window_manager

import (
	"context"
	"go-motions/event"

	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	ErrWindowManager   = errorer.New("window_manager")
	errWindowManagerFn = errorer.Func(ErrWindowManager)
)

type WindowManager interface {
	Start() error
	OnEvent(context.Context, chan event.Event, chan error)
}

func NewWindowManager() (WindowManager, error) {
	var wm WindowManager = nil
	var err error

	switch detectWindowManager() {
	case Kinds.Hyprland:
		wm = &hyperlandWindowManager{}
	default:
		err = errWindowManagerFn("unable to determine window manager")
	}

	err = wm.Start()

	return wm, err
}
