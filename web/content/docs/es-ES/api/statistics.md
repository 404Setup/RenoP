---
title: API de estadísticas de descargas
order: 14
category: Referencia de la API
description: Contabilización acotada de descargas, consultas jerárquicas, controles de repositorios y requisitos de tokens de API
---

# API de estadísticas de descargas

RenoP agrega las descargas de paquetes completadas sin almacenar una fila por petición. Los contadores incluyen el
número de descargas, los bytes lógicos y la hora de la última actualización. La atribución corresponde a la identidad
inmutable de la cuenta, por lo que cambiar el nombre de usuario no divide su historial.

Los repositorios Maven, npm, Cargo y Docker contabilizan por defecto. El motor no estructurado `files` requiere
activación.
Se excluyen las peticiones de sumas de comprobación, firmas separadas, metadatos Maven y archivos complementarios
Javadoc.
No se contabilizan `HEAD`, `304`, peticiones fallidas ni segmentos de rango posteriores al inicial. Docker registra una
extracción al devolver un manifiesto, en lugar de contar cada blob.

## Consultas de cuenta

`GET /api/statistics` devuelve estadísticas del propietario del token de API. `GET /api/statistics/users/:username`
mantiene ese mismo límite de cuenta; consultar otra exige un token de administrador del sistema.

Ambos endpoints requieren un token de API Bearer con `statistics:read`. Se rechazan las cookies de sesión del navegador
y las credenciales Basic. Antes de consultar, se vuelcan los contadores pendientes en memoria, de modo que una respuesta
correcta incluye las descargas ya aceptadas por el proceso actual del servidor.

## Consultas del sistema

`GET /api/statistics/system` requiere una cuenta administradora del sistema y el ámbito `admin:statistics`. Permite
agrupar por `user`, `repository`, `namespace`, `package` o `version`. Los endpoints de cuenta admiten todas las
agrupaciones salvo `user`.

Los filtros exactos opcionales son `username` (solo sistema), `repository`, `format`, `namespace`, `package` y
`version`.
La paginación usa `limit` entre 1 y 100 y un `offset` que empieza en cero, de hasta 1 000 000. Cada página también
devuelve
los valores agregados `count` y `bytes` de todo el resultado filtrado, además del número total de registros agrupados.

## Controles de repositorio

Los administradores consultan los indicadores efectivos con `GET /api/settings/repositories/download-statistics` y
actualizan uno con `PUT /api/settings/repositories/:name/download-statistics`. El cuerpo JSON es `{"enabled": true}` o
`{"enabled": false}`.

`DELETE /api/settings/repositories/:name/download-statistics` borra definitivamente los contadores persistidos y
pendientes.
En repositorios Docker también reinicia el contador de extracciones de compatibilidad mostrado en las páginas de
imágenes.
Eliminar un repositorio borra sus estadísticas automáticamente.

Los esquemas completos de respuesta y los límites de parámetros están definidos en `web/assets/openapi.yaml`.
