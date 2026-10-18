---
title: Arquitetura de armazenamento
order: 3
category: Implementação
description: Sistema de ficheiros local e back-ends de objetos compatíveis com S3 por repositório
---

# Arquitetura de armazenamento

RenoP suporta serviços de disco local e de objectos compatíveis
com S3. Cada repositório seleciona o seu backend; o portão do
repositório serializa as alterações de back-end com operações
ativas.

## Sistema de ficheiros local

A raiz é `storage_path` nas definições do sistema, o predefinido
é `storage` .

### Organização

- **Maven/ficheiros**: `{storage_path}/{repo}/{path}`
- **Cargo**: Os dados de índice e de ficheiro permanecem isolados no diretório do repositório
- **Docker**: Blobs, manifestos e referências são isolados e validados por imagem

Os nomes físicos são detalhes de implementação. Utilize APIs de
protocolo em vez de modificar o diretório diretamente.

### Fiabilidade de gravação

- Os carregamentos utilizam ficheiros temporários limitados e validam o tamanho, o hash e a política antes da
  confirmação.
- A publicação final é atómica quando o sistema de ficheiros a suporta.
- As confirmações, exclusões, migrações e publicações GPG do espelho são sincronizadas com as alterações de back-end.

---

## Armazenamento de objetos compatível com S3

O S3 é adequado para o armazenamento de objetos geridos. A
operação multinó requer também uma base de dados externa e uma
coordenação consistente com as garantias de RenoP; O S3 por si
só não transforma um processo num cluster.

### Fornecedores

- **AWS S3**
- **MinIO**
- **Cloudflare R2**
- Qualquer serviço que implemente a API S3 necessária

### Exemplo de migração herdada

As definições de repositório fazem parte do backup da base de
dados. O YAML legado é importado apenas quando a base de dados
não possui configuração de repositório; não pode substituir um
instantâneo existente. Preservar qualquer ficheiro de migração
separadamente se for necessária a reversão para uma versão mais
antiga RenoP.

```yaml
repositories:
  releases:
    name: releases
    s3:
      enabled: true
      endpoint: "https://minio.internal:9000"
      bucket: "renop-storage"
      key_prefix: "releases/"
      region: "us-east-1"
      access_key_id: "ACCESS_KEY"
      secret_access_key: "SECRET_KEY"
      force_path_style: true
      redirect_downloads: false
```

Crie o bucket primeiro. As credenciais necessitam de acesso de
leitura, escrita, lista e eliminação abaixo de `key_prefix` .
Utilize o TLS e um gestor de segredos; nunca confirme chaves de
acesso ao Git.

### Modos de download

- **Streaming de proxy (`redirect_downloads: false`)**: RenoP autoriza e transmite dados S3 para o cliente. O balde pode
  permanece privado e o seu URL não é exposto.
- **Reencaminhamento direto (`redirect_downloads: true`)**: RenoP autoriza e devolve `302 Found` para um pré-assinado de
  curta duração
  URL, reduzindo a largura de banda RenoP.

A partilha de conteúdos S3 mantém payloads no namespace privado
`.renop-content-v1` . Inclua-o com objetos de repositório em
cópias de segurança e retenha o índice privado para reduzir as
leituras de metadados após a reinicialização. O índice é um
fluxo versionado de registos JSON; instantâneos mais antigos
permanecem legíveis. Consulte
[configuração do repositório](/docs/configuration/repositories)
para o comportamento de desduplicação e recuperação.
