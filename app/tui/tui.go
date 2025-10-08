// Package tui https://github.com/charmbracelet/bubbletea/blob/main/examples/composable-views/main.go
package tui

import (
	"context"
	"fmt"
	"go-motions/hypr"
	"go-motions/model"
	"go-motions/tui/breadcrumb"
	"go-motions/tui/simplelist"
	"sync"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type tui struct {
	config                model.ConfigJson
	root                  *model.KeyBinding
	current               *model.KeyBinding
	hypr                  *hypr.Hypr
	screen                *screen
	navigationBoxStyle    lipgloss.Style
	navigationPathStyle   lipgloss.Style
	navigationOptionStyle lipgloss.Style
	quitting              bool
	loaded                bool
	wg                    *sync.WaitGroup
}

func NewTui(config model.ConfigJson, root *model.KeyBinding, hypr *hypr.Hypr) *tui {
	t := &tui{
		config:                config,
		root:                  root,
		current:               root,
		hypr:                  hypr,
		wg:                    &sync.WaitGroup{},
		navigationPathStyle:   newStyle(config.Style.NavigationPath),
		navigationOptionStyle: newStyle(config.Style.NavigationOption),
		navigationBoxStyle:    newStyle(config.Style.NavigationBox).BorderStyle(lipgloss.NormalBorder()),
		screen: &screen{
			bindingPath:    breadcrumb.New(),
			bindingOptions: simplelist.New(),
		},
	}

	t.screen.tui = t
	return t
}

func (this *tui) Start(ctx context.Context) error {
	this.wg.Add(1)
	go func() {
		defer this.wg.Done()

		for {
			if this.screen.tui == nil {
				continue
			}

			select {
			case <-ctx.Done():
				return
			case err := <-this.hypr.ErrOutCh:
				this.screen.Update(err)
			case event := <-this.hypr.EventOutCh:
				this.screen.Update(event)
			case result := <-this.hypr.CommandOutCh:
				this.screen.Update(result)
			}
		}
	}()

	program := tea.NewProgram(this.screen)

	if _, err := program.Run(); err != nil {
		return err
	}

	this.wg.Wait()
	return nil
}

// ///////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// Utilities
// ///////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// https://www.w3schools.com/colors/colors_picker.asp

func newStyle(jstyle model.ConfigJsonStyle) lipgloss.Style {
	style := lipgloss.NewStyle()

	if jstyle.ForegroundColor != "" {
		style.Foreground(lipgloss.Color(jstyle.ForegroundColor))
	}

	style.Margin(jstyle.Margin).Padding(jstyle.Padding)
	return style
}

func newBindingPath(binding *model.KeyBinding) tea.Cmd {
	var items []fmt.Stringer

	for _, part := range binding.Path() {
		items = append(items, &bindingPath{*part})
	}

	return breadcrumb.BreadCrumpUpdateCmd(items...)
}

type bindingPath struct {
	binding model.KeyBinding
}

func (this bindingPath) String() string {
	return fmt.Sprintf("%s (%s)", this.binding.Key, this.binding.Name)
}

func newBindingOption(binding *model.KeyBinding) simplelist.ListItemMsg {
	var items []simplelist.ListItem

	for _, child := range binding.Children {
		items = append(items, bindingOption{*child})
	}

	return simplelist.NewMsg(items)
}

type bindingOption struct {
	binding model.KeyBinding
}

func (this bindingOption) String() string {
	return fmt.Sprintf("%s (%s)", this.binding.Key, this.binding.Name)
}
