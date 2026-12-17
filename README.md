# Comedor Offline

Aplicación local para apoyar el registro de atención del comedor universitario cuando el sistema principal o Internet no estén disponibles.

## Estado

Versión `0.2.0`: la aplicación carga su configuración JSON, prepara las carpetas locales, inicializa un log JSON, crea automáticamente una base de datos SQLite y controla la versión de su esquema. La TUI y los casos de uso de atención se incorporarán en versiones posteriores.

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

Las rutas relativas de `storage` se resuelven desde la carpeta del archivo de configuración. Al iniciar, la aplicación prepara las carpetas configuradas, escribe logs en formato JSON y crea `schema_version` junto con las tablas iniciales en SQLite.

## Configuración

`config.json` contiene el nombre y versión de la aplicación, las rutas locales, la universidad, la ventanilla y las preferencias de idioma y tema. Los campos omitidos reciben valores predeterminados; el nombre y la versión tienen valores predeterminados para facilitar el arranque.

## Compilar para Windows

```sh
GOOS=windows GOARCH=amd64 go build -o Comedor.exe ./cmd/comedor
```
