package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	ErrConfig   = errorer.New("config")
	errConfigFn = errorer.Func(ErrConfig)
)

// AppName names the application's directory inside each XDG base directory.
const AppName = "bounded-motions"

// //////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// XDG base directories
// https://specifications.freedesktop.org/basedir-spec/latest/
// //////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

// ConfigHome returns $XDG_CONFIG_HOME, or ~/.config.
func ConfigHome() (string, error) {
	return baseDir("XDG_CONFIG_HOME", ".config")
}

// DataHome returns $XDG_DATA_HOME, or ~/.local/share.
func DataHome() (string, error) {
	return baseDir("XDG_DATA_HOME", ".local", "share")
}

// StateHome returns $XDG_STATE_HOME, or ~/.local/state.
func StateHome() (string, error) {
	return baseDir("XDG_STATE_HOME", ".local", "state")
}

// CacheHome returns $XDG_CACHE_HOME, or ~/.cache.
func CacheHome() (string, error) {
	return baseDir("XDG_CACHE_HOME", ".cache")
}

// RuntimeHome returns $XDG_RUNTIME_DIR. The spec gives it no default, so
// when it is unset this falls back to a per-user directory under the system
// temporary directory.
func RuntimeHome() (string, error) {
	if dir := os.Getenv("XDG_RUNTIME_DIR"); filepath.IsAbs(dir) {
		return dir, nil
	}

	return filepath.Join(os.TempDir(), fmt.Sprintf("%s-%d", AppName, os.Getuid())), nil
}

// baseDir returns the value of env when it is an absolute path, and
// otherwise the default under the home directory. The spec says relative
// values are invalid and must be ignored.
func baseDir(env string, fallback ...string) (string, error) {
	if dir := os.Getenv(env); filepath.IsAbs(dir) {
		return dir, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", errConfigFn("%s is unset and the home directory is unknown: %w", env, err)
	}

	return filepath.Join(append([]string{home}, fallback...)...), nil
}

// //////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// Bounded Motions directories
// //////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

// Dirs are the application's own directories, one inside each XDG base
// directory.
type Dirs struct {
	Config  string // $XDG_CONFIG_HOME/bounded-motions: user configuration
	Data    string // $XDG_DATA_HOME/bounded-motions: data that should be kept
	State   string // $XDG_STATE_HOME/bounded-motions: logs, history, last state
	Cache   string // $XDG_CACHE_HOME/bounded-motions: data that can be regenerated
	Runtime string // $XDG_RUNTIME_DIR/bounded-motions: sockets, pid files
}

// All returns the directories in a fixed order.
func (this Dirs) All() []string {
	return []string{this.Config, this.Data, this.State, this.Cache, this.Runtime}
}

// AppDirs returns the application's directories without creating them.
func AppDirs() (Dirs, error) {
	var dirs Dirs

	bases := []struct {
		target *string
		base   func() (string, error)
	}{
		{&dirs.Config, ConfigHome},
		{&dirs.Data, DataHome},
		{&dirs.State, StateHome},
		{&dirs.Cache, CacheHome},
		{&dirs.Runtime, RuntimeHome},
	}

	for _, b := range bases {
		base, err := b.base()
		if err != nil {
			return dirs, err
		}

		*b.target = filepath.Join(base, AppName)
	}

	return dirs, nil
}

// EnsureAppDirs creates any of the application's directories that do not
// exist yet, readable only by the user as the spec requires, and returns
// them. Existing directories are left as they are.
func EnsureAppDirs() (Dirs, error) {
	dirs, err := AppDirs()
	if err != nil {
		return dirs, err
	}

	for _, dir := range dirs.All() {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return dirs, errConfigFn("create %s: %w", dir, err)
		}
	}

	return dirs, nil
}

// //////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// Omarchy
// //////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

// OmarchyDir returns Omarchy's user configuration directory,
// $XDG_CONFIG_HOME/omarchy.
func OmarchyDir() (string, error) {
	home, err := ConfigHome()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, "omarchy"), nil
}

// OmarchyPluginDir returns the directory omarchy-shell loads the user
// plugin with the given id from, $XDG_CONFIG_HOME/omarchy/plugins/<id>.
func OmarchyPluginDir(id string) (string, error) {
	if id == "" {
		return "", errConfigFn("empty Omarchy plugin id")
	}

	dir, err := OmarchyDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, "plugins", id), nil
}
