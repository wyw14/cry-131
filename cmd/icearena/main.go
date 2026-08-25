package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"icearena/internal/api"
	"icearena/internal/service"
)

func main() {
	address := flag.String("address", "127.0.0.1:21231", "HTTP listen address")
	dataDir := flag.String("data", filepath.Join("var", "icearena"), "persistent data directory")
	webRoot := flag.String("web", "web", "web asset directory")
	flag.Parse()
	if err := run(*address, *dataDir, *webRoot); err != nil {
		log.Fatal(err)
	}
}

func run(address, dataDir, webRoot string) error {
	runtime, err := service.NewRuntime(dataDir)
	if err != nil {
		return err
	}
	recoverContext, cancelRecover := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelRecover()
	if err := runtime.Recover(recoverContext); err != nil {
		return fmt.Errorf("recover runtime: %w", err)
	}
	server := &http.Server{Addr: address, Handler: api.NewServer(runtime, webRoot).Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	serveError := make(chan error, 1)
	go func() {
		serveError <- server.ListenAndServe()
	}()
	select {
	case err := <-serveError:
		if err != nil && err != http.ErrServerClosed {
			return err
		}
	case <-stop:
	}
	if err := runtime.SaveRuntime(); err != nil {
		return fmt.Errorf("save runtime: %w", err)
	}
	shutdownContext, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	return server.Shutdown(shutdownContext)
}
