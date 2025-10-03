package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"go-motions/hypr"
	"go-motions/hypr/commands"
	"go-motions/hypr/model"
)

func main() {
	wg := &sync.WaitGroup{}
	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, os.Interrupt, syscall.SIGTERM)
	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		<-signalCh
		fmt.Println("Received shutdown signal")
		cancel()
	}()

	hserver := hypr.New()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case err := <-hserver.ErrOutCh:
				fmt.Printf("    : %+v\n", err)
			case event := <-hserver.EventOutCh:
				fmt.Println(event)
			case result := <-hserver.CommandOutCh:
				fmt.Println(result)
			}
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		// hserver.Write(&commands.Workspaces{})
		// hserver.Write(&commands.Monitors{})
		// hserver.Write(&commands.Version{})
		// hserver.Write(&commands.ActiveWorkspace{})
		// hserver.Write(&commands.ActiveWindow{})
		// hserver.Write(&commands.Exec{Command: "open /tmp"})
		// hserver.Write(&commands.Clients{})
		hserver.Write(&commands.Notify{
			Message:  "This is a test",
			Icon:     commands.NotifyIcons.INFO,
			Duration: 5 * time.Second,
			Padding:  10,
			Color:    commands.NotifyColors.Teal,
		})

		hserver.Write(commands.MoveFocus{
			Direction: model.HyprDirections.Up,
		})
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := hserver.Start(ctx); err != nil {
			panic(err)
		}
	}()

	wg.Wait()
}
