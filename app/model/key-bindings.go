package model

import (
	"slices"
	"strings"
)

////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// Binding
////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

type KeyBinding struct {
	Name     string
	Key      string
	Expanded bool
	Parent   *KeyBinding
	Children []*KeyBinding
	Motion   Motion
	Next     *KeyBinding
	Func     func() error
}

func (this *KeyBinding) ToggleExpanded() {
	this.Expanded = !this.Expanded
}

func (this *KeyBinding) addChild(binding *KeyBinding) {
	this.Children = append(this.Children, binding)
	binding.Parent = this
}

func (this *KeyBinding) NewChild(key, name string) *KeyBinding {
	new := &KeyBinding{
		Key:      key,
		Name:     name,
		Children: []*KeyBinding{},
	}

	this.addChild(new)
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

func (this *KeyBinding) Match(key string) (*KeyBinding, bool) {
	var found *KeyBinding
	var ok bool
	lc := strings.ToLower(key)

	for _, child := range this.Children {
		if lc == strings.ToLower(child.Key) {
			found = child
			ok = true
			break
		}
	}

	return found, ok
}

func (this *KeyBinding) Find(key string) (*KeyBinding, bool) {
	var found *KeyBinding

	matcher := func(key string) func(*KeyBinding) bool {
		lc := strings.ToLower(key)
		return func(binding *KeyBinding) bool {
			if lc == strings.ToLower(binding.Key) {
				found = binding
				return false
			}

			return true
		}
	}

	this.WalkDown(matcher(key))

	return found, found != nil
}
