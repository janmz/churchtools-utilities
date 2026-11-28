# Sicherheitsrichtlinie

Sicherheitsprobleme bitte vertraulich an den Maintainer melden, keine
öffentlichen Issues mit Angriffsdetails.

Sicherheitsrelevantes Verhalten der Bibliothek (Änderungen brauchen Prüfung):

- `ctapi` sendet Zugangsdaten nur an die konfigurierte Instanz und eine
  ausdrücklich eingetragene Zentralinstanz (`main_url`), lehnt Weiterleitungen
  auf andere Hosts sowie OAuth-Weiterleitungen auf fremde Hosts oder ohne https
  ab, begrenzt Antwortgrößen und entfernt Steuerzeichen aus Servertexten.
- `ctconfig` verschlüsselt Zugangsdaten maschinengebunden (sconfig), schreibt
  Konfigurationsdateien atomar und nur für den eigenen Benutzer lesbar; nur
  https-URLs (http nur für localhost).
- `csvutil` schützt exportierte Zellen vor Formel-Injection.
- `ts/` maskiert alle Texte mit `escapeHtml`, bevor sie in HTML eingesetzt werden.
