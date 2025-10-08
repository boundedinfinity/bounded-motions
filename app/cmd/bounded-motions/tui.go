package main

import (
	"context"
	"errors"
	"fmt"
	"go-motions/hypr"
	"go-motions/model"
	"go-motions/tui"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/spf13/cobra"
)

var tuiCommand = &cobra.Command{
	Use:  "tui",
	RunE: execTui,
}

func init() {
	rootCommand.AddCommand(tuiCommand)
}

func execTui(cmd *cobra.Command, args []string) error {
	wg := &sync.WaitGroup{}
	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, os.Interrupt, syscall.SIGTERM)
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error)

	go func() {
		<-signalCh
		fmt.Println("Received shutdown signal")
		cancel()
	}()

	hs := hypr.New()

	var config model.ConfigJson
	if err := model.LoadConfig("./../config.json", &config); err != nil {
		return err
	}

	binding := &model.KeyBinding{}
	if err := model.LoadKeyBindings(config, binding); err != nil {
		return err
	}

	ts := tui.NewTui(config, binding, hs)

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := ts.Start(ctx); err != nil {
			errCh <- err
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := hs.Start(ctx); err != nil {
			errCh <- err
		}
	}()

	var errs []error

Loop:
	for {
		defer close(errCh)
		select {
		case <-ctx.Done():
			break Loop
		case err := <-errCh:
			errs = append(errs, err)
		}
	}

	wg.Wait()
	return errors.Join(errs...)
}

// wg.Add(1)
// go func() {
// 	defer wg.Done()
// 	for {
// 		select {
// 		case <-ctx.Done():
// 			return
// 		case err := <-hserver.ErrOutCh:
// 			fmt.Printf("    : %+v\n", err)
// 		case event := <-hserver.EventOutCh:
// 			fmt.Println(event)
// 		case result := <-hserver.CommandOutCh:
// 			fmt.Println(result)
// 		}
// 	}
// }()

// wg.Add(1)
// go func() {
// 	defer wg.Done()
// 	hserver.Write(&commands.Workspaces{})
// 	hserver.Write(&commands.Monitors{})
// 	hserver.Write(&commands.Version{})
// 	hserver.Write(&commands.ActiveWorkspace{})
// 	hserver.Write(&commands.ActiveWindow{})
// 	hserver.Write(&commands.Exec{Command: "open /tmp"})
// 	hserver.Write(&commands.Clients{})
// 	hserver.Write(&commands.Notify{
// 		Message:  "This is a test",
// 		Icon:     commands.NotifyIcons.INFO,
// 		Duration: 5 * time.Second,
// 		Padding:  10,
// 		Color:    commands.NotifyColors.Teal,
// 	})

// 	hserver.Write(commands.MoveFocus{
// 		Direction: commands.HyprDirections.Up,
// 	})
// }()
