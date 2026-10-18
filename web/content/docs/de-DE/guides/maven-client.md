---
title: Maven und Gradle
order: 1
category: Anleitungen
description: Veröffentlichungsdomäne verifizieren und Maven- sowie Gradle-Clients konfigurieren
---

# Clientkonfiguration für Maven und Gradle

Erstellen Sie ein Maven-Repository. Legen Sie anschließend über das Kontomenü den Namensraum des Artefakts
in umgekehrter Domänenschreibweise an und verifizieren Sie ihn. Die Domäne und ihr L0–L4-Team gelten global
über Maven-Repositories hinweg. Lesezugriffe richten sich nach der Repository-Sichtbarkeit; eine Veröffentlichung
erfordert sowohl Schreibrechte auf das Repository als auch die Veröffentlichungsstufe der Domäne.

Verwenden Sie für Automatisierung vorzugsweise ein befristetes API-Token mit `repository:read` und/oder
`repository:publish`. Tragen Sie den Kontonamen als Basic-Benutzernamen und das Token als Passwort ein.

## Maven

### Abhängigkeiten auflösen (`pom.xml`)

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

Ergänzen Sie bei Bedarf einen zweiten Repository-Eintrag für Snapshots. `HIDDEN`-Repositories sind über ihre
genaue URL erreichbar, erscheinen aber nicht in der Suche. `PRIVATE`-Repositories verlangen Zugangsdaten für
Lesezugriffe.

### Veröffentlichungsziel (`pom.xml`)

```xml
<distributionManagement>
    <repository>
        <id>renop-releases</id>
        <name>RenoP Releases</name>
        <url>https://packages.example.com/releases</url>
    </repository>
</distributionManagement>
```

Die `groupId` muss unter einer verifizierten Domäne liegen, die der Herausgeber kontrolliert.
Klassisches und modernes Maven-Layout verwenden dieselbe Client-URL und dieselben Veröffentlichungsregeln.

### Zugangsdaten (`~/.m2/settings.xml`)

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

Die `<id>` muss genau mit `pom.xml` übereinstimmen. Bewahren Sie Zugangsdaten außerhalb des Projekts auf
und stellen Sie sie in CI über einen Secret Manager bereit.

---

## Gradle

### Abhängigkeiten auflösen (`build.gradle.kts`)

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

### Veröffentlichen (`build.gradle.kts`)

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

Speichern Sie `renopUser` und `renopToken` in benutzerspezifischen Gradle-Eigenschaften oder CI-Secrets,
nicht in der Versionsverwaltung.

## Javadoc-Ansicht

Enthält eine Version eine gültige `*-javadoc.jar` und sind Vorschauen aktiviert, entpackt RenoP sie unter
Pfad- und Größenbeschränkungen für die isolierte Ansicht.

Zugriffs-URL: `https://packages.example.com/javadoc/{repo}/{group}/{artifact}/{version}/index.html`

Die Verfügbarkeit von Javadoc ändert die Artefaktberechtigungen nicht. Der Signaturstatus in der Oberfläche
stammt aus dem GPG-Datensatz im Backend, nicht aus dem Archivnamen.
