package model

import "fmt"

type MotionCommand struct {
	Name string
}

func (this MotionCommand) String() string {
	return fmt.Sprintf("MotionCommand[%s]", this.Name)
}

var NoOpCommand = MotionCommand{
	Name: "noop",
}

// /////////////////////////////////////////////////////////////////////////////

var MotionCommands = motionCommands{
	Window: windowMotionCommands{
		Focus: focusWindowMotionCommands{
			Up:    MotionCommand{Name: "window.focus.up"},
			Down:  MotionCommand{Name: "window.focus.down"},
			Left:  MotionCommand{Name: "window.focus.left"},
			Right: MotionCommand{Name: "window.focus.right"},
		},
		Move: moveWindowMotionCommands{
			Up:    MotionCommand{Name: "window.move.up"},
			Down:  MotionCommand{Name: "window.move.down"},
			Left:  MotionCommand{Name: "window.move.left"},
			Right: MotionCommand{Name: "window.move.right"},
		},
	},
}

type motionCommands struct {
	commands []MotionCommand
	Window   windowMotionCommands
}

func (this motionCommands) Find(name string) MotionCommand {
	found := NoOpCommand

	for _, command := range this.commands {
		if command.Name == name {
			found = command
		}
	}

	return found
}

type windowMotionCommands struct {
	Focus focusWindowMotionCommands
	Move  moveWindowMotionCommands
}

type focusWindowMotionCommands struct {
	Up    MotionCommand
	Down  MotionCommand
	Left  MotionCommand
	Right MotionCommand
}

type moveWindowMotionCommands struct {
	Up    MotionCommand
	Down  MotionCommand
	Left  MotionCommand
	Right MotionCommand
}

func init() {
	MotionCommands.commands = []MotionCommand{
		MotionCommands.Window.Focus.Up, MotionCommands.Window.Focus.Down, MotionCommands.Window.Focus.Left, MotionCommands.Window.Focus.Right,
		MotionCommands.Window.Move.Up, MotionCommands.Window.Move.Down, MotionCommands.Window.Move.Left, MotionCommands.Window.Move.Right,
	}

	// // Window
	// newMotionCommand("window.focus.up", "w", "f", "i")
	// newMotionCommand("window.focus.down", "w", "f", "k")
	// newMotionCommand("window.focus.left", "w", "f", "j")
	// newMotionCommand("window.focus.right", "w", "f", "l")
	// newMotionCommand("window.focus.find", "w", "f", "f")

	// newMotionCommand("window.move.up", "w", "m", "i")
	// newMotionCommand("window.move.down", "w", "m", "k")
	// newMotionCommand("window.move.left", "w", "m", "j")
	// newMotionCommand("window.move.right", "w", "m", "l")
	// newMotionCommand("window.move.cancel", "w", "m", "c")
	// newMotionCommand("window.move.done", "w", "m", "<enter>")

	// newMotionCommand("window.close", "w", "m", "i")

	// // Browser

	// newMotionCommand("browser.tab.left", "b", "t", "j")
	// newMotionCommand("browser.tab.right", "b", "t", "l")
	// newMotionCommand("browser.tab.close", "b", "t", "c")

	// newMotionCommand("browser.tab.search", "b", "t", "f")

	// // Editor

	// newMotionCommand("editor.tab.left", "e", "t", "j")
	// newMotionCommand("editor.tab.right", "e", "t", "l")

	// newMotionCommand("editor.tab.close", "e", "t", "c")
	// newMotionCommand("editor.tab.search", "e", "t", "f")

	// newMotionCommand("editor.word.up", "e", "w", "i")
	// newMotionCommand("editor.word.down", "e", "w", "k")
	// newMotionCommand("editor.word.left", "e", "w", "j")
	// newMotionCommand("editor.word.right", "e", "w", "l")

	// newMotionCommand("editor.navigate.back", "e", "n", "j")
	// newMotionCommand("editor.navigate.forward", "e", "n", "l")
	// newMotionCommand("editor.navigate.end", "e", "n", "e")

	// newMotionCommand("window.pane.up", "w", "p", "i")
	// newMotionCommand("window.pane.down", "w", "p", "k")
	// newMotionCommand("window.pane.left", "w", "p", "j")
	// newMotionCommand("window.pane.right", "w", "p", "l")

	// newMotionCommand("editor.open.file", "e", "o", "f")
	// newMotionCommand("editor.open.terminal", "e", "o", "t")

	// newMotionCommand("editor.edit.undo", "e", "e", "u")
	// newMotionCommand("editor.edit.redo", "e", "e", "r")
	// newMotionCommand("editor.edit.copy", "e", "e", "c")
	// newMotionCommand("editor.edit.paste", "e", "e", "p")

	// newMotionCommand("editor.clipboard.show", "e", "c", "s")
	// newMotionCommand("editor.clipboard.remove", "e", "c", "r")
	// newMotionCommand("window.clipboard.backward", "w", "c", "j")
	// newMotionCommand("window.clipboard.forward", "w", "c", "l")

	// newMotionCommand("editor.find", "e", "f")
	// newMotionCommand("editor.select.next", "e", "s", "n")
	// newMotionCommand("window.select.all", "e", "s", "a")
	// newMotionCommand("window.select.clear", "e", "s", "c")
}
