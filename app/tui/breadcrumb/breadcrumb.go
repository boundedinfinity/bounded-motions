package breadcrumb

import (
	"fmt"
	"go-motions/tui/utils"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type BreadCrumb struct {
	items          []fmt.Stringer
	delimiter      string
	itemStyle      lipgloss.Style
	delimiterStyle lipgloss.Style
	frameStyle     lipgloss.Style
}

func New() *BreadCrumb {
	return &BreadCrumb{
		items:          []fmt.Stringer{},
		delimiter:      ">",
		itemStyle:      defaultItemStyle(),
		delimiterStyle: defaultDelimterStyle(),
		frameStyle:     defaultFrameStyle(),
	}
}

func (this BreadCrumb) Items(items ...fmt.Stringer) BreadCrumb {
	return utils.SetAndReturn(this, &this.items, items)
}

func (this BreadCrumb) Delimiter(delimiter string) BreadCrumb {
	return utils.SetAndReturn(this, &this.delimiter, delimiter)
}

func (this BreadCrumb) ItemStyle(style lipgloss.Style) BreadCrumb {
	return utils.SetAndReturn(this, &this.itemStyle, style)
}

func (this BreadCrumb) DelimiterStyle(style lipgloss.Style) BreadCrumb {
	return utils.SetAndReturn(this, &this.delimiterStyle, style)
}

func (this BreadCrumb) FrameStyle(style lipgloss.Style) BreadCrumb {
	return utils.SetAndReturn(this, &this.frameStyle, style)
}

func (_ BreadCrumb) Init() tea.Cmd {
	return nil
}

func (this *BreadCrumb) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case BreadCrumbUpdateMessage:
		this.items = msg.Items
	}

	return this, nil
}

func (this BreadCrumb) View() string {
	var items []string

	for _, item := range this.items {
		items = append(items, this.itemStyle.Render(item.String()))
	}

	delimiter := this.delimiterStyle.Render(this.delimiter)

	return strings.Join(items, delimiter)
}

// https://www.w3schools.com/colors/colors_picker.asp
var (
	_FG_COLOR = "#d9d9e5ff"
)

func defaultItemStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(_FG_COLOR))
}

func defaultDelimterStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(_FG_COLOR)).
		PaddingLeft(1).PaddingRight(1)
}

func defaultFrameStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(_FG_COLOR))
}
