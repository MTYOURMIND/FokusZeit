from pathlib import Path
p=Path(__file__).resolve().parents[1]/'web/app.js'
s=p.read_text()
def replace(a,b,count=-1):
 global s
 n=s.count(a)
 if n==0:raise ValueError('Could not find '+repr(a[:150]))
 if count!=-1 and n!=count:raise ValueError(f'Expected {count} for '+repr(a[:150])+f' got {n}')
 s=s.replace(a,b)
replace("const modeNames = { countdown: 'Countdown', stopwatch: 'Stopwatch', pomodoro: 'Pomodoro' };\n  const loc = (de, en) => state?.settings?.language === 'de' ? de : en;\n  const appLocale = () => state?.settings?.language || 'en';",
"const modeNames = { countdown: 'Countdown', stopwatch: 'Stopwatch', pomodoro: 'Pomodoro' };\n  const t = key => window.FokusZeitLocale.t(key, appLocale());\n  const loc = (_german, english) => t(english);\n  const appLocale = () => previewLanguage || state?.settings?.language || 'en';")
replace('let state = null;', 'let state = null;\n  // Only a successful Save persists this transient, immediately visible preview.\n  let previewLanguage = null;')
# Extra fallback server messages never display raw German/English in a foreign locale.
locerror='''  function localizedServerError(raw) {
    if (!raw) return t('The action could not be completed.');
    const message = String(raw);
    const exact = {
      'Ungültige Deadline.': 'Invalid task or deadline.',
      'Ungültige Aufgabendaten.': 'Invalid task or deadline.',
      'Ungültige Priorität.': 'Invalid task or deadline.',
      'Die Aufgabenliste ist voll.': 'Invalid task or deadline.',
      'Die Notiz ist zu groß.': 'Invalid task or deadline.',
      'Notiz zu lang.': 'Invalid task or deadline.',
      'Eine Aufgabe braucht 1 bis 300 Zeichen.': 'Invalid task or deadline.',
      'Diese Aufgabe wurde nicht gefunden.': 'That task no longer exists.',
      'Dein Zeitstand ist geschützt. Bitte zuerst den Timer mit zwei Bestätigungen zurücksetzen.': 'This session is protected. Reset the timer with two confirmations first.',
      'Die Dauer lässt sich nach einem bestätigten Reset ändern.': 'This session is protected. Reset the timer with two confirmations first.',
      'Dein Thema bleibt dieser Einheit zugeordnet. Du kannst es nach einem bestätigten Reset ändern.': 'This session is protected. Reset the timer with two confirmations first.',
      'Diese Einheit ist abgeschlossen. Starte die nächste Phase oder setze den Timer bestätigt zurück.': 'This session is protected. Reset the timer with two confirmations first.',
      'Die zweite Bestätigung fehlt oder ist abgelaufen. Bitte den Vorgang erneut öffnen.': 'The confirmation expired. Please try again.',
      'Die zweite Bestätigung fehlt oder ist abgelaufen.': 'The confirmation expired. Please try again.',
      'Bitte eine Timerdauer von 1 bis 1440 Minuten wählen.': 'Invalid timer duration or settings.',
      'Bitte ein Thema mit 1 bis 80 Zeichen eintragen.': 'Invalid timer duration or settings.',
      'Bitte ein gültiges Tagesziel und eine Lautstärke von 0 bis 100 wählen.': 'Invalid timer duration or settings.',
      'Ungültige Sprache.': 'Invalid timer duration or settings.',
      'Ungültiger Modus.': 'Invalid timer duration or settings.',
      'Die Sicherung fehlt.': 'The backup is invalid or unsupported.',
      'Diese Sicherung hat eine nicht unterstützte Version.': 'The backup is invalid or unsupported.',
    };
    if (exact[message]) return t(exact[message]);
    if (message.startsWith('Autostart konnte nicht eingerichtet werden:')) return t('Unable to enable Windows startup.');
    if (message.startsWith('Die Sicherung vor dem Import konnte nicht angelegt werden:')) return t('Your backup could not be restored.');
    if (message.startsWith('Deine gespeicherten Daten konnten nicht sicher gelesen werden.')) return t('The backup is invalid or unsupported.');
    // Do not show untranslated backend diagnostics to the user. They remain
    // available in the developer console when investigation is necessary.
    console.warn('FokusZeit backend detail:', message);
    return t('The action could not be completed.');
  }

'''
replace('  function updateConnection() {',locerror+'  function updateConnection() {')
replace('${saveError}`','${localizedServerError(saveError)}`')
replace("throw new Error('Die App hat keine lesbare Antwort gesendet.');", "throw new Error(t('FokusZeit returned an unreadable response.'));")
replace("throw new Error(result.error || result.message || result.saveError || 'Die Aktion konnte nicht ausgeführt werden.');", "throw new Error(localizedServerError(result.error || result.message || result.saveError));")
replace("throw new Error('Keine Verbindung zur App. Dein letzter gespeicherter Stand bleibt erhalten.');", "throw new Error(t('FokusZeit is not responding. Your last saved progress is safe.'));")
replace("    applyTheme(state.settings.theme);\n    render();", "    applyTheme(state.settings.theme);\n    render();")
replace("    updateConnection();\n    renderClock();\n    renderTasks();", "    if (window.FokusZeitLocale.language !== appLocale()) window.FokusZeitLocale.apply(appLocale());\n    updateConnection();\n    renderClock();\n    renderTasks();")
replace("    text(timerMilliseconds, `${appLocale() === 'de' ? ',' : '.'}${milliseconds}`);", "    text(timerMilliseconds, `${appLocale() === 'en' ? '.' : ','}${milliseconds}`);")
replace("    const signature = `${taskFilter}:${planDate}:${state.settings.language}:${JSON.stringify(tasks)}:${new Date().getHours()}:${localDay()}`;", "    const signature = `${taskFilter}:${planDate}:${appLocale()}:${JSON.stringify(tasks)}:${new Date().getHours()}:${localDay()}`;")
replace("    window.FokusZeitStaticLocale?.apply(appLocale());\n    document.documentElement.lang=appLocale();", "    // Every static and dynamic UI surface shares the same active language.")
replace("    const signature = JSON.stringify(days.map(day => [localDay(day.date), Math.floor(day.value / 60000)]));", "    const signature = `${appLocale()}:${JSON.stringify(days.map(day => [localDay(day.date), Math.floor(day.value / 60000)]))}`;")
replace("    const historySignature = JSON.stringify(state.history);", "    const historySignature = `${appLocale()}:${JSON.stringify(state.history)}`;")
replace("mode.textContent = modeNames[entry.mode] || entry.mode;", "mode.textContent = t(modeNames[entry.mode] || entry.mode);")
replace("      if (notesDirty) throw new Error('Deine neuesten Notizen sind noch nicht gespeichert. Bitte versuche es nach dem Speichern erneut.');", "      if (notesDirty) throw new Error(t('The latest notes have not been saved. Please try again.'));")
replace("      if (result.ok !== true || result.saved !== true || result.saveError) throw new Error(result.error || result.saveError || 'Der gespeicherte Abschluss wurde nicht bestätigt. Die App bleibt geöffnet.');", "      if (result.ok !== true || result.saved !== true || result.saveError) throw new Error(t('Saving did not finish. FokusZeit remains open.'));")
# Replace saved locale restoration in settings dialog; dynamic views are updated once per choice.
replace("  function openSettings() {\n    if (!state) return;", "  function openSettings() {\n    if (!state) return;\n    previewLanguage = window.FokusZeitLocale.normalize(state.settings.language);")
replace('    settingsDialog.showModal();\n  }', '''    settingsDialog.showModal();
  }

  function applyLanguagePreview(language) {
    previewLanguage = window.FokusZeitLocale.normalize(language);
    window.FokusZeitLocale.apply(previewLanguage);
    lastTasksSignature = '';
    lastHistorySignature = '';
    if (state) {
      render();
      text($('#notes-status'), notesDirty ? t('Saving …') : t('Autosaved'));
    }
  }

  function restoreSavedLanguage() {
    if (previewLanguage === null) return;
    previewLanguage = null;
    window.FokusZeitLocale.apply(appLocale());
    lastTasksSignature = '';
    lastHistorySignature = '';
    if (state && !isLeaving) {
      render();
      text($('#notes-status'), notesDirty ? t('Saving …') : t('Autosaved'));
    }
  }''')
