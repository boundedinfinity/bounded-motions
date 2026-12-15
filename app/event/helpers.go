package event

type focusableEvents struct {
	Name Event
	leftRighEvents
	filterableEvents
}

type directionalEvents struct {
	Up    Event
	Down  Event
	Left  Event
	Right Event
}

type leftRighEvents struct {
	Left  Event
	Right Event
}

type filterableEvents struct {
	Filter Event
}

type MinMaxNormal struct {
	Minimize  Event
	Maximize  Event
	Normalize Event
}
