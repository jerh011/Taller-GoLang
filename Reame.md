

# comandos necesarios para correr el proyecto 
- go mod init ApirestWhitGo
- go get modernc.org/SQLite
- go mod tidy
- go run main.go

# Linrerias que se deven de importar para sqlite
	_ "modernc.org/sqlite"

# Ligas para ralizar testeos  

- Post 
 http://localhost:8000/books
	{
	"title": "Cien años de soledad",
	"author": "Gabriel García Márquez"
	}
# Obtener todos los libros
- Get 
	http://localhost:8000/books

# Obtener libro por id 
- Get
  http://localhost:8000/books/{id}

# Actualizar libro
- Put
  http://localhost:8000/books/{id} 
  {
 	 "title": "Clean Code",
 	 "author": "Robert Martin"
 }

# Eliminar libro
- Delete 
  http://localhost:8000/books/5

