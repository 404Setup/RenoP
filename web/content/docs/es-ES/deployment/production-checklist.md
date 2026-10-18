---
title: Lista de comprobación para producción
order: 4
category: Despliegue
description: Comprobaciones de seguridad, persistencia, proxies, repositorios, supervisión y reversión antes del lanzamiento
---

# Lista de comprobación para producción

Usa esta lista después del primer arranque satisfactorio y antes de permitir el acceso de clientes de paquetes o
redes no confiables. Comprobar el estado es necesario, pero no demuestra el funcionamiento completo de la autenticación,
la base de datos, el almacenamiento, las réplicas ni la política de publicación.

## Definir los límites del servicio

Documenta el nombre público, la escucha, el proxy inverso, la base de datos, los backends de almacenamiento y los
responsables de repositorios. Trata RenoP como un servicio coordinado: una base de datos externa o un backend S3
sustituyen un componente local de estado, pero no proporcionan por sí solos coordinación activa-activa segura.

- Asigna un responsable operativo y un contacto de seguridad.
- Registra la versión de RenoP, rutas de configuración, cuenta de servicio, directorio de trabajo y canal de
  actualización.
- Decide qué repositorios serán públicos, ocultos o privados antes de distribuir la configuración de clientes.
- Mantén la administración y los puntos de acceso de paquetes en el mismo origen HTTPS canónico, salvo que hayas probado
  completamente los proxies y las cookies en cada origen publicado.

## Proteger el arranque inicial y la recuperación

Define `RENOP_DEFAULT_ADMIN_PASSWORD` únicamente al crear por primera vez `admin`. Si RenoP generó la contraseña,
recupérala del registro del primer arranque y sustitúyela inmediatamente.

- Crea administradores con nombre propio en lugar de compartir `admin` para el trabajo habitual.
- Registra una Passkey o configura otro método de acceso probado antes de desactivar las contraseñas.
- Genera códigos de recuperación, guárdalos sin conexión y verifica el correo de la cuenta.
- Emite tokens de API distintos y con caducidad para CI, limitando ámbitos y repositorios a lo necesario para cada
  tarea.
- Guarda credenciales de base de datos, S3, OAuth, SMTP, firma y proxy en un gestor de secretos o entorno de servicio
  protegido.

## Publicar mediante HTTPS

Si el proxy inverso termina TLS, limita la escucha de RenoP a una dirección local o privada. Configura el nombre público
y solo las direcciones de proxy que pueden aportar cabeceras con la IP del cliente.

```yaml
server:
  host: "127.0.0.1"
  port: 3000
  domains:
    - "packages.example.com"
  trusted_proxies:
    - "127.0.0.1"
  cdn_ip_header: "X-Forwarded-For"
```

El proxy debe preservar `Host`, el esquema original y la cadena de direcciones del cliente. Desactiva el almacenamiento
intermedio de solicitudes grandes, elimina límites accidentales del cuerpo y configura tiempos de lectura y escritura
suficientes para capas y artefactos grandes. No confíes en cabeceras de reenvío de clientes arbitrarios.
Consulta la [Configuración del proxy inverso](./reverse-proxy.md).

## Proteger la base de datos y los artefactos

Elige una base de datos adecuada y pruébala con una escritura autenticada real. Para SQLite, usa almacenamiento local
duradero y asegúrate de que la cuenta de servicio sea propietaria del archivo y su carpeta. Para una base de datos
externa, exige transporte cifrado cuando esté disponible y limita el acceso de red a RenoP.

En cada repositorio confirma el backend local o S3, bucket o carpeta, prefijo, credenciales y modo de descarga.
Las redirecciones prefirmadas deben ser accesibles y confiables para los clientes; la transmisión a través del servidor
mantiene privado el bucket, pero hace pasar el tráfico de artefactos por RenoP.

