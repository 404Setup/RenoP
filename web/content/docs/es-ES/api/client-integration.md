---
title: Integración de la API HTTP
order: 19
category: Referencia de la API
description: Selección de familias de API, tipos protobuf, credenciales, errores, reintentos y compatibilidad de clientes
---

# Integración de la API HTTP

RenoP ofrece gestión y varios protocolos de paquetes desde el mismo origen. Elige primero la familia de API, antes de
representación o credencial; tratar todas las rutas como REST JSON es incorrecto.

## Elegir la API correcta

| Interfaz                        | Rutas habituales                            | Cliente previsto                                             |
|:--------------------------------|:--------------------------------------------|:-------------------------------------------------------------|
| API de gestión y navegador      | `/api/...`                                  | Interfaz RenoP, herramientas administrativas, automatización |
| Maven y archivos genéricos      | `/{repo}/{path}`                            | Maven, Gradle, clientes HTTP de artefactos                   |
| Registro disperso Cargo         | `/{repo}/config.json`, `/{repo}/api/v1/...` | Cargo y herramientas compatibles                             |
| Registro npm                    | `/{repo}/{package}`, `/{repo}/-/...`        | Clientes compatibles con npm                                 |
| Docker/OCI Distribution         | `/v2/...`, `/v2/token`                      | Docker, Podman, clientes OCI                                 |
| Vistas previas de documentación | `/javadoc/...`, `/cargodoc/...`             | Navegadores tras autorizar repositorio                       |

No antepongas `/api` a URL nativas de clientes de paquetes. Tampoco deduzcas semántica de gestión a partir del método
o formato de errores del protocolo de paquetes.

## Usar la representación declarada

Las API de gestión con esquema usan protobuf binario. Envía `Content-Type: application/x-protobuf`; las peticiones
también admiten `application/protobuf` y `application/octet-stream`, y sin Content-Type se asume protobuf. Los cuerpos
JSON se rechazan con `400` o `415` según endpoint. Las respuestas siempre usan `application/x-protobuf`; `Accept` no
activa JSON. Usa definiciones de `proto/api/v1/api.proto` de la versión desplegada.

Las peticiones de control admiten hasta 1 MiB, conservando límites inferiores por endpoint. Los ejemplos JSON de
protobuf muestran campos decodificados, no formato transmitido. Endpoints exclusivamente JSON, protocolos nativos,
fragmentos binarios, texto de salud y errores específicos conservan sus representaciones declaradas.

```http
Content-Type: application/x-protobuf
Accept: application/x-protobuf
```

## Elegir credenciales según cliente

| Credencial             | Uso                                                | Restricción importante                                       |
|:-----------------------|:---------------------------------------------------|:-------------------------------------------------------------|
| Cookie `renop_session` | Interfaz interactiva y seguridad privada de cuenta | HttpOnly; no extraer ni repetir en scripts                   |
| Token de API Bearer    | Automatización y rutas compatibles                 | Acceso intersectado con permisos actuales de cuenta y equipo |
| HTTP Basic             | Clientes de paquetes y subidas designadas          | No sustituye en general sesiones ni Bearer                   |
| Token Docker Bearer    | Operaciones Docker/OCI Distribution                | Obtenido mediante desafío del registro e intercambio         |

El secreto se muestra solo al crearlo. Guárdalo en un gestor de secretos, pon caducidad, limita destinos y ámbitos y
revócalo al retirar trabajo o dispositivo. Se rechazan credenciales en consultas y `Authorization: Session`.

## Construir correctamente la URL base

Usa un origen HTTPS canónico en producción. Conserva `Host` y esquema originales mediante el proxy para que cookies,
redirecciones, desafíos Docker y URL generadas apunten al servicio público.

```bash
curl --fail-with-body https://packages.example.com/api/status/health
```

El cuerpo correcto es `"UP"`.

Salud sirve para comprobar accesibilidad, no para demostrar que base de datos o almacenamiento pueden confirmar datos.
Si necesitas validar dependencias, usa comprobaciones separadas y autenticadas de disponibilidad en la automatización.

