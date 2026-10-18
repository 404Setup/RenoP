---
title: Tokens y firmas GPG
order: 2
category: Seguridad
description: Credenciales detalladas para automatización, recuperación y verificación de publicaciones OpenPGP
---

# Tokens y firmas GPG

RenoP separa sesiones del navegador, tokens de API, autenticación por contraseña, material de recuperación y
claves de firma de artefactos. Sus reglas de almacenamiento, transporte y revocación son distintas.

La [verificación en dos pasos](../security/two-step-verification.md) explica autenticadores, Passkeys secundarias,
respuesta de acceso pendiente y recuperación. Una Passkey secundaria no cuenta como método principal.
La recuperación sin conexión elimina el autenticador y desactiva Passkeys secundarias; recuperar por correo
conserva ambos ajustes.

## Tokens de API y material de recuperación

Los tokens usan 256 bits aleatorios y prefijo `rnp_pat_`. El secreto se muestra una vez; solo se guarda el resumen
SHA-256 de búsqueda. Cada token tiene etiqueta privada, ámbitos de capacidad, destinos exactos opcionales de
repositorio, paquete, equipo o dominio y caducidad opcional. Una cuenta admite 50 tokens y cada token, 128 destinos.

Usa mínimos privilegios y una duración lo más corta posible. La autorización exige política del token y permisos
actuales de su cuenta sobre sistema, repositorio, dominio o equipo. Revocar limpia inmediatamente la caché de
autenticación. Los tokens antiguos de carga en texto migran a credenciales compatibles resumidas.

Los secretos de sesión solo viajan por cookie. Basic solo se admite en protocolos de paquetes. La automatización
envía `Authorization: Bearer <token>`. Las credenciales de consulta se ignoran o rechazan.

Los códigos de recuperación son independientes. Cada conjunto tiene doce códigos de alta entropía de un solo uso;
RenoP guarda verificadores Argon2id. Cuatro códigos distintos sin usar restablecen la contraseña atómicamente,
se consumen, revocan sesiones y reactivan acceso por contraseña. Guárdalos sin conexión y sustituye el conjunto
tras usarlo o sospechar exposición.

---

## Verificación OpenPGP separada

Los repositorios Maven pueden exigir una firma `.asc` válida antes de mostrar un artefacto. Los usuarios registran
claves públicas en su cuenta; RenoP nunca recibe claves privadas.

### Habilitar la verificación

```yaml
repositories:
  releases:
    name: releases
    format: maven
    require_gpg_signature: true
```

### Flujo de publicación

1. RenoP transmite el artefacto a `.renop.tmp.gpg` y crea una publicación pendiente acotada.
2. Su `.asc` puede llegar antes o después del artefacto, dentro del plazo.
3. Resuelve una huella registrada inequívoca, verifica firma y autorización del editor y vuelve a comprobar
   políticas de repositorio y dominio bajo la barrera del repositorio.
4. Confirma atómicamente el par válido de artefacto y firma, guardando metadatos verificados para la interfaz.
5. Las publicaciones inválidas, ausentes, caducadas, eliminadas o no autorizadas fallan con motivo estable
   en auditoría e historial del perfil.

Las URL de servidores de claves deben usar HTTPS y se configuran globalmente en `server.gpg.key_servers`.
Las solicitudes externas siguen el proxy seleccionado, usan clientes acotados y nunca cargan una clave privada.
