---
title: Registro de cuentas
order: 6
category: Seguridad
description: Habilita registro, confirmación por correo y creación de cuentas mediante GitHub
---

# Registro de cuentas

## Ajustes de registro

El registro está desactivado por defecto. Un administrador puede activarlo en los ajustes. Desactivarlo hace que
`/account/register` y las operaciones de registro devuelvan `404`; el estado público sigue disponible.
Esta configuración de nivel superior muestra los valores predeterminados:

```yaml
registration:
  enabled: false
  default_permissions: [base]
  ip_limit: 1
  ip_interval: {value: 3, unit: week}
  provider_cooldown: {value: 12, unit: hour}
```

**Grupo de permisos predeterminado** concede los permisos de sistema y repositorio seleccionados al crear una cuenta,
incluido registro externo. El valor predeterminado es `default_permissions: [base]`. Cambiarlo no modifica cuentas
existentes. Los clientes antiguos que omiten `default_permissions` preservan la concesión configurada.

Solo los registros satisfactorios consumen el cupo IP. Por defecto hay una cuenta cada tres semanas desde el primer
registro exitoso. Las representaciones equivalentes IPv4 e IPv6 comparten límite. Retirar la cuenta no restituye
el cupo y los límites persisten tras reiniciar. Los recuentos admiten 1–10 000; los intervalos deben ser positivos,
usar `minute`, `hour`, `day`, `week` o `month` y no superar 365 días. Un mes equivale a 30 días.

## Crear una cuenta

Abre el registro desde el acceso. Los nombres usan 4–18 letras ASCII, dígitos o guiones bajos y se guardan en
minúsculas. El apodo es opcional y admite 36 caracteres Unicode. La contraseña es obligatoria y usa 6–72 bytes UTF-8.

Si el correo está habilitado, exige dirección y código de ocho dígitos. Los códigos caducan a los diez minutos y
permiten cinco intentos incorrectos. Confirma desde el mismo navegador e IP. La entrega usa la cola serial existente,
política de destinatarios, cuotas y límites; la página muestra el estado. Sin correo, el registro manual admite
correo opcional. Tras registrarte, inicia sesión con las nuevas credenciales; si hay correo se encola un aviso de éxito.

## Registrarse mediante GitHub

Un acceso GitHub no vinculado abre confirmación. RenoP solicita `read:user read:org user:email`, elige un contacto
real verificado y excluye direcciones sin respuesta. No necesita código de correo. La autorización se vincula
a una cookie HttpOnly de diez minutos y cada estado de retorno solo se usa una vez.

Confirma en diez minutos y establece una contraseña. No existe cuenta utilizable antes de confirmar. Al caducar,
se eliminan datos personales pendientes y la misma identidad GitHub no puede empezar otra vez durante el período
configurado: doce horas por defecto tras caducar. Elige importar nombre, apodo y avatar. Se aplican límites locales;
si el nombre no está disponible, introdúcelo manualmente. Datos opcionales ausentes o un avatar que supera tamaño
o cuota no impiden registrar la cuenta.

## API de registro

Las solicitudes JSON públicas necesitan `Content-Type: application/json` y se limitan a 4096 bytes. Confirmar también
usa la cookie privada HttpOnly; nunca guardes contraseña, código o recibo de correo en almacenamiento del navegador.

- `GET /api/auth/registration/status`: Consulta disponibilidad y requisitos de correo.
- `GET /api/auth/registration/pending`: Consulta la confirmación pendiente de este navegador.
- `POST /api/auth/registration/code`: Encola un código; devuelve `202` y un recibo privado de correo.
- `POST /api/auth/registration`: Confirma el registro.
- `GET /api/settings/registration`, `PUT /api/settings/registration`: Consulta o modifica ajustes como administrador.

```json
{
  "username": "new_user",
  "nickname": "New User",
  "email": "user@example.com",
  "password": "a unique long password",
  "code": "12345678"
}
```

Al confirmar un registro GitHub pendiente usa `provider: "github"`, conserva su correo verificado y omite `code`.
Activa `import_avatar` para importarlo. El éxito devuelve `201` con `username` y `avatar_imported`, sin sesión de
acceso.
Los conflictos devuelven `409`; confirmaciones inválidas o caducadas, `400`; cupos IP agotados o esperas del proveedor,
`429`. Cuenta, correo, vínculo externo, cómputo IP y consumo de confirmación se confirman juntos.

Otros servicios siguen las [reglas de registro externo](./oauth-login.md): envía su identificador para emitir código
y confirmar. Un correo ausente o sin verificar siempre necesita código RenoP; no puede terminarse el registro
si el correo está deshabilitado. Un correo verificado por el proveedor no necesita código adicional.
