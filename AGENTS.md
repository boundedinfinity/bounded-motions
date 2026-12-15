# AGENTS.md

Guidance for coding agents working in this repository.

## What this is

Bounded Motions is a modal, vim-like key-sequence navigator for a Hyprland desktop. A tree of key bindings (e.g. `w` → `f` → `i` = "window focus up") is defined in `config.json`. A Bubble Tea TUI walks that tree, and the leaf nodes fire **motions**, which are translated into Hyprland IPC commands. `motions.md` and `keybindings.drawio` are design notes for the intended binding tree.

## Layout

- `app/` holds the Go module (module name `go-motions`, Go 1.22). All Go commands run from here.
- `app/config/` owns every path under `$XDG_CONFIG_HOME` (`config.ConfigHome`, `config.OmarchyPluginDir`, and so on). It also owns the application's own XDG directories: `config.AppDirs`/`config.EnsureAppDirs` give `bounded-motions/` under the config, data, state, cache and runtime base directories. The root command creates them (mode 0700) before any subcommand runs. Don't read `XDG_CONFIG_HOME` anywhere else.
- `app/gui/` defines the toolkit-independent `gui.Gui` interface, with `gui.Detect`/`gui.New`. Each UI toolkit gets its own sub-package. `app/gui/quickshell/` embeds the Omarchy shell (Quickshell) overlay plugin `bounded-motions.gui` (`plugin/`: `manifest.json`, `Gui.qml`). This is the popup pinned below the bar, laid out from `docs/gui.drawio`. The QML imports Omarchy's `qs.Commons`/`qs.Ui`, so it must run inside `omarchy-shell` as a plugin, not as a standalone Quickshell instance. `bounded-motions gui install|open|toggle|close` writes the embedded files to `~/.config/omarchy/plugins/bounded-motions.gui`, runs `omarchy plugin enable`, and summons or hides the popup over `omarchy-shell` IPC. The installed manifest gets a `revision` field (a hash of the embedded files) that the QML `revision()` function returns. `omarchy-shell` keeps serving previously loaded plugin QML from memory even after a rescan, so when the revision it reports doesn't match, the binary runs `omarchy restart shell` (about 7s). `just start` runs `gui open`. Super+N toggles the popup through `{ panel = "bounded-motions.gui" }` in `~/.config/hypr/bindings.lua`, and Esc closes it.
- `config.json` (repo root) is the single source of key bindings and TUI styles. The Go app reads it.

## Commands

The generated files (`*.gen.go`) are gitignored, so **run code generation before building or testing**:

```sh
just generate                 # = cd app && go generate ./...
```

From `app/`:

```sh
go build ./cmd/bounded-motions
go run ./cmd/bounded-motions tui     # must run from app/: config path is hardcoded as ./../config.json
go test ./hypr/... ./model/... ./tui/... ./vscode/...
go test ./tui/colors -run TestParseRgb/contains_a   # single subtest
just delve-tui                # headless dlv on :2345 (the VS Code task/launch config attaches to it)
staticcheck ./...             # config in app/staticcheck.conf (ST1003, ST1006 disabled)
```

Avoid `go build ./...` and `go test ./...` from `app/`. The root package (`app/*.go`: `ta.go`, `pdf.go`) is scratch code with no `main`, so those commands fail. Target the subpackages instead.

Known state at the time of writing: `hypr/events` fails `go vet` (`%s` used with bool args in `Sprintf`), which breaks `go test` for that package, and `TestParseRgb` in `tui/colors` fails. The root `just debug-tui` recipe calls a recipe (`debug`) that doesn't exist in `app/Justfile`.

## Architecture

**Running the app requires a live Hyprland session.** The IPC sockets are found at `$XDG_RUNTIME_DIR/hypr/$HYPRLAND_INSTANCE_SIGNATURE/`. Commands go to `.socket.sock`, which opens one connection per command and reads until EOF with a 200ms deadline. Events come in on the event socket.

How a keypress becomes a Hyprland action:

1. `cmd/bounded-motions/tui.go` (cobra `tui` subcommand) loads `config.json` into `model.ConfigJson`. `model.LoadKeyBindings` then turns it into a `*model.KeyBinding` tree with `Parent`, `Children`, `Next` and `Motion` links. A leaf with no `next` returns to its parent.
2. Motion strings in the config (e.g. `"window.focus.up"`) must match the generated `model.Motions` set. The list lives in the `all` string inside `model/internal/gen-motions.go`. To add a motion, edit that list and re-run `go generate`. The generator also writes `model.Motions.<PascalName>` constants. The colors in `tui/colors` are generated the same way.
3. `tui/` is a Bubble Tea program (breadcrumb, simplelist and other sub-views) that navigates the tree. It holds the `*hypr.Hypr` and forwards hypr events, results and errors into the screen.
4. `hypr.Hypr` is a channel-driven actor. `Start(ctx)` runs a select loop over its command, event, raw-result and error channels and republishes on the exported `EventOutCh`, `CommandOutCh` and `ErrOutCh`. `WriteMotion` maps a `model.Motion` to a `commands.HyprCommand` in a switch in `hypr/command.go`. **A new motion does nothing until a case is added there.**
5. `hypr/commands/` has one file per hyprctl command or dispatcher. Each implements `HyprCommand` (`String()` gives the wire text, plus an unexported discriminator method). Commands that return output also need a case in `commands.ParseResult` in `0_command.go`. `hypr/events/` parses the event-socket lines into typed `HyprEvent`s the same way (the `Parse` switch in `event.go`).

`vscode/` is early work on driving VS Code through the vscode-remote-control extension over a websocket. Nothing calls it yet.

## Conventions

- Methods use `this` as the receiver name, and `_` for unused receivers. This is why staticcheck ST1006 is disabled.
- Enum-like sets are package-level struct vars, e.g. `commands.HyprCommandTypes.KillActive` and `commands.HyprDirections.Up`.
- Indentation follows `.editorconfig`.
