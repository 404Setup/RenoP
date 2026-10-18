---
title: Tokens e assinaturas GPG
order: 2
category: Segurança
description: Credenciais de máquina refinadas, material de recuperação e verificação de publicação OpenPGP
---

# Tokens e assinaturas GPG

RenoP separa as sessões do browser, o token API, a autenticação
por palavra-passe, o material de recuperação e as chaves de
assinatura de artefactos. Têm regras diferentes de
armazenamento, transporte e revogação.

[Verificação em dois passos](../security/two-step-verification.md)
abrange a configuração do autenticador, as chaves de acesso
secundárias, a resposta de início de sessão pendente e a
recuperação. Um Passkey secundário não conta como método de
início de sessão primário. A recuperação offline remove o
autenticador e desativa as chaves de acesso secundárias; a
recuperação da palavra-passe de e-mail preserva ambas as
definições.

## Token de API e material de recuperação

O token API utiliza 256 bits aleatórios e um prefixo `rnp_pat_`
. O segredo é mostrado uma vez; apenas o seu resumo de pesquisa
SHA-256 é armazenado. Cada token tem um rótulo privado, um ou
mais escopos de capacidade, repositório/pacote/equipa/alvos de
domínio exatos opcionais e uma expiração opcional. As contas
podem possuir um máximo de 50 Tokens e cada Token um máximo de
128 alvos.

Use o mínimo privilégio e a vida prática mais curta. A
autorização requer a política de tokens e a permissão atual do
sistema, repositório, domínio ou equipa de pacotes da sua conta.
A revogação limpa imediatamente as caches de autenticação. Os
tokens legados de carregamento de texto simples migram para
credenciais de compatibilidade com hash.

Os segredos da sessão do browser são apenas cookies. As
credenciais Basic são apenas para o protocolo de pacotes. A
automatização da API envia `Authorization: Bearer <token>` . As
credenciais nas cadeias de consulta são ignoradas ou rejeitadas.

Os códigos de recuperação são separados do API Token. Um
conjunto gerado contém doze códigos únicos de alta entropia;
RenoP armazena os verificadores Argon2id. Quatro códigos
distintos não utilizados redefinem a palavra-passe atomicamente,
consomem esses códigos, revogam sessões e reativam o login com
palavra-passe. Armazene os códigos offline e substitua o
conjunto após utilização ou suspeita de divulgação.

---

## Verificação OpenPGP desanexada

Os repositórios Maven podem exigir uma assinatura `.asc`
desanexada válida antes de um artefacto se tornar visível. Os
utilizadores registam chaves públicas na sua conta; chaves
privadas nunca entram em RenoP.

### Ativar verificação

```yaml
repositories:
  releases:
    name: releases
    format: maven
    require_gpg_signature: true
```

### Fluxo de publicação

1. RenoP transmite o artefacto para `.renop.tmp.gpg` e cria uma
   libertação pendente limitada. 2.º O correspondente `.asc` poderá
   chegar antes ou depois do artefacto dentro do prazo de
   publicação. 3. RenoP resolve uma impressão digital registada
   inequívoca, verifica a assinatura e a autorização do carregador
   e verifica novamente a política do repositório/domínio no portão
   do repositório. 4.Um par artefacto/assinatura bem-sucedido é
   confirmado atomicamente e os seus metadados verificados são
   armazenados para a IU. 5.As libertações inválidas, em falta,
   expiradas, eliminadas ou não autorizadas falham com um motivo
   estável no histórico de auditoria/perfil.

Os URLs do servidor chave devem utilizar HTTPS e estão
configurados globalmente em `server.gpg.key_servers` . Os
pedidos de saída seguem a política de proxy selecionada,
utilizam clientes limitados e nunca transportam uma chave
privada.
