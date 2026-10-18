---
title: Modo de demostración
order: 5
category: Primeros pasos
description: Explora los datos predefinidos sin modificar el conjunto de demostración
---

# Modo de demostración

Ejecuta `--demo` para crear un conjunto aislado de datos predefinidos en el primer arranque y servirlo después en modo
de solo lectura. El formulario de acceso incluye `admin` / `12345678`. Los ejemplos cubren cuentas, sesiones, equipos,
paquetes Maven/Cargo/npm/Docker, metadatos de archivos, revisiones, incidencias, cuotas, notificaciones, estadísticas,
auditoría e historial de correo.

```bash
./renop --demo
./renop --demo --demo-temp
```

Usa `--demo --demo-temp` para guardar ajustes del sistema y definiciones de repositorios. Los cambios persisten;
reinicia solo con `--demo` para mostrarlos en modo de lectura. `--demo-temp` por sí solo se rechaza. Las demás
modificaciones de cuentas o contenido y las escrituras de registros siguen desactivadas en ambos modos.

Los archivos predeterminados son `renop-demo.db` y `renop-demo-settings.db`, sustituibles mediante `RENOP_DEMO_DATABASE`
y `RENOP_DEMO_SETTINGS_DB`. Los datos de una instalación normal permanecen separados. Se conserva cualquier conjunto
de demostración existente, incluso si sus repositorios están vacíos. Solo se crean bases de datos: no hay descargas de
artefactos ni vistas previas de documentación, y no se escriben archivos de artefactos, índices ni registros.
Las sesiones de autenticación permanecen en memoria acotada del proceso; las filas de sesiones predefinidas no permiten
iniciar sesión.

`GET /api/demo` devuelve protobuf binario `DemoInfo` con `enabled`, `temporary` y las credenciales públicas de
demostración.
En modo normal no incluye credenciales. Las modificaciones rechazadas usan `403` y `demo_read_only`; los artefactos
no disponibles usan `demo_file_unavailable`. No se ejecutan trabajadores de correo, réplicas, mantenimiento o
actualización.
