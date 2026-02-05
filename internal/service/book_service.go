package service

import (
	"ApirestWhitGo/internal/model"
	"ApirestWhitGo/internal/store"
	"errors"
)

type Service struct {
	store.Store
}

/*
New crea una nueva instancia del servicio de libros.
Recibe una implementación de Store para poder trabajar con SQLite
@param s store.Store implementación del repositorio de datos
@return *Service instancia del servicio
*/
func New(s store.Store) *Service {
	return &Service{
		Store: s,
	}
}

/*
ObtentodosLosLibros obtiene todos los libros registrados en la base de datos.
@return []*model.Libro lista de libros
*/
func (s *Service) ObtentodosLosLibros() ([]*model.Libro, error) {
	return s.Store.GetAll()
}

/*
ObtenLibroPorId obtiene un libro mediante su ID.
@param id int identificador del libro
@return *model.Libro libro encontrado
*/
func (s *Service) ObtenLibroPorId(id int) (*model.Libro, error) {
	return s.Store.GetByID(id)
}

/*
	CrearLibro valida y crea un nuevo libro en la base de datos.
	@param libro model.Libro datos del libro a crear
	@return *model.Libro libro creado
*/

func (s *Service) CrearLibro(libro model.Libro) (*model.Libro, error) {
	if libro.Titulo == "" {
		return nil, errors.New("Necesitamos el libro")
	}
	return s.Store.Create(&libro)
}

/*
UpdateAllLibro actualiza un libro existente mediante su ID.
Valida que el título y el autor no estén vacíos antes de actualizar.
@param id int identificador del libro
@param libro model.Libro datos actualizados
@return *model.Libro libro actualizado
*/
func (s *Service) UpdateAllLibro(id int, libro model.Libro) (*model.Libro, error) {
	if libro.Titulo == "" {
		return nil, errors.New("necesito el titulo")
	} else if libro.Autor == "" {
		return nil, errors.New("necesito Author")
	}

	return s.Store.Update(id, &libro)
}

/*
RemoveLibro elimina un libro de la base de datos mediante su ID.
@param id int identificador del libro
*/
func (s *Service) RemoveLibro(id int) error {
	return s.Store.Delete(id)
}
