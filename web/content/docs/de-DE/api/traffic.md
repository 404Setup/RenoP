---
title: Verkehrspools und Rücksetzkarten
order: 20
category: API-Referenz
description: Downloadkontingente, IP-Risikokürzungen, Abzugsprotokolle und kontobezogene Rücksetzkarten
---

# Verkehrspools und Rücksetzkarten

Alle Endpunkte verwenden binäres protobuf aus `proto/api/v1/api.proto`; Anfragen und Antworten verwenden
`application/x-protobuf`. Rücksetzkarten und Abzugsprotokolle erfordern ein Browser-Sitzungscookie. Administratoren
erstellen Karten und prüfen Protokolle; Benutzer beanspruchen und verwenden Karten nur für das eigene Konto.

## Kontingente und IP-Informationen

Konfigurieren Sie endliche Kontingente für angemeldete und anonyme Zugriffe unter Einstellungen → Dienst und
Netzwerk → Datenverkehr. IP-Informationen unterstützen deaktivierten Betrieb, MMDB und Anbieter-API.
Gespeicherte API-Schlüssel sind nur schreibbar. Das Download-Inaktivitätszeitlimit ist in Sekunden konfigurierbar
und beträgt standardmäßig 30. Kapazitätsänderungen erhalten bereits verbrauchten Verkehr: Restkapazität ist
`max(0, new capacity - used capacity)`.

Die erweiterte Begrenzung ist optional und benötigt aktivierte IP-Informationen sowie endliche globale Kontingente.
Unbegrenzte Konten sind ausgenommen. Deaktivierte IP-Informationen oder zwei unbegrenzte globale Stufen deaktivieren
die erweiterte Begrenzung. Proxy- oder Missbrauchsmerkmale reduzieren einen anonymen IP-Pool standardmäßig dauerhaft
auf 20 %, auch nach späteren Zeitfenster-Rücksetzungen. Der anonyme Prozentsatz ist konfigurierbar.

Bei angemeldeten Konten bewirken sieben Tage Nutzung riskanter IPs einen Faktor von 60 %. Fortgesetzte riskante
Nutzung über 31 Tage ab der ersten Kürzung fügt einen Faktor von 50 % hinzu. Je 18 Tage mit unauffälligen IPs
entfernen eine aktive Kürzung. Rückkehr nach Inaktivität führt höchstens eine fällige Entfernung aus, nicht mehrere
angesammelte. Nach der letzten Entfernung folgt eine weitere Beobachtungsphase von 14 Tagen. Riskante Nutzung
während Erholung oder Beobachtung stellt entfernte Kürzungen wieder her und fügt einen Faktor von 30 % hinzu,
bis höchstens drei Kürzungen bestehen. Daher gilt `200 GB × 60% × 50% × 30% = 18 GB`.

Hosting-IPs teilen einen zusätzlichen Pool mit ihrem vom Anbieter angegebenen Netz, wenn dessen exaktes Präfix
unterstützt wird. IPv4-Multiplikatoren für /24, /23 und /16 betragen standardmäßig 120, 200 und 1200 und sind
konfigurierbar. IPv6-Multiplikatoren für /64, /56, /48 und /32 sind fest auf 2, 28, 48 und 300 gesetzt. Andere
Präfixe erzeugen keine gemeinsamen Pools. Kapazitätsmultiplikation sättigt an der Obergrenze statt überzulaufen.

## Abzugsprotokolle

Administratoren können Downloadabzüge mit einer Aufbewahrung von 14 Tagen auflisten. Datensätze enthalten
angemeldetes Konto, IP, Datei, Repository, Anfragepfad, abgezogene Bytes, aktive Downloadverbindungen und den
Fortsetzungsstatus. Erstattungen unterbrochener Downloads ändern denselben Datensatz. Seitennavigation liefert
einen undurchsichtigen `next_cursor`.

