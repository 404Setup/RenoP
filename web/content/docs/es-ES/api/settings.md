---
title: API de ajustes
order: 8
category: Referencia de la API
description: Ajustes de servicios por dominio, gestión de repositorios y reconstrucción de índices
---

# API de ajustes

Todas las rutas requieren cuenta gestora o token con `admin:settings` o `admin:repositories`, según operación.
Las respuestas usan protobuf donde lo define `proto/api/v1/api.proto`.

## Descubrir dominios de ajustes

- **Ruta**: `GET /api/settings/domains`
- **Respuesta**: Nombres estables admitidos actualmente, incluidos `server`, `proxy`, `storage`, `updater` y `frontend`.

## Páginas de ajustes del navegador

La interfaz ofrece una página por cada uno de los 13 dominios anunciados. En escritorio, la navegación aparece junto al
formulario; en pantallas pequeñas se usa un selector. Anterior y siguiente siguen ese orden. Abrir una página obtiene
solo su configuración, no la de todos los servicios.

Cada página conserva el borrador al cambiar sección o idioma. Guardar actualiza solo la activa e impide temporalmente
editar o cambiar página. Un fallo conserva el borrador; descartar vuelve a cargar tras confirmación. La navegación
marca cambios pendientes. Recargar o cerrar advierte de cambios, pero los borradores viven solo en memoria y se borran
al cerrar sesión o cambiar cuenta. Las credenciales guardadas de solo escritura permanecen ocultas y los secretos
introducidos se borran del borrador tras guardar correctamente.

GPG sigue dentro de servicios. Límites de equipos, cuotas de publicación, registro, caché, correo, proveedores OAuth y
seguridad de dominios tienen páginas separadas. Ajustes legales y OAuth unificado usan protobuf binario; otras páginas
conservan formatos documentados. Etiquetas y ayudas permanecen asociadas y la navegación enfoca el encabezado.

Secciones elegidas, marcas pendientes y texto secundario usan colores compartidos tanto en tema claro como oscuro.

## Consultar y actualizar un dominio

- **Consultar**: `GET /api/settings/domain/:name`
- **Actualizar**: `PUT /api/settings/domain/:name`
- **Comportamiento**: El esquema depende de `:name`. Se rechazan campos desconocidos y valores inválidos.
  Cambios de host, puerto, TLS, base de datos y determinados ajustes de ejecución pueden requerir reinicio.

**Acceso de terceros**: `GET /api/settings/oauth-providers` devuelve `OAuthSettings` binario con GitHub integrado,
clientes sin secretos y preajustes. `PUT /api/settings/oauth-providers` exige `replace_providers: true` y `providers`,
guardando ambos grupos atómicamente dentro de 128 KiB. Admite hasta 12 clientes adicionales y GitHub. Omitir GitHub lo
conserva; desactiva su entrada y usa `clear_client_secret` para quitar credenciales. Una lista vacía elimina solo otros
clientes. `revocation_secret` es de solo escritura; vacío conserva el de ese cliente y `clear_revocation_secret` lo
borra.
`GET /api/settings/github-oauth` y `PUT /api/settings/github-oauth` conservan JSON y gestionan la misma configuración
GitHub.

[OAuth](../security/oauth-login.md)

## Ajustes de repositorios

Se prefieren las rutas genéricas `/api/settings/repositories`. Los alias Maven permanecen por compatibilidad.

Los cambios se confirman en base de datos antes de reemplazar la configuración activa. Borrar el último repositorio
persiste un conjunto vacío tras reiniciar; YAML heredado solo es origen de la migración inicial.

### Listar repositorios

- **Ruta**: `GET /api/settings/repositories`
- **Alias**: `GET /api/settings/maven/repositories`

### Crear, actualizar, eliminar o migrar

- **Crear o actualizar**: `PUT /api/settings/repositories/:name`
- **Eliminar**: `DELETE /api/settings/repositories/:name`
- **Migrar Maven/files**: `POST /api/settings/repositories/:name/migrate/:target`, con `:target` igual a `maven` o
  `files`. Los objetos no se mueven; al volver a Maven se reconstruye el catálogo.

## Reconstruir el índice de búsqueda

- **Ruta**: `POST /api/settings/index/rebuild`
- **Comportamiento**: Solicita una reconstrucción agrupada en segundo plano. No inicia dos simultáneas.

## Reserva de dominios de publicación

`GET /api/settings/maven-domains` y `PUT /api/settings/maven-domains` usan JSON.
El descubrimiento incluye `maven_domains`. Configuración predeterminada:

```json
{"release_value":2,"release_unit":"year"}
```

`release_value` es entero de 1 a 100. `release_unit` admite `month` o `year`, con cálculo natural UTC.
La base de ajustes guarda los mismos campos en `maven_domains`. El cambio afecta a nuevos bloqueos de seguridad sin
alterar fechas existentes ni el plazo separado de cierre voluntario de 31 días.
Consulta [Salud del dominio Maven](maven.md).

[Documentos legales y preferencias de cookies](../configuration/legal.md)

Navegación, editores de proveedores y campos dependientes usan transiciones cancelables y respetan movimiento reducido.
Listas vacías usan avisos compartidos. Los desplegables cerrados no mantienen menús ni escuchas globales activas;
al abrirlos se crean bajo demanda.

Los recursos integrados se transmiten desde el ejecutable. RenoP guarda tipo, tamaño y ETag sin duplicar cada bundle
y variante comprimida en el heap Go. Conserva negociación precomprimida y peticiones condicionales.

[Verificación de seguridad](../security/captcha.md)

`capacity_limit_bytes` limita bytes instalados por repositorio; `0` es ilimitado. La interfaz edita MiB. Las
confirmaciones Disk/S3 cuentan artefactos, sumas generadas, objetos pendientes y contenido de espejos en caché, no
copias
temporales. La capacidad se reserva antes de confirmar, de modo que subidas concurrentes comparten límite. El exceso
devuelve `507` con `repository_capacity_exceeded`; una respuesta válida de espejo puede transmitirse sin guardarse.
Los archivos existentes siguen legibles al bajar el límite por debajo del uso. Tras cambios externos, reconstruye el
índice o reinicia para volver a medir. Omitir el campo opcional conserva el límite para clientes antiguos.

Los documentos legales se editan en Interfaz y se guardan atómicamente con la marca; omitir `legal` conserva documentos.
Los índices están en Almacenamiento. Se mantienen endpoints legales y de índice compatibles. Servidor expone IP y
puerto de escucha, TLS, base de datos y rendimiento; cambios de escucha y base de datos requieren reinicio.
