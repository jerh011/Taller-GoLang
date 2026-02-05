package transport

import (
	"ApirestWhitGo/internal/model"
	"ApirestWhitGo/internal/service"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type BookHandler struct {
	service *service.Service
}

func New(s *service.Service) *BookHandler {
	return &BookHandler{
		service: s,
	}
}

func (h *BookHandler) HandleBook(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		libros, err := h.service.ObtentodosLosLibros()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(libros)
		//===============min 2:59:20=============================//
		//https://www.youtube.com/watch?v=ID9NZ88JeOE&t=8247s
	case http.MethodPost:
		var libro model.Libro
		if err := json.NewDecoder(r.Body).Decode(&libro); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		created, err := h.service.CrearLibro(libro)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(created)
	default:
		http.Error(w, "Metodo no dispnible ", http.StatusMethodNotAllowed)
	}
}

func (h *BookHandler) HandleBookById(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/books/")
	fmt.Println("Este es el id resivido: ", idStr)
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "no lo encontre", http.StatusBadRequest)
	}

	switch r.Method {
	case http.MethodGet:
		// fmt.Println("id desde handler", id)
		libro, err := h.service.ObtenLibroPorId(id)
		if err != nil {
			http.Error(w, "No lo encontramos", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(libro)

	case http.MethodPut:
		var libro model.Libro

		if err := json.NewDecoder(r.Body).Decode(&libro); err != nil {
			http.Error(w, "input invalido", http.StatusBadRequest)
			return
		}
		updated, err := h.service.UpdateAllLibro(id, libro)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(updated)

	case http.MethodDelete:
		err := h.service.RemoveLibro(id)
		// fmt.Println("Id obtenida para ser borrada", id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "Metodo no dispnible ", http.StatusMethodNotAllowed)
	}

}
