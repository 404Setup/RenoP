---
title: Backup, restauro e migração
order: 5
category: Implementação
description: Backups consistentes, ensaios de restauro, migração de back-end e validação de recuperação de desastres
---

# Backup, restauro e migração

Um backup RenoP será concluído apenas quando a configuração, a
política do repositório, o estado da base de dados e os dados do
artefacto não reconstruível puderem ser restaurados em conjunto.
Copiar `index.json` ou um bucket S3 por si só não é suficiente.

As definições de repositório fazem parte do backup da base de
dados. O YAML legado é importado apenas quando a base de dados
não possui configuração de repositório; não pode substituir um
instantâneo existente. Preservar qualquer ficheiro de migração
separadamente se for necessária a reversão para uma versão mais
antiga RenoP.

## Classificar os dados

| Dados                                  | Localização típica                         | Função de recuperação                                                                   |
|:---------------------------------------|:-------------------------------------------|:----------------------------------------------------------------------------------------|
| Configuração principal                 | `renop-settings.db` ou `RENOP_SETTINGS_DB` | Listener, base de dados, proxy, segurança, visualizações, atualizador                   |
| Definições do repositório              | Base de dados                              | Formato, visibilidade, espelhos, back-end de armazenamento, política                    |
| Base de dados                          | `renop.db` ou DSN externo                  | Contas, permissões, sessões, tokens, equipas, revisões, auditoria, mensagens            |
| Dados de artefactos locais             | `storage_path`                             | Pacotes publicados, uploads, conteúdo upstream armazenado em cache                      |
| Dados de artefactos compatíveis com S3 | Bucket e prefixo por repositório           | Pacotes publicados e conteúdo em cache para repositórios baseados em S3                 |
| Índice de arquivo                      | `index.json` ou `RENOP_INDEX`              | Instantâneo de desempenho; útil de manter, mas reconstruível a partir de dados oficiais |
| TLS e segredos de integração           | Proxy ou gestor de segredos                | Necessário para repor o mesmo serviço público e integrações                             |

A saída gerada do site, as dependências de front-end
descarregadas e as caches de construção podem ser recriadas e
não devem ser a única cópia de qualquer segredo operacional.

## Escolha um ponto de consistência

O procedimento geral mais seguro é um backup frio: bloquear novo
tráfego, parar RenoP de forma limpa, capturar instantâneos da
base de dados e dos back-ends do artefacto, copiar a
configuração e, em seguida, reiniciar o serviço. Isto evita um
registo na base de dados referente a um objeto que foi capturado
num momento diferente.

Quando o tempo de inatividade for inaceitável, utilize cópias de
segurança de base de dados transacionalmente consistentes e
instantâneos de armazenamento com um ponto de recuperação comum
documentado. Uma cópia ativa apenas do ficheiro principal do
SQLite não é segura, enquanto os ficheiros de registo
write-ahead ainda podem conter dados confirmados. Os
instantâneos do fornecedor não são consistentes apenas porque
foram iniciados em momentos semelhantes.

## Fazer backup de uma implementação SQLite local

Pare RenoP através do mesmo gestor de serviços que o inicia.
Após a conclusão do processo, copie a base de dados fechada, a
configuração, o ficheiro de repositório, o instantâneo do índice
e a árvore de armazenamento local.

```bash
install -d /backup/renop
cp renop-settings.db renop.db index.json /backup/renop/
rsync -a storage/ /backup/renop/storage/
```

Utilize os caminhos configurados através de `RENOP_SETTINGS_DB`
, `RENOP_INDEX` , DSN da base de dados e `storage_path` ; os
nomes dos exemplos são padrões. Preservar a propriedade do
ficheiro, as permissões, os atributos estendidos quando
necessário e espaço livre suficiente para o carregamento
temporário de ficheiros.

## Fazer backup de bases de dados externas

Utilize o dump lógico, o backup físico ou o mecanismo de
snapshot gerido suportado pelo fornecedor da base de dados.
Inclui todas as tabelas RenoP e metadados de migração. Encripte
o tráfego e os ficheiros de cópia de segurança, retenha a versão
do servidor e a versão do motor de base de dados e verifique a
cópia de segurança com as ferramentas de restauro do fornecedor.

Para MySQL ou PostgreSQL, prefira um instantâneo consistente que
inclua todas as tabelas numa transação ou ponto de recuperação.
Para ClickHouse, siga os requisitos operacionais da
implementação configurada e retenha todos os dados necessários
ao diário de transações de RenoP. Não reconstrua o estado da
conta ou da equipa a partir da UI web após perder a base de
dados.

