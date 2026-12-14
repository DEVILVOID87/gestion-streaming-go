package api

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"sync"

	"github.com/DEVILVOID87/gestion-streaming-go/interna/catalogo"
)

type contenidoJSON struct {
	Codigo     string        `json:"codigo"`
	Titulo     string        `json:"titulo"`
	Tipo       catalogo.Tipo `json:"tipo"`
	Disponible bool          `json:"disponible"`
}

type perfil struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	lista  []string
}

type servicio struct {
	mu       sync.Mutex
	catalogo *catalogo.Catalogo
	perfiles map[string]perfil
}

// Nueva registra los ocho servicios web. El manejador conserva el estado de una sesión.
func Nueva(datos *catalogo.Catalogo) http.Handler {
	s := &servicio{catalogo: datos, perfiles: make(map[string]perfil)}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/contenidos", s.listar)
	mux.HandleFunc("GET /api/contenidos/busqueda", s.buscar)
	mux.HandleFunc("GET /api/contenidos/disponibles", s.disponibles)
	mux.HandleFunc("POST /api/contenidos", s.registrar)
	mux.HandleFunc("PATCH /api/contenidos/{codigo}/disponibilidad", s.cambiarDisponibilidad)
	mux.HandleFunc("POST /api/perfiles", s.crearPerfil)
	mux.HandleFunc("PUT /api/perfiles/{id}/lista/{codigo}", s.agregarALista)
	mux.HandleFunc("GET /api/perfiles/{id}/lista", s.consultarLista)
	return mux
}

func (s *servicio) listar(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	resultado := convertirLista(s.catalogo.Listar())
	s.mu.Unlock()
	responder(w, http.StatusOK, resultado)
}

func (s *servicio) buscar(w http.ResponseWriter, r *http.Request) {
	titulo := strings.TrimSpace(r.URL.Query().Get("titulo"))
	if titulo == "" {
		fallar(w, http.StatusBadRequest, "indica el título o un fragmento")
		return
	}
	s.mu.Lock()
	resultado := convertirLista(s.catalogo.Buscar(titulo))
	s.mu.Unlock()
	responder(w, http.StatusOK, resultado)
}

func (s *servicio) disponibles(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	resultado := convertirLista(s.catalogo.Disponibles())
	s.mu.Unlock()
	responder(w, http.StatusOK, resultado)
}

func (s *servicio) registrar(w http.ResponseWriter, r *http.Request) {
	var entrada struct {
		Codigo     string        `json:"codigo"`
		Titulo     string        `json:"titulo"`
		Tipo       catalogo.Tipo `json:"tipo"`
		Disponible *bool         `json:"disponible"`
	}
	if !leerJSON(w, r, &entrada) {
		return
	}
	if entrada.Disponible == nil {
		fallar(w, http.StatusBadRequest, "el campo disponible debe ser true o false")
		return
	}
	s.mu.Lock()
	err := s.catalogo.Registrar(entrada.Codigo, entrada.Titulo, entrada.Tipo, *entrada.Disponible)
	contenido, _ := s.catalogo.PorID(entrada.Codigo)
	s.mu.Unlock()
	switch {
	case errors.Is(err, catalogo.ErrDuplicado):
		fallar(w, http.StatusConflict, err.Error())
	case err != nil:
		fallar(w, http.StatusBadRequest, err.Error())
	default:
		responder(w, http.StatusCreated, convertir(contenido))
	}
}

func (s *servicio) cambiarDisponibilidad(w http.ResponseWriter, r *http.Request) {
	var entrada struct {
		Disponible *bool `json:"disponible"`
	}
	if !leerJSON(w, r, &entrada) {
		return
	}
	if entrada.Disponible == nil {
		fallar(w, http.StatusBadRequest, "el campo disponible debe ser true o false")
		return
	}
	codigo := r.PathValue("codigo")
	s.mu.Lock()
	err := s.catalogo.CambiarDisponibilidad(codigo, *entrada.Disponible)
	contenido, _ := s.catalogo.PorID(codigo)
	s.mu.Unlock()
	if err != nil {
		fallar(w, http.StatusNotFound, err.Error())
		return
	}
	responder(w, http.StatusOK, convertir(contenido))
}

