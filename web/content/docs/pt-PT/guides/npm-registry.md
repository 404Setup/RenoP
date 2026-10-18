---
title: Registo npm
order: 4
category: Guias
description: Reservar pacotes e utilizar npm, pnpm, Yarn ou Bun com RenoP
---

# Guia de registo npm

Crie um repositório com o formato `npm` e reserve cada pacote da
página do repositório antes de publicar. RenoP não permite que
um cliente crie um nome de pacote implicitamente. Os exemplos
utilizam o repositório `javascript` e o pacote
`@example/library` .

## Configurar um cliente

Crie um token de API expirado com escopos de leitura e
publicação do repositório. Adicione o ciclo de vida do pacote ou
a gestão de pessoal apenas quando a automatização necessitar
destas operações. Para um registo dedicado, coloque no projeto
ou utilizador `.npmrc` :

```ini
registry=https://packages.example.com/javascript/
//packages.example.com/javascript/:_authToken=${RENOP_NPM_TOKEN}
always-auth=true
```

Para encaminhar apenas um âmbito através de RenoP, mantenha o
registo predefinido e configure o âmbito separadamente:

```ini
@example:registry=https://packages.example.com/javascript/
//packages.example.com/javascript/:_authToken=${RENOP_NPM_TOKEN}
always-auth=true
```

Utilize HTTPS fora de uma rede de desenvolvimento local fiável.
Utilize um token API para automatização npm e como password
Basic; Basic não aceita passwords de contas.

## Preparar e publicar um pacote

O nome reservado e o campo `name` em `package.json` devem
corresponder exatamente. As versões utilizam versionamento
semântico e são imutáveis ​​após uma publicação bem-sucedida.

```json
{
  "name": "@example/library",
  "version": "1.0.0",
  "description": "Example library",
  "publishConfig": {
    "registry": "https://packages.example.com/javascript/"
  }
}
```

Publique e consuma o pacote com qualquer cliente compatível:

```bash
npm publish
npm install @example/library
pnpm add @example/library
yarn add @example/library
bun add @example/library
```

RenoP valida o tarball gzip limitado, requer
`package/package.json` para corresponder ao pedido, calcula os
valores de integridade SHA-1 e SHA-512 compatíveis com npm e
confirma o ficheiro apenas após a validação ser bem-sucedida.

Quando qualquer uma das políticas de revisão de publicações
estiver ativada, a criação do pacote irá retornar `202 Accepted`
e não reservará o nome até à aprovação. Em `new_packages` , as
operações subsequentes `npm publish` ocorrem normalmente. Em
`every_version` , uma publicação bem-sucedida é também aceite
para revisão, enquanto a versão permanece ausente dos pacotes e
das rotas tarball. Um moderador do repositório ou administrador
do sistema revê o manifesto imutável, as etiquetas dist e o
tarball em conjunto.

## Visibilidade e equipas de pacotes

Os pacotes públicos seguem a visibilidade do repositório. Os
pacotes privados devem ter âmbito e exigir a associação
explícita ao pacote ou o acesso de administrador. L0 lê, L1
publica versões, L2 gere versões e metadados, L3 gere a equipa
do pacote e L4 detém o pacote. Remover ou rebaixar membros não
pode deixar um pacote sem proprietário L4.

Utilize a página do pacote para convidar as contas RenoP
existentes. Os convites são ações duráveis ​​do centro de
mensagens. Um pacote espelhado não tem equipa local, é rotulado
com a sua origem upstream e permanece apenas pull.

## Dist-tags, suspensão de utilização e cancelamento de publicação

Os comandos npm padrão gerem as etiquetas de distribuição e os
metadados de descontinuação:

```bash
npm dist-tag add @example/library@1.0.0 stable
npm deprecate @example/library@1.0.0 "Use version 2"
npm unpublish @example/library@1.0.0
```

O cancelamento da publicação marca a versão e remove o seu
tarball, mas o número da versão não pode ser reutilizado. A
eliminação de um pacote marca todas as versões e mantém o nome
do pacote reservado.

## Espelhos upstream

Um repositório npm pode fazer proxy de um registo upstream
ordenado. Os nomes exatos dos pacotes e as regras `@scope/*`
restringem o acesso ao espelho. Os pacotes atualizados são
limitados, as atualizações simultâneas são unidas, os URLs
tarball locais substituem os URLs upstream e as versões upstream
que desaparecem são removidas do catálogo local. Os pacotes
descobertos por espelho não podem receber push locais.

## Bloqueios de recursos

As páginas do pacote e da versão mostram motivos de bloqueio
público localizados. Os administradores e moderadores de
repositórios podem gerir bloqueios manuais nestas páginas. Os
bloqueios de gravação congelam as alterações; os bloqueios de
leitura também limitam os metadados à equipa e aos colaboradores
atuais e bloqueiam todos os downloads de ficheiros. A remoção de
um bloqueio manual deixa as restrições do sistema ativas.

As versões bloqueadas mantêm as suas tags associadas e bloqueiam
as alterações no ciclo de vida de todo o pacote. Publique outras
versões com uma etiqueta separada quando a etiqueta existente
for direcionada para uma versão bloqueada. As atualizações de
espelho preservam o conteúdo armazenado bloqueado. Consulte a
[API npm](/api/npm) para obter os endpoints e os códigos de
resposta.

A navegação descarta as respostas de pacotes obsoletos e
bloqueia as atualizações para que não possam substituir uma
página de pacote diferente.
