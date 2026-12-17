# Comedor Offline

Aplicación local para apoyar el registro de atención del comedor universitario cuando el sistema principal o Internet no estén disponibles.

## Estado

Versión `0.8.0`: integra los reportes diarios en la pantalla TUI. F3 muestra totales, atenciones por servicio, modalidad y horario, además del detalle de asistentes libres.

Para registrar atenciones, configure `institution.window` y cargue previamente en SQLite los estudiantes, modalidades y horarios del día. La aplicación crea la base de datos vacía; la importación y administración de esos datos aún no están incluidas.

## Requisitos

- Go 1.26 o posterior para compilar desde el código fuente (requerido por la versión del driver SQLite usada en esta entrega).

## Ejecución

Desde la raíz del proyecto:

```sh
go run ./cmd/comedor
```

Se puede indicar otro archivo de configuración con `-config`:

```sh
go run ./cmd/comedor -config ruta/config.json
```

Las rutas de almacenamiento relativas se resuelven desde la carpeta del archivo de configuración. Al iniciar, la aplicación prepara las carpetas configuradas, escribe logs en formato JSON y crea `schema_version` junto con las tablas iniciales en SQLite. La pantalla permite buscar y registrar estudiantes, registrar asistentes libres y consultar los reportes diarios con F3. La configuración avanzada y los respaldos siguen pendientes.

## Configuración

`config.json` contiene el nombre y versión de la aplicación, las rutas locales, la universidad, la ventanilla y las preferencias de idioma y tema. Los campos omitidos reciben valores predeterminados; el nombre y la versión tienen valores predeterminados para facilitar el arranque.

## Compilar para Windows

```sh
GOOS=windows GOARCH=amd64 go build -o Comedor.exe ./cmd/comedor
```
