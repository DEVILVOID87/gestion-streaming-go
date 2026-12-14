package catalogo

import (
	"errors"
	"fmt"
	"strings"
)

type Tipo string

var (
	ErrDuplicado = errors.New("código duplicado")
	ErrNoExiste  = errors.New("contenido inexistente")
)

const (
	Pelicula   Tipo = "Película"
	Serie      Tipo = "Serie"
	Documental Tipo = "Documental"
)

// Contenido se entrega por valor. El catálogo controla los cambios.
type Contenido struct {
	id         string
	titulo     string
	tipo       Tipo
	disponible bool
}

func (c Contenido) ID() string       { return c.id }
func (c Contenido) Titulo() string   { return c.titulo }
func (c Contenido) Tipo() Tipo       { return c.tipo }
func (c Contenido) Disponible() bool { return c.disponible }

// Catalogo usa un mapa para acceder por código y un slice para conservar el orden.
type Catalogo struct {
	porID map[string]Contenido
	orden []string
}

func Nuevo() *Catalogo {
	return &Catalogo{porID: make(map[string]Contenido)}
}

func normalizarID(id string) string {
	return strings.ToUpper(strings.TrimSpace(id))
}

func (c *Catalogo) Registrar(id, titulo string, tipo Tipo, disponible bool) error {
	id = normalizarID(id)
	titulo = strings.TrimSpace(titulo)
	if id == "" || titulo == "" {
		return errors.New("el código y el título son obligatorios")
	}
	switch tipo {
	case Pelicula, Serie, Documental:
	default:
		return errors.New("selecciona película, serie o documental")
	}
	if _, existe := c.porID[id]; existe {
		return fmt.Errorf("el código %s ya existe: %w", id, ErrDuplicado)
	}
	c.porID[id] = Contenido{id: id, titulo: titulo, tipo: tipo, disponible: disponible}
	c.orden = append(c.orden, id)
	return nil
}

func (c *Catalogo) CambiarDisponibilidad(id string, disponible bool) error {
	id = normalizarID(id)
	elemento, existe := c.porID[id]
	if !existe {
		return fmt.Errorf("el código %s no existe: %w", id, ErrNoExiste)
	}
	elemento.disponible = disponible
	c.porID[id] = elemento
	return nil
}

func (c *Catalogo) Listar() []Contenido {
	resultado := make([]Contenido, 0, len(c.orden))
	for _, id := range c.orden {
		resultado = append(resultado, c.porID[id])
	}
	return resultado
}

func (c *Catalogo) PorID(id string) (Contenido, bool) {
	contenido, existe := c.porID[normalizarID(id)]
	return contenido, existe
}

func (c *Catalogo) Buscar(titulo string) []Contenido {
	return BuscarPorTitulo(c.Listar(), titulo)
}

func (c *Catalogo) Disponibles() []Contenido {
	return FiltrarDisponibles(c.Listar())
}

// BuscarPorTitulo conserva el orden y devuelve una colección independiente.
func BuscarPorTitulo(datos []Contenido, titulo string) []Contenido {
	titulo = strings.ToLower(strings.TrimSpace(titulo))
	var resultado []Contenido
	if titulo == "" {
		return resultado
	}
	for _, elemento := range datos {
		if strings.Contains(strings.ToLower(elemento.titulo), titulo) {
			resultado = append(resultado, elemento)
		}
	}
	return resultado
}

func FiltrarDisponibles(datos []Contenido) []Contenido {
	var resultado []Contenido
	for _, elemento := range datos {
		if elemento.disponible {
			resultado = append(resultado, elemento)
		}
	}
	return resultado
}
