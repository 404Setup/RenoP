---
title: Introdução
order: 1
category: Primeiros passos
description: Clientes de pacotes, armazenamento, bases de dados e permissões
---

# Introdução a RenoP

O RenoP serve repositórios de pacotes e ficheiros a partir de um processo Go. A interface de gestão é integrada; os
clientes ligam-se pelos seus próprios protocolos. Configure contas, equipas, revisões de publicação, armazenamento e
espelhos no mesmo servidor.

## Protocolos suportados

- **Maven / Gradle**: domínios de publicação global verificados, catálogos de domínios modernos, compatibilidade de
  layout clássico, Maven 2
  caminhos de cliente, espelhos, Javadoc e verificação desanexada OpenPGP.
- **Cargo**: Índice esparso, propriedade explícita de pacotes, publicação, pesquisa, yank/unyank, espelhos e Cargodoc.
- **npm**: Reserva explícita de pacotes, versões imutáveis, pacotes privados com âmbito definido, dist-tags, equipas e
  espelhos.
- **Docker / OCI**: Distribuição v2, reserva explícita de imagens, equipas de imagens privadas, blobs fragmentados,
  repositórios cruzados
  montagens, manifestos de múltiplas arquiteturas e espelhos upstream.
- **Conan / Conda**: Publicação de pacotes nativos, inspeção de metadados, downloads de clientes e controlo de acesso a
  repositórios.
- **APK/apt/rpm-yum**: ingestão de pacotes nativos, índices de pacotes e assinatura de repositório configurável.
- **Ficheiros**: armazenamento de ficheiros substituíveis não estruturados com espelhos e sem metadados Maven gerados ou
  fluxo de trabalho de assinatura.

## Armazenamento e bases de dados

- **Armazenamento**: streaming de disco local ou armazenamento de objetos compatível com S3 específico do repositório.
- **Base de dados**: SQLite incorporado por defeito, com MySQL externo, PostgreSQL e suporte nativo ClickHouse.
- **Consistência**: as portas do repositório coordenam uploads, exclusões, commits de espelho, publicação GPG e
  motor/armazenamento
  muda sem ler objetos grandes totalmente para a memória.

## Capacidades principais

| Capacidade                | Descrição                                                                                                                                 |
|:--------------------------|:------------------------------------------------------------------------------------------------------------------------------------------|
| **Atendimento único**     | APIs de front-end e protocolo incorporadas sem tempo de execução de aplicação separado                                                    |
| **Identidade global**     | Perfis públicos baseados no nome de utilizador suportados por IDs de utilizador internos imutáveis                                        |
| **Acesso granular**       | Permissões de repositório, equipas de pacote/domínio L0-L4, tokens de API com âmbito definido e expirados                                 |
| **Publicação verificada** | Propriedade de domínio Maven, verificações upstream de conflitos de nomes e quarentena opcional OpenPGP                                   |
| **Operações**             | Instalação de serviço nativo, manutenção programada, auditoria/mensagens duráveis ​​e atualizações no local                                 |
| **Defesa**                | Streaming limitado, limites de taxa, proibições de anomalias, validação de proxy fiável e visualizadores de documentação em área restrita |

## Mapa de documentação

- [Instalação](./install.md) — Pacotes de lançamento, seleção de plataforma e compilações de origem
- [Quickstart](./quickstart.md) — Primeira inicialização, inicialização do administrador e criação de repositório
- [Modelo de segurança](../security/security-model.md) — Identidade, autorização e limites de publicação
- [Configuração](../configuration/overview.md) — Configurações validadas e substituições de ambiente
- [Maven & Gradle](../guides/maven-client.md) — Domínios verificados e configuração do cliente JVM
- [Cargo](../guides/cargo-registry.md) — Registo esparso e ciclo de vida da caixa
- [Docker & OCI](../guides/docker-registry.md) — Reserva de imagem, autenticação, push e pull
- [npm Registry](../guides/npm-registry.md) — Reserva de pacotes, configuração do cliente, publicação e equipas
