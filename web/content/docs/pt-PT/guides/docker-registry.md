---
title: Docker e Registo OCI
order: 3
category: Guias
description: Criação de imagens e utilização de Docker, Podman, containerd ou nerdctl com RenoP
---

# Docker e Guia de Registo OCI

Crie um repositório com o formato `docker` e, em seguida, crie
cada imagem de destino no seu repositório antes de enviar. Os
exemplos utilizam o repositório `containers` e a imagem
`team/service` , produzindo o nome do registo
`containers/team/service` .

## Login e transporte

```bash
docker login localhost:3000
# Username: admin
# Password: <your_password_or_API_token>
```

Utilize um token API dedicado: `repository:read` para pull,
`repository:publish` para push, `repository:delete` para
eliminação remota, `package:create` para reserva de imagem
através da API de gestão e `team:manage` para colaboradores. O
token de curta duração Docker apenas recebe ações permitidas
pelos escopos/destinos e pela política L0-L4 atual da imagem.

Os registos de produção devem utilizar HTTPS. Apenas para testes
HTTP locais, configure Docker explicitamente:

```json
{
  "insecure-registries": ["localhost:3000"]
}
```

Reinicie o daemon Docker após alterar `daemon.json` . Podman e
containerd têm definições de confiança de registo equivalentes.

## Criar, marcar e enviar

Abra o repositório `containers` , crie a imagem `team/service` e
escolha a visibilidade pública ou privada. As imagens privadas
não concedem acesso L0 implícito; adicione leitores ou
colaboradores da equipa de imagem. Os nomes utilizam componentes
de caminho em letras minúsculas.

A criação retorna um conflito quando o nome existe localmente ou
num upstream aplicável aplicável. Se a verificação upstream for
inconclusiva, RenoP não reserva o nome. As imagens descobertas
por espelho permanecem apenas pull.

```bash
# Tag local image
docker tag service:latest localhost:3000/containers/team/service:1.0.0

# Push image to RenoP
docker push localhost:3000/containers/team/service:1.0.0
```

RenoP rejeita as concessões de push de token, início de
carregamento de blob e publicação de manifesto até que a imagem
seja criada. As novas tentativas de bloco permanecem válidas
após uma falha no pedido de gestão; não é necessário recriar a
caixa de diálogo de início de sessão ou do browser.

Com qualquer uma das políticas de revisão, a criação da imagem
retorna `202 Accepted` e não reserva o nome antes da aprovação.
Em `new_packages` , os push posteriores prosseguem normalmente.
Em `every_version` , cada envio de manifesto também devolve um
identificador de revisão aceite e permanece ausente nas
respostas pull, lista de etiquetas e catálogo. A aprovação
verifica novamente o editor e os blobs referenciados antes de
publicar a etiqueta atomicamente. A rejeição apenas descarta o
manifesto virtual; os blobs partilhados e as tags existentes
permanecem intactos. As importações espelhadas ignoram a
revisão.

## Puxe e execute

```bash
# Pull image
docker pull localhost:3000/containers/team/service:1.0.0

# Run container
docker run -d -p 8080:8080 localhost:3000/containers/team/service:1.0.0
```

As imagens públicas podem ser lidas anonimamente. As imagens
privadas requerem um membro ou administrador L0-L4 explícito. O
acesso ao blob tem âmbito de imagem: possuir um resumo de outra
imagem não concede acesso.

## Comportamento do OCI

- **Multiarquitetura**: as listas de manifestos e índices OCI podem fazer referência a amd64, arm64 e outras
  plataformas.
- **Uploads em partes**: os blobs grandes suportam fluxos POST/PATCH/PUT recuperáveis ​​e armazenamento temporário
  limitado.
- **Montagens entre repositórios**: as montagens requerem acesso de leitura à origem e acesso de escrita a um destino
  pré-criado.
- **Exclusão**: a eliminação de etiqueta, manifesto e imagem requer capacidade de token e autorização de
  imagem/repositório.
- **Espelhos**: as respostas upstream são transmitidas e catalogadas com metadados de origem; imagens espelhadas não
  podem ser enviadas.

As páginas de imagens mostram motivos de bloqueio públicos e
localizados. A equipa pode bloquear uma imagem inteira ou um
resumo imutável do manifesto. Os bloqueios de resumo incluem
aliases de etiquetas e conteúdo de múltiplas arquiteturas
referenciado. Os bloqueios de gravação congelam as alterações;
os bloqueios de leitura retêm os metadados para os funcionários
e colaboradores, ao mesmo tempo que bloqueiam os downloads e as
montagens para todos. Os bloqueios do sistema e herdados
permanecem até que a sua origem seja libertada. Uma atualização
de página após uma alteração de bloqueio será descartada se
tiver saído da mesma.
