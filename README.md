Sistema de gestión de streaming en Go
Proyecto académico orientado a diseñar un prototipo para gestionar el catálogo de una plataforma ficticia de streaming. La propuesta permite organizar películas, series y documentales y consultar contenido por título.

El sistema simula la gestión del servicio: no transmite videos comerciales, no cobra suscripciones ni utiliza cuentas reales.
Estado del proyecto
Esta entrega documenta la planificación del prototipo. El repositorio se inicia con este README; la estructura y las funciones descritas corresponden al desarrollo previsto. Este archivo por sí solo no contiene una aplicación ejecutable.
Objetivo general
Diseñar e implementar en Go un sistema sencillo que mantenga un catálogo audiovisual organizado, permita consultar contenido por título y ofrezca una base modular para incorporar perfiles y listas personales en futuras versiones.
Objetivos específicos
- Definir una estructura clara para representar películas, series y documentales.
- Consultar el catálogo y filtrar el contenido disponible.
- Aplicar reglas de negocio mediante funciones pequeñas y reutilizables.
- Separar la lógica del dominio de la entrada y salida para facilitar futuras ampliaciones.
Alcance inicial
La primera versión se plantea como una aplicación local de consola, con datos de ejemplo almacenados en memoria. Incluirá la carga de un catálogo de muestra, la visualización del contenido disponible y la búsqueda por título.

Los datos no persistirán entre ejecuciones. No se contempla inicialmente una base de datos ni un despliegue público.

Quedan fuera del alcance la reproducción y el alojamiento de video, los pagos reales, la autenticación para un entorno productivo y las recomendaciones basadas en datos personales.
Módulos propuestos
Módulo	Responsabilidad	Etapa
Catálogo	Representar, listar, buscar y filtrar películas, series y documentales.	Inicial
Perfiles	Modelar perfiles y preferencias básicas.	Futura
Listas personales	Guardar y consultar títulos que un perfil desea ver.	Futura
Suscripciones	Modelar planes y estados de suscripciones ficticias, sin cobros.	Futura
Historial	Registrar títulos vistos y avances de reproducción simulados.	Futura


Arquitectura propuesta
La aplicación separará la interacción por consola de los tipos y las reglas del catálogo. Una capa de almacenamiento podrá incorporarse posteriormente sin mezclar la persistencia con las funciones del dominio.
Ruta prevista	Responsabilidad
cmd/streaming/main.go	Punto de entrada, coordinación y presentación de resultados.
internal/catalogo/	Tipo Content y funciones para consultar el catálogo.
internal/profile/	Reglas de perfiles y listas personales, en una etapa posterior.
internal/storage/	Adaptadores de lectura y escritura persistente, en una etapa posterior.
go.mod	Declaración del módulo de Go cuando se incorpore el código.
README.md	Descripción, alcance y planificación del proyecto.


Se utiliza el nombre internal, siguiendo la organización documentada por Go para paquetes internos. Las rutas de la tabla son una propuesta; no representan archivos ya implementados.

El flujo previsto comienza con la solicitud del usuario. El programa recibe la entrada, invoca las funciones del catálogo y presenta el resultado. Si después se incorpora almacenamiento, se conectará desde la capa de coordinación.
Enfoque funcional
Aunque Go es un lenguaje multiparadigma, el proyecto aplicará principios de programación funcional en las reglas del dominio:
- Funciones que reciben datos y devuelven resultados.
- Ausencia de estado global mutable en la lógica del catálogo.
- Consultas que no modifican la lista recibida.
- Entrada y salida por consola separadas de las reglas de negocio.
Por ejemplo, se propone una función Search que reciba una lista de contenidos y una consulta, y devuelva una nueva lista con los títulos coincidentes. La búsqueda no distinguirá entre mayúsculas y minúsculas. Mostrar los resultados será responsabilidad del programa principal.
Paquetes y dependencias
La primera versión utilizará únicamente la biblioteca estándar de Go.
Paquete	Uso previsto	Etapa
fmt	Mostrar el catálogo y mensajes en consola.	Inicial
strings	Normalizar texto y buscar coincidencias sin distinguir mayúsculas.	Inicial
net/http	Crear una API HTTP si se incorpora una interfaz web.	Futura
encoding/json	Leer y codificar datos JSON para archivos o una API.	Futura


No se prevén dependencias de terceros en esta etapa.
Plan de desarrollo
1. Definir el tipo Content y los datos de ejemplo.
2. Implementar la consulta del catálogo y la búsqueda por título.
3. Conectar las funciones con la interfaz de consola.
4. Comprobar búsquedas con coincidencias, sin resultados y con diferencias de mayúsculas.
5. Documentar los requisitos y comandos de ejecución una vez que exista una versión ejecutable.
Criterios de aceptación previstos
- El catálogo representa películas, series y documentales.
- La consulta muestra los contenidos disponibles.
- La búsqueda encuentra coincidencias sin distinguir mayúsculas y minúsculas.
- Una búsqueda sin coincidencias devuelve un resultado vacío y un mensaje comprensible.
- Las funciones de consulta conservan los datos originales.
- La lógica del catálogo funciona separada de la presentación en consola.
Ejecución
Esta entrega contiene documentación. No es necesario instalar Go para leer o publicar el README en GitHub.

Cuando se incorpore el código, se documentarán la versión de Go requerida, la configuración del módulo y los comandos exactos para ejecutar y comprobar el prototipo.
