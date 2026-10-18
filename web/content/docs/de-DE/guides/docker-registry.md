---
title: Docker- und OCI-Registry
order: 3
category: Anleitungen
description: Images erstellen und RenoP mit Docker, Podman, containerd oder nerdctl nutzen
---

# Anleitung zur Docker- und OCI-Registry

Erstellen Sie ein Repository mit dem Format `docker` und vor jedem ersten Push das jeweilige Ziel-Image
in diesem Repository. Die Beispiele verwenden `containers` und das Image `team/service`;
daraus ergibt sich der Registry-Name `containers/team/service`.

## Anmeldung und Transport

```bash
docker login localhost:3000
# Username: admin
# Password: <your_password_or_API_token>
```

Nutzen Sie ein eigenes API-Token: `repository:read` für Pull, `repository:publish` für Push, `repository:delete`
für serverseitiges Löschen, `package:create` für die Image-Reservierung über die Verwaltungs-API und `team:manage`
für Mitwirkende. Das kurzlebige Docker-Token erhält ausschließlich Aktionen, die sowohl Scopes und Zielvorgaben
als auch die aktuelle L0–L4-Richtlinie des Images erlauben.

Produktive Registries sollten HTTPS verwenden. Konfigurieren Sie Docker nur für lokale HTTP-Tests ausdrücklich so:

```json
{
  "insecure-registries": ["localhost:3000"]
}
```

Starten Sie den Docker-Daemon nach Änderungen an `daemon.json` neu. Podman und containerd haben entsprechende
Einstellungen für das Vertrauen in Registries.

## Erstellen, taggen und pushen

Öffnen Sie das Repository `containers`, erstellen Sie das Image `team/service` und wählen Sie öffentliche oder
private Sichtbarkeit. Private Images gewähren keine impliziten L0-Leserechte; ergänzen Sie Leser und Mitwirkende
im Image-Team. Namen verwenden Pfadbestandteile in Kleinbuchstaben.

Die Erstellung meldet einen Konflikt, wenn der Name lokal oder auf einem einschlägigen aktivierten Upstream existiert.
Ist die Upstream-Prüfung nicht eindeutig, reserviert RenoP den Namen nicht. Durch Spiegelung erkannte Images bleiben nur
lesbar.

```bash
# Tag local image
docker tag service:latest localhost:3000/containers/team/service:1.0.0

# Push image to RenoP
docker push localhost:3000/containers/team/service:1.0.0
```

RenoP weist Push-Freigaben für Tokens, den Beginn von Blob-Uploads und Manifestveröffentlichungen ab,
solange das Image nicht erstellt wurde. Nach einer fehlgeschlagenen Verwaltungsanfrage bleiben Chunk-Wiederholungen
gültig; Anmeldung oder Browserdialog müssen nicht neu angelegt werden.

Bei beiden Prüfregeln antwortet die Image-Erstellung mit `202 Accepted` und reserviert den Namen erst nach Genehmigung.
Unter `new_packages` laufen spätere Pushes normal ab. Unter `every_version` liefert auch jeder Manifest-Push
eine angenommene Prüfkennung und bleibt Pull-, Taglisten- und Katalogantworten fern. Die Genehmigung prüft Herausgeber
und referenzierte Blobs erneut, bevor sie den Tag atomar veröffentlicht. Eine Ablehnung verwirft nur das virtuelle
Manifest; gemeinsam verwendete Blobs und bestehende Tags bleiben erhalten. Spiegelimporte umgehen die Prüfung.

## Pullen und ausführen

```bash
# Pull image
docker pull localhost:3000/containers/team/service:1.0.0

# Run container
docker run -d -p 8080:8080 localhost:3000/containers/team/service:1.0.0
```

Öffentliche Images sind anonym lesbar. Private Images verlangen eine ausdrückliche L0–L4-Mitgliedschaft oder
Administratorrechte. Blob-Zugriff ist imagebezogen: Ein Digest aus einem anderen Image gewährt keinen Zugriff.

## OCI-Verhalten

- **Multiarchitektur**: Manifestlisten und OCI-Indizes können amd64, arm64 und weitere Plattformen referenzieren.
- **Chunk-Uploads**: Große Blobs unterstützen fortsetzbare POST/PATCH/PUT-Abläufe mit begrenztem temporärem Speicher.
- **Repositoryübergreifende Mounts**: Erfordern Lesezugriff auf die Quelle und Schreibzugriff auf ein bereits erstelltes
  Ziel.
- **Löschen**: Tags, Manifeste und Images lassen sich nur mit passender Token-Funktion und
  Image-/Repository-Berechtigung löschen.
- **Spiegel**: Upstream-Antworten werden gestreamt und mit Herkunftsmetadaten katalogisiert; gespiegelte Images erlauben
  keinen Push.

Image-Seiten zeigen öffentliche, übersetzte Sperrgründe. Zuständige Mitarbeiter können ein ganzes Image oder einen
unveränderlichen Manifest-Digest sperren. Digest-Sperren erfassen Tag-Aliase und referenzierte Multiarchitektur-Inhalte.
Schreibsperren verhindern Änderungen; Lesesperren erhalten Metadatenzugriff für Mitarbeiter und Mitwirkende,
verhindern aber Downloads und Mounts für alle. System- und geerbte Sperren bleiben bestehen, bis ihre Quelle
freigegeben wird. Eine Seitenaktualisierung nach einer Sperränderung wird verworfen, wenn Sie inzwischen weiter
navigiert sind.
