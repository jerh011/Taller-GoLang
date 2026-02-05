package service

import (
	"ApirestWhitGo/internal/model"
	"ApirestWhitGo/internal/store"
	"errors"
)

type Service struct {
	store.Store
}

func New(s store.Store) *Service {
	return &Service{
		Store: s,
	}
}

func (s *Service) ObtentodosLosLibros() ([]*model.Libro, error) {
	return s.Store.GetAll()
}

func (s *Service) ObtenLibroPorId(id int) (*model.Libro, error) {
	return s.Store.GetByID(id)
}

func (s *Service) CrearLibro(libro model.Libro) (*model.Libro, error) {
	if libro.Titulo == "" {
		return nil, errors.New("Necesitamos el libro")
	}
	return s.Store.Create(&libro)
}

func (s *Service) UpdateAllLibro(id int, libro model.Libro) (*model.Libro, error) {
	if libro.Titulo == "" {
		return nil, errors.New("necesito el titulo")
	} else if libro.Autor == "" {
		return nil, errors.New("necesito Author")
	}

	return s.Store.Update(id, &libro)
}

func (s *Service) RemoveLibro(id int) error {
	return s.Store.Delete(id)
}