func (s *servicio) crearPerfil(w http.ResponseWriter, r *http.Request) {
	var entrada perfil
	if !leerJSON(w, r, &entrada) {
		return
	}
	entrada.ID = strings.ToLower(strings.TrimSpace(entrada.ID))
	entrada.Nombre = strings.TrimSpace(entrada.Nombre)
	if !idPerfilValido(entrada.ID) || entrada.Nombre == "" {
		fallar(w, http.StatusBadRequest, "usa un ID de perfil alfanumérico, con guiones opcionales, y un nombre")
		return
	}
	s.mu.Lock()
	_, existe := s.perfiles[entrada.ID]
	if !existe {
		s.perfiles[entrada.ID] = entrada
	}
	s.mu.Unlock()
	if existe {
		fallar(w, http.StatusConflict, "el perfil ya existe")
		return
	}
	responder(w, http.StatusCreated, entrada)
}

func idPerfilValido(id string) bool {
	if len(id) == 0 || len(id) > 40 {
		return false
	}
	for _, letra := range id {
		if !(letra >= 'a' && letra <= 'z' || letra >= '0' && letra <= '9' || letra == '-') {
			return false
		}
	}
	return true
}

func (s *servicio) agregarALista(w http.ResponseWriter, r *http.Request) {
	id := strings.ToLower(r.PathValue("id"))
	codigo := r.PathValue("codigo")
	s.mu.Lock()
	p, existePerfil := s.perfiles[id]
	contenido, existeContenido := s.catalogo.PorID(codigo)
	if existePerfil && existeContenido {
		guardarEnLista(&p, contenido.ID())
		s.perfiles[id] = p
	}
	s.mu.Unlock()
	switch {
	case !existePerfil:
		fallar(w, http.StatusNotFound, "el perfil no existe")
	case !existeContenido:
		fallar(w, http.StatusNotFound, "el contenido no existe")
	default:
		responder(w, http.StatusOK, convertir(contenido))
	}
}

func guardarEnLista(p *perfil, codigo string) {
	for _, guardado := range p.lista {
		if guardado == codigo {
			return
		}
	}
	p.lista = append(p.lista, codigo)
}

func (s *servicio) consultarLista(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	p, existe := s.perfiles[strings.ToLower(r.PathValue("id"))]
	resultado := make([]contenidoJSON, 0, len(p.lista))
	for _, codigo := range p.lista {
		contenido, _ := s.catalogo.PorID(codigo)
		resultado = append(resultado, convertir(contenido))
	}
	s.mu.Unlock()
	if !existe {
		fallar(w, http.StatusNotFound, "el perfil no existe")
		return
	}
	responder(w, http.StatusOK, resultado)
}

func convertir(c catalogo.Contenido) contenidoJSON {
	return contenidoJSON{Codigo: c.ID(), Titulo: c.Titulo(), Tipo: c.Tipo(), Disponible: c.Disponible()}
}

func convertirLista(datos []catalogo.Contenido) []contenidoJSON {
	resultado := make([]contenidoJSON, 0, len(datos))
	for _, c := range datos {
		resultado = append(resultado, convertir(c))
	}
	return resultado
}

func leerJSON(w http.ResponseWriter, r *http.Request, destino any) bool {
	tipo, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if tipo != "application/json" {
		fallar(w, http.StatusUnsupportedMediaType, "envía Content-Type: application/json")
		return false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destino); err != nil {
		var exceso *http.MaxBytesError
		if errors.As(err, &exceso) {
			fallar(w, http.StatusRequestEntityTooLarge, "el cuerpo supera 16 KiB")
		} else {
			fallar(w, http.StatusBadRequest, "el cuerpo JSON es inválido")
		}
		return false
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		fallar(w, http.StatusBadRequest, "se espera un único objeto JSON")
		return false
	}
	return true
}

func responder(w http.ResponseWriter, estado int, cuerpo any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(estado)
	_ = json.NewEncoder(w).Encode(cuerpo)
}

func fallar(w http.ResponseWriter, estado int, mensaje string) {
	responder(w, estado, map[string]string{"error": mensaje})
}
