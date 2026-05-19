package model

type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Address  Address

	Domain     string `json:"domain"`
	NameLength int    `json:"nameLength"`
}
