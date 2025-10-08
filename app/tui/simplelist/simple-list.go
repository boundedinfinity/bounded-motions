package simplelist

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func New() *SimpleList {
	return NewWithConfig(Config{
		Sep: "\n",
	})
}

func NewWithConfig(config Config) *SimpleList {
	m := &SimpleList{
		Items:  []ListItem{},
		Config: config,
	}

	if m.Config.Sep == "" {
		m.Config.Sep = "\n"
	}

	return m
}

type Config struct {
	Sep string
}

type SimpleList struct {
	Items  []ListItem
	Config Config
}

func (_ SimpleList) Init() tea.Cmd {
	return nil
}

func (this *SimpleList) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case ListItemMsg:
		this.Items = msg.Items
	}

	return this, nil
}

func (this SimpleList) View() string {
	var items []string

	for _, item := range this.Items {
		items = append(items, fmt.Sprintf("- %s", item.String()))
	}

	return strings.Join(items, this.Config.Sep)
}

type ListItem fmt.Stringer

type ListItemMsg struct {
	Items []ListItem
}

func NewMsg(items []ListItem) ListItemMsg {
	return ListItemMsg{Items: items}
}
