package case_use

import "app_docker/internal/domain/entities"

func AuthPassword(user entities.User) string {

	secret := "secret"

	if user.Password.VerifyHMAC(
		secret,
		string(user.Password),
		user.Password.GenerateHMAC(
			secret,
			string(user.Password))) {
		return "error ao autenticar"
	}

	token := "token"

	return token
}
