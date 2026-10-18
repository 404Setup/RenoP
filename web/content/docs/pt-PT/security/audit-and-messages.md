---
title: Registos de auditoria e centro de mensagens
order: 3
category: Segurança
description: Registos de comportamento duráveis, notificações de workflow e limites de privacidade
---

# Registos de auditoria e centro de mensagens

Os registos de auditoria e as mensagens do utilizador têm
finalidades diferentes. Os registos de auditoria respondem quem
executou uma ação relevante para a segurança; as mensagens
apresentam um resultado ou fluxo de trabalho localizado ao
utilizador afetado. Ambos são dados de base de dados duráveis.

## Registos de auditoria

As gravações de auditoria utilizam identificadores de ação
estáveis de um registo de back-end. A validação do frontend
exige que cada ação registada tenha uma tradução em cada local
suportado.

### Eventos registados

- sucesso/falha de login, alterações de password, recuperação e alterações no método de login;
- Criação/revogação de token API e revogação de sessão;
- administração de utilizadores, função, repositório, armazenamento, proxy e atualização;
- Maven verificação de domínio/alterações de equipa e ciclo de vida de equipa de pacote npm/Cargo/Docker;
- uploads, eliminações, quarentena/publicação GPG e outras mutações de pacotes.

As entradas incluem o assunto, o operador quando aplicável, o
método de autenticação, o ID público da sessão, o IP do cliente,
a hora e uma sequência de detalhes limitada. A retenção e o
máximo de linhas são configurados globalmente. Apenas os
utilizadores autorizados podem visualizar ou limpar registos.

## Central de mensagens

As mensagens suportam paginação, contagens de não lidas,
operações por mensagem/todas lidas, eliminação e ações de
workflow pendentes.

### Categorias de mensagens e privacidade

- **Anúncios**: mensagens do administrador para as contas selecionadas ou para todas as contas.
- **Fluxo de trabalho**: convites de equipa, resultados de GPG e outras ações que exigem uma decisão.
- **Colaboração**: alterações na associação de pacotes/domínios e avisos de remoção neutros.
- **Resultados do sistema**: Disponibilidade de atualização e falhas duradouras; O progresso transitório de
  download/reinicialização continua a ser um brinde.

Uma mensagem de remoção de pessoal identifica o repositório e o
pacote ou o domínio Maven, mas omite deliberadamente o operador.
As mensagens de atualização e de fluxo de trabalho utilizam
chaves de desduplicação para que as verificações repetidas não
inundem a caixa de entrada. A contagem de não lidos aparece no
menu da conta e junto ao avatar de navegação.
