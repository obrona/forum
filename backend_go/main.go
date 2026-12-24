package main

import (
	"context"
	"log"
	"net/http"

	"backend_go/api"
	"backend_go/db"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal(err)
	}

	if err := db.InitDB(context.Background()); err != nil {
		log.Fatal(err)
	}
	defer db.CloseDB()

	if err := http.ListenAndServe("127.0.0.1:8000", api.InitAPI()); err != nil {
		log.Print(err)
	}
}
