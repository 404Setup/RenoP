---
title: Resolución de problemas
order: 5
category: Guías
description: Diagnostica arranque, autenticación, proxies, protocolos, réplicas y almacenamiento empezando por el estado
---

# Resolución de problemas

Empieza por el estado HTTP, URL exacta, formato y visibilidad del repositorio y tipo de credencial. No cambies varios
ajustes a la vez: un cliente puede ocultar la respuesta original del servidor tras un mensaje genérico propio.

## Recopilar pruebas mínimas

Antes de reiniciar o eliminar estado, registra:

- versión de RenoP y hora de arranque;
- hora de la solicitud, método, URL sin secretos y estado de respuesta;
- nombre, formato y visibilidad del repositorio, y si hay réplicas o revisión de publicaciones;
- nombre y versión del cliente, comando y registro detallado sin secretos;
- líneas relevantes del servidor y, si existe, `X-Renop-Error-Code`;
- accesibilidad de base de datos y almacenamiento, espacio libre y cambios recientes de configuración.

Nunca pegues cookies de sesión, secretos de tokens, contraseñas, claves S3, secretos OAuth ni cabeceras completas
de autorización en una incidencia o conversación.

## El proceso no arranca

Comprueba primero rutas y directorio de trabajo. Las rutas relativas de `renop-settings.db`, base SQLite,
`index.json` y almacenamiento local se resuelven desde el entorno de trabajo del servicio, que puede diferir
de una consola interactiva.

Las causas comunes son puerto ocupado, YAML mal formado, DSN inaccesible, permisos de escritura ausentes,
archivos TLS inválidos o secretos que la cuenta de servicio no puede leer. La contraseña inicial solo afecta
al arranque de la cuenta: cambiar `RENOP_DEFAULT_ADMIN_PASSWORD` no restablece un administrador existente.

## El estado es correcto pero la aplicación falla

```bash
curl -i https://packages.example.com/api/status/health
```

`"UP"` confirma que el proceso atiende la ruta de estado. No valida acceso, escrituras en base de datos,
almacenamiento local o S3, réplicas ni políticas de publicación. Continúa con una solicitud autenticada del
navegador y una operación de paquete desechable en el backend afectado.

Si la interfaz anuncia una versión más reciente, recárgala antes de investigar errores de decodificación protobuf
o rutas ausentes. La caché del navegador o proxy podría conservar JavaScript de otra versión del servidor.

## Interpretar el estado antes del mensaje

| Estado | Primeras comprobaciones                                                                                                      |
|:-------|:-----------------------------------------------------------------------------------------------------------------------------|
| `400`  | Protobuf/JSON mal formado, ruta o nombre inválidos, campo obligatorio ausente u operación no compatible                      |
| `401`  | Credencial ausente, caducada, mal formada o de tipo prohibido; cookie no devuelta mediante HTTPS o proxy                     |
| `403`  | Permisos de cuenta, ámbitos o destinos del token, nivel de equipo, visibilidad, modo de depuración o rol de revisión         |
| `404`  | Repositorio o ruta incorrectos, recurso oculto, versión ausente, fallo de réplica o datos privados ocultados deliberadamente |
| `409`  | Conflicto de versión o etiqueta inmutable, reserva existente, transición de estado o decisión concurrente                    |
| `413`  | Límite del proxy o servidor; comprueba tamaño de capa o artefacto y búferes                                                  |
| `429`  | Control de frecuencia o concurrencia; respeta la espera indicada y reduce el trabajo paralelo                                |
| `5xx`  | Fallo de base de datos, almacenamiento, origen externo, firma, extracción o interno; inspecciona los registros               |

Los mensajes de texto son para personas y pueden cambiar. Usa estado, cuerpo estructurado propio del protocolo
y cabecera estable de error cuando exista.

## Autenticación y sesiones del navegador

La administración usa la cookie HttpOnly `renop_session`. Las rutas privadas de seguridad de cuentas no aceptan
contraseña, token Bearer, `Authorization: Session` ni sesión en la URL. Confirma HTTPS, reenvío correcto de esquema
y nombre de host por el proxy y devolución de la cookie al mismo origen desde el navegador.

