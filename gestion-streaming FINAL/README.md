# Sistema de Gestión de Streaming

**Entrega final del 13 de diciembre de 2026**  
Universidad Internacional del Ecuador (UIDE) · Programación Orientada a Objetos  
**Integrante:** Angulo Quizhpe Camilo Jampier  
**Docente:** Avalos Silva Hector Guillermo  
**Repositorio:** [gestion-streaming-go](https://github.com/DEVILVOID87/gestion-streaming-go)

## Objetivo

Administrar el catálogo de una plataforma ficticia de streaming. El sistema permite buscar títulos, consultar disponibilidad y guardar contenidos en una lista personal asociada a un perfil.

## Ejecutar

Instala Go 1.22 o superior y abre en VS Code la carpeta que contiene `go.mod`.

| Acción | Comando |
| --- | --- |
| Iniciar el menú de consola | `go run ./cmd/streaming` |
| Iniciar los servicios web | `go run ./cmd/api` |
| Ejecutar las pruebas | `go test -v ./...` |
| Revisar el código | `go vet ./...` |

Ctrl + Shift + B abre la consola desde VS Code. El menú permite listar, buscar, filtrar por disponibilidad, registrar títulos y cambiar su disponibilidad. La opción 0 cierra el programa.

La API escucha en `http://127.0.0.1:8080`. Cada proceso carga sus propios ejemplos. El catálogo, los perfiles y las listas se guardan en memoria durante la sesión. El prototipo gestiona metadatos de contenido audiovisual y utiliza perfiles locales de demostración.

## Ocho servicios web

| Método | Ruta | Función | Éxito |
| --- | --- | --- | --- |
| GET | `/api/contenidos` | Listar el catálogo | 200 |
| GET | `/api/contenidos/busqueda?titulo=andina` | Buscar por título o fragmento | 200 |
| GET | `/api/contenidos/disponibles` | Consultar títulos disponibles | 200 |
| POST | `/api/contenidos` | Registrar un título | 201 |
| PATCH | `/api/contenidos/{codigo}/disponibilidad` | Activar o desactivar un título | 200 |
| POST | `/api/perfiles` | Crear un perfil local | 201 |
| PUT | `/api/perfiles/{id}/lista/{codigo}` | Guardar un título en la lista | 200 |
| GET | `/api/perfiles/{id}/lista` | Consultar la lista personal | 200 |

Usa `Content-Type: application/json` en las solicitudes con cuerpo. Los tipos válidos son `Película`, `Serie` y `Documental`. La búsqueda ignora mayúsculas y distingue tildes.

```json
{"codigo":"S02","titulo":"Ruta Andina","tipo":"Serie","disponible":false}
```

El PATCH recibe `{"disponible":true}` y el POST de perfil recibe `{"id":"camilo","nombre":"Camilo"}`. El ID del perfil admite letras ASCII, números y guiones, hasta 40 caracteres. El PUT se envía sin cuerpo. Al repetirlo se conserva una sola entrada.

Los servicios utilizan `encoding/json` para serializar los resultados. Un listado vacío devuelve `[]`. Los servicios devuelven 400 por datos inválidos, 404 cuando falta un perfil o contenido requerido y 409 por un identificador duplicado.

## Demostración

Importa `demo/Streaming.postman_collection.json` en Postman. Con la API recién iniciada, ejecuta las solicitudes en el orden de la colección. La secuencia registra Ruta Andina, la busca, cambia su disponibilidad y la guarda en la lista de un perfil. Reinicia la API para repetir la demostración.

## Integración de los conocimientos

| Unidad | Aplicación en el código |
| --- | --- |
| 1 | Funciones, condiciones y selección de opciones en el menú. |
| 2 | Tipos, métodos, encapsulación e interfaz de la consola. |
| 3 | Mapa por código, slice que mantiene el orden, validación y pruebas del catálogo. |
| 4 | Servicios HTTP y serialización JSON. Integración de catálogo, perfiles y listas. |

`cmd/streaming` contiene el menú y `cmd/api` inicia el servidor. Ambos reutilizan las reglas de `interna/catalogo`. Los servicios y la representación JSON están en `interna/api`.

