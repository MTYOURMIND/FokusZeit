# FokusZeit 1.2

Eine lokale Lern-App für Windows mit Timer, dauerhaftem Zeitstand und geschütztem Reset.

## Starten

1. Die ZIP-Datei vollständig entpacken.
2. `FokusZeit.exe` doppelt anklicken.
3. Optional ein Fach oder Lernziel eintragen, eine Dauer wählen und **Starten** drücken.

Für Windows 10/11 mit 64-Bit-Prozessor. Die App benötigt keine Installation von Python, Node.js oder Go und fordert keine Administratorrechte an. Für ihr Fenster verwendet sie einen bereits installierten Microsoft Edge, Chrome oder Brave mit einem eigenen App-Profil. Falls diese Browser nicht am üblichen Ort gefunden werden, öffnet sich die Oberfläche im Standardbrowser. Timer und Datenspeicherung laufen im lokalen Programm; für die Nutzung ist keine Internetverbindung und kein Konto nötig.

Du kannst eine Windows-Verknüpfung zur EXE auf dem Desktop erstellen. Die EXE darf verschoben oder später durch eine neue Version ersetzt werden: Deine Daten liegen getrennt davon im Windows-Benutzerordner.

## Update von Version 1.0 oder 1.1

Entpacke das neue Paket zunächst in einen neuen Ordner. Darin liegen die neue `FokusZeit.exe` und `FokusZeit_aktualisieren.exe` nebeneinander.

1. Die bisherige FokusZeit-App pausieren und schließen.
2. `FokusZeit_aktualisieren.exe` aus dem neuen Paket starten.
3. Im Dateidialog die **bisherige** `FokusZeit.exe` auswählen, zum Beispiel in deinem bisherigen Ordner auf dem Desktop.
4. Den angezeigten Zielpfad prüfen und das Update bestätigen.

Die Update-Hilfe prüft die neue Programmdatei, wartet gegebenenfalls auf das Ende der alten App und ersetzt die ausgewählte EXE. Sie legt vorher eine Rückfallkopie der alten Programmdatei an. Deine vorhandene Verknüpfung zeigt danach weiter auf denselben Dateinamen. Der Datenordner mit Timer, Aufgaben, Notizen und Verlauf wird dabei nicht verändert.

Version 1.0 kann nach dem Schließen des Fensters noch ungefähr 30 Sekunden im Hintergrund laufen. Die Update-Hilfe berücksichtigt diese Wartezeit. Seit Version 1.1 gibt es zusätzlich **Einstellungen → App beenden**, womit der Stand gespeichert und das Programm gezielt beendet wird.

Alternativ kannst du nach dem vollständigen Beenden der alten App deren EXE selbst durch die neue EXE ersetzen. Einen separaten „Deleter“ für den gesamten Ordner brauchst du nicht. Der Quellcode-Ordner wird zum Benutzen oder Aktualisieren nicht benötigt.

## Mini-Fenster und Anheften

Über **Mini-Fenster** oder **M** wird die aktuelle App zu einer kompakten Timeransicht. Zeit, Start/Pause, Phasenwechsel und geschützter Reset bleiben erreichbar. Es wird kein zweiter Timer gestartet. Das Umschalten pausiert oder verändert die Lernzeit nicht.

Auf Windows passt die App die Größe ihres eigenen Fensters an. Über **Immer im Vordergrund** kannst du es über normalen anderen Fenstern anheften. **Vergrößern**, **M** oder **Esc** bringt dich zurück zur normalen Ansicht, stellt die vorherige Fenstergröße wieder her und löst die Anheftung. Innerhalb der Miniansicht lässt sich das Anheften jederzeit ein- oder ausschalten. Windows-Systemdialoge und manche Vollbildanwendungen können weiterhin davor erscheinen.

Die Fenstersteuerung wird nur für das eigene, von FokusZeit geöffnete Edge-/Chrome-/Brave-App-Fenster aktiviert. In einem gewöhnlichen Browser oder auf einem anderen Betriebssystem funktioniert die kompakte Darstellung; die Fenstergröße wird dort manuell geändert und die native Anheftfunktion ist nicht verfügbar. Die Fensteransicht bleibt beim Neuladen desselben Fensters erhalten; ein vollständiger neuer App-Start beginnt in der Normalansicht.

## Millisekundenanzeige

Countdown, Stoppuhr und Pomodoro zeigen jetzt drei kleinere Nachkommastellen: **00:03,427** bedeutet 3 Sekunden und 427 Millisekunden. Die Anzeige ist in der normalen Ansicht, der Fokusansicht und im Mini-Fenster vorhanden. Ab einer Stunde lautet das Format beispielsweise **1:02:03,427**.

Die Ziffern werden während des Laufens passend zur Bildwiederholrate flüssig aktualisiert. Beim Pausieren zeigt die App den tatsächlich gespeicherten Millisekundenstand; nach Neuladen oder erneutem Öffnen steht derselbe Wert dort. Die Anzeige erhöht die Zahl der Schreibvorgänge auf dem Datenträger nicht. Das bestehende Speicherformat bleibt erhalten, sodass ältere Lernstände übernommen werden.

