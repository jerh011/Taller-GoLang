package model

/*
	Libro representa la entidad libro dentro del sistema.
	Este modelo se utiliza para mapear los datos que vienen de la base de datos
	y también los que se envían o reciben en formato JSON desde la API.
*/
type Libro struct {
	/*
		ID identificador único del libro en la base de datos.
		Se envía en el JSON como "id".
	*/
	ID int `json:"id"`
	/*
		Titulo nombre del libro.
		Se envía en el JSON como "title".
	*/
	Titulo string `json:"title"`

	/*
		Autor nombre del autor del libro.
		Se envía en el JSON como "author".
	*/
	Autor string `json:"author"`
}
