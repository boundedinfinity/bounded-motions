// Package quickshell hosts the Bounded Motions popup as an Omarchy shell
// (Quickshell) plugin.
//
// The popup's QML imports Omarchy's shell modules (qs.Commons, qs.Ui), so it
// has to run inside the omarchy-shell process as a plugin rather than as a
// standalone Quickshell instance. The plugin files are compiled into the
// binary and written to the Omarchy plugin directory (see
// [config.OmarchyPluginDir]).
//
// omarchy-shell notices changes there and rescans, but keeps serving the
// previously loaded QML from memory. Install therefore compares the revision
// the shell reports with the embedded one and restarts the shell when they
// differ.
package quickshell

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go-motions/config"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// PluginID is the plugin id from plugin/manifest.json.
const PluginID = "bounded-motions.gui"

//go:embed plugin
var pluginFiles embed.FS

// Quickshell manages the popup plugin inside omarchy-shell.
type Quickshell struct{}

func New() *Quickshell {
	return &Quickshell{}
}

// Location returns the directory omarchy-shell loads the plugin from.
func (_ Quickshell) Location() (string, error) {
	return config.OmarchyPluginDir(PluginID)
}

// Install writes the embedded plugin into Location, enables it in the
// Omarchy shell configuration, and makes sure the running shell has loaded
// this revision, restarting the shell if it has not. Files whose content is
// unchanged are left alone. It reports whether any file was written or
// removed.
func (this Quickshell) Install() (bool, error) {
	dir, err := this.Location()
	if err != nil {
		return false, err
	}

	changed, err := writePlugin(dir)
	if err != nil {
		return changed, err
	}

	// Idempotent: adds the id to shell.json's plugins list only when missing.
	if out, err := exec.Command("omarchy", "plugin", "enable", PluginID).CombinedOutput(); err != nil {
		return changed, fmt.Errorf("omarchy plugin enable %s: %w: %s", PluginID, err, strings.TrimSpace(string(out)))
	}

	return changed, ensureLoaded()
}

// Open installs the plugin if needed and shows the popup. payloadJson is
// passed to the QML open() function; "" opens it with its current content.
func (this Quickshell) Open(payloadJson string) error {
	if _, err := this.Install(); err != nil {
		return err
	}

	return summon(payloadJson)
}

// Toggle shows the popup when hidden and hides it when shown.
func (_ Quickshell) Toggle() error {
	return shellCall("toggle", PluginID, "")
}

// Close hides the popup.
func (_ Quickshell) Close() error {
	return shellCall("hide", PluginID)
}

// //////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

func writePlugin(dir string) (bool, error) {
	changed := false

	// An older setup symlinked the plugin directory into the repository.
	// Replace the link with a real directory owned by this binary.
	if info, err := os.Lstat(dir); err == nil && info.Mode()&fs.ModeSymlink != 0 {
		if err := os.Remove(dir); err != nil {
			return false, err
		}
		changed = true
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return changed, err
	}

	root, err := fs.Sub(pluginFiles, "plugin")
	if err != nil {
		return changed, err
	}

	wanted := map[string]bool{}

	revision, err := Revision()
	if err != nil {
		return changed, err
	}

	err = fs.WalkDir(root, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || path == "." {
			return err
		}

		target := filepath.Join(dir, filepath.FromSlash(path))
		wanted[target] = true

		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}

		data, err := fs.ReadFile(root, path)
		if err != nil {
			return err
		}

		if path == "manifest.json" {
			if data, err = withRevision(data, revision); err != nil {
				return err
			}
		}

		if current, err := os.ReadFile(target); err == nil && bytes.Equal(current, data) {
			return nil
		}

		changed = true
		return os.WriteFile(target, data, 0o644)
	})

	if err != nil {
		return changed, err
	}

	// Drop files from earlier versions that are no longer embedded.
	err = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || path == dir || wanted[path] {
			return err
		}

		changed = true

		if err := os.RemoveAll(path); err != nil {
			return err
		}

		if entry.IsDir() {
			return filepath.SkipDir
		}

		return nil
	})

	return changed, err
}

func summon(payloadJson string) error {
	out, err := exec.Command("omarchy-shell", "shell", "summon", PluginID, payloadJson).CombinedOutput()
	if err != nil {
		return fmt.Errorf("omarchy-shell shell summon %s: %w: %s", PluginID, err, strings.TrimSpace(string(out)))
	}

	if result := strings.TrimSpace(string(out)); result != "ok" {
		return fmt.Errorf("omarchy-shell shell summon %s: %s", PluginID, result)
	}

	return nil
}

func shellCall(args ...string) error {
	args = append([]string{"shell"}, args...)
	out, err := exec.Command("omarchy-shell", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("omarchy-shell %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}

	return nil
}

// withRevision adds a "revision" field to the manifest. The shell hands the
// manifest to the plugin on every load, so the QML revision() function can
// report which build the shell is running.
func withRevision(manifest []byte, revision string) ([]byte, error) {
	var fields map[string]any
	if err := json.Unmarshal(manifest, &fields); err != nil {
		return nil, fmt.Errorf("plugin/manifest.json: %w", err)
	}

	fields["revision"] = revision

	data, err := json.MarshalIndent(fields, "", "  ")
	if err != nil {
		return nil, err
	}

	return append(data, '\n'), nil
}

// Revision is a content hash of the embedded plugin files.
func Revision() (string, error) {
	hash := sha256.New()

	err := fs.WalkDir(pluginFiles, "plugin", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}

		data, err := pluginFiles.ReadFile(path)
		if err != nil {
			return err
		}

		fmt.Fprintf(hash, "%s\x00%d\x00", path, len(data))
		hash.Write(data)
		return nil
	})

	if err != nil {
		return "", err
	}

	return hex.EncodeToString(hash.Sum(nil))[:16], nil
}

// ensureLoaded restarts omarchy-shell when it is not running the embedded
// revision of the plugin, then waits for the restarted shell to load it.
func ensureLoaded() error {
	want, err := Revision()
	if err != nil {
		return err
	}

	if loadedRevision() == want {
		return nil
	}

	fmt.Fprintf(os.Stderr, "Restarting omarchy-shell to load %s revision %s\n", PluginID, want)

	if out, err := exec.Command("omarchy", "restart", "shell").CombinedOutput(); err != nil {
		return fmt.Errorf("omarchy restart shell: %w: %s", err, strings.TrimSpace(string(out)))
	}

	deadline := time.Now().Add(20 * time.Second)

	for {
		got := loadedRevision()
		if got == want {
			return nil
		}

		if time.Now().After(deadline) {
			return fmt.Errorf("omarchy-shell did not load %s revision %s (reports %q)", PluginID, want, got)
		}

		time.Sleep(200 * time.Millisecond)
	}
}

// loadedRevision returns the revision the running shell reports for the
// plugin, or "" when the shell or the plugin is not loaded.
func loadedRevision() string {
	out, err := exec.Command("omarchy-shell", "shell", "call", PluginID, "revision", "").Output()
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(out))
}
