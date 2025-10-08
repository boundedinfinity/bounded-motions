package commands

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &FocusUrgentOrLast{}

type FocusUrgentOrLast struct{}

func (this FocusUrgentOrLast) String() string {
	return "dispatch focusurgentorlast"
}

func (_ FocusUrgentOrLast) hyprCommand() HyprCommandType {
	return HyprCommandTypes.FocusUrgentOrLast
}
