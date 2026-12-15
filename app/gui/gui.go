// Package gui shows the Bounded Motions popup through whichever desktop UI
// toolkit is available. Each toolkit lives in its own sub-package and
// implements [Gui]; Quickshell (the Omarchy shell) is the only one so far.
package gui

import (
	"go-motions/gui/quickshell"
	"os/exec"

	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	ErrGui   = errorer.New("gui")
	errGuiFn = errorer.Func(ErrGui)
)

// Gui is a desktop UI toolkit that can host the popup.
type Gui interface {
	// Install puts the popup's files where the toolkit loads them from and
	// makes sure the toolkit is running them. It reports whether anything
	// on disk changed.
	Install() (bool, error)

	// Location is where Install puts the popup's files.
	Location() (string, error)

	// Open installs the popup if needed and shows it. payloadJson is handed
	// to the popup; "" opens it with its current content.
	Open(payloadJson string) error

	// Toggle shows the popup when hidden and hides it when shown.
	Toggle() error

	// Close hides the popup.
	Close() error
}

var _ Gui = quickshell.New()

type Kind string

var Kinds = struct {
	Quickshell Kind // Omarchy shell plugin
	None       Kind
}{
	Quickshell: "quickshell",
	None:       "none",
}

// Detect reports which supported UI toolkit is available.
func Detect() Kind {
	if _, err := exec.LookPath("omarchy-shell"); err == nil {
		return Kinds.Quickshell
	}

	return Kinds.None
}

// New returns the Gui for kind.
func New(kind Kind) (Gui, error) {
	switch kind {
	case Kinds.Quickshell:
		return quickshell.New(), nil
	default:
		return nil, errGuiFn("unsupported UI toolkit: %q", kind)
	}
}
