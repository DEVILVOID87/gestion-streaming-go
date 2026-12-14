package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/DEVILVOID87/gestion-streaming-go/interna/api"
	"github.com/DEVILVOID87/gestion-streaming-go/interna/catalogo"
)

func main() {
	direccion := flag.String("addr", "127.0.0.1:8080", "dirección de escucha")
	flag.Parse()
	servidor := &http.Server{
		Addr: *direccion, Handler: api.Nueva(catalogo.ConEjemplos()),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second, IdleTimeout: time.Minute,
	}
	log.Printf("API de streaming disponible en http://%s", *direccion)
	log.Fatal(servidor.ListenAndServe())
}
