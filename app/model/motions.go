package model

import (
	"fmt"
)

//go:generate go run internal/gen-motions.go .

type Motion struct {
	Value string
}

func (this Motion) String() string {
	return fmt.Sprintf("MotionCommand[%s]", this.Value)
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

func (this motions) Find(name string) (Motion, bool) {
	var found Motion
	var ok bool

	for _, motion := range this.All {
		if motion.Value == name {
			found = motion
			ok = true
			break
		}
	}

	return found, ok
}

func (this motions) MustFind(name string) Motion {
	found, ok := this.Find(name)

	if !ok {
		panic(fmt.Errorf("invalid motion: %s", name))
	}

	return found
}
