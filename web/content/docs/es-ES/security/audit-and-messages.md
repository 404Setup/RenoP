---
title: Auditoría y centro de mensajes
order: 3
category: Seguridad
description: Registros duraderos de acciones, notificaciones de flujos y límites de privacidad
---

# Auditoría y centro de mensajes

La auditoría y los mensajes tienen funciones distintas. La auditoría identifica quién realizó una acción relevante
para seguridad; los mensajes muestran resultados o flujos traducidos al usuario afectado. Ambos persisten en la base de
datos.

## Registros de auditoría

Las escrituras usan identificadores estables de un registro único del servidor. La validación de la interfaz exige
una traducción de cada acción registrada en todos los idiomas compatibles.

### Eventos registrados

- accesos correctos o fallidos, cambios de contraseña, recuperación y cambios de método de acceso;
- creación o revocación de tokens de API y revocación de sesiones;
- administración de usuarios, roles, repositorios, almacenamiento, proxies y actualizaciones;
- verificación de dominios Maven, cambios de sus equipos y ciclo de vida de equipos npm/Cargo/Docker;
- cargas, eliminaciones, cuarentena y publicación GPG y otras modificaciones de paquetes.

Las entradas incluyen sujeto, operador cuando corresponde, método de autenticación, identificador público de
sesión, IP cliente, hora y detalles acotados. Retención y filas máximas son ajustes globales. Solo usuarios
autorizados pueden consultar o vaciar los registros.

## Centro de mensajes

Los mensajes admiten paginación, recuento de no leídos, marcado individual o total, eliminación y acciones pendientes.

### Categorías y privacidad

- **Anuncios**: Mensajes administrativos a cuentas seleccionadas o todas.
- **Flujos de trabajo**: Invitaciones, resultados GPG y acciones que requieren decisión.
- **Colaboración**: Cambios de membresía en paquetes o dominios y avisos neutrales de eliminación.
- **Resultados del sistema**: Actualizaciones disponibles y fallos duraderos; progreso temporal de descargas o
  reinicios permanece como aviso emergente.

Eliminar a alguien de un equipo genera un mensaje con repositorio y paquete o dominio Maven, pero omite
deliberadamente al operador. Las actualizaciones y flujos usan claves de deduplicación para no saturar la bandeja.
El recuento no leído aparece en el menú de cuenta y junto al avatar de navegación.
