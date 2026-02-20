package main

import (
	"log"
	"net/http"
	"meu-primeiro-go/internal/database"
	"meu-primeiro-go/internal/handlers"
)

func main() {
	db, err := database.Conectar()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	
	handler := handlers.UsuarioHandler{
		DB: db,
	}

	http.HandleFunc("/usuario", handler.CriarUsuario)

	log.Println("Servidor rodando na porta 8080...")
	http.ListenAndServe(":8080", nil)
}