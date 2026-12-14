package api

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DEVILVOID87/gestion-streaming-go/interna/catalogo"
)

func TestRecorridoStreaming(t *testing.T) {
	handler := Nueva(catalogo.ConEjemplos())
	for _, caso := range []struct {
		Titulo, Metodo, Ruta, Cuerpo string
		Estado                       int
		Contiene, Omite              string
	}{
		{"Listar catálogo", "GET", "/api/contenidos", "", 200, "D01", "S02"},
		{"Registrar Ruta Andina", "POST", "/api/contenidos", `{"codigo":"S02","titulo":"Ruta Andina","tipo":"Serie","disponible":false}`, 201, "S02", ""},
		{"Buscar título", "GET", "/api/contenidos/busqueda?titulo=andina", "", 200, `"disponible":false`, "P01"},
		{"Cambiar disponibilidad", "PATCH", "/api/contenidos/S02/disponibilidad", `{"disponible":true}`, 200, `"disponible":true`, ""},
		{"Filtrar disponibles", "GET", "/api/contenidos/disponibles", "", 200, "S02", "D01"},
		{"Crear perfil", "POST", "/api/perfiles", `{"id":"camilo","nombre":"Camilo"}`, 201, "camilo", ""},
		{"Guardar en lista", "PUT", "/api/perfiles/camilo/lista/S02", "", 200, "S02", ""},
		{"Consultar lista", "GET", "/api/perfiles/camilo/lista", "", 200, "S02", "P01"},
		{"Validar código duplicado", "POST", "/api/contenidos", `{"codigo":"s02","titulo":"Otro","tipo":"Serie","disponible":true}`, 409, "ya existe", ""},
		{"Repetir guardado", "PUT", "/api/perfiles/camilo/lista/s02", "", 200, "S02", ""},
		{"Confirmar una sola entrada", "GET", "/api/perfiles/camilo/lista", "", 200, `[{"codigo":"S02","titulo":"Ruta Andina","tipo":"Serie","disponible":true}]`, ""},
		{"Validar estado obligatorio", "PATCH", "/api/contenidos/S02/disponibilidad", `{}`, 400, "true o false", ""},
		{"Validar perfil inexistente", "GET", "/api/perfiles/otro/lista", "", 404, "no existe", ""},
	} {
		t.Run(caso.Titulo, func(t *testing.T) {
			req := httptest.NewRequest(caso.Metodo, caso.Ruta, strings.NewReader(caso.Cuerpo))
			if caso.Cuerpo != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			resp := httptest.NewRecorder()
			handler.ServeHTTP(resp, req)
			salida := strings.TrimSpace(resp.Body.String())
			if resp.Code != caso.Estado || !json.Valid(resp.Body.Bytes()) ||
				!strings.Contains(salida, caso.Contiene) ||
				(caso.Omite != "" && strings.Contains(salida, caso.Omite)) {
				t.Fatalf("%s %s: HTTP %d %s", caso.Metodo, caso.Ruta, resp.Code, salida)
			}
			registro, err := json.Marshal(map[string]any{
				"title": caso.Titulo, "request": caso.Metodo + " " + caso.Ruta,
				"body": caso.Cuerpo, "status": resp.Code, "response": salida,
			})
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("EVIDENCIA %s", registro)
		})
	}
}
