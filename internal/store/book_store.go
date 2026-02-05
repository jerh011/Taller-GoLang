package store

import (
	"ApirestWhitGo/internal/model"
	"database/sql"
)

/*
Store representa la capa de acceso a datos para la entidad Libro.
Define las operaciones CRUD que cualquier implementación de almacenamiento debe cumplir
con SQLite
*/
type Store interface {
	GetAll() ([]*model.Libro, error)
	GetByID(id int) (*model.Libro, error)
	Create(book *model.Libro) (*model.Libro, error)
	Update(id int, book *model.Libro) (*model.Libro, error)
	Delete(id int) error
}

/*
store es la implementación concreta de la interfaz Store.
Contiene la conexión a la base de datos que se usará para
realizar las operaciones CRUD de los libros.
*/
type store struct {
	db *sql.DB
}

/*
New crea una nueva instancia de store y retorna la interfaz Store.
Se utiliza para inyectar la conexión a la base de datos en la capa
de almacenamiento.

@param db *sql.DB conexión activa a la base de datos
@return Store implementación de la interfaz de almacenamiento
*/
func New(db *sql.DB) Store {
	return &store{db: db}
}

/*
Obtiene todos los libros de la base de datos.
@return []*model.Libro lista de libros
*/
func (s *store) GetAll() ([]*model.Libro, error) {
	q := `select id , title,author from books`
	rows, err := s.db.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var libros []*model.Libro

	for rows.Next() {
		b := model.Libro{}

		if err := rows.Scan(&b.ID, &b.Titulo, &b.Autor); err != nil {
			return nil, err
		}
		libros = append(libros, &b)
	}
	return libros, nil
}

/*
Obtiene un libro de la base de datos mediante su ID.
@param id int identificador del libro
@return *model.Libro libro encontrado
*/
func (s *store) GetByID(id int) (*model.Libro, error) {
	// fmt.Print("Este esl id obtenido desde store", id)
	q := `select id , title,author from books where id=?`

	b := model.Libro{}
	err := s.db.QueryRow(q, id).Scan(&b.ID, &b.Titulo, &b.Autor)
	if err != nil {
		return nil, err
	}
	// fmt.Print(b)
	return &b, nil
}

/*
Crea un nuevo libro en la base de datos.
@param book *model.Libro datos del libro a crear
@return *model.Libro libro creado
*/
func (s *store) Create(libro *model.Libro) (*model.Libro, error) {
	q := `insert into books (title,author) values(?,?)`
	resp, err := s.db.Exec(q, libro.Titulo, libro.Autor)

	if err != nil {
		return nil, err
	}
	id, err := resp.LastInsertId()

	if err != nil {
		return nil, err
	}
	libro.ID = int(id)
	return libro, nil
}

/*
Actualiza un libro existente mediante su ID.
@param id int identificador del libro
@param book *model.Libro datos actualizados
@return *model.Libro libro actualizado
*/
func (s *store) Update(id int, libro *model.Libro) (*model.Libro, error) {
	q := `update books set title=?, author=? where id=?`
	_, err := s.db.Exec(q, libro.Titulo, libro.Autor, id)

	if err != nil {
		return nil, err
	}
	libro.ID = id
	// fmt.Println("libro que se envio ", libro)
	return libro, nil
}

/*
Elimina un libro de la base de datos mediante su ID.
@param id int identificador del libro
*/
func (s *store) Delete(id int) error {
	q := `delete from books where id=?`
	_, err := s.db.Exec(q, id)

	if err != nil {
		return err
	}
	return nil
}
