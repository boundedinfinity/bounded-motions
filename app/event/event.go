package event

import (
	"strings"
)

type Event string

type EventDescriptor struct {
	Event       Event
	Description string
}

var Events = events{
	Motion: "motion",
	Window: windowEvents{
		Name:      "motion.window",
		Stop:      "motion.window.stop",
		Kill:      "motion.window.kill",
		Minimize:  "motion.window.minimize",
		Maximize:  "motion.window.maximize",
		Normalize: "motion.window.normalize",
		Focus: directionalEvents{
			Up:    "motion.window.focus.up",
			Down:  "motion.window.focus.down",
			Left:  "motion.window.focus.left",
			Right: "motion.window.focus.right",
		},
		Swap: directionalEvents{
			Up:    "motion.window.swap.up",
			Down:  "motion.window.swap.down",
			Left:  "motion.window.swap.left",
			Right: "motion.window.swap.right",
		},
	},
	Pane: paneEvents{
		Focus: directionalEvents{
			Up:    "motion.pane.focus.up",
			Down:  "motion.pane.focus.down",
			Left:  "motion.pane.focus.left",
			Right: "motion.pane.focus.right",
		},
		Swap: directionalEvents{
			Up:    "motion.pane.swap.up",
			Down:  "motion.pane.swap.down",
			Left:  "motion.pane.swap.left",
			Right: "motion.pane.swap.right",
		},
	},
	Tab: tabEvents{
		Focus: directionalEvents{
			Up:    "motion.tab.focus.up",
			Down:  "motion.tab.focus.down",
			Left:  "motion.tab.focus.left",
			Right: "motion.tab.focus.right",
		},
		Swap: directionalEvents{
			Up:    "motion.tab.swap.up",
			Down:  "motion.tab.swap.down",
			Left:  "motion.tab.swap.left",
			Right: "motion.tab.swap.right",
		},
	},
	Focusable: focusableEvents{
		Name:   "motion.focusable.focus",
		Left:   "motion.focusable.focus.left",
		Right:  "motion.focusable.focus.right",
		Filter: "motion.focusable.filter",
	},
	descriptors: map[Event]EventDescriptor{},
}

func init() {
	describe := func(event Event, description string) {
		Events.descriptors[event] = EventDescriptor{
			Event:       event,
			Description: description,
		}
	}

	describe(Events.Motion, "The top level motion")

	describe(Events.Window.Name, "Window motions")
	describe(Events.Window.Stop, "Stop the active window")
	describe(Events.Window.Kill, "Kill the active window")

	describe(Events.Window.Focus.Up, "Move focus to the window above")
	describe(Events.Window.Focus.Down, "Move focus to the window below")
	describe(Events.Window.Focus.Left, "Move focus to the window on the left")
	describe(Events.Window.Focus.Right, "Move focus to the window on the right")

	describe(Events.Window.Swap.Up, "Swap the active window with the window above")
	describe(Events.Window.Swap.Down, "Swap the active window with the window below")
	describe(Events.Window.Swap.Left, "Swap the active window with the window on the left")
	describe(Events.Window.Swap.Right, "Swap the active window with the window on the right")
	describe(Events.Window.Minimize, "Minimize the active window")
	describe(Events.Window.Maximize, "Maximize the active window")
	describe(Events.Window.Normalize, "Set the active window to it's normal size")

	describe(Events.Pane.Focus.Up, "Move focus to the pane above")
	describe(Events.Pane.Focus.Down, "Move focus to the pane below")
	describe(Events.Pane.Focus.Left, "Move focus to the pane on the left")
	describe(Events.Pane.Focus.Right, "Move focus to the pane on the right")

	describe(Events.Pane.Swap.Up, "Swap the active pane with the pane above")
	describe(Events.Pane.Swap.Down, "Swap the active pane with the pane below")
	describe(Events.Pane.Swap.Left, "Swap the active pane with the pane on the left")
	describe(Events.Pane.Swap.Right, "Swap the active pane with the pane on the right")

	describe(Events.Tab.Focus.Up, "Move focus to the tab above")
	describe(Events.Tab.Focus.Down, "Move focus to the tab below")
	describe(Events.Tab.Focus.Left, "Move focus to the tab on the left")
	describe(Events.Tab.Focus.Right, "Move focus to the tab on the right")

	describe(Events.Tab.Swap.Up, "Swap the active tab with the tab above")
	describe(Events.Tab.Swap.Down, "Swap the active tab with the tab below")
	describe(Events.Tab.Swap.Left, "Swap the active tab with the tab on the left")
	describe(Events.Tab.Swap.Right, "Swap the active tab with the tab on the right")
}

type events struct {
	Motion      Event
	Window      windowEvents
	Pane        paneEvents
	Tab         tabEvents
	Focusable   focusableEvents
	descriptors map[Event]EventDescriptor
}

func (this events) ParseOk(s string) (Event, bool) {
	var found Event
	var ok bool

	for _, current := range this.All() {
		if string(current) == strings.ToLower(s) {
			found = current
			ok = true
			break
		}
	}

	return found, ok
}

func (this events) DescriptorOk(event Event) (EventDescriptor, bool) {
	found, ok := this.descriptors[event]
	return found, ok
}

type windowEvents struct {
	Name  Event
	Focus directionalEvents
	Swap  directionalEvents
	Stop  Event
	Kill  Event
	MinMaxNormal
}

type paneEvents struct {
	Name  Event
	Focus directionalEvents
	Swap  directionalEvents
}

type tabEvents struct {
	Name  Event
	Focus directionalEvents
	Swap  directionalEvents
}
