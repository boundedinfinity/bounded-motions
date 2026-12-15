package window_manager

import (
	"context"
	"fmt"
	"go-motions/event"
	"sync"
)

var _ WindowManager = &hyperlandWindowManager{}

type hyperlandWindowManager struct {
	wg *sync.WaitGroup
}

// Start implements [WindowManager].
func (h *hyperlandWindowManager) Start() error {
	panic("unimplemented")
}

// OnEvent implements [WindowManager].
func (h *hyperlandWindowManager) OnEvent(ctx context.Context, events chan event.Event, errs chan error) {
	h.wg.Go(func() {
		select {
		case <-ctx.Done():
			return
		case event := <-events:
			fmt.Print(event)
		}
	})
}
