package event

func (this events) All() []Event {
	return []Event{
		this.Motion,
		this.Window.Name,
		this.Window.Minimize,
		this.Window.Maximize,
		this.Window.Normalize,
		this.Window.Stop,
		this.Window.Kill,

		this.Window.Focus.Up,
		this.Window.Focus.Down,
		this.Window.Focus.Left,
		this.Window.Focus.Right,

		this.Window.Swap.Up,
		this.Window.Swap.Down,
		this.Window.Swap.Left,
		this.Window.Swap.Right,

		this.Pane.Focus.Up,
		this.Pane.Focus.Down,
		this.Pane.Focus.Left,
		this.Pane.Focus.Right,

		this.Pane.Swap.Up,
		this.Pane.Swap.Down,
		this.Pane.Swap.Left,
		this.Pane.Swap.Right,

		this.Tab.Focus.Up,
		this.Tab.Focus.Down,
		this.Tab.Focus.Left,
		this.Tab.Focus.Right,

		this.Tab.Swap.Up,
		this.Tab.Swap.Down,
		this.Tab.Swap.Left,
		this.Tab.Swap.Right,
	}
}
