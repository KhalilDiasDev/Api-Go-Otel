package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type TraducaoRequest struct {
	Palavra string `json:"palavra"`
}

type TraducaoResponse struct {
	Resultado string `json:"resultado"`
}

func traduzirHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	var req TraducaoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	resp := TraducaoResponse{Resultado: req.Palavra}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/traduzir", traduzirHandler)

	log.Println("Servidor 'servico-tradutor' rodando na porta :5001")
	if err := http.ListenAndServe("0.0.0.0:5001", mux); err != nil {
		log.Fatalf("Servidor falhou: %v", err)
	}
}
