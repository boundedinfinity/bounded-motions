package commands

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &FocusCurrentOrLast{}

type FocusCurrentOrLast struct{}

func (this FocusCurrentOrLast) String() string {
	return "dispatch focuscurrentorlast"
}

func (_ FocusCurrentOrLast) hyprCommand() HyprCommandType {
	return HyprCommandTypes.FocusCurrentOrLast
}
