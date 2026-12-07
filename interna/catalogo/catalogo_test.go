package catalogo_test

import (
	"testing"

	"github.com/DEVILVOID87/gestion-streaming-go/interna/catalogo"
)

func TestRegistroValidaSinAlterarCatalogo(t *testing.T) {
	c := catalogo.Nuevo()
	if err := c.Registrar(" p01 ", " Horizonte de Cristal ", catalogo.Pelicula, true); err != nil {
		t.Fatal(err)
	}
	for _, caso := range []struct {
		id, titulo string
		tipo       catalogo.Tipo
	}{
		{"P01", "Otro título", catalogo.Serie},
		{"", "Sin código", catalogo.Serie},
		{"S01", " ", catalogo.Serie},
		{"S01", "Tipo inválido", "Video"},
	} {
		if err := c.Registrar(caso.id, caso.titulo, caso.tipo, true); err == nil {
			t.Errorf("registro inválido aceptado: %+v", caso)
		}
	}
	datos := c.Listar()
	if len(datos) != 1 || datos[0].ID() != "P01" || datos[0].Titulo() != "Horizonte de Cristal" {
		t.Fatalf("registros inesperados: %+v", datos)
	}
}

func TestBusquedaDisponibilidadYEncapsulacion(t *testing.T) {
	c := catalogo.Nuevo()
	if err := c.Registrar("P01", "Horizonte de Cristal", catalogo.Pelicula, true); err != nil {
		t.Fatal(err)
	}
	if err := c.Registrar("D01", "Océanos del Ecuador", catalogo.Documental, false); err != nil {
		t.Fatal(err)
	}
	if datos := c.Buscar(" CRISTAL "); len(datos) != 1 || datos[0].ID() != "P01" {
		t.Fatalf("búsqueda inesperada: %+v", datos)
	}
	if len(c.Buscar("")) != 0 || len(c.Buscar("inexistente")) != 0 {
		t.Fatal("una búsqueda vacía o sin coincidencias devolvió elementos")
	}
	if len(c.Disponibles()) != 1 {
		t.Fatal("el contenido no disponible apareció en el filtro")
	}
	if err := c.CambiarDisponibilidad("X99", true); err == nil {
		t.Fatal("se aceptó un código inexistente")
	}
	if err := c.CambiarDisponibilidad(" d01 ", true); err != nil {
		t.Fatal(err)
	}
	datos := c.Disponibles()
	if len(datos) != 2 || datos[0].ID() != "P01" || datos[1].ID() != "D01" {
		t.Fatalf("disponibilidad u orden incorrecto: %+v", datos)
	}
	datos[0] = datos[1]
	if c.Listar()[0].ID() != "P01" {
		t.Fatal("modificar el resultado alteró el catálogo")
	}
}