Para automatizar, usa un token Bearer de API con ámbito. El acceso efectivo intersecta ámbitos y destinos del token,
permisos actuales de cuenta, política del repositorio y equipo del paquete. Emitir un token más amplio no corrige
permisos ausentes de la cuenta o el equipo.

## Maven y Gradle

- Confirma que la URL termina en el nombre del repositorio RenoP y no en `/api`.
- Haz coincidir `<server><id>` con el identificador en `distributionManagement` o el repositorio de dependencias.
- Usa el nombre de cuenta como usuario Basic y un token limitado como contraseña.
- Verifica que `groupId` pertenece a un dominio controlado por la cuenta y que esta tenga el nivel de equipo requerido.
- En repositorios firmados carga la firma separada necesaria y comprueba el registro del servidor, no solo el nombre.
- Una republicación inmutable debe fallar; no la fuerces eliminando archivos del servidor.

## Cargo

- Usa una URL dispersa con repositorio y barra final, por ejemplo `sparse+https://packages.example.com/crates/`.
- Ejecuta `cargo login --registry <name>` y guarda el token RenoP completo esperado por Cargo.
- Distingue ámbitos `repository:publish`, `package:create`, ciclo de vida y administración de equipos.
- La primera publicación puede fallar de forma segura si no se comprueba el nombre externo; reintenta al recuperar
  conectividad, sin dar por reservado el nombre.
- Mientras la revisión esté pendiente, el archivo aceptado aún no aparece en el índice disperso ni catálogo público.

## npm

- Define el registro con la ruta del repositorio, no solo el host; configura un registro por ámbito cuando haga falta.
- Revisa la entrada exacta del token en `.npmrc` del usuario o CI y no la incluyas en el proyecto.
- Reserva el paquete antes de publicar cuando lo requiera la política.
- Las versiones son inmutables; más concurrencia no arregla una versión en conflicto.
- En paquetes replicados distingue si la versión es externa o local antes de modificar equipo o etiquetas.

## Docker y OCI

- Inicia sesión en el host del registro; pasa nombres de imágenes y repositorios a `pull`, `push` o Podman por separado.
- Usa certificados confiables para el cliente; habilita registros inseguros solo en pruebas aisladas.
- Crea o reserva imagen o espacio de nombres requerido antes de la primera publicación.
- Conserva el desafío `/v2/` y el intercambio `/v2/token` a través del proxy. Quitar `Authorization` o reescribir rutas
  rompe el flujo Bearer.
- Si falla una publicación, identifica blob, manifiesto o etiqueta rechazados y compara resumen y tipo de medio
  con la respuesta del servidor.

## Réplicas, almacenamiento y proxies inversos

Un fallo de réplica puede ser un `404` externo, caché negativa, rechazo de lista permitida, credencial caducada,
fallo de proxy o confirmación local. Compara una solicitud directa desde el host RenoP con otra a través de RenoP,
sin eludir autorización en producción.

En S3 comprueba endpoint, región, estilo de rutas, bucket, prefijo, reloj, confianza TLS y permisos de lectura,
escritura, listado y eliminación. Prueba URL prefirmadas desde la red del cliente. En almacenamiento local comprueba
propiedad, espacio, capacidad temporal y renombrado atómico del sistema de archivos.

En cargas grandes desactiva búferes de solicitudes, elimina límites del cuerpo y amplía tiempos de espera.
Confía en cabeceras reenviadas solo desde proxies configurados; de lo contrario pueden falsearse límites e IP de
auditoría.

## Escalar con un caso reproducible

Reduce el fallo a un repositorio, un paquete desechable y un comando. Incluye configuración sin secretos, estados
esperado y real y si funciona directamente sin el proxy inverso. Indica recuperaciones ya intentadas.
No elimines base de datos, prefijo de almacenamiento ni propiedad del paquete antes de recopilar pruebas.

Para detalles de clientes API, consulta [Integración HTTP](../api/client-integration.md). Para validar el despliegue,
usa la [Lista de comprobación para producción](../deployment/production-checklist.md).
