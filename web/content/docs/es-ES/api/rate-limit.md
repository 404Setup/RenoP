---
title: Límites de solicitudes y protección
order: 12
category: Referencia API
description: Algoritmos de límites, detección de anomalías y defensa por IP
---

# Límites de solicitudes y protección

RenoP combina límites de varios niveles y mitigación de anomalías contra fuerza bruta, denegación de servicio
y extracción masiva de datos.

## Límites anónimos

Las IP sin autenticar se rigen por un depósito de tokens con ventana deslizante:

- **Descargas públicas**: Límites amplios.
- **Búsqueda y metadatos**: Límites más estrictos; superar umbral devuelve `429 Too Many Requests`.

## Fallos repetidos de autenticación y bloqueos IP

- Credenciales o accesos fallidos con `401 Unauthorized` o `403 Forbidden` se cuentan por IP.
- Tras diez fallos, solicitudes posteriores reciben `403 Forbidden`. El contador caduca cinco minutos después
  del último fallo contado; los rechazos no amplían el plazo.
- Desafíos anónimos y denegaciones de permisos de sesiones válidas no cuentan. Páginas y recursos estáticos
  siguen accesibles.

## Concurrencia (`max_active_requests`)

Configura `server.max_active_requests` en ajustes, con valor predeterminado 512:

- Al alcanzar el máximo de solicitudes simultáneas, las entrantes reciben `503 Service Unavailable`.

## Proxies de confianza

Detrás de proxies o CDN configura `server.trusted_proxies` y `server.cdn_ip_header` para evaluar IP reales,
no las del proxy.
