package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func check[T comparable](t *testing.T, want, got T, msg ...any) {
	t.Helper()
	if want != got {
		t.Errorf("%v: want %v, got %v", msg, want, got)
	}
}

func noError(t *testing.T, err error, msg ...any) {
	t.Helper()
	if err != nil {
		t.Fatalf("%v: %v", msg, err)
	}
}

func setXdg(t *testing.T, root string) {
	t.Setenv("HOME", filepath.Join(root, "home"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(root, "data"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(root, "cache"))
	t.Setenv("XDG_RUNTIME_DIR", filepath.Join(root, "runtime"))
}

func TestAppDirsFromEnvironment(t *testing.T) {
	root := t.TempDir()
	setXdg(t, root)

	dirs, err := AppDirs()
	noError(t, err)

	check(t, Dirs{
		Config:  filepath.Join(root, "config", AppName),
		Data:    filepath.Join(root, "data", AppName),
		State:   filepath.Join(root, "state", AppName),
		Cache:   filepath.Join(root, "cache", AppName),
		Runtime: filepath.Join(root, "runtime", AppName),
	}, dirs)
}

func TestAppDirsDefaultsIgnoreRelativeValues(t *testing.T) {
	root := t.TempDir()
	setXdg(t, root)
	home := filepath.Join(root, "home")

	for _, env := range []string{"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "XDG_CACHE_HOME"} {
		t.Setenv(env, "relative/path")
	}

	dirs, err := AppDirs()
	noError(t, err)

	check(t, filepath.Join(home, ".config", AppName), dirs.Config)
	check(t, filepath.Join(home, ".local", "share", AppName), dirs.Data)
	check(t, filepath.Join(home, ".local", "state", AppName), dirs.State)
	check(t, filepath.Join(home, ".cache", AppName), dirs.Cache)
}

func TestEnsureAppDirsCreatesPrivateDirectories(t *testing.T) {
	root := t.TempDir()
	setXdg(t, root)

	dirs, err := EnsureAppDirs()
	noError(t, err)

	for _, dir := range dirs.All() {
		info, err := os.Stat(dir)
		noError(t, err, dir)
		check(t, true, info.IsDir(), dir)
		check(t, os.FileMode(0o700), info.Mode().Perm(), dir)
	}

	// A second call leaves the existing directories alone.
	_, err = EnsureAppDirs()
	noError(t, err)
}

func TestOmarchyPluginDir(t *testing.T) {
	root := t.TempDir()
	setXdg(t, root)

	dir, err := OmarchyPluginDir("some.plugin")
	noError(t, err)
	check(t, filepath.Join(root, "config", "omarchy", "plugins", "some.plugin"), dir)

	_, err = OmarchyPluginDir("")
	check(t, true, errors.Is(err, ErrConfig), "empty id error")
}
