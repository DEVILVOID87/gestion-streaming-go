package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/DEVILVOID87/gestion-streaming-go/interna/catalogo"
)

// ServicioCatalogo expresa las operaciones que necesita la consola.
type ServicioCatalogo interface {
	Listar() []catalogo.Contenido
	Buscar(titulo string) []catalogo.Contenido
	Disponibles() []catalogo.Contenido
	Registrar(id, titulo string, tipo catalogo.Tipo, disponible bool) error
	CambiarDisponibilidad(id string, disponible bool) error
}

var _ ServicioCatalogo = (*catalogo.Catalogo)(nil)

func main() {
	datos := catalogo.Nuevo()
	for _, ejemplo := range []struct {
		id, titulo string
		tipo       catalogo.Tipo
		disponible bool
	}{
		{"P01", "Horizonte de Cristal", catalogo.Pelicula, true},
		{"S01", "Guardianes del Bosque", catalogo.Serie, true},
		{"D01", "Océanos del Ecuador", catalogo.Documental, false},
	} {
		if err := datos.Registrar(ejemplo.id, ejemplo.titulo, ejemplo.tipo, ejemplo.disponible); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if err := ejecutar(os.Stdin, os.Stdout, datos); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func ejecutar(entrada io.Reader, salida io.Writer, servicio ServicioCatalogo) error {
	lector := bufio.NewScanner(entrada)
	pedir := func(mensaje string) (string, bool) {
		fmt.Fprint(salida, mensaje)
		if !lector.Scan() {
			return "", false
		}
		return strings.TrimSpace(lector.Text()), true
	}
	fmt.Fprintln(salida, "Sistema de Gestión de Streaming")
	fmt.Fprintln(salida, "1 Listar | 2 Buscar | 3 Disponibles | 4 Registrar | 5 Cambiar disponibilidad | 0 Salir")
	for {
		opcion, ok := pedir("\nOpción > ")
		if !ok {
			return lector.Err()
		}
		switch opcion {
		case "0":
			fmt.Fprintln(salida, "Sesión finalizada.")
			return nil
		case "1":
			mostrar(salida, servicio.Listar())
		case "2":
			titulo, ok := pedir("Título o fragmento > ")
			if !ok {
				return lector.Err()
			}
			if titulo == "" {
				fmt.Fprintln(salida, "Escribe un título o fragmento para buscar.")
				continue
			}
			mostrar(salida, servicio.Buscar(titulo))
		case "3":
			mostrar(salida, servicio.Disponibles())
		case "4":
			id, ok := pedir("Código > ")
			if !ok {
				return lector.Err()
			}
			titulo, ok := pedir("Título > ")
			if !ok {
				return lector.Err()
			}
			tipo, ok := pedir("Tipo [1 película, 2 serie, 3 documental] > ")
			if !ok {
				return lector.Err()
			}
			tipos := map[string]catalogo.Tipo{"1": catalogo.Pelicula, "2": catalogo.Serie, "3": catalogo.Documental}
			if err := servicio.Registrar(id, titulo, tipos[tipo], true); err != nil {
				fmt.Fprintln(salida, "Error:", err)
			} else {
				fmt.Fprintln(salida, "Contenido registrado.")
			}
		case "5":
			id, ok := pedir("Código > ")
			if !ok {
				return lector.Err()
			}
			estado, ok := pedir("Disponible [s/n] > ")
			if !ok {
				return lector.Err()
			}
			estado = strings.ToLower(estado)
			if estado != "s" && estado != "n" {
				fmt.Fprintln(salida, "Escribe s o n.")
				continue
			}
			if err := servicio.CambiarDisponibilidad(id, estado == "s"); err != nil {
				fmt.Fprintln(salida, "Error:", err)
			} else {
				fmt.Fprintln(salida, "Disponibilidad actualizada.")
			}
		default:
			fmt.Fprintln(salida, "Opción inválida. Elige un número del 0 al 5.")
		}
	}
}

func mostrar(salida io.Writer, datos []catalogo.Contenido) {
	if len(datos) == 0 {
		fmt.Fprintln(salida, "No se encontraron contenidos.")
		return
	}
	for _, elemento := range datos {
		estado := "no disponible"
		if elemento.Disponible() {
			estado = "disponible"
		}
		fmt.Fprintf(salida, "%s | %s | %s | %s\n", elemento.ID(), elemento.Titulo(), elemento.Tipo(), estado)
	}
}
