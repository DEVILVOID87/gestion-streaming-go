package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/DEVILVOID87/gestion-streaming-go/interna/catalogo"
)

func TestFlujoDeConsola(t *testing.T) {
	entrada := "4\nS02\nRuta Andina\n2\n2\nANDINA\n4\ns02\nOtro título\n2\n5\nS02\nn\n3\n0\n"
	var salida bytes.Buffer
	if err := ejecutar(strings.NewReader(entrada), &salida, catalogo.Nuevo()); err != nil {
		t.Fatal(err)
	}
	for _, esperado := range []string{
		"Contenido registrado.",
		"S02 | Ruta Andina | Serie | disponible",
		"el código S02 ya existe",
		"Disponibilidad actualizada.",
		"No se encontraron contenidos.",
		"Sesión finalizada.",
	} {
		if !strings.Contains(salida.String(), esperado) {
			t.Errorf("falta %q en la salida:\n%s", esperado, salida.String())
		}
	}
}

func TestFinDeEntradaNoRegistraDatosIncompletos(t *testing.T) {
	var salida bytes.Buffer
	datos := catalogo.Nuevo()
	if err := ejecutar(strings.NewReader("4\nP09\n"), &salida, datos); err != nil {
		t.Fatal(err)
	}
	if len(datos.Listar()) != 0 {
		t.Fatal("se registró una entrada incompleta")
	}
}
