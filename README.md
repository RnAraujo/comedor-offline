# Comedor Offline

Aplicación local para apoyar el registro de atención del comedor universitario cuando el sistema principal o Internet no estén disponibles.

## Estado

Versión `0.1.0`: infraestructura inicial. La aplicación carga su configuración JSON, crea las carpetas locales de base de datos y respaldos, inicializa un log JSON y muestra la configuración activa. La interfaz TUI, SQLite y los casos de uso de atención se incorporarán en versiones posteriores.

## Requisitos

- Go 1.25 o posterior para compilar desde el código fuente.

## Ejecución

Desde la raíz del proyecto:

```sh
go run ./cmd/comedor
```

Se puede indicar otro archivo de configuración con `-config`:

```sh
go run ./cmd/comedor -config ruta/config.json
```

Las rutas relativas de `storage` se resuelven desde la carpeta del archivo de configuración. Al iniciar, la aplicación prepara las carpetas configuradas y escribe logs en formato JSON.

## Configuración

`config.json` contiene el nombre y versión de la aplicación, las rutas locales, la universidad, la ventanilla y las preferencias de idioma y tema. Los campos omitidos reciben valores predeterminados; el nombre y la versión tienen valores predeterminados para facilitar el arranque.

## Compilar para Windows

```sh
GOOS=windows GOARCH=amd64 go build -o dist/Comedor.exe ./cmd/comedor
```
