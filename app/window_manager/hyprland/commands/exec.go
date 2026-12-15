package commands

import "fmt"

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// https://wiki.hypr.land/Configuring/Dispatchers/#list-of-dispatchers

var _ HyprCommand = &Exec{}

type Exec struct {
	Command string
}

func (this Exec) String() string {
	return fmt.Sprintf("dispatch command %s", this.Command)
}

func (_ Exec) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Exec
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommandResult = &ExecResult{}

type ExecResult struct {
}

func (_ ExecResult) String() string {
	return "exec []"
}

func (_ ExecResult) hyprCommandResult() {}

func parseExec(input string, i int) (*ExecResult, error) {
	var result ExecResult
	var err error

	return &result, err
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// https://wiki.hypr.land/Configuring/Dispatchers/#list-of-dispatchers

var _ HyprCommand = &Execr{}

type Execr struct {
	Command string
}

func (this Execr) String() string {
	return fmt.Sprintf("dispatch command %s", this.Command)
}

func (_ Execr) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Execr
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommandResult = &ExecrResult{}

type ExecrResult struct {
}

func (_ ExecrResult) String() string {
	return "execr []"
}

func (_ ExecrResult) hyprCommandResult() {}

func parserExec(input string, i int) (*ExecrResult, error) {
	var result ExecrResult
	var err error

	return &result, err
}
