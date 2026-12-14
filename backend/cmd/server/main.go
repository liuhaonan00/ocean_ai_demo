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
	router := app.Router()
	if root := os.Getenv("WEB_ROOT"); root != "" {
		router.StaticFile("/", root+"/index.html")
		router.Static("/assets", root+"/assets")
	}
	srv := &http.Server{
		Addr:              net.JoinHostPort("127.0.0.1", port),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("Ocean http://%s/ (SQLite %s)", srv.Addr, path)
	log.Fatal(srv.ListenAndServe())
}
