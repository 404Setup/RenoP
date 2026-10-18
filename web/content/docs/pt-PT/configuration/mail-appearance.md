---
title: Aspeto do e-mail
order: 8
category: Configuração
description: Predefinições de modelo, visualização do browser e estilo visual partilhado RenoP
---

# Aspeto do e-mail

Os modelos de e-mail utilizam botões de ação azuis, cartões
arredondados, fundos neutros e tipografia de sistema de RenoP. O
nome do site aparece por cima da mensagem, os códigos de
verificação têm um painel distinto e os detalhes adicionais são
separados da mensagem principal. As alternativas de texto
simples contêm a mesma mensagem e URL de ação.

## Escolha uma predefinição

Defina `mail.template_style` ou escolha o estilo do modelo na
página Definições de e-mail:

```yaml
mail:
  template_style: card
```

- `card`: o cartão padrão com espaçamento confortável.
- `compact`: preenchimento de conteúdo e tamanho de título mais pequenos.
- `notice`: o cartão padrão com bordo superior âmbar.

Todas as predefinições mantêm os mesmos identificadores de cena
e seleção de idioma da conta. Não são necessárias imagens, tipos
de letra, scripts ou folhas de estilo externas. As cores
incorporadas proporcionam a aparência básica; as regras de modo
responsivo e escuro aplicam-se quando o cliente do destinatário
as suporta. O texto do utilizador permanece com escape e os URLs
de ação devem pertencer à instância configurada.

## Visualização e entrega

Os administradores podem visualizar uma cena nas definições de
e-mail sem enviar uma mensagem. `GET /api/settings/mail/templates/:scene?style=card`  devolve o seu
assunto, HTML e texto simples. O idioma de visualização segue o
`Accept-Language` do pedido; as notificações de conta entregues
utilizam o idioma armazenado do destinatário, com o inglês como
alternativa. A visualização utiliza valores de exemplo e não
contém credenciais armazenadas.

As alterações de modelo aplicam-se quando uma nova mensagem
entra na fila de envio. Uma mensagem já enfileirada mantém o
conteúdo renderizado armazenado com esse trabalho. Os limites de
entrega, as reservas de crédito, as verificações de estado e a
regra contra a repetição de um envio interrompido permanecem
inalterados. Consulte [Entrega de e-mail](mail.md) para a
configuração do fornecedor e da fila.