## Tratar respuestas en orden estable

1. Leer estado HTTP.
2. Consultar `Content-Type`.
3. Leer `X-Renop-Error-Code` si existe.
4. Decodificar el cuerpo nativo solo con el decodificador correspondiente.
5. Registrar hora de correlación y contexto depurado, nunca credenciales.

Los fallos de gestión pueden incluir explicaciones breves en texto. Docker Distribution, Cargo y npm conservan errores
estructurados nativos. No tomes decisiones comparando una oración inglesa completa.

## Asociar estado y comportamiento

| Estado      | Acción del cliente                                                                                    |
|:------------|:------------------------------------------------------------------------------------------------------|
| `200`–`204` | Decodificar según tipo documentado; un cuerpo vacío correcto es válido donde se especifique           |
| `202`       | Operación aceptada, no necesariamente visible; puede quedar revisión pendiente                        |
| `302`       | Seguir solo descargas documentadas, como redirección S3 prefirmada autorizada                         |
| `400`       | Corregir petición; repetir automáticamente suele reproducir el fallo                                  |
| `401`       | Renovar credencial tras comprobar que se admite su tipo                                               |
| `403`       | No repetir a ciegas; deben cambiar ámbitos, destinos, permisos, equipo, política o modo de depuración |
| `404`       | Comprobar ruta y visibilidad; datos privados u ocultos pueden esconderse intencionadamente            |
| `409`       | Volver a leer estado antes de cambiar una operación inmutable o concurrente                           |
| `413`       | Reducir contenido solo si es válido; de otro modo corregir límites del proxy/servidor                 |
| `429`       | Respetar instrucciones de espera, añadir aleatoriedad y reducir concurrencia                          |
| `5xx`       | Repetir solo operaciones seguras y acotadas; conservar error original y revisar dependencias          |

## Reintentar solo si la semántica lo permite

GET y HEAD suelen ser seguros tras fallo de transporte. Para escrituras, determina si el endpoint o protocolo es
idempotente y si pudo confirmar antes de perder conexión. Usa espera exponencial acotada, aleatoria y plazo total.

No repitas publicaciones inmutables cambiando silenciosamente versión, borrando datos ni ampliando credenciales.
En subidas por fragmentos o registro, continúa con su estado propio sin repetir pasos ajenos.

## Respetar paginación y filtros específicos

No existe un único modelo de cursor o página. Usa parámetros documentados, conserva ID estables y detente al indicar
fin la página. Filtra en el servidor cuando se admita, pero no supongas que un filtro de interfaz cambia autorización
o visibilidad.

## Conservar contratos de la misma versión

`web/assets/openapi.yaml` / `proto/api/v1/api.proto`

Conserva definiciones OpenAPI y protobuf de la versión desplegada. Decodifica binario con el tipo correspondiente;
los clientes nativos mantienen sus representaciones de protocolo.

Antes de actualizar producción, prueba contratos en una instancia no productiva: acceso, tokens, lista de repositorios,
lectura y escritura representativas por formato activo, paginación, errores y proxy inverso.

## Lista de integración

- [ ] Familia API y ruta base correctas.
- [ ] Origen HTTPS, host y esquema del proxy canónicos.
- [ ] Tipos de petición y respuesta explícitos.
- [ ] Credencial admitida por la ruta.
- [ ] Ámbito, destino, caducidad y permiso del propietario mínimos y actuales.
- [ ] Estado procesado antes del texto.
- [ ] Reintentos acotados, aleatorios y seguros.
- [ ] Registros ocultan cookies, contraseñas, tokens y URL firmadas.
- [ ] OpenAPI y protobuf coinciden con la versión desplegada.
- [ ] Prueba integral nativa antes de desplegar.

Consulta [API de autenticación](./authentication.md), [Tokens de API y usuarios](./tokens.md) y
[Solución de problemas](../guides/troubleshooting.md) para rutas y diagnóstico.
