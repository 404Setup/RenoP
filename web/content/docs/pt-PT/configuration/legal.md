---
title: Documentos legais e opções de cookies
order: 15
category: Configuração
description: Configurar páginas de política, consentimento de entrada de conta e preferências do browser
---

# Documentos legais e opções de cookies

## Páginas de política

Os administradores editam a política de privacidade, os termos
de serviço e o aviso legal na página de definições de Documentos
legais. Todos os três utilizam o mesmo editor Markdown e
visualização segura; cada documento está limitado a 512 KiB de
texto UTF-8. O conteúdo vazio restaura um espaço reservado.
Substitua os espaços reservados pelos seus documentos de
instância.

Os documentos são armazenados em `legal` nas definições do
sistema e aplicados imediatamente após serem guardados. O antigo
ficheiro de privacidade já não é lido: copie o seu conteúdo para
as definições antes de atualizar. O antigo URL de aviso legal
externo também foi retirado. Os arquivos existentes são
preservados.

As páginas públicas são `/privacy-policy` , `/terms-of-service`
e `/legal-notice` . Permanecem legíveis com credenciais
expiradas. `GET /api/legal` retorna a revisão atual de
privacidade/termos e `cookie_banner` ;
`GET /api/legal/:document` devolve texto simples delimitado.
`GET /api/privacy-policy` permanece um alias.

`GET /api/settings/legal` e `PUT /api/settings/legal` requerem
autoridade de administrador de definições e binário protobuf
`LegalSettings` (`application/x-protobuf`). Os campos são
`privacy_policy` , `terms_of_service` , `legal_notice` e
`cookie_banner` ; cada documento continua limitado a 512 KiB.

`GET /api/legal` serve binário protobuf `LegalMetadata` ,
incluindo `content_revision` para invalidação da cache de
documentos. Os metadados e os documentos suportam ETags e `304`
com revalidação obrigatória. Os hashes e metadados codificados
são reutilizados até que a configuração seja alterada. O browser
procura documentos on-demand ou passa o rato sobre o link; não
pré-carrega todas as políticas em cada visita.

## Entrada na conta

O login e o registo requerem a aceitação explícita da política e
dos termos de privacidade atuais. Isto inclui a palavra-passe,
Passkey, login do fornecedor e conclusão do segundo fator. A
autenticação por palavra-passe por clientes de pacotes mantém as
suas regras de protocolo existentes.

Os clientes obtêm a revisão de `GET /api/legal` e reconhecem-na
através de `X-Renop-Legal-Revision` ou do cookie de
consentimento do browser. A aceitação em falta ou obsoleta
retorna HTTP 428 com
`X-Renop-Error-Code: legal_consent_required` . A entrada de
conta bem-sucedida regista a revisão aceite no evento de
auditoria existente.

## Opções de cookies

O aviso flutuante oferece preferências apenas necessárias,
aceitar tudo e categoria. Os cookies necessários suportam
sessões e segurança; a verificação opcional por terceiros requer
uma escolha explícita. As preferências de rodapé podem sempre
reabrir a caixa de diálogo, incluindo quando o aviso está
desativado.

As opções de categoria permanecem no armazenamento do browser
durante um ano e são invalidadas quando a política de
privacidade ou os termos são alterados. A recusa de serviços
facultativos continua válida; as integrações não devem
carregá-los até que o consentimento seja concedido.
