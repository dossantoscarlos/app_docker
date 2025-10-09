package main

import (
	"app_docker/internal/infra/routers"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	routers.Router(mux)

	go func() {
		_, err := http.Get("http://localhost:8080/hello")
		if err == nil {
			log.Println("Server running on port 8080")
		}
	}()

	if err := http.ListenAndServe(":8080", mux); err != nil {
		panic(err)
	}

}
