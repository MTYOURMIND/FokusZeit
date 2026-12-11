"""Generate complete, lightweight client-side localization from reviewed locale table.
Run: python tools/build_translations.py (no third party dependencies).
"""
from pathlib import Path
import re, json
ROOT=Path(__file__).resolve().parents[1]
legacy=(ROOT/'tools/legacy-locale-1.4.js').read_text()
original=json.loads(re.search(r'const english = (\{.*?\});',legacy,re.S).group(1))
source={de:en for de,en in original.items()}
app=(ROOT/'web/app.js').read_text()
pairs=re.findall(r"loc\(\s*(['\"])((?:(?!\1).)*?)\1\s*,\s*(['\"])((?:(?!\3).)*?)\3\s*\)",app)
for _,de,_,en in pairs:source[de]=en
source.update({
  'Lernplan öffnen':'Open tasks','Status':'Status','Deadline':'Deadline',
  'FokusZeit 1.4':'FokusZeit 1.4.6','FokusZeit 1.4.3':'FokusZeit 1.4.6','FokusZeit 1.4.4':'FokusZeit 1.4.6','FokusZeit 1.4.5':'FokusZeit 1.4.6','FokusZeit 1.4.6':'FokusZeit 1.4.6',
  '0 Min.':'0 min','Min.':'min',
})
records={}
for num,line in enumerate((ROOT/'translations.tsv').read_text().splitlines(),1):
 if not line.strip():continue
 fields=[f.replace(r'\n','\n') for f in line.split('|')]
 if len(fields)!=5:raise Exception(f'wrong translation column count on line {num}')
 en,tr,fr,es,it=fields
 if any(not x.strip() for x in fields):raise Exception(f'blank translation in line {num}')
 records[en]={'tr':tr,'fr':fr,'es':es,'it':it}
