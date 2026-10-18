---
title: E-Mail-Gestaltung
order: 8
category: Konfiguration
description: Vorlagenstile, Browservorschau und das gemeinsame Erscheinungsbild von RenoP
---

# E-Mail-Gestaltung

E-Mail-Vorlagen verwenden die blauen Aktionsschaltflächen, abgerundeten Karten, neutralen Hintergründe und
Systemschriftarten von RenoP. Der Sitename steht oberhalb der Nachricht, Bestätigungscodes erscheinen in einem
eigenen Bereich, und Zusatzinformationen sind vom Haupttext getrennt. Klartextalternativen enthalten dieselbe
Nachricht und Aktions-URL.

## Vorlage wählen

Setzen Sie `mail.template_style` oder wählen Sie den Vorlagenstil auf der E-Mail-Einstellungsseite:

```yaml
mail:
  template_style: card
```

- `card`: Die Standardkarte mit großzügigen Abständen.
- `compact`: Kleinere Innenabstände und Überschriften.
- `notice`: Die Standardkarte mit bernsteinfarbenem oberen Rand.

Alle Vorlagen behalten dieselben Szenenkennungen und die Sprachauswahl des Kontos. Externe Bilder, Schriftarten,
Skripte oder Stylesheets sind nicht erforderlich. Inline-Farben bestimmen die Grundgestaltung; Regeln für responsive
Darstellung und Dunkelmodus greifen, sofern der E-Mail-Client sie unterstützt. Benutzertexte bleiben maskiert,
und Aktions-URLs müssen zur konfigurierten Instanz gehören.

## Vorschau und Versand

Administratoren können in den E-Mail-Einstellungen eine Szene ansehen, ohne eine Nachricht zu versenden.
GET /api/settings/mail/templates/:scene?style=card liefert Betreff, HTML und Klartext.
Die Vorschau richtet sich nach `Accept-Language` der Anfrage. Zugestellte Kontobenachrichtigungen verwenden
die gespeicherte Sprache des Empfängers mit Englisch als Rückfalloption. Vorschauen enthalten Beispielwerte
und keine gespeicherten Zugangsdaten.

Vorlagenänderungen gelten, wenn eine neue Nachricht in die Versandwarteschlange aufgenommen wird.
Bereits eingereihte Nachrichten behalten den mit dem Auftrag gespeicherten gerenderten Inhalt.
Versandlimits, Guthabenreservierungen, Statusprüfungen und das Verbot, eine unterbrochene Übermittlung zu wiederholen,
bleiben unverändert. Anbieter- und Warteschlangeneinstellungen stehen unter [E-Mail-Versand](mail.md).
