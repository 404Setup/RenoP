---
title: API do Centro de Mensagens
order: 7
category: Referência API
description: Notificações de conta, contagens de não lidas, ações de workflow e anúncios de administradores
---

# API do Centro de Mensagens

As rotas de mensagens requerem autenticação. As respostas
bem-sucedidas utilizam o binário protobuf e nunca são
armazenadas em cache. Um token API necessita de `messages:read`
; a composição do administrador também necessita de
`admin:notifications` e da função de gestor de conta.

As respostas bem-sucedidas utilizam `application/x-protobuf` .
Enviar anúncios como binário `SendNotificationRequest` ; Os
exemplos JSON abaixo mostram campos descodificados, e não o
formato de ligação.

## Listar ou limpar mensagens

- **Lista**: `GET /api/messages?limit=30&cursor=...`
- **Limpar mensagens resolvidas**: `DELETE /api/messages`
- `limit` é 1-100. `cursor` é o `next_cursor` opaco da página anterior.
- A limpeza não elimina uma mensagem cuja ação de workflow ainda é `pending`.

### Exemplo de resposta descodificada

```json
{
  "messages": [
    {
      "id": "00000000-0000-4000-8000-000000000001",
      "kind": "announcement",
      "severity": "info",
      "title": "Maintenance",
      "body": "Maintenance starts at 02:00 UTC.",
      "action_status": "",
      "created_at": 1787731200000,
      "read_at": 0
    }
  ],
  "unread_count": 1,
  "next_cursor": ""
}
```

## Ler a contagem de não lidos

- **Caminho**: `GET /api/messages/unread-count`
- **Resposta descodificada**: `{"unread_count":3}`

## Marcar ou eliminar mensagens

### Uma mensagem

- **Marcar como lido**: `POST /api/messages/:id/read`
- **Apagar**: `DELETE /api/messages/:id`
- A eliminação da mensagem de outra conta retorna `404`. A eliminação de uma mensagem de workflow pendente retorna
  `409`.

### Cada mensagem

- **Marcar tudo como lido**: `POST /api/messages/read-all`
- A resposta inclui o número de linhas atualizadas.

## Enviar um comunicado ao administrador

- **Localizar destinatários**: `GET /api/messages/admin/users?q=alice` devolve um máximo de oito nomes.
- **Enviar**: `POST /api/messages/admin`
- Defina `all` como `true` para cada conta ou forneça um ou mais `recipients` exatos. Título, corpo, gravidade e
  destinatário
  as contagens são limitadas pelo servidor.

```json
{
  "recipients": ["alice", "bob"],
  "all": false,
  "severity": "warning",
  "title": "Scheduled maintenance",
  "body": "The service will restart at 02:00 UTC."
}
```

Os convites de fluxo de trabalho e os resultados do sistema são
criados pelos serviços proprietários. As mensagens de remoção da
equipa do pacote identificam o repositório e o pacote ou o
domínio Maven, mas deliberadamente não divulgam qual o membro
que executou a remoção. As tarefas de revisão enviam mensagens
`review_pending` desduplicadas para os revisores qualificados. A
primeira decisão remove todas as cópias restantes do revisor e
envia uma `review_result` localizada ao requerente sem a
identidade do revisor.

## Notificações dirigidas à sessão

Defina `session_id` como um ID de sessão de browser público e
forneça exatamente um destinatário com `all: false` . Um ID
vazio preserva a entrega de todas as credenciais dessa conta. O
servidor verifica novamente se a sessão ainda está ativa e se
pertence ao destinatário; um destino revogado ou expirado
retorna `409` .

`GET /api/messages/admin/sessions?username=alice&cursor=...`
lista as sessões ativas em páginas de, no máximo, 100. Siga
`next_cursor` para obter as restantes sessões. A resposta contém
IDs públicos, informações do dispositivo e carimbos de
data/hora, nunca segredos de sessão. A autoridade do gestor e o
`admin:notifications` são necessários para os chamadores de
tokens API.

As listas, as contagens não lidas, as operações de
leitura/eliminação individuais e em massa utilizam o âmbito da
sessão autenticada. Outras sessões e tokens de API não podem
recuperar ou modificar uma notificação direcionada, mesmo quando
o seu ID é conhecido ou um pedido de API também transporta o
cookie de destino. As notificações direcionadas são excluídas da
entrega de e-mail. O compositor do navegador mostra um seletor
personalizado animado para um único destinatário e o padrão é
todas as sessões.

```json
{"recipients":["alice"],"all":false,"session_id":"00000000-0000-4000-8000-000000000001","severity":"info","title":"Session notice","body":"Only this browser session can read this notification."}
```
