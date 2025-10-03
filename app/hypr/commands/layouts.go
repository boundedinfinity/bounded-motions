package commands

// /////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &Layouts{}

type Layouts struct{}

func (this Layouts) String() string {
	return "layouts"
}

func (_ Layouts) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Layouts
}
