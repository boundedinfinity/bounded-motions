package vscode

type terminal struct{}

func (_ terminal) Focus() VsCodeCommand {
	return &genericCommand{Command: "terminal.focus"}
}
