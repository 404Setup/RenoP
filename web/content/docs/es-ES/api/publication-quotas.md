---
title: Cuotas de publicación
order: 18
category: Referencia API
description: Límites periódicos de publicación para cuentas y equipos globales
---

# Cuotas de publicación

Las cuotas acotan archivos cargados, bytes y publicaciones de proyectos completadas. Una instalación nueva
admite por defecto 600 archivos, 40 MiB y 20 publicaciones mensuales. Un administrador cambia los valores
globales o define excepciones por cuenta o equipo global.

## Política

`period` admite `day`, `week`, `month` o `lifetime`; los límites recurrentes usan UTC. Cero solo es válido
en excepciones de propietario y prohíbe esa operación. `unlimited`, exclusivo de administración, desactiva
consumo para ese propietario. Una excepción vacía restaura todos los valores globales.

`lifetime` acumula sin reinicios automáticos y aplica todos los límites. `period_start` y `period_end` son `0`.
El uso sobrevive limpieza y reinicios. Cambiar a recurrente no borra el uso vitalicio; volver reanuda su total.
El uso recurrente no se añade retroactivamente al vitalicio.

## Propiedad

Un paquete personal consume cuota de la cuenta que publica. Un paquete o dominio Maven vinculado a equipo
global consume solo cuota de ese equipo. Transferir propiedad cambia el propietario de cuota futuro,
no mueve historial. Descargas y actualizaciones de catálogo de réplicas nunca consumen cuota de publicación.

## Cómputo de uso

Cargo y npm cuentan un archivo y una publicación por versión aceptada. Docker cuenta descriptores de
manifiesto, configuración y capas y completa una publicación al enviar manifiesto. Maven cuenta cada PUT
como archivo y una publicación de proyecto al aceptar POM. `files` cuenta cada PUT como archivo y publicación.
Índices y sumas generados por el servidor no añaden uso separado.

Las cargas concurrentes crean primero reserva duradera con caducidad. Validar correctamente confirma;
rechazar o abandonar libera o permite limpieza programada. El estado incluye uso confirmado y reservas
activas para impedir exceder límites con solicitudes paralelas.

## Rutas

```http
GET /api/publication-quota
GET /api/publication-quota/users/{username}
PUT /api/publication-quota/users/{username}
GET /api/publication-quota/super-teams/{prefix}
PUT /api/publication-quota/super-teams/{prefix}
GET /api/settings/publication-quota
PUT /api/settings/publication-quota
```

La cuenta consulta su estado; miembros consultan el de su equipo global. Solo un administrador consulta
otras cuentas, cambia excepciones, usa `unlimited` o modifica valores globales.

## Aplicación de límites

Agotar cuota devuelve `429 Too Many Requests`. `X-Renop-Error-Code` distingue `publication_file_quota`,
`publication_byte_quota` y `publication_count_quota`. Se aplican después de autenticación, permisos,
reserva, vínculo de espacio de nombres y dominio Maven verificado; nunca conceden permisos ausentes.