| Methode | Endpunkt                             | Zweck                                                 |
|:--------|:-------------------------------------|:------------------------------------------------------|
| GET     | `/api/traffic-quota`                 | Kontingent des aktuellen Kontos oder der anonymen IP  |
| GET     | `/api/traffic-quota/logs`            | Administrator-Abzugsprotokoll mit optionalem `cursor` |
| GET     | `/api/settings/ip-database`          | Administrator-Einstellungen für IP-Informationen      |
| PUT     | `/api/settings/ip-database`          | `IPDatabaseConfig` ändern                             |
| POST    | `/api/settings/ip-database/mmdb`     | MMDB als mehrteilige Formulardaten hochladen          |
| GET     | `/api/settings/domain/traffic_limit` | Administrator-Verkehrseinstellungen                   |
| PUT     | `/api/settings/domain/traffic_limit` | `TrafficLimitConfig` ändern                           |

## Rücksetzkarten

Administratoren erstellen einen CDKEY, liefern an ein Konto oder an alle berechtigten Konten. Eine CDKEY-Vorschau
erfordert Bestätigung vor der Beanspruchung und reserviert die Karte nicht. Bankkarten bleiben bis zur Verwendung
oder zum Ablauf im Konto. Sofort-Rücksetzkarten werden beim Empfang atomar aktiviert. Ablauf null bedeutet keine
Ablauffrist. Global unbegrenzter Verkehr verhindert Erstellung, Zustellung, Beanspruchung und Verwendung.
Unbegrenzte Benutzer können keine Karte erhalten. CDKEYs werden als Hashes gespeichert; gleichzeitige
Beanspruchungen können dieselbe Karte nicht zweimal ausgeben.

| Art                     | Wirkung                                                                                        |
|:------------------------|:-----------------------------------------------------------------------------------------------|
| `penalty`               | Eine bis drei aktive Kürzungen entfernen; vollständige Entfernung beendet auch die Beobachtung |
| `hourly`                | Stundenpool zurücksetzen                                                                       |
| `daily`                 | Stunden- und Tagespool zurücksetzen                                                            |
| `monthly`               | Stunden-, Tages- und Monatspool zurücksetzen                                                   |
| `complete`              | Alle Verkehrspools, Kürzungen und Beobachtung zurücksetzen                                     |
| `traffic_credit`        | Stapelbare Stunden-, Tages- und Monatsbytes hinzufügen                                         |
| `publication_reset`     | Veröffentlichungsauslastung des Kontos zurücksetzen, nicht die des Teams                       |
| `publication_credit`    | Stapelbare Datei-, Speicherbyte- und Veröffentlichungsanzahl-Guthaben hinzufügen               |
| `publication_unlimited` | Kontoveröffentlichungen unbegrenzt machen; nicht stapelbar                                     |
| `unlimited`             | Kontoverkehr unbegrenzt machen und sämtliche Kürzungen entfernen; nicht stapelbar              |

Zusatzvorteile verwenden `extra_validity_seconds`; null bedeutet dauerhaft. Ablauf reduziert Kapazität unter
Erhaltung des Verbrauchs. Veröffentlichungsvorteile gehören zur unveränderlichen Konto-ID und verändern niemals
separat gespeicherte Teamkontingente.

| Methode | Endpunkt                              | Zweck                                                                |
|:--------|:--------------------------------------|:---------------------------------------------------------------------|
| GET     | `/api/traffic-quota/cards`            | Verfügbare Bankkarten des aktuellen Kontos auflisten                 |
| POST    | `/api/traffic-quota/cards`            | Als Administrator `TrafficResetCardRequest` erstellen oder zustellen |
| POST    | `/api/traffic-quota/cards/claim`      | `TrafficResetCardClaim` vorschauen oder bestätigen                   |
| POST    | `/api/traffic-quota/cards/{card}/use` | Eine Bankkarte genau einmal verbrauchen                              |

Ungültige, abgelaufene, verbrauchte oder inkompatible Karten liefern `409` mit
`X-Renop-Error-Code: traffic_card_unavailable`. Erstellungs- und Beanspruchungsanfragen sind auf 4096 Byte begrenzt.
Fehlgeschlagene Vorgänge verbrauchen keine Karte und verändern Pools nicht teilweise.
