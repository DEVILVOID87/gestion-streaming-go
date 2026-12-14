package catalogo

// ConEjemplos crea el catálogo inicial de la consola y de la API.
func ConEjemplos() *Catalogo {
	datos := Nuevo()
	for _, ejemplo := range []Contenido{
		{"P01", "Horizonte de Cristal", Pelicula, true},
		{"S01", "Guardianes del Bosque", Serie, true},
		{"D01", "Océanos del Ecuador", Documental, false},
	} {
		if err := datos.Registrar(ejemplo.ID(), ejemplo.Titulo(), ejemplo.Tipo(), ejemplo.Disponible()); err != nil {
			panic(err)
		}
	}
	return datos
}
