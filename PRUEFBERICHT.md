# FokusZeit 1.4.2 — Testbericht

Datum: 11.12.2026. Herausgeber: MTYOURMIND.

## Fehlerursache 1.4.1

Die Windows-App lieferte `/locale.js` mit HTTP 404. Dadurch brach die JavaScript-Initialisierung mit einem Fehler ab; die unübersetzte Startmeldung "Verbinden …" blieb stehen und die Pomodoro-Schaltfläche reagierte nicht. Der frühere Browser-Test hatte die App mit inlined JS getestet und diesen echten Auslieferungsfehler nicht gesehen.

## Behoben und geprüft

- `/locale.js`, `/app.js`, `/app.css` über echten Go-HTTP-Router: HTTP 200, korrekter MIME-Typ, kein Debug-/Dateileak.
- Countdown, Stoppuhr, Pomodoro: Wechsel in der echten Anwendung mit gespeichertem Backend-Zustand.
- Bei geschützter Einheit führt Moduswechsel zu zwei separaten Bestätigungen; keine Zeit geht beim Abbruch verloren; bestätigter Wechsel archiviert Lernzeit.
- Sprachen EN/TR/DE/FR/ES/IT: unmittelbare Änderung, Save, Cancel, vollständiges neues Laden mit echten gespeicherten Einstellungen.
- Aufgabe mit Deadline, Priorität und Notiz erstellen, bearbeiten, abschließen; Notizen speichern.
- Mini-Fenster, Reset mit Doppelbestätigung; Fortschritt und Gerät-ID über Prozessneustart erhalten.
- Echter 1.4.1-Prozess speicherte einen Zeitstand. Ein 1.4.2-Prozess übernahm Timerzeit (ms-genau), Sprache, Aufgaben, Notizen, History, Tageswerte und Geräte-ID unverändert.

Durchgeführt wurden `go test -count=1 ./...`, `go test -race ./...`, `go vet ./...`, `python qa/production_asset_ui_e2e.py`, `python qa/language_e2e.py` und `python qa/language_persistence.py --binary dist/fokuszeit-linux`.

**Grenzen:** Browser-Navigation auf 127.0.0.1 ist in diesem Testsystem gesperrt. Deshalb wurden die exakten HTTP-Ressourcen der laufenden Go-App in Chromium geladen und `fetch` testweise an das echte lokale Backend weitergeleitet. Die Windows-Installation, Verknüpfungen, SmartScreen und nativen Fenstermanipulationen wurden nur für Windows kompiliert, aber hier nicht auf einem echten Windows-Desktop ausgeführt. Das ist keine Garantie für Fehlerfreiheit.
