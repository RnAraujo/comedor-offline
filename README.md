# Comedor Offline

Aplicación local para apoyar el registro de atención del comedor universitario cuando el sistema principal o Internet no estén disponibles.

## Estado

Versión `0.9.2`: agrega la exportación CSV del reporte de atenciones por fecha y servicio (desayuno, almuerzo o cena) desde la vista F7 con la tecla `E`. F4 administra los datos maestros y provisionales; F3 muestra los reportes diarios.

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

Las rutas de almacenamiento relativas se resuelven desde la carpeta del archivo de configuración. Al iniciar, la aplicación prepara las carpetas configuradas, escribe logs en formato JSON y crea `schema_version` junto con las tablas iniciales en SQLite. F1/ENTER registra estudiantes, F2 busca comensales del padrón provisional, F3 consulta reportes y F4 administra estudiantes, modalidades, horarios, operadores y registros provisionales. Los respaldos siguen pendientes.

## Configuración

`config.json` contiene el nombre y versión de la aplicación, las rutas locales, la universidad, la ventanilla y las preferencias de idioma y tema. `storage.export_path` define la carpeta de los CSV exportados (valor predeterminado `exports`, resuelta desde el archivo de configuración). `interface.records_per_page` determina cuántos registros muestra cada página (entre 1 y 200; el valor predeterminado es 100). Los campos omitidos reciben valores predeterminados; el nombre y la versión tienen valores predeterminados para facilitar el arranque.

En la vista F7 (Estudiantes atendidos), seleccione la fecha con `←/→` y un servicio específico con `B` (desayuno), `A` (almuerzo) o `C` (cena); luego presione `E` para exportar el reporte de atenciones a `atenciones_AAAA-MM-DD_<servicio>.csv` en la carpeta configurada. El CSV incluye beneficiarios, atenciones libres y comensales provisionales.

## Compilar para Windows

```sh
GOOS=windows GOARCH=amd64 go build -o Comedor.exe ./cmd/comedor
```
