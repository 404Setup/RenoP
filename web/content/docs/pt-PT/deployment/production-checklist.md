---
title: Lista de verificação de implantação de produção
order: 4
category: Implementação
description: Verificações de segurança, persistência, proxy, repositório, validação, monitorização e reversão antes da entrada em funcionamento
---

# Lista de verificação de implantação de produção

Utilize esta lista de verificação após a primeira inicialização
bem-sucedida e antes de permitir que clientes de pacotes ou
redes não fidedignas acedam ao serviço. É necessária uma
investigação de integridade, mas não prova que a autenticação, a
base de dados, o armazenamento, os espelhos ou a política de
publicação funcionam de ponta a ponta.

## Definir o limite de serviço

Documente o nome do host público, o listener, o proxy reverso, a
base de dados, os back-ends de armazenamento e os proprietários
do repositório. Trate RenoP como um serviço coordenado. Uma base
de dados externa ou back-end compatível com S3 substitui um
componente de estado local; não proporciona, por si só, uma
coordenação ativo-ativa segura.

- Atribuir um proprietário operacional e um contacto de segurança.
- Registe a versão RenoP, os caminhos de configuração, a conta de serviço, o diretório de trabalho e o canal de
  atualização.
- Decida quais os repositórios que são públicos, ocultos ou privados antes de publicar a configuração do cliente.
- Manter a interface de gestão e os endpoints do pacote na mesma origem HTTPS canónica, a menos que o proxy completo e
  o comportamento do cookie foi testado em todas as origens publicadas.

## Bootstrap seguro e recuperação de conta

Defina `RENOP_DEFAULT_ADMIN_PASSWORD` apenas para a primeira
criação da conta `admin` . Se RenoP tiver gerado a
palavra-passe, recupere-a do registo de primeira inicialização e
substitua-a imediatamente.

- Criar contas de administrador nomeadas em vez de partilhar `admin` para trabalho de rotina.
- Registe um Passkey ou configure outro método de início de sessão testado antes de desativar o início de sessão por
  palavra-passe.
- Gere códigos de recuperação, armazena-os offline e verifica se o e-mail da conta está correto.
- Emitir tokens API separados e expirados para trabalhos de CI. Conceda apenas os escopos e os destinos do repositório
  de que cada trabalho necessita.
- Armazene base de dados, S3, OAuth, SMTP, assinatura e credenciais de proxy num gestor secreto ou ambiente de serviço
  protegido.

## Publicar por HTTPS

Ligue RenoP a um loopback ou endereço privado quando um proxy
inverso termina o TLS. Configure o host público e apenas os
endereços proxy que têm permissão para fornecer cabeçalhos IP do
cliente.

```yaml
server:
  host: "127.0.0.1"
  port: 3000
  domains:
    - "packages.example.com"
  trusted_proxies:
    - "127.0.0.1"
  cdn_ip_header: "X-Forwarded-For"
```

O proxy deve preservar `Host` , o esquema original e a cadeia de
endereços do cliente. Desative o buffer de pedidos para
carregamentos grandes, remova um limite acidental de tamanho do
corpo e defina tempos limite de leitura/escrita suficientemente
longos para camadas de imagem e artefactos grandes. Não confie
no encaminhamento de cabeçalhos de clientes arbitrários.
Consulte [Configuração de proxy inverso](./reverse-proxy.md) .

## Proteja a base de dados e o armazenamento de artefactos

Escolha uma base de dados apropriada para a implementação e
teste-a com uma gravação autenticada real. Para o SQLite,
coloque a base de dados em armazenamento local durável e
certifique-se de que a conta de serviço é proprietária do
ficheiro e do seu diretório. Para uma base de dados externa,
exija transporte encriptado onde existe suporte e restrinja o
acesso à rede para RenoP.

Para cada repositório, confirme o back-end, bucket ou diretório
local ou compatível com S3 selecionado, prefixo, credenciais e
modo de download. Um redireccionamento pré-assinado deve ser
acessível e fiável para os clientes; o streaming de proxy mantém
o bucket privado, mas envia tráfego de artefactos através de
RenoP.

Prepare um procedimento de cópia de segurança que capte a
configuração, as definições do repositório, a base de dados e os
dados dos artefactos não reconstruíveis como um conjunto
recuperável. Em seguida, execute um ensaio de restauro. Consulte
[Cópia de segurança, restauro e migração](./backup-and-recovery.md)
.

