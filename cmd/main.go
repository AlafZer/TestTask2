package main

import (
	"TestTask2/internal/app"
	"TestTask2/internal/config"
	"context"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	config.LoadConfig("./config.yaml")

	ctx, canc := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer canc()

	ap := &app.App{}

	err := ap.Start(ctx)
	if err != nil {
		panic(err)
	}

	os.Exit(0)
}
