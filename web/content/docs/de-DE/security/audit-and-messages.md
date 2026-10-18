---
title: Auditprotokolle und Nachrichtencenter
order: 3
category: Sicherheit
description: Dauerhafte Aktionsnachweise, Ablaufbenachrichtigungen und Datenschutzgrenzen
---

# Auditprotokolle und Nachrichtencenter

Auditprotokolle und Benutzernachrichten erfüllen unterschiedliche Zwecke. Auditdatensätze zeigen, wer eine
sicherheitsrelevante Aktion ausgeführt hat. Nachrichten stellen dem betroffenen Benutzer ein übersetztes Ergebnis
oder einen Ablauf dar. Beide sind dauerhaft gespeicherte Datenbankdaten.

## Auditprotokolle

Auditvorgänge verwenden stabile Aktionskennungen aus einem zentralen Backendregister.
Die Frontend-Validierung verlangt für jede registrierte Aktion eine Übersetzung in jeder unterstützten Sprache.

### Erfasste Ereignisse

- Erfolgreiche und fehlgeschlagene Anmeldung, Passwortänderungen, Wiederherstellung und Änderung von Anmeldemethoden;
- Erstellung und Widerruf von API-Tokens sowie Widerruf von Sitzungen;
- Verwaltung von Benutzern, Rollen, Repositories, Speicher, Proxys und Updates;
- Verifizierung und Teamänderungen von Maven-Domänen sowie Teamlebenszyklen von npm-/Cargo-/Docker-Paketen;
- Uploads, Löschungen, GPG-Quarantäne und -Veröffentlichung sowie weitere Paketänderungen.

Einträge enthalten Betroffenen, gegebenenfalls ausführendes Konto, Authentifizierungsmethode, öffentliche Sitzungs-ID,
Client-IP, Zeit und eine begrenzte Detailzeichenfolge. Aufbewahrung und maximale Zeilenanzahl werden global
konfiguriert. Nur berechtigte Benutzer dürfen Protokolle ansehen oder leeren.

## Nachrichtencenter

Nachrichten unterstützen Seitennavigation, Ungelesen-Zähler, das Markieren einzelner oder aller Nachrichten als gelesen,
Löschen und ausstehende Aktionen von Arbeitsabläufen.

### Nachrichtenkategorien und Datenschutz

- **Ankündigungen**: Administratornachrichten an ausgewählte oder alle Konten.
- **Arbeitsabläufe**: Teameinladungen, GPG-Ergebnisse und andere Vorgänge, die eine Entscheidung verlangen.
- **Zusammenarbeit**: Änderungen der Paket- oder Domänenmitgliedschaft und neutrale Hinweise auf Entfernung.
- **Systemergebnisse**: Updateverfügbarkeit und dauerhafte Fehler; vorübergehender Download- oder Neustartfortschritt
  bleibt eine Kurzmeldung.

Eine Nachricht über Teamentfernung nennt Repository und Paket oder Maven-Domäne, lässt das ausführende Konto
aber bewusst weg. Update- und Ablaufnachrichten verwenden Deduplizierungsschlüssel, damit wiederholte Prüfungen
den Posteingang nicht überfüllen. Der Ungelesen-Zähler erscheint im Kontomenü und neben dem Navigationsavatar.
