---
title: Globale Teams
order: 12
category: API-Referenz
description: Unveränderliche gemeinsame Präfixe, T1–T4-Mitgliedschaft, Einladungen und Kontogrenzen
---

# Globale Teams

Globale Teams sind instanzweite Identitäten für Zusammenarbeit. Jedes Team besitzt ein unveränderliches Präfix,
auf das Paketengines verweisen können, ohne Mitglieder in paketbezogene Listen zu kopieren. Teamdatensätze und
Mitgliedschaften verwenden intern unveränderliche Konto-IDs; Antworten enthalten nur Benutzernamen.

## Rollen und Eigentum

Rollen bauen aufeinander auf. T1 gewährt Lesezugriff entsprechend der Paketsichtbarkeit. T2 veröffentlicht und
pflegt Versionen und darf ein neues npm-Paket oder Docker-Image für das Team beantragen. Ein T3- oder T4-Mitglied
muss diesen Antrag freigeben. T3 verwaltet T1-/T2-Mitglieder und darf Pakete direkt erstellen. T4 besitzt die
Teammetadaten und darf T3/T4 vergeben.

Mindestens ein T4-Eigentümer muss erhalten bleiben. T3 darf weder andere T3- oder T4-Mitglieder ändern noch diese
Rollen vergeben. Systemadministratoren können jedes Team ohne Beitritt verwalten; beim Hinzufügen von Mitgliedern
gelten trotzdem deren Kontomitgliedschaftsgrenzen. Das Hinzufügen des eigenen Administratorkontos erzeugt keine
überflüssige Nachricht.

## Bindungen von Paketen und Domains

GET /api/super-teams/eligible liefert standardmäßig Teams, in denen der Aufrufer mindestens T3 besitzt;
`minimum_role` kann T1–T4 anfordern. Die npm- und Docker-Erstellungsdialoge fragen T2 ab, damit berechtigte Mitglieder
eine Freigabeaufgabe einreichen können. Docker-Image-Namen mit Schrägstrich müssen das Team des ersten Pfadteils
wählen. npm-Pakete mit Namensbereich müssen das Team ihres Bereichs ohne `@` wählen. Docker-Images ohne Präfix
und npm-Pakete ohne Namensbereich dürfen persönlich verwaltet bleiben.

Ein T2-Erstellungsantrag reserviert den Paketnamen nicht. Seine T3-/T4-Teamfreigabe ist die erste Prüfungsstufe.
Prüft das Repository ebenfalls neue Pakete, geht dieselbe Aufgabe danach an dessen Moderatoren. Bis zur endgültigen
Freigabe bleibt der Name verfügbar. So kann keine der beiden Berechtigungsgrenzen die andere umgehen.

Dieselbe Bindung gibt es für Cargo-Crates, Maven-Artefakte und Maven-Veröffentlichungsdomains. Wirksamer Zugriff
entspricht dem höheren Wert aus ausdrücklicher Paketberechtigung und abgebildeter Teamrolle. Teammitglieder werden
niemals in Paketmitgliedschaftstabellen kopiert. Ein gebundenes Team darf erst gelöscht werden, wenn alle Projekte
und Veröffentlichungsdomains übertragen oder entfernt sind. Ein L4-Eigentümer beantragt die Übertragung unter
`/account/tickets`; ein T3-/T4-Teamverwalter oder Systemadministrator entscheidet genau einmal.

## Grenzen

Globale Standardwerte stehen in `super_teams.create_limit` und `super_teams.join_limit`. Standardmäßig sind fünf
erstellte Teams und zwanzig Mitgliedschaften erlaubt. Eigene Teams zählen für beide Werte.

Das angemeldete Konto liest wirksame Grenzen und Verbrauch über GET /api/super-teams/limits. Administratoren lesen
oder ändern ein Konto über GET /api/super-teams/users/{username}/limits und PUT
/api/super-teams/users/{username}/limits. `-1` übernimmt den globalen Wert; null verhindert die jeweilige Aktion.
Globale Standardwerte verwalten Administratoren über GET /api/settings/super-teams und PUT
/api/settings/super-teams.

## Teamlebenszyklus

