# Changelog

## [0.9.2] - Exportación CSV de atenciones

- Se añadió la exportación CSV del reporte de atenciones por fecha y tipo de servicio (desayuno, almuerzo o cena), incluyendo beneficiarios, atenciones libres y comensales provisionales.
- El archivo se genera en la carpeta configurada en `storage.export_path` con el nombre `atenciones_AAAA-MM-DD_<servicio>.csv`, en UTF-8 con BOM.
- La vista F7 permite exportar con la tecla `E` usando la fecha y el servicio seleccionados (B/A/C).
- Se agregó la ruta de exportación a la configuración, con valor predeterminado `exports`.

## [0.9.1] - Ajustes de estudiantes y pantalla

- Se eliminó el campo UUID del modelo y del esquema. La migración de esquema 1 a 2 conserva los demás campos y relaciones de estudiantes existentes.
- Se ajustó el ancho útil de los paneles TUI para conservar el borde derecho y responder al tamaño de la terminal.
- Se añadió paginación SQLite para estudiantes, con lotes de hasta 100 registros en F4.

## [0.9.0] - CRUD de modelos

- Se añadieron operaciones crear, consultar, listar, actualizar y eliminar para estudiantes, modalidades de acceso, horarios, operadores, categorías provisionales y estudiantes provisionales.
- F4 abre el menú de administración con formularios para altas y ediciones, selección de registros y confirmación antes de eliminar.
- Se añadieron consultas por ID y fecha para atenciones e intentos; ambos historiales conservan operaciones de alta y lectura.
- Se agregaron validaciones de datos en la capa de aplicación y traducción de restricciones SQLite a conflictos de repositorio.
- Se conectó el servicio de administración al contexto principal de la aplicación.

## [0.8.0] - Reportes

- Se añadieron consultas SQLite para totales diarios, desglose por modalidad y horario, y detalle de atenciones libres.
- Se creó el caso de uso que reúne las vistas del reporte diario.
- F3 abre una vista desplazable con las cuatro secciones; la pantalla principal también muestra los totales diarios.
- Los reportes se actualizan al abrirlos y después de una atención registrada correctamente.

## [0.7.0] - Registro de atención

- Se conectó la interfaz TUI con los servicios de aplicación y repositorios SQLite.
- ENTER registra al estudiante buscado por DNI o código, con validación de servicio, horario, modalidad, elegibilidad y duplicados.
- F2 abre el formulario de atención libre cuando hay un servicio activo.
- La pantalla muestra el servicio vigente, los datos encontrados y los datos de la atención anterior si ya existe un registro.
- Las operaciones de persistencia se ejecutan como comandos de Bubble Tea para mantener la pantalla receptiva.
- Se requiere configurar la ventanilla y cargar previamente estudiantes, modalidades y horarios en SQLite.

## [0.6.0] - Casos de uso

- Se añadieron servicios de aplicación para buscar estudiantes y coordinar la atención de beneficiarios y asistentes libres.
- El registro valida horario, modalidad activa, elegibilidad, modalidad libre y duplicados, y conserva el intento y su resultado.
- Los casos de uso devuelven el resultado anterior cuando detectan una atención duplicada.

## [0.5.0] - Repositorios

- Se definieron interfaces de repositorio en el dominio para estudiantes, horarios, atenciones e intentos.
- Se añadieron adaptadores SQLite para buscar estudiantes por DNI o código, consultar horarios, detectar atenciones existentes, registrar atenciones y persistir intentos.
- Se añadieron errores comunes de registro no encontrado y conflicto de unicidad.

## [0.4.0] - Dominio

- Se añadieron entidades independientes de infraestructura para estudiantes, modalidades de acceso, operadores, horarios, atenciones, intentos y registros provisionales.
- Se añadieron tipos para servicios de comida, tipos de registro y resultados de intentos.
- Se incorporaron reglas puras de elegibilidad por comida y disponibilidad de horario.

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
