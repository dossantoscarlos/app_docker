package controller

import "app_docker/internal/service"

func UserAll() []service.User {
	service := service.UserAll()
	return service
}