## Definir repositório e política de publicação

- Selecione o formato correto para cada repositório; os protocolos do cliente não são intercambiáveis.
- Analise a visibilidade, as permissões de leitura e publicação, a adesão à equipa, a propriedade do namespace, as
  quotas e a política de revisão.
- Configure espelhos deliberadamente. Defina os tempos limite, os tempos de vida da cache, a cache negativa e as listas
  de permissões adequadas para o
  upstream em vez de tratar um registo público como implicitamente fiável.
- Verifique os domínios de publicação Maven, reserve os pacotes npm e os nomes das imagens Docker quando necessário e
  confirme o nome Cargo
  disponibilidade antes de anunciar um caminho de publicação.
- Decida quem pode aprovar revisões de publicações e quem pode responder às tarefas de transferência de propriedade.

## Validar com clientes nativos

Teste o nome exato do host, as credenciais, o nome do
repositório e o caminho do proxy que os utilizadores irão
receber. Inclua pelo menos uma leitura e uma escrita autorizada
para cada formato ativado. Onde as permissões do ciclo de vida
estiverem ativadas, teste também as alterações de eliminação,
extração, arquivo ou marcação num pacote descartável.

```bash
curl --fail-with-body https://packages.example.com/api/status/health
```

O corpo da resposta esperado é `"UP"` .

Verifique também se um pedido anónimo não consegue ler um
repositório privado, se um token com âmbito insuficiente foi
negado, se um repositório oculto está ausente da descoberta e se
uma publicação sobredimensionada ou não permitida falha sem
deixar um estado parcial visível.

## Estabelecer operações e monitorização

- Monitorize a disponibilidade do processo, a capacidade de armazenamento, a integridade da base de dados, a expiração
  do certificado, a latência upstream e as repetições
  falhas de autenticação ou de publicação.
- Retenha os registos de serviço fora do diretório de trabalho da aplicação e proteja-os como dados potencialmente
  confidenciais.
- Reveja regularmente o registo de auditoria e as mensagens na aplicação; nenhum deles substitui o alerta externo.
- Teste o fluxo de trabalho de atualização estável ou noturno selecionado numa implementação que não seja de produção
  antes de ativar a automatização.
- Defina uma janela de manutenção e documente quem pode revogar sessões, tokens ou propriedade de pacote comprometido.

## Lista de verificação de ativação

- [ ] O nome de host HTTPS canónico é resolvido a partir de cada rede de cliente necessária.
- [ ] Os limites do corpo do proxy, do buffer, dos tempos limite e dos cabeçalhos encaminhados foram testados com um
  upload grande.
- [ ] Estão disponíveis métodos de recuperação de administrador e códigos de recuperação offline.
- [ ] O CI utiliza tokens com âmbito expirado em vez de uma palavra-passe pessoal.
- [ ] A base de dados e cada back-end de artefactos passaram um teste de escrita/leitura/eliminação.
- [ ] A visibilidade do repositório, a propriedade, as quotas, os espelhos e a política de revisão foram revistos.
- [ ] Um repositório privado permanece privado através de URLs diretos e com proxy.
- [ ] Os backups existem num domínio de falha separado e um ensaio de restauro foi bem-sucedido.
- [ ] Os alertas de capacidade e de certificado têm destinatários nomeados.
- [ ] O binário atual, a configuração e o procedimento de reversão são registados.

## Preparar a reversão antes de alterar a produção

Mantenha o binário anteriormente funcional, os ficheiros de
configuração e o backup da base de dados/armazenamento até que a
nova versão tenha passado a validação do cliente. Restaure a
versão anterior da aplicação juntamente com um instantâneo de
dados mutuamente compatível; não presuma que uma base de dados
alterada por uma versão mais recente possa ser sempre utilizada
por um binário mais antigo. Registe o motivo, os carimbos de
data/hora e os repositórios afetados para cada reversão.

Para validação específica do protocolo, continue com
[Maven](../guides/maven-client.md) ,
[Cargo](../guides/cargo-registry.md) ,
[npm](../guides/npm-registry.md) e
[Docker/OCI](../guides/docker-registry.md) guias.
