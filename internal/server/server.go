package server

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func Run(ctx context.Context, router http.Handler, httpAddr string) {
	server := &http.Server{
		Addr:    httpAddr,
		Handler: router,
	}

	go func() {
		log.Printf("Server started on %s", httpAddr)

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("The server caught a sad one:", err)
		}
	}()

	quit := make(chan os.Signal, 1)

	signal.Notify(
		quit,
		syscall.SIGINT,
		syscall.SIGTERM,
	)

	defer signal.Stop(quit)

	<-quit
	log.Println("Shutting down server...")

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced shutdown:", err)
	}

	log.Println("Server stopped")
}
