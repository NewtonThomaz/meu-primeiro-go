package handlers

import (
	"database/sql"
	"encoding/json"
	"meu-primeiro-go/internal/models"
	"net/http"
)

type UsuarioHandler struct {
	DB *sql.DB
}

func (h *UsuarioHandler) CriarUsuario(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	var u models.Usuario
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		http.Error(w, "Erro no JSON", http.StatusBadRequest)
		return
	}

	stmt := "INSERT INTO usuarios (nome, email) VALUES (?, ?)"

	resultado, err := h.DB.Exec(stmt, u.Nome, u.Email)
	if err != nil {
		http.Error(w, "Erro ao salvar: "+err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := resultado.LastInsertId()
	u.ID = id

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(u)
}
