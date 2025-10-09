package entities

type User struct {
	Id       int      `json:"id"`
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	Password Password `json:"password"`
}

func NewUser(id int, name string, email string, password Password) *User {
	return &User{
		Id:       id,
		Name:     name,
		Email:    email,
		Password: password,
	}
}
