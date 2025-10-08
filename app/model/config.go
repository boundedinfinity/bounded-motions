package model

import (
	"encoding/json"
	"fmt"
	"os"
)

////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

func LoadKeyBindings(config ConfigJson, binding *KeyBinding) error {
	return walkConfig(config.Keybindings, nil, binding)
}

func walkConfig(c KeyBindingJson, p, b *KeyBinding) error {
	b.Name = c.Name
	b.Key = c.Key
	b.Expanded = c.Expanded

	if p != nil {
		b.Parent = p
		p.Children = append(p.Children, b)
	}

	if c.Motion != "" {
		if motion, ok := Motions.Find(c.Motion); ok {
			b.Motion = motion
		} else {
			return fmt.Errorf("invalid motion: %s", b.Motion)
		}
	} else {
		b.Motion = Motions.Noop
	}

	if c.Next == "" && len(c.Children) == 0 {
		b.Next = b.Parent
	}

	for _, child := range c.Children {
		n := &KeyBinding{}
		walkConfig(child, b, n)
	}

	if b.Expanded {
		b.WalkUp(func(kb *KeyBinding) bool {
			kb.Expanded = true
			return true
		})
	}

	return nil
}

func LoadConfig(path string, config *ConfigJson) error {
	data, err := os.ReadFile(path)

	if err != nil {
		return err
	}

	if err := json.Unmarshal(data, &config); err != nil {
		return err
	}

	return nil
}

////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

type ConfigJson struct {
	Keybindings KeyBindingJson   `json:"key-binding"`
	Style       ConfigJsonStyles `json:"style"`
}

type ConfigJsonStyles struct {
	NavigationBox    ConfigJsonStyle `json:"navigation-box"`
	NavigationPath   ConfigJsonStyle `json:"navigation-path"`
	NavigationOption ConfigJsonStyle `json:"navigation-option"`
}

type ConfigJsonStyle struct {
	ForegroundColor string `json:"foreground-color"`
	Padding         int    `json:"padding"`
	Margin          int    `json:"margin"`
}

type KeyBindingJson struct {
	Name     string           `json:"name"`
	Key      string           `json:"key"`
	Expanded bool             `json:"expanded"`
	Children []KeyBindingJson `json:"children"`
	Motion   string           `json:"motion"`
	Next     string           `json:"next"`
}
