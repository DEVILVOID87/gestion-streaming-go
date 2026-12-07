# Sistema de Gestión de Streaming

Aprendizaje Autónomo 2 · Programación Orientada a Objetos  
Universidad Internacional del Ecuador (UIDE) · Facultad de Ingeniería  
Angulo Quizhpe Camilo Jampier · Docente Avalos Silva Hector Guillermo

## Ejecutar desde Visual Studio Code

1. Instala [Go 1.22 o superior](https://go.dev/dl/) y abre una terminal nueva para confirmar con `go version`. El proyecto utiliza la biblioteca estándar.
2. Extrae el ZIP. En Visual Studio Code, elige **Archivo → Abrir carpeta** y abre **gestion-streaming-go**, la carpeta que contiene `go.mod`.
3. Presiona **Ctrl + Shift + B** para iniciar **Streaming: ejecutar**. La aplicación recibe las opciones directamente en la terminal integrada.
4. Para ejecutar las pruebas, abre la paleta con **Ctrl + Shift + P**, elige **Tareas: Ejecutar tarea** y selecciona **Streaming: ejecutar pruebas**.

También puedes usar la terminal integrada:

```powershell
go run ./cmd/streaming
go test -v ./...
go vet ./...
```

La extensión oficial **Go** (`golang.Go`) es opcional para estos comandos y aporta asistencia en la edición. Si el editor ya estaba abierto cuando instalaste Go, reinícialo para que reciba la nueva configuración de PATH.

## Funciones del menú

| Opción | Función | Ejemplo |
| --- | --- | --- |
| 1 | Listar el catálogo completo | Muestra tres contenidos iniciales y su disponibilidad. |
| 2 | Buscar por título o fragmento | `CRISTAL` encuentra *Horizonte de Cristal*. |
| 3 | Listar solo los contenidos disponibles | Al iniciar aparecen P01 y S01. |
| 4 | Registrar un contenido disponible | Código S02, título *Ruta Andina*, tipo 2. |
| 5 | Cambiar la disponibilidad de un contenido | Introduce D01 y `s` para habilitarlo. |
| 0 | Salir | Al volver a ejecutar se cargan los ejemplos iniciales. |

## Paso 1. Continuación del plan

El Autónomo 1 propuso un prototipo local en Go para gestionar películas, series y documentales. Su primera fase contemplaba datos de ejemplo, consulta de títulos y filtro de disponibilidad. Este avance implementa esas tres funciones y agrega alta de contenido y cambio de disponibilidad para comprobar las reglas del catálogo con entradas de usuario. Los perfiles, las listas personales, las suscripciones ficticias, el historial y la persistencia quedan como fases posteriores.

| Tipo o elemento | Ubicación | Responsabilidad y relación con el Autónomo 1 |
| --- | --- | --- |
| `Contenido` | `interna/catalogo/catalogo.go` | Estructura equivalente a la entidad de dominio. Conserva el código, el título, el tipo y la disponibilidad. Sus métodos permiten consultar los atributos. |
| `Tipo` | `interna/catalogo/catalogo.go` | Define las tres categorías de contenido y participa en la validación del registro. |
| `Catalogo` | `interna/catalogo/catalogo.go` | Encapsula los datos en memoria y aplica las reglas de registro, búsqueda y disponibilidad. |
| `ServicioCatalogo` | `cmd/streaming/main.go` | Interfaz Go que define el contrato del catálogo con la consola. `*Catalogo` satisface este contrato. |
| `ejecutar` y `mostrar` | `cmd/streaming/main.go` | Reciben opciones y presentan resultados. La consola consume el contrato y las reglas quedan en el dominio. |

### Análisis y decisión

Las publicaciones oficiales de Go describen el slice como una secuencia y muestran que el recorrido de un mapa carece de un orden garantizado [2, 3]. Un slice por sí solo permitiría resolver el problema, aunque verificar códigos duplicados y localizar un registro para cambiar su disponibilidad exigiría recorrer la colección. Un mapa por sí solo facilitaría esas operaciones, aunque para presentar un orden estable sería necesario ordenar las claves o guardar el orden aparte. Elegí un mapa para identificar cada contenido y un slice de códigos para conservar el orden de alta. Esta elección añade memoria para el índice y obliga a mantener ambas estructuras coordinadas. Para este prototipo, `Registrar` concentra la escritura en ambas estructuras tras validar la entrada. [2, 3]

La búsqueda parcial y el filtro recorren los títulos o elementos almacenados. Su costo crece aproximadamente de forma lineal con el tamaño del catálogo, y el costo de la búsqueda también depende de la longitud de los títulos. La búsqueda ignora mayúsculas y espacios externos, y conserva la distinción de tildes. Las funciones de filtrado devuelven resultados nuevos y conservan el enfoque funcional propuesto en el Autónomo 1. [1]

### Conclusiones y logros

La meta prioritaria era completar las consultas del catálogo. El menú permite listar las tres categorías, buscar por una parte del título y consultar la disponibilidad. Incorporar el registro y el cambio de estado permitió verificar las reglas del sistema con entradas válidas e inválidas. El catálogo conserva el orden de alta y el rechazo de un código duplicado preserva el registro original. La implementación trabaja en memoria durante una sesión, por lo que los cambios se reinician al cerrar. Una futura capa de almacenamiento tendría que preservar la identidad, el estado y el orden de los contenidos.

## Paso 2. Desarrollo del sistema

- **Encapsulación.** `Contenido` y `Catalogo` tienen campos sin exportar. Fuera del paquete, el contenido se consulta mediante métodos y la disponibilidad cambia mediante una operación que verifica el código. El listado se construye como una colección nueva y entrega elementos por valor.
- **Interfaz.** `ejecutar` recibe un `ServicioCatalogo`. La verificación de compilación en `main.go` comprueba que `*catalogo.Catalogo` cumple el conjunto de métodos. Go satisface las interfaces mediante los métodos del tipo. [4]
- **Manejo de errores.** El dominio devuelve `error` ante datos obligatorios vacíos, categorías incorrectas, códigos duplicados o cambios sobre códigos inexistentes. La consola comunica los errores y mantiene la sesión activa. Si se cierra la entrada a mitad de un registro, el programa sale sin guardar esa entrada.
- **Comentarios.** El código documenta el contrato, el uso coordinado del mapa y el slice, y la devolución de una colección independiente en la búsqueda.

### Pruebas

| Caso | Resultado esperado |
| --- | --- |
| Alta válida y validación de código, título y categoría | Se registra solo el contenido válido. |
| Código repetido con otro uso de mayúsculas | El sistema rechaza la alta duplicada y conserva los datos originales. |
| Búsqueda parcial, vacía y sin coincidencias | Encuentra solo las coincidencias válidas. |
| Cambio de disponibilidad y código inexistente | Se actualiza el contenido existente y se devuelve un error para un código inválido. |
| Modificar la colección devuelta | El catálogo conserva sus datos y su orden de alta. |
| Entrada interrumpida a mitad de un registro | El contenido incompleto queda fuera del catálogo. |

### Fuentes

1. Angulo Quizhpe, C. J. (2026). *Sistema de Gestión de Streaming*. Aprendizaje Autónomo 1, UIDE.
2. The Go Authors. [Go Slices: usage and internals](https://go.dev/blog/slices-intro).
3. Gerrand, A. (2013). [Go maps in action](https://go.dev/blog/maps).
4. The Go Authors. [The Go Programming Language Specification, Interface types](https://go.dev/ref/spec#Interface_types).

Repositorio señalado en el Autónomo 1: [gestion-streaming-go](https://github.com/DEVILVOID87/gestion-streaming-go).
