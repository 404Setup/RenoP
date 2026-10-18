---
title: Documentos legales y preferencias de cookies
order: 15
category: Configuración
description: Configura páginas legales, consentimiento de acceso y preferencias del navegador
---

# Documentos legales y preferencias de cookies

## Páginas de políticas

Administradores editan privacidad, condiciones del servicio y aviso legal en sus ajustes. Los tres usan el mismo
editor Markdown y vista segura, con límite de 512 KiB de texto UTF-8 por documento. Vaciar contenido restaura
un marcador provisional; sustitúyelo por los documentos de tu instancia.

Se guardan en `legal` y se aplican al guardar. El antiguo archivo de privacidad ya no se lee: copia su contenido
antes de actualizar. También se retira la URL externa antigua del aviso legal. Los archivos existentes se conservan.

Las páginas públicas `/privacy-policy`, `/terms-of-service` y `/legal-notice` siguen legibles con credenciales
caducadas. `GET /api/legal` devuelve revisión de privacidad y condiciones y `cookie_banner`;
`GET /api/legal/:document` devuelve texto acotado. `GET /api/privacy-policy` conserva su alias.

`GET /api/settings/legal` y `PUT /api/settings/legal` exigen administración de ajustes y protobuf binario
`LegalSettings` (`application/x-protobuf`): `privacy_policy`, `terms_of_service`, `legal_notice` y `cookie_banner`.
Cada documento conserva su límite de 512 KiB.

`GET /api/legal` sirve protobuf binario `LegalMetadata`, con `content_revision` para invalidar caché de documentos.
Metadatos y documentos admiten ETags y `304` con revalidación obligatoria. Se reutilizan resúmenes y metadatos
codificados hasta cambiar configuración. El navegador pide documentos al necesitarlos o al pasar sobre el enlace,
no precarga todas las políticas en cada visita.

## Acceso a la cuenta

Acceso y registro requieren aceptar explícitamente privacidad y condiciones actuales. Incluye contraseña,
Passkey, proveedor externo y finalización de segundo factor. La autenticación por contraseña de clientes
mantiene sus reglas de protocolo existentes.

Los clientes obtienen revisión con `GET /api/legal` y la reconocen mediante `X-Renop-Legal-Revision` o cookie de
consentimiento. Aceptación ausente u obsoleta devuelve HTTP 428 con `X-Renop-Error-Code: legal_consent_required`.
El acceso correcto registra la revisión aceptada en su evento de auditoría existente.

## Preferencias de cookies

El aviso flotante permite solo necesarias, aceptar todas o elegir categorías. Las necesarias sirven para sesión
y seguridad; verificación externa opcional exige elección explícita. Las preferencias del pie reabren siempre
el diálogo, aunque el aviso esté deshabilitado.

Las categorías se conservan un año en el navegador y se invalidan al cambiar privacidad o condiciones.
Rechazar servicios opcionales sigue siendo válido; las integraciones no los cargan sin consentimiento.