## Fazer backup de artefactos locais e compatíveis com S3

Para armazenamento local, copie a raiz configurada completa. Não
selecione ficheiros por extensão: metadados, manifestos, índices
de pacotes, assinaturas e estado de carregamento podem ser tão
importantes como o ficheiro principal.

Para armazenamento compatível com S3:

- Proteja cada bucket e `key_prefix` utilizados por um repositório.
- Ative o controlo de versão ou replicação quando existe suporte e teste a recuperação de objetos, e não apenas a
  listagem de objetos.
- Manter as credenciais de cópia de segurança separadas das credenciais utilizadas por RenoP.
- Preservar os metadados dos objetos e verificar se as regras do ciclo de vida não conseguem remover a única cópia
  retida demasiado cedo.
- Mantenha o bucket privado, a menos que um design deliberado de download predefinido exija o contrário.

Os caches espelhados podem geralmente ser repovoados, mas os
artefactos publicados localmente podem ser insubstituíveis.
Aplique regras de retenção diferentes apenas depois de as poder
distinguir de forma fiável.

## Restaurar num ambiente controlado

Restaure primeiro para um host ou rede isolada. Utilize a mesma
versão RenoP que criou o backup, confirme se o serviço
restaurado funciona e execute uma atualização em separado, se
necessário.

1.º Restaure `renop-settings.db` , certificados e segredos de
integração com permissões restritivas. 2.º Restaure a base de
dados e verifique se o nome do host, as credenciais e as
definições TLS configuradas são válidas. 3.º Restaure o
armazenamento local ou volte a ligar o bucket e o prefixo S3
exatos. 4.º Restaure `index.json` se disponível; caso contrário,
permita que RenoP reconstrua índices a partir do armazenamento
oficial. 5. Inicie RenoP sem tráfego público e inspecione os
erros de arranque. 6.º Faça login, liste repositórios e teste
leituras de pacotes representativos. 7.º Publique e remova um
pacote descartável utilizando um token de âmbito restrito. 8.º
Reative o tráfego apenas após a verificação da autorização, dos
espelhos, das revisões, das quotas, das visualizações e da
gravação de auditoria.

Após um incidente de segurança, a restauração de sessões e
tokens válidos pode ser indesejável. Revogue sessões, alterne os
tokens API e substitua a base de dados, o armazenamento, OAuth,
SMTP, proxy e credenciais de assinatura de acordo com o âmbito
do incidente.

## Migrar um backend de repositório

Utilize o caminho de migração da gestão do repositório de RenoP
para que as operações do repositório sejam serializadas com a
alteração de backend. Não edite diretórios físicos, copie
objetos ativos atrás de RenoP nem altere a configuração antes de
a cópia ser verificada.

Antes da migração, registe as contagens de pacotes e versões, o
total de bytes, a política do repositório, as definições de
origem e destino e a capacidade livre disponível. Após a
migração, compare listagens e hashes representativos, teste as
leituras e escritas do cliente nativo e mantenha a origem como
uma cópia de reversão de leitura apenas até que a janela de
aceitação termine.

## Executar exercícios de recuperação

Defina um objetivo de ponto de recuperação e um objetivo de
tempo de recuperação para o serviço completo, e não apenas para
a base de dados. Pelo menos periodicamente, restaure o backup
mais recente num ambiente vazio e registe:

- carimbos de data e hora de início e conclusão do backup;
- as versões de RenoP, a base de dados e os serviços de armazenamento;
- duração do restauro e etapas manuais;
- resultados da verificação de leitura/escrita de pacotes para cada formato ativado;
- objetos em falta, erros de permissões, DNS ou certificados obsoletos e ações de acompanhamento.

Um backup que nunca foi restaurado é uma suposição não testada.
Ligue o runbook final da
[Lista de verificação de implementação de produção](./production-checklist.md)
e mantenha uma cópia offline disponível durante uma interrupção.

A partilha de conteúdos S3 mantém payloads no namespace privado
`.renop-content-v1` . Inclua-o com objetos de repositório em
cópias de segurança e retenha o índice privado para reduzir as
leituras de metadados após a reinicialização. O índice é um
fluxo versionado de registos JSON; instantâneos mais antigos
permanecem legíveis. Consulte
[configuração do repositório](/docs/configuration/repositories)
para o comportamento de desduplicação e recuperação.
