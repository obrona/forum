package main

import (
	"context"
	"log"
	"net/http"

	"backend_go/api"
	"backend_go/db"
)

func main() {
	if err := db.InitDB(context.Background()); err != nil {
		log.Fatal(err)
	}
	defer db.CloseDB()

	if err := http.ListenAndServe(":8000", api.InitAPI()); err != nil {
		log.Print(err)
	}
}
