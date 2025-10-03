package vscode

type editor struct {
	Action editorAction
}

type editorAction struct {
}

func (_ editorAction) MoveLinesDownAction() VsCodeCommand {
	return &genericCommand{Command: "editor.action.moveLinesDownAction"}
}

func (_ editorAction) MoveLinesUpAction() VsCodeCommand {
	return &genericCommand{Command: "editor.action.moveLinesUpAction"}
}

func (_ editorAction) MoveCarretLeftAction() VsCodeCommand {
	return &genericCommand{Command: "editor.action.moveCarretLeftAction"}
}

func (_ editorAction) MoveCarretCarretAction() VsCodeCommand {
	return &genericCommand{Command: "editor.action.moveCarretRightAction"}
}