Prepara una copia que capture configuración, definiciones de repositorios, base de datos y artefactos no reconstruibles
como un conjunto recuperable. Después ensaya su restauración. Consulta
[Copias de seguridad, restauración y migración](./backup-and-recovery.md).

## Definir políticas de repositorio y publicación

- Selecciona el formato correcto de cada repositorio; los protocolos de los clientes no son intercambiables.
- Revisa visibilidad, permisos de lectura y publicación, equipos, propiedad de espacios de nombres, cuotas y revisiones.
- Configura las réplicas deliberadamente. Adapta tiempos de espera, duración de caché, caché negativa y listas
  permitidas
  al origen externo, sin dar por confiable un registro público.
- Verifica dominios Maven, reserva paquetes npm e imágenes Docker cuando corresponda y comprueba disponibilidad de
  nombres Cargo antes de anunciar una ruta de publicación.
- Decide quién aprueba revisiones y quién responde a tareas de transferencia de propiedad.

## Validar con clientes nativos

Prueba exactamente el nombre, las credenciales, el repositorio y la ruta del proxy que recibirán los usuarios.
Incluye una lectura y una escritura autorizada por formato. Si existen permisos de ciclo de vida, prueba también
eliminación, retirada, archivo o cambios de etiquetas sobre un paquete desechable.

```bash
curl --fail-with-body https://packages.example.com/api/status/health
```

El cuerpo esperado es `"UP"`.

Verifica además que un usuario anónimo no lea repositorios privados, que se rechacen tokens con ámbito insuficiente,
que los repositorios ocultos no aparezcan en el descubrimiento y que las publicaciones excesivas o prohibidas fallen
sin dejar estados parciales visibles.

## Establecer operaciones y supervisión

- Supervisa disponibilidad, capacidad, estado de la base de datos, caducidad de certificados, latencia externa y fallos
  repetidos de autenticación o publicación.
- Conserva registros del servicio fuera del directorio de trabajo y protégelos como datos potencialmente sensibles.
- Revisa auditoría y mensajes internos con regularidad; ninguno sustituye las alertas externas.
- Prueba el canal estable o nocturno elegido fuera de producción antes de activar actualizaciones automáticas.
- Define una ventana de mantenimiento y quién puede revocar sesiones, tokens o propiedad de paquetes comprometida.

## Lista de lanzamiento

- [ ] El nombre HTTPS canónico se resuelve desde todas las redes cliente necesarias.
- [ ] Se probaron límites del cuerpo, búferes, tiempos de espera y cabeceras del proxy con una carga grande.
- [ ] Están disponibles métodos de recuperación de administradores y códigos sin conexión.
- [ ] CI usa tokens limitados y con caducidad, no una contraseña personal.
- [ ] La base de datos y todos los backends superaron pruebas de escritura, lectura y eliminación.
- [ ] Se revisaron visibilidad, propiedad, cuotas, réplicas y políticas de revisión.
- [ ] Un repositorio privado sigue siendo privado tanto por URL directa como mediante proxy.
- [ ] Hay copias en otro dominio de fallo y el ensayo de restauración fue satisfactorio.
- [ ] Las alertas de capacidad y certificados tienen destinatarios asignados.
- [ ] Se registraron ejecutable, configuración y procedimiento de reversión actuales.

## Preparar la reversión antes de cambiar producción

Conserva el ejecutable anterior, la configuración y la copia de base de datos y almacenamiento hasta que la nueva
versión supere la validación de clientes. Restaura la aplicación anterior junto a una instantánea compatible: no
supongas que una base de datos modificada por una versión nueva funciona siempre con un ejecutable antiguo.
Registra motivos, fechas, horas y repositorios afectados en cada reversión.

Para validar cada protocolo, continúa con las guías de [Maven](../guides/maven-client.md),
[Cargo](../guides/cargo-registry.md), [npm](../guides/npm-registry.md) y
[Docker/OCI](../guides/docker-registry.md).