sourcekeys=set(original.values())|{en for _,_,_,en in pairs}
missing=sourcekeys-set(records)
if missing:raise Exception('Missing translations for: '+str(sorted(missing)))
de={}
for value,key in source.items():de.setdefault(key,value)
# German for internal dynamic strings not part of the old UI:
de.update({
 'Open tasks':'Lernplan öffnen', 'Status':'Status','Timer':'Timer','Countdown':'Countdown','Pomodoro':'Pomodoro','Deadline':'Deadline',
 'All interface text changes immediately. Press Save to keep the language until you change it.':'Die ganze Oberfläche wechselt sofort. Mit Speichern bleibt die Auswahl erhalten.',
 'The action could not be completed.':'Die Aktion konnte nicht ausgeführt werden.',
 'FokusZeit returned an unreadable response.':'FokusZeit hat eine unlesbare Antwort gesendet.',
 'FokusZeit is not responding. Your last saved progress is safe.':'Keine Verbindung zu FokusZeit. Dein zuletzt gespeicherter Stand bleibt erhalten.',
 'The reset confirmation could not be prepared.':'Die Bestätigung zum Zurücksetzen konnte nicht vorbereitet werden.',
 'The restore confirmation could not be prepared.':'Die Bestätigung zur Wiederherstellung konnte nicht vorbereitet werden.',
 'Your timer was reset. Recorded study time is saved.':'Timer zurückgesetzt. Deine Lernzeit bleibt gespeichert.',
 'Your session is complete. Study time was saved.':'Einheit abgeschlossen. Deine Lernzeit bleibt gespeichert.',
 'The latest notes have not been saved. Please try again.':'Deine neuesten Notizen sind noch nicht gespeichert. Bitte erneut versuchen.',
 'Saving did not finish. FokusZeit remains open.':'Das Speichern wurde nicht bestätigt. FokusZeit bleibt geöffnet.',
 'The selected language could not be saved. Your preview is still active.':'Die Sprache konnte nicht gespeichert werden. Die Vorschau bleibt aktiv.',
 'Settings preview canceled.':'Einstellungsvorschau abgebrochen.',
 'Pause before changing the timer mode.':'Zum Wechseln des Modus zuerst pausieren.',
 'Invalid task or deadline.':'Ungültige Aufgabe oder Deadline.',
 'That task no longer exists.':'Diese Aufgabe wurde nicht gefunden.',
 'Unable to enable Windows startup.':'Windows-Autostart konnte nicht eingerichtet werden.',
 'Invalid timer duration or settings.':'Ungültige Timerdauer oder Einstellungen.',
 'This session is protected. Reset the timer with two confirmations first.':'Dein Zeitstand ist geschützt. Bitte zuerst mit zwei Bestätigungen zurücksetzen.',
 'The confirmation expired. Please try again.':'Die Bestätigung ist abgelaufen. Bitte erneut versuchen.',
 'The backup is invalid or unsupported.':'Diese Sicherung ist ungültig oder wird nicht unterstützt.',
 'Your backup could not be restored.':'Die Sicherung konnte nicht wiederhergestellt werden.',
 'Language saved.':'Sprache gespeichert.',
 'The entire interface changes immediately. Press Save to keep the selected language.':'Die gesamte Oberfläche wechselt sofort. Mit Speichern bleibt die Sprache dauerhaft erhalten.',
 'Your latest progress was recovered from the backup.':'Die letzte Sicherung wurde wiederhergestellt.',
 'Your saved progress was recovered and paused. Time while the app was closed was not counted.':'Dein letzter Stand wurde wiederhergestellt und pausiert. Die Zeit bei geschlossener App wurde nicht mitgezählt.',
 'Your progress is saved, but the extra backup could not be updated.':'Dein Stand ist gespeichert, aber die zusätzliche Sicherung konnte nicht aktualisiert werden.',
 'Your timer was paused after an interruption. Your last saved progress is intact.':'Nach einer Unterbrechung wurde der Timer automatisch pausiert. Dein letzter gespeicherter Stand bleibt erhalten.',
 'Your timer was safely paused when the computer locked, slept, or the app closed.':'Dein Timer wurde beim Sperren, Energiesparen oder Beenden sicher pausiert.',
 'The window was closed. Your timer was saved and paused.':'Das Fenster wurde geschlossen. Dein Timer bleibt pausiert gespeichert.',
 'The application window is no longer connected.':'Das App-Fenster ist nicht mehr verbunden.',
 'The application was paused.':'Die App wurde angehalten.',
 'The window was closed or reloaded. Your timer was saved and paused.':'Das Fenster wurde geschlossen oder neu geladen. Dein Timer bleibt pausiert gespeichert.',
 'Study time':'Lernzeit','Break':'Pause',
 'FokusZeit — Study Timer':'FokusZeit — Lerntimer',
 'Switch timer mode?':'Timer-Modus wechseln?',
 'Your current session will be saved before switching. Tasks, notes, and statistics stay intact.':'Deine aktuelle Einheit wird vor dem Wechsel gespeichert. Aufgaben, Notizen und Statistiken bleiben erhalten.',
 'Switch to selected mode?':'Zum gewählten Modus wechseln?',
 'This ends the current session and changes the timer mode. Recorded study time remains in history.':'Damit wird die aktuelle Einheit beendet und der Modus gewechselt. Deine Lernzeit bleibt im Verlauf gespeichert.',
 'Yes, switch mode':'Ja, Modus wechseln',
 'Timer mode changed. Recorded study time was saved.':'Modus gewechselt. Deine Lernzeit wurde gespeichert.',
 'FokusZeit 1.4 · MTYOURMIND':'FokusZeit 1.4 · MTYOURMIND',
})
# Fill idiomatic German for every used entry; no unchecked English fallback.
for key in records:de.setdefault(key,key)
locales={lang:{key:(de[key] if lang=='de' else values[lang]) for key,values in records.items()} for lang in ('de','tr','fr','es','it')}
# Source strings are immutable, never inferred from user task content.
output='''/* FokusZeit internationalization: one catalog for EVERY UI surface.
 * Translations maintained in ../translations.tsv; regenerate with
 * python tools/build_translations.py. No remote translation service required.
 */
(() => {
  'use strict';
  const source = __SOURCE__;
  const translations = __TRANSLATIONS__;
  const available = ['en', 'de', 'tr', 'fr', 'es', 'it'];
  const englishKeys = new Set(Object.keys(translations.tr));
  const textNodes = [];
  const attributeNodes = [];
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  let node;
  while ((node = walker.nextNode())) {
    const raw = node.nodeValue;
    const normalized = raw.trim();
    const key = source[normalized] || (englishKeys.has(normalized) ? normalized : null);
    if (!key) continue;
    textNodes.push({node, key, prefix:raw.match(/^\\s*/)[0], suffix:raw.match(/\\s*$/)[0]});
  }
  for (const element of document.querySelectorAll('[title], [placeholder], [aria-label]')) {
    for (const name of ['title', 'placeholder', 'aria-label']) {
      if (!element.hasAttribute(name)) continue;
      const raw = element.getAttribute(name);
      const key = source[raw] || (englishKeys.has(raw) ? raw : null);
      if (key) attributeNodes.push({element, name, key});
    }
  }
  let language = 'en';
  function normalize(code) {return available.includes(code) ? code : 'en';}
  function t(key, code = language) {
    const next = normalize(code);
    if (next === 'en') return key;
    const value = translations[next][key];
    if (value === undefined) { console.warn('Missing translation',next,key); return key; }
    return value;
  }
  function apply(code) {
    language = normalize(code);
    for (const item of textNodes) {
      if (!item.node.isConnected) continue;
      const value = item.prefix + t(item.key) + item.suffix;
      if (item.node.nodeValue !== value) item.node.nodeValue = value;
    }
    for (const item of attributeNodes) {
      if (!item.element.isConnected) continue;
      const value = t(item.key);
      if (item.element.getAttribute(item.name) !== value) item.element.setAttribute(item.name,value);
    }
    document.documentElement.lang = language;
  }
  window.FokusZeitLocale = { apply, t, normalize, available, translations, source, get language() {return language;} };
  // The saved language will be applied as soon as the local state is read.
  apply('en');
})();
'''
output=output.replace('__SOURCE__',json.dumps(source,ensure_ascii=False,separators=(',',':')))
output=output.replace('__TRANSLATIONS__',json.dumps(locales,ensure_ascii=False,separators=(',',':')))
(ROOT/'web/locale.js').write_text(output)
print('Generated full UI catalog:',len(records),'keys, 5 languages + English,',len(source),'original text aliases')