## Dein Zeitstand bleibt erhalten

- **Pausieren** speichert den genauen internen Millisekundenstand sofort. Die Anzeige zeigt diesen Stand mit drei Nachkommastellen, beispielsweise **00:03,427**. Nach der Speicherbestätigung bleibt dieser Stand auch nach einem normalen Neustart des PCs erhalten.
- **Fortsetzen** läuft genau von diesem Stand weiter.
- Das Schließen des Fensters pausiert den Timer ebenfalls. Wenn Windows das Fenster ohne Abschlussmeldung schließt, erkennt die App die getrennte Fensterverbindung und pausiert als Rückfallebene.
- Nach einem vollständigen App-Neustart ist ein zuvor laufender Timer immer pausiert. Die Zeit bei ausgeschaltetem PC wird nicht nachträglich als Lernzeit gezählt.
- Während des Laufens gibt es ungefähr jede Sekunde einen Speicherpunkt. Bei einem abrupten Stromausfall oder erzwungenen Prozessabbruch wird der letzte erfolgreich geschriebene Speicherpunkt wiederhergestellt. Seitdem vergangene, noch nicht gespeicherte Zeit kann fehlen; eine Garantie gegen Datenträgerdefekte kann keine App geben.
- Windows-Meldungen für Sperren, Energiesparen, Abmelden und Herunterfahren lösen zusätzlich eine Pause aus. Längere unerwartete Zeitlücken führen ebenfalls zu einer Pause.
- Die Anzeige **Gespeichert** bestätigt erfolgreiche Speicherung; ein Speicherfehler wird sichtbar gemeldet und der Timer pausiert.

### Zurücksetzen braucht zwei Bestätigungen

**Zurücksetzen → Weiter → Ja, Timer zurücksetzen.** Der erste Bestätigungsschritt pausiert den Timer, setzt ihn aber noch nicht zurück. **Abbrechen** lässt den Stand unverändert pausiert stehen. Auch **Einheit abschließen** benötigt zwei Bestätigungen, weil danach ein neuer Timer vorbereitet wird.

Reset und Abschluss entfernen keine bereits erfasste Lernzeit, Aufgaben, Notizen oder Verlaufsdaten. Der aktuelle Lernabschnitt bleibt im Verlauf. Modus, Thema und aktuelle Dauer können während einer begonnenen Einheit nicht durch einen einfachen Wechsel überschrieben werden.

## Die drei Modi

| Modus | Verhalten |
| --- | --- |
| Countdown | Wähle 25, 50 oder 90 Minuten oder eine eigene Dauer von 1 bis 1440 Minuten. Bei null bleibt die abgeschlossene Einheit stehen. |
| Stoppuhr | Zählt deine aktive Lernzeit hoch, bis du pausierst oder die Einheit bestätigt abschließt. |
| Pomodoro | Standard: 25 Minuten Lernen, 5 Minuten kurze Pause, nach 4 Lernphasen 15 Minuten lange Pause. Zeiten und Rundenzahl sind einstellbar. |

Pomodoro wechselt standardmäßig erst über **Zur Pause** beziehungsweise **Zur Fokusphase** in die nächste Phase. Diese neue Phase wartet auf **Starten**. Optional können Pausen und die nächste Lernphase in den Einstellungen automatisch starten. Das Fortschalten einer regulär abgeschlossenen Pomodoro-Phase ist Teil des Ablaufs; ein Reset der laufenden Einheit bleibt geschützt.

Geänderte Zeiten gelten für eine neue beziehungsweise folgende Phase. Eine schon laufende oder pausierte Phase behält ihre bisherige Dauer. Lernstatistiken zählen ausschließlich aktive Fokuszeit, nicht Pomodoro-Pausen oder angehaltene Zeit.

## Lernfunktionen

- **Lernplan:** Aufgaben hinzufügen, abhaken, filtern und mit Bestätigung löschen.
- **Notizen:** Ein freies Notizfeld mit automatischer Speicherung kurz nach dem Schreiben. Der Status am Feld zeigt an, ob die letzte Änderung gespeichert ist.
- **Tagesziel:** Einstellbares Lernziel in Minuten mit Fortschrittsanzeige.
- **Statistik:** Heute, letzte sieben Tage, gesamte erfasste Lernzeit und Sitzungsverlauf. In der Ansicht werden die neuesten 100 Einträge gezeigt; der CSV-Export enthält den vollständigen Verlauf.
- **Fach/Lernziel:** Vor einer neuen Einheit eintragen, zum Beispiel `MATH255` oder `ME343 – Wiederholung`.
- **Fokusansicht:** Blendet die Nebenbereiche aus und lässt den Timer im Vordergrund der Oberfläche stehen. Sie ist kein Windows-„Immer im Vordergrund“-Fenster.
- **Mini-Fenster:** Kompakter Timer mit optionalem Anheften über anderen Fenstern. Die separate Fokusansicht bleibt ebenfalls verfügbar.
- **Signalton:** Einstellbarer Ton zum Ende einer Phase, einschließlich Lautstärke und Testfunktion. Der Ton wird im App-Fenster erzeugt; ein geöffnetes Fenster und eine verfügbare Audioausgabe sind erforderlich.
- **Darstellung:** Hell, Dunkel oder wie das System.