replace("    const current = `${timer.subject} · ${timeText(currentElapsed())} ${timer.phase === 'focus' ? 'gelernt' : 'Pause'}`;", "    const current = `${timer.subject} · ${timeText(currentElapsed())} ${t(timer.phase === 'focus' ? 'Study time' : 'Break')}`;")
replace("if (!response.resetChallenge) throw new Error('Die Bestätigung konnte nicht vorbereitet werden.');", "if (!response.resetChallenge) throw new Error(t('The reset confirmation could not be prepared.'));")
replace("current: `${state.timer.subject} · ${timeText(state.timer.elapsedMs)} ${state.timer.phase === 'focus' ? 'gelernt' : 'Pause'}`", "current: `${state.timer.subject} · ${timeText(state.timer.elapsedMs)} ${t(state.timer.phase === 'focus' ? 'Study time' : 'Break')}`")
replace("showToast(finishing ? 'Einheit abgeschlossen. Deine Lernzeit bleibt gespeichert.' : 'Timer zurückgesetzt. Deine Lernzeit bleibt gespeichert.');", "showToast(finishing ? t('Your session is complete. Study time was saved.') : t('Your timer was reset. Recorded study time is saved.'));")
replace("if (!response.importChallenge) throw new Error('Die Wiederherstellung konnte nicht vorbereitet werden.');", "if (!response.importChallenge) throw new Error(t('The restore confirmation could not be prepared.'));")
replace("  $$('.settings-trigger').forEach(button => button.addEventListener('click', openSettings));", "  $$('.settings-trigger').forEach(button => button.addEventListener('click', openSettings));\n  $('#language-input').addEventListener('change', event => applyLanguagePreview(event.target.value));\n  // Closing by Cancel, X, Esc or outside click must discard an unsaved preview.\n  settingsDialog.addEventListener('close', restoreSavedLanguage);")
replace("    try { await action('settings', { settings }); settingsDialog.close(); showToast(loc('Einstellungen gespeichert.','Settings saved.')); }\n    catch { /* keep settings dialog for correction */ }", "    try { await action('settings', { settings }); settingsDialog.close(); showToast(t('Settings saved.')); }\n    catch { showToast(t('The selected language could not be saved. Your preview is still active.'), true); }")
replace("    if (!state || !connected) { showToast(loc('Bitte warte, bis die Verbindung wiederhergestellt ist.','Please wait while FokusZeit reconnects.'), true); return; }", "    if (!state || !connected) { showToast(t('Please wait while FokusZeit reconnects.'), true); return; }")
# All planner language hint strings were misleading. Replace with correct fully translated description.
repls={
"languageHint:'Englisch ist bei neuen Installationen die Standardsprache. Hier kannst du sie ändern.'": "languageHint:'Die gesamte Oberfläche wechselt sofort. Mit Speichern bleibt die Sprache dauerhaft erhalten.'",
"languageHint:'Planlayıcı çok dillidir; zamanlayıcı metinleri aşamalı çevrilecek.'": "languageHint:'Tüm arayüz seçtiğin anda değişir. Kalıcı olması için Kaydet’e bas.'",
"languageHint:'English is the default language for new installations. You can change it here.'": "languageHint:'The entire interface changes immediately. Press Save to keep your choice.'",
"languageHint:'Le planificateur est multilingue. Les autres textes suivront.'": "languageHint:'Toute l’interface change aussitôt. Cliquez sur Enregistrer pour conserver votre choix.'",
"languageHint:'El planificador es multilingüe; los demás textos se traducirán después.'": "languageHint:'Toda la interfaz cambia de inmediato. Pulsa Guardar para conservar el idioma.'",
"languageHint:'Il planner è multilingue; le altre etichette verranno tradotte.'": "languageHint:'L’intera interfaccia cambia subito. Premi Salva per mantenere la lingua.'",
}
for k,v in repls.items():replace(k,v)
# UI strings already part of translated catalog; no untranslated German error shown.
p.write_text(s)
print('Patched',p)
