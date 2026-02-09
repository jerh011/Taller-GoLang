package main

import (
	transport "ApirestWhitGo/internal/Transport"
	"ApirestWhitGo/internal/service"
	"ApirestWhitGo/internal/store"
	"database/sql"
	"fmt"
	"log"
	"net/http"

	// _ "github.com/mattn/go-sqlite3"
	_ "modernc.org/sqlite"
)

func main() {
	//conectar sqqlLite

	db, err := sql.Open("sqlite", "./books.db")
	if err != nil {
		log.Fatal(err)
	}
	//al terminar de ejecutar cierra la conexion
	defer db.Close()

	//crear tablas i no existe
	q := `CREATE TABLE IF NOT EXISTS books(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		author TEXT NOT NULL
	)`
	if _, err := db.Exec(q); err != nil {
		log.Fatal(err.Error())
	}

	//Inyectar nustras dependencias
	bookStore := store.New(db)
	bookService := service.New(bookStore)
	bookHander := transport.New(bookService)

	//configurar las rutas
	http.HandleFunc("/books", bookHander.HandleBook)
	http.HandleFunc("/books/", bookHander.HandleBookById)


	fmt.Println("Servidor ejecutandoce en http://localhost:8080")
	fmt.Println("Api Endpoints:")
	fmt.Println(" GET    /books      - Obtener todos los libros ")
	fmt.Println(" POST   /books      - Crear un nuevo libro")
	fmt.Println(" GET    /books/{id} - Obtener un libro especifico")
	fmt.Println(" PUT    /books/{id} - Actualizar un libro")
	fmt.Println(" DELETE /books/{id} - Eliminar un libro")

	//Empezar y escuchar al servidor
	log.Fatal(http.ListenAndServe(":8080", nil))
}
