---
title: Apariencia del correo
order: 8
category: Configuración
description: Plantillas, vista previa del navegador y estilo visual compartido de RenoP
---

# Apariencia del correo

Las plantillas usan botones azules RenoP, tarjetas redondeadas, fondos neutros y tipografía del sistema.
El nombre del sitio aparece sobre el mensaje, los códigos tienen panel propio y los detalles adicionales se
separan del texto principal. Las alternativas de texto contienen el mismo mensaje y URL de acción.

## Elegir una plantilla

Configura `mail.template_style` o elige estilo en los ajustes de correo:

```yaml
mail:
  template_style: card
```

- `card`: Tarjeta habitual con espacio cómodo.
- `compact`: Menos relleno y encabezados pequeños.
- `notice`: Tarjeta habitual con borde superior ámbar.

Todos conservan identificadores de escena y selección de idioma de cuenta. No necesitan imágenes, fuentes,
scripts ni estilos externos. Colores en línea dan la apariencia básica; reglas adaptables y oscuras se aplican
si el cliente las admite. Texto de usuario sigue escapado y URL de acción pertenecen a la instancia configurada.

## Vista previa y entrega

Administradores pueden previsualizar escenas sin enviar correo.
GET /api/settings/mail/templates/:scene?style=card devuelve asunto, HTML y texto. El idioma sigue `Accept-Language`;
las notificaciones usan la preferencia guardada del destinatario, con inglés como alternativa.
La vista usa ejemplos y no contiene credenciales almacenadas.

Cambiar plantilla afecta a mensajes nuevos en cola. Los ya encolados conservan contenido renderizado con su tarea.
No cambian límites, reservas de créditos, comprobaciones de estado ni la prohibición de reintentar un envío
interrumpido. Consulta [Entrega de correo](mail.md) para proveedores y configuración de cola.
