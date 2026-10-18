---
title: API de actualización en el servidor
order: 13
category: Referencia de la API
description: Consulta de actualizaciones, cambio de canal y aplicación de actualizaciones
---

# API de actualización en el servidor

Los paquetes en línea deben proceder del host oficial de RenoP o de la ruta de lanzamientos de GitHub mediante URL HTTPS
canónicas y redirecciones confiables. Cada ejecutable de RenoP incluye un bloque de firma integrado al final del binario
similar a Android APK Signature Scheme v2. Tanto el arranque como las actualizaciones verifican esa firma directamente
sobre el ejecutable; ya no se usan archivos `.br.sig` separados ni omisiones manuales.

Las mutaciones requieren sesión de administrador o token con `admin:updates`. Los errores devuelven JSON y la cabecera
`X-Renop-Error-Code`. Las respuestas correctas devuelven protobuf binario `UpdateState` (`application/x-protobuf`)
según `proto/api/v1/api.proto`.

## Leer el estado del actualizador

`GET /api/updater/status` devuelve `UpdateState` con estado `idle`, `checking`, `available`, `downloading`,
`ready_to_restart`, `restarting`, `disabled` o `error`. En contenedores las mutaciones devuelven `409` con
`container_managed`.

## Comprobar el canal configurado

`POST /api/updater/check?channel=release|nightly` devuelve `UpdateState` binario. El parámetro opcional sustituye el
canal actual para esta solicitud.

## Iniciar una instalación en línea

`POST /api/updater/install` descarga el paquete, verifica SHA-256, extrae el ejecutable (`.br` o `.zip`), valida
sistema operativo y arquitectura, extrae la firma integrada, comprueba que coincida con el programa en ejecución y
verifica formato, vigencia, firma y hash antes de preparar el reinicio.

## Instalar un paquete sin conexión

`POST /api/updater/upload` acepta el campo multipart `file` o `package` con un paquete `.br` o `.zip`. Para archivos
grandes use carga fragmentada con `purpose=updater` y `POST /api/upload/chunked/{upload_id}/complete`.
Los paquetes sin conexión aplican las mismas comprobaciones. Si la firma falta, no es válida, expiró o no coincide, se
rechaza con `400` y `signature_verification_failed` y se elimina el binario temporal.

## Reiniciar

`POST /api/updater/restart` vuelve a verificar el ejecutable preparado contra la firma actual, lo instala si es válido y
reinicia RenoP. Si falla la verificación, elimina el archivo y rechaza el arranque.

## Códigos de error estables

`X-Renop-Error-Code` puede devolver `forbidden`, `insufficient_space`, `missing_file`, `install_busy`,
`invalid_package`, `incompatible_binary`, `signature_verification_failed`, `package_too_large`,
`package_processing_failed`, `check_failed`, `notification_failed`, `restart_failed` o `container_managed`.
