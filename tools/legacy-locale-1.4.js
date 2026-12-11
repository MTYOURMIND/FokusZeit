/* FokusZeit default language: English. Static text is kept in a reversible map. */
(() => {
  'use strict';
  const english = {
  "Fokuszeit – dein Lerntimer": "FokusZeit — Study Timer",
  "Fokuszeit – Timer öffnen": "FokusZeit — Open timer",
  "Hauptnavigation": "Main navigation",
  "Einstellungen öffnen": "Open settings",
  "Einstellungen schließen": "Close settings",
  "Einstellungen": "Settings",
  "Raum zum Lernen.": "Space to focus.",
  "Lernplan": "Tasks",
  "Statistik": "Statistics",
  "Verbinden …": "Connecting …",
  "Verbindung unterbrochen. Der angezeigte Stand bleibt stehen. Die App verbindet sich erneut.": "Connection lost. The display is paused while FokusZeit reconnects.",
  "DEIN NÄCHSTER GUTER SCHRITT": "ONE STEP AT A TIME",
  "Zeit für deinen Fokus.": "Time to focus.",
  "Mini-Fenster": "Mini window",
  "Mini-Fenster (M)": "Mini window (M)",
  "Fokusansicht": "Focus view",
  "Fokusansicht (F)": "Focus view (F)",
  "Fenster vergrößern und zur normalen Ansicht zurückkehren": "Expand to the normal window",
  "Vergrößern (M oder Esc)": "Expand (M or Esc)",
  "Vergrößern": "Expand",
  "Lerntimer": "Study timer",
  "Timer-Modus": "Timer mode",
  "Stoppuhr": "Stopwatch",
  "Fach oder Lernziel": "Subject or focus goal",
  "aktive Einheit": "active session",
  "DEIN COUNTDOWN": "YOUR COUNTDOWN",
  "Verbleibende Zeit": "Time remaining",
  "Pomodoro-Fortschritt": "Pomodoro progress",
  "Bereit, wenn du es bist.": "Ready when you are.",
  "Minuten": "Minutes",
  "Eigene Dauer in Minuten": "Custom duration in minutes",
  "Eigene Dauer übernehmen": "Apply custom duration",
  "25 Min. Fokus · 5 Min. Pause · 4 Runden": "25 min focus · 5 min break · 4 rounds",
  "Ohne Zeitlimit. Jeder konzentrierte Moment zählt.": "No time limit. Every focused moment counts.",
  "Timer-Fortschritt": "Timer progress",
  "Starten": "Start",
  "Pause beginnen": "Start break",
  "Timer mit zwei Bestätigungen zurücksetzen": "Reset timer with two confirmations",
  "Timer zurücksetzen": "Reset timer",
  "Zurücksetzen": "Reset",
  "Einheit abschließen": "Finish session",
  "Modus und Dauer bleiben für diese Einheit erhalten.": "Mode and duration stay fixed for this session.",
  "Fenster über anderen Fenstern halten": "Keep window on top",
  "Immer im Vordergrund": "Always on top",
  "Fokusansicht verlassen": "Exit focus view",
  "Heute": "Today",
  "Min. gelernt": "min studied",
  "Tagesziel": "Daily goal",
  "Dein Ziel: 120 Min.": "Your goal: 120 min",
  "Tagesziel in den Einstellungen ändern": "Change daily goal in settings",
  "Ändern": "Change",
  "Ein Anfang ist schon Fortschritt.": "Starting is progress.",
  "Als Nächstes": "Up next",
  "Aufgaben planen": "Plan tasks",
  "Dein Stand bleibt.": "Your progress is safe.",
  "Pause, Fenster schließen oder PC aus: Beim Öffnen geht es an deinem gespeicherten Stand weiter.": "Pause, close the window or shut down: your saved progress will be here when you return.",
  "Leertaste": "Spacebar",
  "Start / Pause": "Start / Pause",
  "EIN KLARER KOPF": "CLEAR YOUR MIND",
  "Dein Lernplan.": "Your tasks.",
  "Kleine Schritte, die etwas bewegen.": "Small steps add up.",
  "Aufgaben": "Tasks",
  "0 offen": "0 open",
  "Neue Lernaufgabe": "New study task",
  "Was möchtest du schaffen?": "What would you like to accomplish?",
  "Priorität": "Priority",
  "Normal": "Normal",
  "Hoch": "High",
  "Niedrig": "Low",
  "Notiz": "Note",
  "Details zur Aufgabe …": "Task details …",
  "Hinzufügen": "Add",
  "Aufgabe hinzufügen": "Add task",
  "Datum": "Date",
  "Alle Daten": "All dates",
  "Aufgaben filtern": "Filter tasks",
  "Alle": "All",
  "Offen": "Open",
  "Erledigt": "Completed",
  "Platz für deinen nächsten Schritt.": "Ready for your next step.",
  "Eine konkrete Aufgabe macht den Anfang leichter.": "A clear task makes it easier to begin.",
  "Gedanken & Notizen": "Thoughts & notes",
  "Automatisch gespeichert": "Autosaved",
  "Deine Notizen": "Your notes",
  "Formel merken, Frage festhalten, Gedanken parken …\n\nHier ist Platz dafür.": "Keep a formula, jot down a question, or capture an idea …\n\nThis space is yours.",
  "Notizen werden beim Schreiben gespeichert.": "Notes are saved as you type.",
  "DEIN FORTSCHRITT": "YOUR PROGRESS",
  "Zeit, die sich sammelt.": "Focus time that adds up.",
  "CSV exportieren": "Export CSV",
  "Die letzten 7 Tage": "Last 7 days",
  "Nur deine aktive Lernzeit. Pausen zählen nicht mit.": "Only active study time. Breaks are not counted.",
  "Letzte 7 Tage": "Last 7 days",
  "Insgesamt": "Total",
  "Lernzeit der letzten sieben Tage": "Study time over the last seven days",
  "Deine Einheiten": "Your sessions",
  "0 Einheiten": "0 sessions",
  "Fach / Lernziel": "Subject / Goal",
  "Lernzeit": "Study time",
  "Deine erste Einheit wartet.": "Your first session awaits.",
  "Abgeschlossene Einheiten erscheinen hier. Deine Lernminuten werden schon während des Timers gezählt.": "Completed sessions appear here. Your focus minutes are counted while the timer runs.",
  "Die letzten 100 Einheiten. Alle Einträge sind im CSV-Export enthalten.": "Last 100 sessions. The CSV export includes all entries.",
  "Lokal auf deinem PC": "Stored locally on your PC",
  "Ein Schritt nach dem anderen.": "One step at a time.",
  "DEIN RHYTHMUS": "YOUR RHYTHM",
  "Lernzeiten": "Study intervals",
  "Fokus": "Focus",
  "Kurze Pause": "Short break",
  "Lange Pause": "Long break",
  "Runden bis zur langen Pause": "Rounds until long break",
  "Runden": "Rounds",
  "Neue Zeiten gelten ab der nächsten passenden Einheit. Dein laufender Timer wird nicht zurückgesetzt.": "Changes take effect in your next session. Your current timer will not reset.",
  "Pausen automatisch starten": "Start breaks automatically",
  "Nach einer Pomodoro-Fokusphase": "After a Pomodoro focus session",
  "Nächste Fokusphase automatisch starten": "Start the next focus session automatically",
  "Nach einer Pomodoro-Pause": "After a Pomodoro break",
  "Ton & Darstellung": "Sound & appearance",
  "Signal am Ende einer Phase": "Play a sound at the end of a phase",
  "Ein kurzer, sanfter Glockenton": "A short, gentle chime",
  "Lautstärke": "Volume",
  "Ton testen": "Test sound",
  "Darstellung": "Appearance",
  "Hell": "Light",
  "Dunkel": "Dark",
  "Wie das System": "Match system",
  "Sprache / Language": "Language",
  "Die Planeransicht ist mehrsprachig. Die übrigen Timertexte werden schrittweise übersetzt.": "Choose your language. English is the default on new installations.",
  "Gerätekennung": "Device ID",
  "Diese zufällig erzeugte Kennung bleibt auf dieser Installation erhalten; keine Hardwaredaten werden ausgelesen.": "A random local ID for this installation. No hardware identifiers are collected.",
  "Windows-Autostart": "Windows startup",
  "Beim Windows-Anmelden automatisch öffnen": "Open when signing into Windows",
  "Dein Timer startet immer pausiert.": "Your timer always opens paused.",
  "Deine Daten": "Your data",
  "Timer, Aufgaben, Notizen und Verlauf bleiben auf deinem PC. Eine Sicherung enthält deinen vollständigen Stand.": "Your timer, tasks, notes and history stay on this PC. A backup includes your full progress.",
  "Sicherung herunterladen": "Export backup",
  "Sicherung wiederherstellen": "Restore backup",
  "Beim erneuten Öffnen ist der Timer immer pausiert. Zurücksetzen erfordert zwei Bestätigungen.": "Your timer opens paused. Reset always requires two confirmations.",
  "Beenden pausiert deinen Timer und speichert deinen Stand.": "Quitting pauses the timer and saves your progress.",
  "App beenden": "Quit app",
  "Abbrechen": "Cancel",
  "Speichern": "Save",
  "BESTÄTIGUNG 1 VON 2": "CONFIRMATION 1 OF 2",
  "Timer zurücksetzen?": "Reset timer?",
  "Dein aktueller Timerstand wird beendet. Deine bereits gelernte Zeit bleibt in der Statistik erhalten.": "Your current timer position will reset. Your study time remains in statistics.",
  "Weiter": "Continue",
  "App geschlossen.": "App closed.",
  "Dein Stand ist gespeichert.": "Your progress is saved.",
  "Du kannst dieses Fenster schließen.": "You can close this window.",
  "Gut gemacht.": "Well done.",
  "Deine Fokuszeit ist geschafft.": "Your focus session is complete.",
  "Hinweis schließen": "Dismiss notification",
  "Fokuszeit 1.3": "FokusZeit 1.4 · MTYOURMIND"
};
  const textEntries = [];
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  let node;
  while ((node = walker.nextNode())) {
    if (!node.nodeValue.trim()) continue;
    const base = node.nodeValue.trim();
    if (!(base in english)) continue;
    textEntries.push({node, base, before: node.nodeValue.match(/^\s*/)[0], after: node.nodeValue.match(/\s*$/)[0]});
  }
  const attrs = [];
  for (const element of document.querySelectorAll('[title], [aria-label], [placeholder]')) {
    for (const name of ['title', 'aria-label', 'placeholder']) {
      if (!element.hasAttribute(name)) continue;
      const base = element.getAttribute(name);
      if (base in english) attrs.push({element,name,base});
    }
  }
  function apply(lang) {
    const chosen = lang || 'en';
    for (const entry of textEntries) {
      if (!entry.node.isConnected) continue;
      const value = chosen === 'de' ? entry.base : english[entry.base];
      const next = entry.before + value + entry.after;
      if (entry.node.nodeValue !== next) entry.node.nodeValue = next;
    }
    for (const entry of attrs) {
      if (!entry.element.isConnected) continue;
      entry.element.setAttribute(entry.name, chosen === 'de' ? entry.base : english[entry.base]);
    }
    document.documentElement.lang = chosen;
  }
  window.FokusZeitStaticLocale = { apply, english };
  apply('en');
})();
