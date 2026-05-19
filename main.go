package main

import (
	"fmt"
	"net/http"
	"users/handler"
)

func main() {
	http.HandleFunc("/users/enriched", handler.GetUsers)
	fmt.Println("sevidor corriendo en http://localhost:8080")
	http.ListenAndServe(":8080", nil)

}