GET /api/super-teams liefert eine begrenzte, nach Präfix sortierte Seite. Normale Konten sehen nur eigene
Mitgliedschaften, Systemadministratoren alle Teams. POST /api/super-teams reserviert das Präfix und erstellt den
Aufrufer als T4. Das Präfix erlaubt 2–64 Kleinbuchstaben, Ziffern, Bindestriche oder Unterstriche, muss mit Buchstabe
oder Ziffer beginnen und enden und ist unveränderlich.

GET /api/super-teams/{prefix} liefert Metadaten und Mitglieder ausschließlich mit Benutzernamen. PUT
/api/super-teams/{prefix} ändert Anzeigename und Beschreibung. DELETE /api/super-teams/{prefix} löscht das Team und
bricht offene Einladungen atomar ab.

## Mitgliedschaftsablauf

POST /api/super-teams/{prefix}/members akzeptiert ein bis zwanzig Benutzernamen und eine Rolle T1–T4. Normale
Teamverwalter erstellen einmalige, sieben Tage gültige Einladungen in der Nachrichtenzentrale. Systemadministratoren
fügen gültige Konten sofort hinzu.

PUT /api/super-teams/{prefix}/members/{username} ändert eine Rolle. DELETE
/api/super-teams/{prefix}/members/{username} entfernt ein Mitglied oder lässt den Aufrufer austreten. POST
/api/super-teams/invitations/{id}/{decision} akzeptiert `accept` oder `reject`. Gleichzeitige oder wiederholte
Antworten können dieselbe Einladung nicht zweimal anwenden.

## API-Token-Grenzen

Globale Teamrouten erfordern `team:manage`; exakte Zielbeschränkungen lauten `global/{prefix}`. Das Lesen von
Kontogrenzen verwendet `account:read`, Kontoabweichungen `admin:users` und globale Einstellungen `admin:settings`.
Ein beschränktes Token kann weder alle Teams auflisten noch ein Präfix außerhalb seines exakten Ziels erstellen.

Verwaltungsfehler liefern einen stabilen `X-Renop-Error-Code` und einen begrenzten allgemeinen Antwortkörper.
Clients sollten HTTP-Status und registrierten Code auswerten statt Antworttext anzuzeigen.

## Ressourcensperren

Systemadministratoren und globale Moderatoren (`canmoderate:*`) dürfen ein Team mit dem Cookie einer aktiven
Browsersitzung sperren. Repository-Moderation allein erlaubt keine Änderungen an globalen Teams. API-Tokens können
Sperren nicht verwalten.

- `PUT /api/super-teams/{prefix}/locks`
- `DELETE /api/super-teams/{prefix}/locks`

```json
{"mode":"read","reason":"abuse"}
```

Beide Modi verhindern Änderungen an Teammetadaten, Mitgliedschaften, angenommenen Einladungen,
Kontingentabweichungen, Eigentumsübertragungen sowie Erstellung oder Änderung gebundener Ressourcen. `write`
erhält Downloads. `read` verbirgt das Team vor Nichtmitgliedern und beschränkt Paketmetadaten auf berechtigtes
Personal und vorhandene Eigentümer oder Mitwirkende einschließlich T1. Dateiinhalte sind für alle unzugänglich.
Mitgliedslisten und Rollen bleiben erhalten. Eine Sperre des Teams einer Maven-Domain gilt auch für deren nicht
katalogisierte Pfade; unabhängig verifizierte Unterdomains behalten ihre eigene Zuständigkeit.

Teamlisten und Details enthalten öffentliche `locks`. Details enthalten `moderator` für die aktuelle Anfrage,
ohne Teamverwaltungsrechte zu vergeben. Konto- und öffentliche Seiten zeigen lokalisierte Gründe und
Personalbedienelemente. DELETE akzeptiert `{}` und entfernt nur die manuelle Sperre; Systemsperren bleiben
unabhängig. Gesperrte Änderungen liefern `423` mit `X-Renop-Error-Code: resource_locked`, verborgene Ressourcen `404`.
Entsperren stellt die erhaltenen Rechte wieder her, sofern keine weiteren wirksamen Sperren bestehen.
