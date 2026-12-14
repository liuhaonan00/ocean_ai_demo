package main

import (
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"ocean_ai_demo/backend/internal/console"
)

func main() {
	path := os.Getenv("DB_PATH")
	if path == "" {
		path = "../demo.db"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "18086"
	}
	gin.SetMode(gin.ReleaseMode)
	app, err := console.Open(path)
	if err != nil {
		log.Fatalf("open %s: %v", path, err)
	}
	defer app.Close()
	srv := &http.Server{
		Addr:              net.JoinHostPort("127.0.0.1", port),
		Handler:           app.Router(),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("API http://%s/api/v1 (SQLite %s)", srv.Addr, path)
	log.Fatal(srv.ListenAndServe())
}
