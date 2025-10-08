package tui

import (
	"go-motions/hypr/commands"
	"go-motions/hypr/events"
	"go-motions/tui/breadcrumb"
	"go-motions/tui/simplelist"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type screen struct {
	tui            *tui
	width          int
	height         int
	bindingPath    *breadcrumb.BreadCrumb
	bindingOptions *simplelist.SimpleList
}

func (this screen) Init() tea.Cmd {
	this.bindingPath.Update(newBindingPath(this.tui.current)())
	this.bindingOptions.Update(newBindingOption(this.tui.current))

	return nil
}

func (this screen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		key.Matches(msg)

		switch key := msg.String(); key {
		case "ctrl+c", "q":
			cmds = append(cmds, tea.Quit)
			this.tui.quitting = true

		default:
			if found, ok := this.tui.current.Match(key); ok {
				this.tui.hypr.WriteMotion(found.Motion)

				if found.Next != nil {
					this.tui.current = found.Next
				} else {
					this.tui.current = found
				}

				_, cmd := this.bindingPath.Update(newBindingPath(this.tui.current)())
				cmds = append(cmds, cmd)
				_, cmd = this.bindingOptions.Update(newBindingOption(this.tui.current))
				cmds = append(cmds, cmd)
			}
		}
	case tea.WindowSizeMsg:
		// calcWidth := func(p int) int {
		// 	return int(float32(this.width) * float32(p/100))
		// }

		this.height = msg.Height
		this.width = msg.Width
		// this.navigationBoxStyle.Width(calcWidth(this.width))
		this.tui.navigationBoxStyle.Width(this.width)
		this.tui.loaded = true
	case error:
		// TODO
	case events.HyprEvent:

	case commands.HyprCommandResult:

	}

	return this, tea.Batch(cmds...)
}

func (this screen) View() string {
	var s string

	if this.tui.quitting {
		return s
	}

	if !this.tui.loaded {
		return "loading..."
	}

	s = this.tui.navigationBoxStyle.Render(
		lipgloss.JoinHorizontal(
			lipgloss.Left,
			this.tui.navigationPathStyle.Render(this.bindingPath.View()),
			this.tui.navigationOptionStyle.Render(this.bindingOptions.View()),
		),
	)

	return s
}
