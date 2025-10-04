package model

import (
	"slices"
	"strings"
)

type KeyState interface {
	Name() string
	Description() string
	Next() []KeyState
	Matches(key string) bool
	Update(key string) (MotionCommand, KeyState)
}

var _ KeyState = &NavDirectionalState{}

type NavDirectionalState struct {
	name        string
	description string
	key         string
	parent      KeyState
	children    []KeyState
}

func (this NavDirectionalState) Name() string {
	return this.name
}

func (this NavDirectionalState) Description() string {
	return this.description
}

func (this NavDirectionalState) Next() []KeyState {
	return this.children
}

func (this NavDirectionalState) Matches(key string) bool {
	for _, child := range this.children {
		if child.Matches(key) {
			return true
		}
	}
	return false
}

func (this NavDirectionalState) Update(key string) (MotionCommand, KeyState) {
	motionCommand := NoOpCommand
	var keyState KeyState = &this

	for _, child := range this.children {
		if child.Matches(key) {
			motionCommand, keyState = child.Update(key)
		}
	}

	return motionCommand, keyState
}

//////////////////////////////////////////////////////////////////////////////////////

func NewDirectionalState(name, description, key string, parent KeyState, up, down, left, right MotionCommand) KeyState {
	return &NavDirectionalState{
		name:        name,
		description: description,
		key:         key,
		parent:      parent,
		children: []KeyState{
			&CommandState{name: "up", key: "i", command: up},
			&CommandState{name: "down", key: "k", command: down},
			&CommandState{name: "left", key: "j", command: left},
			&CommandState{name: "right", key: "l", command: right},
			&CommandState{name: "back", key: "q", command: NoOpCommand},
		},
	}
}

//////////////////////////////////////////////////////////////////////////////////////

var _ KeyState = &CommandState{}

type CommandState struct {
	key         string
	parent      KeyState
	name        string
	description string
	command     MotionCommand
}

func (this CommandState) Name() string {
	return this.name
}

func (this CommandState) Description() string {
	return this.description
}

func (this CommandState) Next() []KeyState {
	return []KeyState{}
}

func (this CommandState) Matches(key string) bool {
	return this.key == key
}

func (this CommandState) Update(key string) (MotionCommand, KeyState) {
	return this.command, this.parent
}

//////////////////////////////////////////////////////////////////////////////////////
// Config
//////////////////////////////////////////////////////////////////////////////////////

type KeyBindingJson struct {
	Name     string           `json:"name"`
	Key      string           `json:"key"`
	Expanded bool             `json:"expanded"`
	Children []KeyBindingJson `json:"children"`
}

//////////////////////////////////////////////////////////////////////////////////////
// Binding
//////////////////////////////////////////////////////////////////////////////////////

type KeyBinding struct {
	Name     string
	Key      string
	Expanded bool
	Parent   *KeyBinding
	Children []*KeyBinding
}

func (this *KeyBinding) ToggleExpanded() {
	this.Expanded = !this.Expanded
}

func (this *KeyBinding) AddChild(binding *KeyBinding) {
	this.Children = append(this.Children, binding)
	binding.Parent = this
}

func (this *KeyBinding) NewChild(key, name string) *KeyBinding {
	new := &KeyBinding{
		Key:      key,
		Name:     name,
		Children: []*KeyBinding{},
	}

	this.AddChild(new)
	return new
}

func (this *KeyBinding) WalkDown(fn func(*KeyBinding) bool) bool {
	if fn == nil {
		return false
	}

	if !fn(this) {
		return false
	}

	for _, child := range this.Children {
		if !child.WalkDown(fn) {
			return false
		}
	}

	return true
}

func (this *KeyBinding) WalkUp(fn func(*KeyBinding) bool) bool {
	if fn == nil {
		return false
	}

	if !fn(this) {
		return false
	}

	if this.Parent != nil {
		if !this.Parent.WalkUp(fn) {
			return false
		}
	}

	return true
}

func (this *KeyBinding) Path() []*KeyBinding {
	found := []*KeyBinding{}

	this.WalkUp(func(kb *KeyBinding) bool {
		found = append(found, kb)
		return true
	})

	slices.Reverse(found)
	return found
}

func (this *KeyBinding) MatchChild(key string) (*KeyBinding, bool) {
	var found *KeyBinding
	var ok bool

	for _, child := range this.Children {
		if key == child.Key {
			found = child
			ok = true
			break
		}
	}

	return found, ok
}

func (this *KeyBinding) Find(keys ...string) (*KeyBinding, bool) {
	var found *KeyBinding

	matcher := func(key string) func(*KeyBinding) bool {
		lcKey := strings.ToLower(key)
		return func(binding *KeyBinding) bool {
			if lcKey == strings.ToLower(binding.Key) {
				found = binding
				return false
			}

			return true
		}
	}

	for _, key := range keys {
		if !this.WalkDown(matcher(key)) {
			break
		}
	}

	return found, found != nil
}

func (this *KeyBinding) Matches(keys ...string) bool {
	_, ok := this.Find(keys...)
	return ok
}

//////////////////////////////////////////////////////////////////////////////////////
// Utilities
//////////////////////////////////////////////////////////////////////////////////////

func LoadKeyBindings(config ConfigJson, binding *KeyBinding) error {
	result := walkConfig(config.Keybindings, nil)
	*binding = *result

	return nil
}

func walkConfig(c KeyBindingJson, p *KeyBinding) *KeyBinding {
	b := &KeyBinding{
		Name:     c.Name,
		Key:      c.Key,
		Expanded: c.Expanded,
	}

	if p != nil {
		b.Parent = p
		p.Children = append(p.Children, b)
	}

	if b.Expanded {
		b.WalkUp(func(kb *KeyBinding) bool {
			kb.Expanded = true
			return true
		})
	}

	for _, child := range c.Children {
		walkConfig(child, b)
	}

	return b
}
