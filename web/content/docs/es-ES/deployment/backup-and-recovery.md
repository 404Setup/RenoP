---
title: Copias de seguridad, restauración y migración
order: 5
category: Despliegue
description: Copias coherentes, ensayos de restauración, migración de backends y recuperación ante desastres
---

# Copias de seguridad, restauración y migración

Una copia de RenoP solo está completa cuando permite restaurar conjuntamente configuración, políticas de repositorio,
estado de la base de datos y artefactos no reconstruibles. Copiar únicamente `index.json` o un bucket S3 no basta.

Las definiciones de repositorios forman parte de la copia de base de datos. El YAML antiguo solo se importa si todavía
no hay configuración de repositorios y no puede sustituir una instantánea existente. Guarda por separado los archivos
de migración si necesitas volver a una versión anterior de RenoP.

## Clasificar los datos

| Datos                        | Ubicación habitual                        | Función en la recuperación                                                          |
|:-----------------------------|:------------------------------------------|:------------------------------------------------------------------------------------|
| Configuración principal      | `renop-settings.db` o `RENOP_SETTINGS_DB` | Escucha, base de datos, proxy, seguridad, vistas previas y actualizador             |
| Definiciones de repositorios | Base de datos                             | Formato, visibilidad, réplicas, backend y políticas                                 |
| Base de datos                | `renop.db` o DSN externo                  | Cuentas, permisos, sesiones, tokens, equipos, revisiones, auditoría y mensajes      |
| Artefactos locales           | `storage_path`                            | Paquetes publicados, cargas y contenido externo en caché                            |
| Artefactos S3                | Bucket y prefijo por repositorio          | Paquetes publicados y caché en repositorios respaldados por S3                      |
| Índice de archivos           | `index.json` o `RENOP_INDEX`              | Instantánea de rendimiento útil, pero reconstruible a partir de datos autoritativos |
| Secretos TLS e integraciones | Proxy o gestor de secretos                | Necesarios para recuperar el mismo servicio público y sus integraciones             |

La salida web generada, las dependencias descargadas de la interfaz y las cachés de compilación se pueden regenerar
y no deben contener la única copia de ningún secreto operativo.

## Elegir un punto de coherencia

El procedimiento general más seguro es una copia en frío: bloquea tráfico nuevo, detén RenoP de forma ordenada,
obtén instantáneas de la base de datos y los artefactos, copia la configuración y reinicia el servicio. Así evitas
que un registro de base de datos apunte a un objeto capturado en otro momento.

Si no puedes interrumpir el servicio, usa copias transaccionalmente coherentes y instantáneas de almacenamiento con
un punto común de recuperación documentado. Copiar en vivo solo el archivo principal SQLite es inseguro: el registro
anticipado puede contener datos confirmados. Iniciar varias instantáneas a horas parecidas no garantiza su coherencia.

## Copiar un despliegue SQLite local

Detén RenoP con el mismo gestor que lo inicia. Tras finalizar el proceso, copia la base de datos cerrada, configuración,
archivo de repositorios, instantánea del índice y árbol de almacenamiento local.

```bash
install -d /backup/renop
cp renop-settings.db renop.db index.json /backup/renop/
rsync -a storage/ /backup/renop/storage/
```

Usa las rutas configuradas mediante `RENOP_SETTINGS_DB`, `RENOP_INDEX`, DSN de la base de datos y `storage_path`;
los nombres del ejemplo son predeterminados. Preserva propietarios, permisos y atributos extendidos cuando sean
necesarios, y deja espacio suficiente para archivos temporales de carga.

## Copiar bases de datos externas

Usa mecanismos admitidos por el proveedor: exportación lógica, copia física o instantánea gestionada. Incluye todas
las tablas RenoP y metadatos de migración. Cifra tráfico y archivos, registra versiones del servidor y del motor
y verifica la copia con las herramientas de restauración del proveedor.

