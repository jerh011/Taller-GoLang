package service

import (
	"ApirestWhitGo/internal/model"
	"testing"
)

/* ---------- TESTS ---------- */

// TestCrearLibro_OK verifica creación exitosa de un libro
func TestCrearLibro_OK(t *testing.T) {
	s := New(newMockStore())
	libro := model.Libro{
		Titulo: "Clean Code",
		Autor:  "Robert Martin",
	}

	result, err := s.CrearLibro(libro)

	if err != nil {
		t.Fatal("error inesperado:", err)
	}
	if result.ID == 0 {
		t.Error("falta ID asignado")
	}
}

// TestCrearLibro_SinTitulo verifica validación cuando falta el título
func TestCrearLibro_SinTitulo(t *testing.T) {
	s := New(newMockStore())
	libro := model.Libro{Autor: "Alguien"}

	_, err := s.CrearLibro(libro)

	if err == nil {
		t.Error("se esperaba error por título vacío")
	}
}

// TestObtenerTodos verifica obtención de todos los libros
func TestObtenerTodos(t *testing.T) {
	s := New(newMockStore())
	s.CrearLibro(
		model.Libro{
			Titulo: "L1", 
			Autor: "A1"
	}
	)
	s.CrearLibro(
		model.Libro{
			Titulo: "L2", 
			Autor: "A2"
		}
	)

	libros, err := s.ObtentodosLosLibros()

	if err != nil {
		t.Fatal(err)
	}
	if len(libros) != 2 {
		t.Errorf("esperados 2 libros, obtenidos %d", len(libros))
	}
}

// TestObtenerPorId_OK verifica búsqueda exitosa por ID
func TestObtenerPorId_OK(t *testing.T) {
	s := New(newMockStore())
	creado, _ := s.CrearLibro(model.Libro{
		Titulo: "Test",
		Autor:  "Author",
	})

	resultado, err := s.ObtenLibroPorId(creado.ID)

	if err != nil {
		t.Fatal(err)
	}
	if resultado.ID != creado.ID {
		t.Error("el ID no coincide")
	}
}

// TestObtenerPorId_NoExiste verifica error cuando el libro no existe
func TestObtenerPorId_NoExiste(t *testing.T) {
	s := New(newMockStore())

	_, err := s.ObtenLibroPorId(999)

	if err == nil {
		t.Error("se esperaba error por libro no encontrado")
	}
}

// TestUpdate_OK verifica actualización exitosa de un libro
func TestUpdate_OK(t *testing.T) {
	s := New(newMockStore())
	creado, _ := s.CrearLibro(model.Libro{
		Titulo: "Original",
		Autor:  "Autor",
	})

	actualizado, err := s.UpdateAllLibro(creado.ID, model.Libro{
		Titulo: "Nuevo",
		Autor:  "Nuevo Autor",
	})

	if err != nil {
		t.Fatal(err)
	}
	if actualizado.Titulo != "Nuevo" {
		t.Error("el título no se actualizó correctamente")
	}
}

// TestUpdate_SinTitulo verifica validación cuando falta el título
func TestUpdate_SinTitulo(t *testing.T) {
	s := New(newMockStore())

	_, err := s.UpdateAllLibro(1, model.Libro{Autor: "Autor"})

	if err == nil {
		t.Error("se esperaba error por título vacío")
	}
}

// TestDelete_OK verifica eliminación exitosa de un libro
func TestDelete_OK(t *testing.T) {
	s := New(newMockStore())
	creado, _ := s.CrearLibro(model.Libro{
		Titulo: "Borrar",
		Autor:  "X",
	})

	err := s.RemoveLibro(creado.ID)

	if err != nil {
		t.Fatal(err)
	}

	// Verifica que el libro ya no existe
	_, err = s.ObtenLibroPorId(creado.ID)
	if err == nil {
		t.Error("el libro debería haber sido eliminado")
	}
}
