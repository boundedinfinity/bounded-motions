package window_manager

import (
	"os"
	"runtime"
)

type Kind string

var Kinds = struct {
	Windows  Kind // Desktop Window Manager
	MacOS    Kind // Quartz Compositor
	Hyprland Kind
	Wayland  Kind // some other Wayland compositor
	X11      Kind
	None     Kind // tty / no graphical session / unknown OS
}{
	Windows:  "windows",
	MacOS:    "macos",
	Hyprland: "hyprland",
	Wayland:  "wayland",
	X11:      "x11",
	None:     "none",
}

// detectWindowManager reports which window manager this process is running under.
//
// Usage:
//
//	switch window_manager.detectWindowManager() {
//	case window_manager.Kinds.Hyprland:
//		// start hypr.Hypr
//	case window_manager.Kinds.Windows, window_manager.Kinds.MacOS:
//		// ...
//	default:
//		log.Fatalf("unsupported window manager: %s", window_manager.detectWindowManager())
//	}
func detectWindowManager() Kind {
	switch runtime.GOOS {
	case "windows":
		return Kinds.Windows
	case "darwin":
		return Kinds.MacOS
	case "linux", "freebsd", "openbsd", "netbsd", "dragonfly":
		return detectUnix()
	default:
		return Kinds.None
	}
}

// detectUnix handles Linux and the BSDs, which all run Wayland or X11.
func detectUnix() Kind {
	if os.Getenv("WAYLAND_DISPLAY") != "" || os.Getenv("XDG_SESSION_TYPE") == "wayland" {
		return Kinds.Wayland
	}
	if os.Getenv("DISPLAY") != "" || os.Getenv("XDG_SESSION_TYPE") == "x11" {
		return Kinds.X11
	}
	return Kinds.None
}
