# Changelog

## [0.3.0] - Interfaz TUI

- Se añadió la pantalla principal con Bubble Tea, Bubbles y Lip Gloss.
- La pantalla muestra fecha, hora, servicio, ventanilla, búsqueda, estado, estadísticas y atajos.
- ESC sale de la aplicación; los demás atajos indican el estado de las funciones aún no implementadas.

## [0.2.0] - Persistencia SQLite inicial

- Se añadió `modernc.org/sqlite` y una capa de apertura basada en `database/sql`.
- La base de datos y el esquema inicial se crean automáticamente al arrancar.
- Se añadió `schema_version` para controlar la versión del esquema.
- El esquema inicial incluye estudiantes, modalidades, horarios, atenciones, intentos, operadores y registros provisionales.
- La conexión queda disponible en el contexto de aplicación para los próximos repositorios.
- La versión mínima de Go sube a 1.26 por el requisito del driver disponible en el entorno.

## [0.1.0] - Infraestructura inicial

- Se amplió la configuración JSON para almacenamiento, institución e interfaz.
- Se añadieron valores predeterminados, validación y resolución de rutas relativas al archivo de configuración.
- El arranque prepara las carpetas de base de datos y respaldos, e inicializa logging estructurado en JSON.
- Se añadió la opción `-config` y una salida de consola que informa la configuración activa.
