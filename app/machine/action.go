package machine

import "slices"

type Action struct {
	Name string
	Run  func() error
}

func (this Action) Matches(name string) bool {
	return this.Name == name
}

func ActionMatches(name string) func(action Action) bool {
	return func(action Action) bool {
		return action.Matches(name)
	}
}

type Actions []Action

func (this *Actions) Add(action Action) {
	if !slices.ContainsFunc(*this, ActionMatches(action.Name)) {
		*this = append(*this, action)
	}
}

func (this *Actions) Remove(action Action) {
	*this = slices.DeleteFunc(*this, ActionMatches(action.Name))
}
