package vscode

type workbench struct {
	Explorer   workbenchExplorer
	Extentions workbenchExtentions
	Action     workbenchAction
}

type workbenchAction struct{}

func (_ workbenchAction) NavigateBack() VsCodeCommand {
	return &genericCommand{Command: "workbench.action.navigateBack"}
}

func (_ workbenchAction) NavigateForward() VsCodeCommand {
	return &genericCommand{Command: "workbench.action.navigateForward"}
}

func (_ workbenchAction) NavigateToLastEditLocation() VsCodeCommand {
	return &genericCommand{Command: "workbench.action.navigateToLastEditLocation"}
}

type workbenchExtentions struct {
	Actions extentionActions
}

type extentionActions struct{}

func (_ extentionActions) FocusExtensionsView() VsCodeCommand {
	return &genericCommand{Command: "workbench.extensions.action.focusExtensionsView"}
}

type workbenchExplorer struct {
	FileView fileView
}

type fileView struct{}

func (_ fileView) Focus() VsCodeCommand {
	return &genericCommand{Command: "workbench.explorer.fileView.focus"}
}
