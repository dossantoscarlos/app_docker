package routers

import (
	"app_docker/internal/controller"
	"log"
	"net/http"
)

func Router(mux *http.ServeMux) {
	mux.HandleFunc("/hello", controller.Hello)

	log.Println("Routers initialized")
}
