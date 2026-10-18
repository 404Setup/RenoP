---
title: Maven y Gradle
order: 1
category: Guías
description: Verifica un dominio de publicación y configura clientes Maven y Gradle
---

# Configuración de clientes Maven y Gradle

Crea un repositorio Maven y registra y verifica el espacio de nombres de dominio inverso del artefacto desde el menú
de la cuenta. El dominio y su equipo L0-L4 son globales entre repositorios Maven. Las lecturas siguen la visibilidad
del repositorio; publicar exige permiso de escritura en él y el nivel de publicación del dominio.

Para automatización, usa un token de API con caducidad y `repository:read` o `repository:publish` según corresponda.
El nombre de la cuenta es el usuario Basic y el token es su contraseña.

## Maven

### Resolución de dependencias (`pom.xml`)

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

Añade otro repositorio para snapshots si hace falta. Los repositorios `HIDDEN` se resuelven mediante su URL exacta,
pero no aparecen en el descubrimiento; los `PRIVATE` requieren credenciales para leer.

### Destino de publicación (`pom.xml`)

```xml
<distributionManagement>
    <repository>
        <id>renop-releases</id>
        <name>RenoP Releases</name>
        <url>https://packages.example.com/releases</url>
    </repository>
</distributionManagement>
```

El `groupId` debe estar bajo un dominio verificado controlado por el editor. Las estructuras Maven clásica y moderna
usan la misma URL de cliente y las mismas reglas de publicación.

### Credenciales (`~/.m2/settings.xml`)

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

El `<id>` debe coincidir exactamente con `pom.xml`. Guarda las credenciales fuera del proyecto e inyéctalas en CI
mediante un gestor de secretos.

---

## Gradle

### Resolución de dependencias (`build.gradle.kts`)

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

### Publicación (`build.gradle.kts`)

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

Guarda `renopUser` y `renopToken` en propiedades Gradle del usuario o secretos de CI, no en el control de versiones.

## Visor Javadoc

Si una versión contiene un `*-javadoc.jar` válido y está habilitada la vista previa, RenoP lo extrae con límites de
ruta y tamaño dentro del visor aislado.

URL de acceso: `https://packages.example.com/javadoc/{repo}/{group}/{artifact}/{version}/index.html`

La disponibilidad de Javadoc no altera la autorización del artefacto. El estado firmado que muestra la interfaz
procede del registro GPG del servidor, no del nombre del archivo.
