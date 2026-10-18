---
title: API do atualizador local
order: 13
category: Referência API
description: Verificação de atualizações, mudança de canal e aplicação de atualizações
---

# API do atualizador local

Os pacotes online têm de vir do host oficial do RenoP ou do caminho de lançamentos no GitHub através de URLs HTTPS
canónicos e redirecionamentos de confiança. Cada executável RenoP transporta um bloco de assinatura integrado do tipo
Android APK Signature Scheme v2 no final do binário. O arranque e as atualizações validam essa assinatura diretamente
no executável; os ficheiros `.br.sig` separados e a aprovação manual de exceções deixaram de existir.

As mutações exigem sessão de gestor ou token com `admin:updates`. As falhas devolvem JSON e o cabeçalho
`X-Renop-Error-Code`. As respostas bem-sucedidas usam protobuf binário `UpdateState` (`application/x-protobuf`),
definido em `proto/api/v1/api.proto`.

## Ler o estado do atualizador

`GET /api/updater/status` devolve `UpdateState` com estado `idle`, `checking`, `available`, `downloading`,
`ready_to_restart`, `restarting`, `disabled` ou `error`. Em contentores, as mutações devolvem `409` com
`container_managed`.

## Verificar o canal configurado

`POST /api/updater/check?channel=release|nightly` devolve `UpdateState` binário. O parâmetro opcional substitui o canal
apenas para este pedido. O SHA-256 é validado internamente e não faz parte de `UpdateState`.

## Iniciar uma instalação online

`POST /api/updater/install` transfere o pacote, valida o SHA-256, extrai o executável (`.br` ou `.zip`), verifica
sistema operativo e arquitetura, extrai a assinatura integrada, confirma que coincide com o executável atual e valida
formato, validade, assinatura e hash antes de preparar o reinício. A resposta bem-sucedida é um instantâneo binário
de `UpdateState` e não reinicia o processo automaticamente.

## Instalar um pacote offline

`POST /api/updater/upload` aceita o campo multipart `file` ou `package` com um pacote `.br` ou `.zip`. Pacotes grandes
devem usar carregamento em partes com `purpose=updater` e `POST /api/upload/chunked/{upload_id}/complete`.
Os pacotes offline seguem as mesmas verificações. Assinaturas ausentes, inválidas, expiradas ou incompatíveis são
rejeitadas com `400` e `signature_verification_failed`, e o ficheiro temporário é removido.

## Reiniciar

`POST /api/updater/restart` volta a validar o executável preparado contra a assinatura em execução, aplica-o se for
válido e reinicia o RenoP. Em caso de falha, remove o ficheiro e recusa o arranque. A ligação pode encerrar antes de
o `UpdateState` binário com `status: "restarting"` chegar ao cliente.

## Códigos de erro estáveis

`X-Renop-Error-Code` pode devolver `forbidden`, `insufficient_space`, `missing_file`, `install_busy`,
`invalid_package`, `incompatible_binary`, `signature_verification_failed`, `package_too_large`,
`package_processing_failed`, `check_failed`, `notification_failed`, `restart_failed` ou `container_managed`.
