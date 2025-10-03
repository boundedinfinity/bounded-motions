package vscode

type VsCodeCommand interface {
	vsCodeCommand()
}

var _ VsCodeCommand = &genericCommand{}

type genericCommand struct {
	Command string `json:"command"`
}

func (_ genericCommand) vsCodeCommand() {}

var VsCodeCommands = vsCodeCommands{}

type vsCodeCommands struct {
	Editor    editor
	Terminal  terminal
	Workbench workbench
}
