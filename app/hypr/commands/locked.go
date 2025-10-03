package commands

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &Locked{}

type Locked struct{}

func (this Locked) String() string {
	return "locked"
}

func (_ Locked) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Locked
}
