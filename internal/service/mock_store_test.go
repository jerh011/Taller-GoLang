package service

import (
	"ApirestWhitGo/internal/model"
	"ApirestWhitGo/internal/store"
	"errors"
)

/* ---------- MOCK STORE ---------- */

// mockStore simula el comportamiento de Store usando memoria
//========= *nota* ============//
//trabaja directamente con los metodos de la interface simulando que esta 
//utilizando base de datos

type mockStore struct {
	libros map[int]*model.Libro // Simula la tabla books de la BD
	nextID int                   // Simula AUTOINCREMENT de la BD
}

// Verifica en compilación que mockStore implementa Store
//con sus interfaces
var _ store.Store = (*mockStore)(nil)

//newMockStore crea un mockStore vacío (contructor vacio)
func newMockStore() *mockStore {
	return &mockStore{
		libros: make(map[int]*model.Libro),//CREA EL ARREGLO
		nextID: 1,
	}
}

// GetAll retorna todos los libros almacenados
func (m *mockStore) GetAll() ([]*model.Libro, error) {
	var result []*model.Libro
	for _, libro := range m.libros {
		result = append(result, libro)//AGREGA AL FINAL DEL ARREGLO
	}
	return result, nil
}

// GetByID busca un libro por su ID
func (m *mockStore) GetByID(id int) (*model.Libro, error) {
	libro, ok := m.libros[id]
	if !ok {
		return nil, errors.New("libro no encontrado")
	}
	return libro, nil
}

// Create guarda un nuevo libro y le asigna un ID
func (m *mockStore) Create(libro *model.Libro) (*model.Libro, error) {
	libro.ID = m.nextID
	m.libros[libro.ID] = libro
	m.nextID++
	return libro, nil
}

// Update modifica un libro existente
func (m *mockStore) Update(id int, libro *model.Libro) (*model.Libro, error) {
	if _, ok := m.libros[id]; !ok {
		return nil, errors.New("libro no encontrado")
	}
	libro.ID = id
	m.libros[id] = libro
	return libro, nil
}

// Delete elimina un libro del almacenamiento
func (m *mockStore) Delete(id int) error {
	if _, ok := m.libros[id]; !ok {
		return errors.New("libro no encontrado")
	}
	delete(m.libros, id)
	return nil
}