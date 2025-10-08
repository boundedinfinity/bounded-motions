package commands

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommand = &Instances{}

type Instances struct{}

func (this Instances) String() string {
	return "instances"
}

func (_ Instances) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Instances
}
