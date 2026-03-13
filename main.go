package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
)

var clientes = make(map[string]any)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		json.NewEncoder(w).Encode(map[string]map[string]any{"CLIENTES": clientes})
		return
	}

	if r.Method == "POST" || r.Method == "DELETE" {
		var newPost map[string]map[string]any
		if err := json.NewDecoder(r.Body).Decode(&newPost); err != nil {
			http.Error(w, "JSON inválido", http.StatusBadRequest)
			return
		}

		for password, cliente := range newPost {
			if password == os.Args[1] {
				for nome, value := range cliente {
					if r.Method == "DELETE" {
						delete(clientes, nome)
						w.WriteHeader(http.StatusNoContent)
						return
					}

					telefone := value.(string)
					clientes[nome] = telefone
					w.WriteHeader(http.StatusCreated)
					return
				}
			}
		}
	}
}

func main() {
	r := mux.NewRouter()
	r.HandleFunc("/", homeHandler).Methods("GET", "POST", "DELETE")

	http.Handle("/", r)
	err := http.ListenAndServe(":3000", r)
	if err != nil {
		log.Fatal(err)
	}
}
