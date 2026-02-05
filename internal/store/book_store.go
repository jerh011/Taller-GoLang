package store

import (
	"ApirestWhitGo/internal/model"
	"database/sql"
)

type Store interface {
	GetAll() ([]*model.Libro, error)
	GetByID(id int) (*model.Libro, error)
	Create(book *model.Libro) (*model.Libro, error)
	Update(id int, book *model.Libro) (*model.Libro, error)
	Delete(id int) error
}

type store struct {
	db *sql.DB
}

func New(db *sql.DB) Store {
	return &store{db: db}
}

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

func (s *store) Delete(id int) error {
	q := `delete from books where id=?`
	_, err := s.db.Exec(q, id)

	if err != nil {
		return err
	}
	return nil
}
