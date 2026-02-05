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

/*
BookHandler maneja las peticiones HTTP relacionadas con libros.
Funciona como capa de transporte entre HTTP y la capa de servicio.
*/
type BookHandler struct {
	service *service.Service
}

/*
New crea una nueva instancia de BookHandler.

Recibe el servicio de libros que contiene la lógica de negocio y acceso a datos.

@param s *service.Service servicio de libros
@return *BookHandler instancia del handler
*/
func New(s *service.Service) *BookHandler {
	return &BookHandler{
		service: s,
	}
}

/*
HandleBook maneja las peticiones HTTP para la ruta /books.

Métodos soportados:
- GET: obtiene todos los libros
- POST: crea un nuevo libro

@param w http.ResponseWriter escritor de la respuesta HTTP
@param r *http.Request petición HTTP entrante
*/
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

/*
HandleBookById maneja las peticiones HTTP para la ruta /books/{id}.

Métodos soportados:
- GET: obtiene un libro por ID
- PUT: actualiza un libro completo
- DELETE: elimina un libro

@param w http.ResponseWriter escritor de la respuesta HTTP
@param r *http.Request petición HTTP entrante
*/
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
