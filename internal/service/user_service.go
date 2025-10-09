package service

import "app_docker/internal/domain/entities"

type User = entities.User

func UserAll() []User {
	return []User{}
}
