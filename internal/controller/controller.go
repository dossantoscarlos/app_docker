package controller

import "internal/domain/entities"

type User = entities.User

func UserAll() []User {
	return []User{
		{ID: 1, Name: "Alice"},
		{ID: 2, Name: "Bob"},
	}
}