### Tastatur

| Taste | Funktion |
| --- | --- |
| Leertaste | Start/Pause in der Timeransicht |
| F | Fokusansicht ein-/ausschalten |
| M | Mini-Fenster ein-/ausschalten |
| Esc | Mini-/Fokusansicht verlassen beziehungsweise einen offenen Dialog abbrechen |

Beim Schreiben in Eingabefeldern und in Bestätigungsdialogen werden die Timer-Kürzel nicht ausgelöst. Fokussierte Schaltflächen behalten die übliche Tastaturbedienung.

## Sicherung und PC-Wechsel

In **Einstellungen → Deine Daten → Sicherung herunterladen** erhältst du eine JSON-Datei mit Timer, Einstellungen, Aufgaben, Notizen und vollständigem Verlauf. Über **Sicherung wiederherstellen** kannst du sie wieder laden. Dafür sind zwei Bestätigungen erforderlich. Der wiederhergestellte Timer bleibt pausiert. Vor dem Ersetzen wird zusätzlich eine Kopie des bisherigen Standes gespeichert.

Für einen PC-Wechsel die JSON-Sicherung auf den neuen PC kopieren, die App dort öffnen und die Sicherung wiederherstellen. Ein CSV-Export dient zur Auswertung in Excel; er ist keine vollständige App-Sicherung.

### Speicherort

Drücke **Win + R**, gib `%APPDATA%\FokusZeit` ein und bestätige. Dort liegen:

- `state.json`: der aktuelle Stand mit Prüfsumme.
- `state.backup.json`: eine zusätzliche Kopie des zuletzt gesicherten Standes.
- `before-import-....json`: der vorherige Stand vor einer Wiederherstellung, falls durchgeführt.
- `browser-profile`: das separate Fensterprofil; darin liegen nicht die maßgeblichen Timerdaten.

Die App schreibt zunächst eine temporäre Datei, synchronisiert sie und ersetzt dann den bisherigen Stand. Ist die Hauptdatei nicht lesbar, wird die zusätzliche Sicherung geprüft. Sind beide Dateien beschädigt, überschreibt die App sie nicht mit einem leeren Stand. Ein neuer App-Start kann dann erst nach Wiederherstellung einer gültigen Speicherdatei erfolgen.

Zum Entfernen des Programms genügt es, die EXE zu löschen. Deine Lerndaten bleiben bestehen. Den genannten Datenordner nur selbst löschen, wenn du wirklich alle Daten entfernen möchtest; das ist kein normaler Timer-Reset.

## Prüfung und Grenzen

Die gemeinsame Timer- und Speicherlogik wurde mit automatisierten Tests geprüft, darunter Neustarts, abrupte Abbrüche, beschädigte Dateien, zweistufige Bestätigungen, Pomodoro, Tagesgrenzen und Timerpräzision. Zusätzlich wurde die echte Oberfläche mit der laufenden lokalen Anwendung im Chromium-Testbrowser geprüft. Der Windows-Build wurde als ausführbare x64-GUI-Datei mit Symbol und Versionsinformationen erstellt. Die native Fensteröffnung und Windows-Energieereignisse konnten in dieser Linux-Umgebung nicht auf einem echten Windows-PC ausgeführt werden.

Die Datei ist nicht digital signiert. Deshalb kann Windows sie als unbekannte Anwendung melden oder abhängig von den lokalen Richtlinien blockieren. Die App enthält keine Funktion zum Abschalten von Windows-Schutzfunktionen. Microsoft erläutert das Verhalten hier:
https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation

## Quellcode und erneuter Build

Der separate Quellcode-Download enthält die vollständige Anwendung, Tests, Windows-Ressourcen und `build_windows.ps1`. Für einen eigenen Build wird Go 1.24 oder neuer benötigt. Die PowerShell-Datei baut sowohl die App als auch den dazugehörigen Updater, der genau diese App-Datei anhand ihrer SHA-256-Prüfsumme erkennt. Zum Bauen nur der App kann auch dieser Befehl verwendet werden:

```powershell
go build -trimpath -buildvcs=false -ldflags "-s -w -H windowsgui" -o FokusZeit.exe .
```

Die Windows-Ressource für x64 ist bereits enthalten. Es werden keine zusätzlichen Go-Pakete heruntergeladen. Tests: `go test -count=1 .`. Der zusätzliche Browser-Integrationstest im Ordner `qa` benötigt Playwright und ein Chromium-Testprogramm.

Stand: 11. Dezember 2026.
