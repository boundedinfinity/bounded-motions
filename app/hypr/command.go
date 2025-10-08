package hypr

// https://wiki.hypr.land/Configuring/Using-hyprctl/

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"go-motions/hypr/commands"
	"go-motions/model"
	"io"
	"net"
	"strings"
	"time"
)

type commandRaw struct {
	Command commands.HyprCommand
	Text    string
}

func (this commandRaw) String() string {
	sep := strings.Repeat("=", 100)
	return fmt.Sprintf(`%s\n%s\n%s\n%s\n%s\n`, sep, this.Command, sep, this.Text, sep)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

func (this *Hypr) WriteMotion(motion model.Motion) {
	go func() {
		var raw commandRaw
		var err error

		switch motion {
		case model.Motions.Noop:
			// Nothing to do
		case model.Motions.WindowFocusUp:
			raw, err = this.WriteCommand(commands.MoveFocus{Direction: commands.HyprDirections.Up})
		case model.Motions.WindowFocusDown:
			raw, err = this.WriteCommand(commands.MoveFocus{Direction: commands.HyprDirections.Down})
		case model.Motions.WindowFocusLeft:
			raw, err = this.WriteCommand(commands.MoveFocus{Direction: commands.HyprDirections.Left})
		case model.Motions.WindowFocusRight:
			raw, err = this.WriteCommand(commands.MoveFocus{Direction: commands.HyprDirections.Right})
		case model.Motions.WindowClose:
			raw, err = this.WriteCommand(commands.KillActive{})
		default:
			return
		}

		if err != nil {
			this.errInCh <- err
		} else {
			this.commandRawCh <- raw
		}
	}()
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

func (this *Hypr) WriteCommand(cmd commands.HyprCommand) (commandRaw, error) {
	result := commandRaw{Command: cmd}
	fmt.Println(result.Command.String())

	path, err := this.getSocketPath(".socket.sock")

	if err != nil {
		return result, err
	}

	socket, err := net.Dial("unix", path)

	if err != nil {
		return result, err
	}

	defer socket.Close()

	reader := bufio.NewReader(socket)
	deadline := time.Now().Add(this.readDeadLine)

	var buf bytes.Buffer

	if err := socket.SetReadDeadline(deadline); err != nil {
		return result, err
	}

	if _, err := socket.Write([]byte(result.Command.String())); err != nil {
		return result, err
	}

	for {
		if line, err := reader.ReadString('\n'); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return result, err
		} else {
			buf.WriteString(line)
		}
	}

	result.Text = buf.String()
	return result, nil
}
