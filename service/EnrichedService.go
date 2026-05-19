package service

import (
	"encoding/json"
	"net/http"
	"strings"
	"users/model"
)

func FetchUsers() ([]model.User, error) {

	//llamar a la API externa
	resp, err := http.Get("https://jsonplaceholder.typicode.com/users")
	if err != nil {
		return nil, err
	}

	//Cerrar la conexión al terminar
	defer resp.Body.Close()

	// guardar los structs en un slice
	var users []model.User

	//decodificar JSON
	err = json.NewDecoder(resp.Body).Decode(&users)
	if err != nil {
		return nil, err
	}

	return users, nil

}

func GetDomain(users []model.User) []model.User {

	//extraer el dominio del correo
	for i := range users {
		email := users[i].Email
		parts := strings.Split(email, "@")

		if len(parts) > 1 {
			users[i].Domain = parts[1]
		}

	}
	return users

}

func GetNameLen(users []model.User) []model.User {

	//contar la longitud del nombre
	for i := range users {
		users[i].NameLength = len(users[i].Name)
	}
	return users

}

func GetEnrichUsers() (users []model.User, err error) {
	users, _ = FetchUsers()
	users = GetNameLen(GetDomain(users))

	return users, nil

}