Para MySQL o PostgreSQL, usa preferentemente una instantánea que reúna todas las tablas en una transacción o punto de
recuperación. Para ClickHouse, respeta los requisitos del despliegue y conserva los datos necesarios para el diario
transaccional de RenoP. No reconstruyas cuentas o equipos desde la interfaz después de perder la base de datos.

## Copiar artefactos locales y S3

En almacenamiento local, copia toda la raíz configurada. No filtres por extensión: metadatos, manifiestos, índices,
firmas y estados de carga pueden ser tan importantes como el archivo principal.

Para almacenamiento compatible con S3:

- Protege todos los buckets y `key_prefix` utilizados por los repositorios.
- Activa versionado o replicación cuando sea posible y prueba la recuperación de objetos, no solo sus listados.
- Separa las credenciales de copia de las usadas por RenoP.
- Preserva metadatos de objetos y verifica que las reglas de ciclo de vida no eliminen prematuramente la única copia.
- Mantén privado el bucket salvo que un diseño deliberado de descargas prefirmadas exija lo contrario.

Las cachés de réplicas normalmente se pueden repoblar, pero los artefactos publicados localmente pueden ser
irremplazables. Aplica retenciones distintas solo cuando puedas distinguirlos con fiabilidad.

## Restaurar en un entorno controlado

Restaura primero en un host o red aislados. Usa la versión de RenoP que creó la copia, confirma su funcionamiento
y realiza después la actualización como operación separada si hace falta.

1. Restaura `renop-settings.db`, certificados y secretos con permisos restrictivos.
2. Restaura la base de datos y verifica nombre de host, credenciales y ajustes TLS.
3. Restaura almacenamiento local o conecta exactamente el bucket y prefijo S3 correspondientes.
4. Restaura `index.json` si existe; si no, permite reconstruir índices desde el almacenamiento autoritativo.
5. Inicia RenoP sin tráfico público e inspecciona los errores de arranque.
6. Inicia sesión, lista repositorios y prueba lecturas representativas de paquetes.
7. Publica y elimina un paquete desechable con un token de ámbito reducido.
8. Reactiva tráfico solo tras verificar autorización, réplicas, revisiones, cuotas, vistas previas y auditoría.

Después de un incidente puede no convenir recuperar sesiones y tokens válidos. Revoca sesiones, rota tokens y
sustituye credenciales de base de datos, almacenamiento, OAuth, SMTP, proxy y firma según el alcance del incidente.

## Migrar el backend de un repositorio

Usa la migración de la administración de repositorios para serializar operaciones con el cambio de backend.
No edites directorios físicos, copies objetos activos al margen de RenoP ni cambies configuración antes de verificar
la copia.

Antes de migrar, registra recuentos de paquetes y versiones, bytes totales, políticas, ajustes de origen y destino
y capacidad libre. Después compara listados y resúmenes representativos, prueba lecturas y escrituras con clientes
nativos y conserva el origen como copia de reversión de solo lectura hasta acabar la ventana de aceptación.

## Ensayar la recuperación

Define objetivos de punto y tiempo de recuperación para todo el servicio, no solo la base de datos.
Restaura periódicamente la copia más reciente en un entorno vacío y registra:

- horas de inicio y finalización de la copia;
- versiones de RenoP, base de datos y servicios de almacenamiento;
- duración de restauración y pasos manuales;
- resultados de lectura y escritura para cada formato habilitado;
- objetos ausentes, errores de permisos, DNS o certificados obsoletos y acciones de seguimiento.

Una copia que nunca se ha restaurado es una suposición sin probar. Enlaza el procedimiento final desde la
[Lista de comprobación para producción](./production-checklist.md) y conserva una copia sin conexión para
interrupciones.

La compartición S3 guarda los datos en el espacio privado `.renop-content-v1`. Inclúyelo junto a los objetos de
repositorios en las copias y conserva el índice privado para reducir lecturas de metadatos tras reiniciar.
El índice es un flujo versionado de registros JSON compatible con instantáneas antiguas. Consulta la
[configuración de repositorios](/docs/configuration/repositories) para la deduplicación y recuperación.
