---
title: Maven e Gradle
order: 1
category: Guias
description: Verificação de um domínio de publicação e configuração de clientes Maven e Gradle
---

# Maven e Gradle Configuração do cliente

Crie um repositório Maven e, em seguida, crie e verifique o
namespace de domínio inverso do artefacto no menu da conta. O
domínio e a sua equipa L0-L4 são globais nos repositórios Maven.
As leituras utilizam a visibilidade do repositório; a publicação
requer a permissão de escrita do repositório e o nível de
publicação do domínio.

Para automatização, prefira um token da API com prazo de validade e permissões
`repository:read` e/ou `repository:publish` . Utilize o nome da
conta como nome de utilizador Basic e o token como
palavra-passe.

## Maven

### Resolução de dependências (`pom.xml`)

```xml
<repositories>
    <repository>
        <id>renop-releases</id>
        <name>RenoP Releases</name>
        <url>https://packages.example.com/releases</url>
        <releases><enabled>true</enabled></releases>
        <snapshots><enabled>false</enabled></snapshots>
    </repository>
</repositories>
```

Utilize uma segunda entrada de repositório para capturas
instantâneas, quando necessário. Os repositórios `HIDDEN` são
resolvidos por URL exato, mas não aparecem na descoberta; Os
repositórios `PRIVATE` requerem credenciais para as leituras.

### Alvo de implantação (`pom.xml`)

```xml
<distributionManagement>
    <repository>
        <id>renop-releases</id>
        <name>RenoP Releases</name>
        <url>https://packages.example.com/releases</url>
    </repository>
</distributionManagement>
```

O `groupId` deve pertencer a um domínio verificado controlado
pelo editor. Os layouts clássico e moderno Maven utilizam o
mesmo URL do cliente e regras de publicação.

### Credenciais (`~/.m2/settings.xml`)

```xml
<settings>
    <servers>
        <server>
            <id>renop-releases</id>
            <username>alice</username>
            <password>rnp_pat_REDACTED</password>
        </server>
    </servers>
</settings>
```

O `<id>` deve corresponder exatamente ao `pom.xml` . Mantenha as
credenciais fora do projeto e o gestor de segredos injete-as no
CI.

---

## Gradle

### Resolução de dependências (`build.gradle.kts`)

```kotlin
repositories {
    maven {
        name = "renopReleases"
        url = uri("https://packages.example.com/releases")
        credentials {
            username = providers.gradleProperty("renopUser").get()
            password = providers.gradleProperty("renopToken").get()
        }
    }
}
```

### Publicação (`build.gradle.kts`)

```kotlin
plugins {
    `maven-publish`
}

publishing {
    repositories {
        maven {
            name = "renop"
            url = uri("https://packages.example.com/releases")
            credentials {
                username = providers.gradleProperty("renopUser").get()
                password = providers.gradleProperty("renopToken").get()
            }
        }
    }
    publications {
        create<MavenPublication>("mavenJava") {
            from(components["java"])
        }
    }
}
```

Armazene `renopUser` e `renopToken` nas propriedades do
utilizador Gradle ou nos segredos do CI, e não no controlo de
origem.

## Visualizador Javadoc

Quando uma versão contém um `*-javadoc.jar` válido e a
visualização está ativada, RenoP extrai-a com limites de
percurso e tamanho para o visualizador numa área restrita.

URL de acesso:
`https://packages.example.com/javadoc/{repo}/{group}/{artifact}/{version}/index.html`

A disponibilidade do Javadoc não altera a autorização do
artefacto. O estado assinado mostrado na IU vem do registo GPG
de back-end, não do nome do ficheiro comprimido.
