(() => {
  'use strict';
  const $ = (selector, root = document) => root.querySelector(selector);
  const $$ = (selector, root = document) => [...root.querySelectorAll(selector)];
  const token = new URLSearchParams(location.search).get('token') || '';
  const clientId = (() => {
    const fresh = () => typeof crypto.randomUUID === 'function' ? crypto.randomUUID() : Math.random().toString(36).slice(2);
    try {
      const existing = sessionStorage.getItem('fokuszeit-client-id');
      if (existing && existing.length <= 100) return existing;
      const id = fresh();
      sessionStorage.setItem('fokuszeit-client-id', id);
      return id;
    } catch { return fresh(); }
  })();
  const modeNames = { countdown: 'Countdown', stopwatch: 'Stopwatch', pomodoro: 'Pomodoro' };
  const t = key => window.FokusZeitLocale.t(key, appLocale());
  const loc = (_german, english) => t(english);
  const appLocale = () => previewLanguage || state?.settings?.language || 'en';
  const numDateLocale = () => ({de:'de-DE',tr:'tr-TR',en:'en-GB',fr:'fr-FR',es:'es-ES',it:'it-IT'})[appLocale()] || 'en-GB';
  const settingsDialog = $('#settings-dialog');
  const confirmDialog = $('#confirm-dialog');
  const notesInput = $('#notes-input');
  const timerValue = $('#timer-value');
  const timerSeconds = $('#timer-seconds');
  const timerMilliseconds = $('#timer-milliseconds');
  const systemTheme = matchMedia('(prefers-color-scheme: dark)');
  let state = null;
  // Only a successful Save persists this transient, immediately visible preview.
  let previewLanguage = null;
  let responseAt = performance.now();
  let timerSampleAgeMs = 0;
  let visualRunKey = '';
  let lastVisualElapsed = 0;
  let connected = false;
  let saveError = '';
  let currentNotice = '';
  let savedAt = '';
  let activeView = 'timer';
  let taskFilter = 'all';
  let planDate = '';
  let startupSummaryShown = false;
  let pollBusy = false;
  let actionCount = 0;
  let timerActionCount = 0;
  let actionQueue = Promise.resolve();
  let toastTimeout;
  let notesTimeout;
  let notesDirty = false;
  let notesVersion = 0;
  let lastTasksSignature = '';
  let lastHistorySignature = '';
  let lastSubjectsSignature = '';
  let lastEventSeq = null;
  let modalAction = null;
  let pendingImport = null;
  let eventStream = null;
  let audioContext = null;
  let hasInteracted = false;
  let isLeaving = false;
  let lastRenderTime = 0;
  let completionKey = '';
  let lastRevision = -1;
  let miniMode = false;
  let alwaysOnTop = false;
  let nativeWindowSupported = null;
  let windowControlBusy = false;
  let windowActionCount = 0;
  let windowActionVersion = 0;
  let windowQueue = Promise.resolve();
  let quitting = false;

  function text(node, value) {
    if (node && node.textContent !== String(value)) node.textContent = String(value);
  }

  function timeText(milliseconds, countdown = false) {
    const seconds = Math.max(0, countdown ? Math.ceil(milliseconds / 1000) : Math.floor(milliseconds / 1000));
    const hours = Math.floor(seconds / 3600);
    const minutes = Math.floor((seconds % 3600) / 60);
    const remainder = seconds % 60;
    return hours > 0
      ? `${hours}:${String(minutes).padStart(2, '0')}:${String(remainder).padStart(2, '0')}`
      : `${String(minutes).padStart(2, '0')}:${String(remainder).padStart(2, '0')}`;
  }

  function durationText(milliseconds) {
    const minutes = Math.floor(Math.max(0, milliseconds) / 60000);
    if (minutes < 1 && milliseconds > 0) return loc('< 1 Min.', '< 1 min');
    if (minutes < 60) return `${minutes} ${loc('Min.', 'min')}`;
    const hours = Math.floor(minutes / 60);
    return minutes % 60 ? `${hours} ${loc('Std.', 'hr')} ${minutes % 60} ${loc('Min.', 'min')}` : `${hours} ${loc('Std.', 'hr')}`;
  }

  function localDay(date = new Date()) {
    return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`;
  }

  function currentElapsed() {
    if (!state) return 0;
    const timer = state.timer;
    let elapsed = Math.max(0, Number(timer.elapsedMs) || 0);
    if (timer.running && connected) {
      // The server sample may be between ticks. Interpolate only this visible
      // value; the persisted state remains the authority when pausing/reopening.
      elapsed += Math.min(2000, timerSampleAgeMs + Math.max(0, performance.now() - responseAt));
      const key = `${timer.id}:${timer.mode}:${timer.phase}:${timer.round}:${timer.startedAt}`;
      if (visualRunKey === key) elapsed = Math.max(elapsed, Math.min(lastVisualElapsed, timer.elapsedMs + 2000));
      visualRunKey = key;
    } else {
      visualRunKey = '';
    }
    lastVisualElapsed = timer.mode === 'stopwatch' ? elapsed : Math.min(elapsed, timer.durationMs);
    return lastVisualElapsed;
  }

  function isLocked() {
    if (!state) return true;
    const timer = state.timer;
    return timer.running || timer.elapsedMs > 0 || timer.completed || Boolean(timer.startedAt)
      || (timer.mode === 'pomodoro' && (timer.phase !== 'focus' || timer.completedFocus > 0));
  }

  function showToast(message, error = false) {
    const toast = $('#toast');
    text(toast, message);
    toast.classList.toggle('error', error);
    toast.hidden = false;
    clearTimeout(toastTimeout);
    toastTimeout = setTimeout(() => { toast.hidden = true; }, error ? 6500 : 3500);
  }

  function localizedServerError(raw) {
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

  function localizedServerNotice(raw) {
    if (!raw) return '';
    const message = String(raw);
    const exact = {
      'Die Hauptdatei war nicht lesbar. Dein Stand wurde aus der Sicherung wiederhergestellt.': 'Your latest progress was recovered from the backup.',
      'Dein letzter Stand wurde wiederhergestellt und pausiert. Die Zeit bei geschlossener App wurde nicht mitgezählt.': 'Your saved progress was recovered and paused. Time while the app was closed was not counted.',
      'Nach einer Unterbrechung wurde der Timer automatisch pausiert. Dein letzter gespeicherter Stand bleibt erhalten.': 'Your timer was paused after an interruption. Your last saved progress is intact.',
      'Sicherung wiederhergestellt. Dein Timer bleibt pausiert.': 'Backup restored. Your timer stays paused.',
      'Dein Timer wurde beim Sperren, Energiesparen oder Beenden sicher pausiert.': 'Your timer was safely paused when the computer locked, slept, or the app closed.',
      'Das Fenster wurde geschlossen. Dein Timer bleibt pausiert gespeichert.': 'The window was closed. Your timer was saved and paused.',
      'Das App-Fenster ist nicht mehr verbunden.': 'The application window is no longer connected.',
      'Die App wurde angehalten.': 'The application was paused.',
      'Das Fenster wurde geschlossen oder neu geladen. Dein Timer bleibt pausiert gespeichert.': 'The window was closed or reloaded. Your timer was saved and paused.',
    };
    if (exact[message]) return t(exact[message]);
    if (message.startsWith('Dein Stand ist gespeichert, aber die zusätzliche Sicherung konnte nicht aktualisiert werden:'))
      return t('Your progress is saved, but the extra backup could not be updated.');
    // Preserve the warning without exposing untranslated internal details.
    console.warn('FokusZeit notice detail:', message);
    return t('Your timer was paused after an interruption. Your last saved progress is intact.');
  }

  function updateConnection() {
    const badge = $('#save-status');
    badge.classList.toggle('error', !connected || Boolean(saveError));
    badge.classList.toggle('saving', connected && actionCount > 0);
    const label = !connected ? (state ? loc('Verbindung fehlt', 'Offline') : loc('Verbinden …', 'Connecting …'))
      : saveError ? loc('Speichern fehlgeschlagen', 'Save failed')
      : actionCount ? loc('Wird gespeichert …','Saving …') : loc('Gespeichert','Saved');
    text(badge.lastElementChild, label);
    badge.title = savedAt && connected && !saveError
      ? `${loc('Zuletzt gesichert', 'Last saved')}: ${new Date(savedAt).toLocaleTimeString(numDateLocale())}` : label;
    const miniBadge = $('#mini-save-status');
    miniBadge.classList.toggle('error', !connected || Boolean(saveError));
    miniBadge.classList.toggle('saving', connected && actionCount > 0);
    text(miniBadge.lastElementChild, saveError ? loc('Speicherfehler', 'Save error') : actionCount && connected ? loc('Speichert …', 'Saving …') : label);
    miniBadge.title = badge.title;
    $('#connection-banner').hidden = connected || !state;
    const warning = $('#warning-banner');
    if (saveError) {
      text(warning, `${loc('Der aktuelle Stand konnte nicht gespeichert werden', 'Your progress could not be saved')}: ${localizedServerError(saveError)}`);
      warning.hidden = false;
    }
    renderControls();
    renderWindowControls();
  }

  async function request(path, options = {}) {
    const { affectsConnection = true, ...fetchOptions } = options;
    const controller = new AbortController();
    const timeout = setTimeout(() => controller.abort(), 7000);
    try {
      const response = await fetch(path, {
        cache: 'no-store',
        ...fetchOptions,
        headers: { 'X-Fokus-Token': token, ...(options.body ? { 'Content-Type': 'application/json' } : {}), ...options.headers },
        signal: controller.signal
      });
      let result;
      try { result = await response.json(); } catch { if (affectsConnection) { connected = false; updateConnection(); } throw new Error(t('FokusZeit returned an unreadable response.')); }
      if (result.state) acceptState(result);
      else if (!response.ok && affectsConnection) { connected = false; updateConnection(); }
      if (!response.ok) throw new Error(localizedServerError(result.error || result.message || result.saveError));
      return result;
    } catch (error) {
      if (error.name === 'AbortError' || error instanceof TypeError) {
        if (affectsConnection) { connected = false; updateConnection(); }
        throw new Error(t('FokusZeit is not responding. Your last saved progress is safe.'));
      }
      throw error;
    } finally {
      clearTimeout(timeout);
    }
  }

  async function poll() {
    if (pollBusy || actionCount || isLeaving || quitting) return;
    pollBusy = true;
    try { await request('/api/state'); }
    catch (error) {
      if (!state) {
        text($('#timer-status'), loc('App wird verbunden …', 'Connecting to FokusZeit …'));
        const warning = $('#warning-banner');
        text(warning, error.message);
        warning.hidden = false;
      }
    } finally { pollBusy = false; }
  }

  function action(name, payload = {}, options = {}) {
    const changesTimer = ['start', 'pause', 'next', 'reset_prepare', 'reset_confirm', 'import_prepare', 'import_confirm', 'settings', 'set_mode', 'set_duration'].includes(name);
    actionCount += 1;
    if (changesTimer) timerActionCount += 1;
    updateConnection();
    const run = async () => {
      try {
        const result = await request('/api/action', { method: 'POST', body: JSON.stringify({ action: name, ...payload, clientId }) });
        if (options.success) showToast(options.success);
        return result;
      } catch (error) {
        if (!options.quiet) showToast(error.message, true);
        throw error;
      } finally {
        actionCount -= 1;
        if (changesTimer) timerActionCount -= 1;
        updateConnection();
      }
    };
    const pending = actionQueue.then(run, run);
    actionQueue = pending.catch(() => {});
    return pending;
  }

  function acceptState(result) {
    const revision = Number(result.state?.revision);
    if (Number.isFinite(revision) && revision < lastRevision) return;
    if (Number.isFinite(revision)) lastRevision = revision;
    const previous = state;
    state = result.state;
    if (!previous?.timer.running || !state.timer.running || !connected || state.timer.elapsedMs < previous.timer.elapsedMs) visualRunKey = '';
    state.tasks = state.tasks || [];
    state.history = state.history || [];
    state.daily = state.daily || {};
    state.subjects = state.subjects || [];
    responseAt = performance.now();
    timerSampleAgeMs = Math.min(2000, Math.max(0, Number(result.timerSampleAgeMs) || 0));
    connected = true;
    saveError = result.saveError || '';
    savedAt = result.savedAt || savedAt;
    const eventChanged = lastEventSeq !== null && Number(result.eventSeq) > lastEventSeq;
    if (result.eventSeq !== undefined) lastEventSeq = Number(result.eventSeq);
    if (previous && (eventChanged || (!previous.timer.completed && state.timer.completed))) {
      const key = `${result.eventSeq}:${previous.timer.id || previous.timer.startedAt}:${previous.timer.phase}`;
      if (key !== completionKey) { completionKey = key; notifyCompletion(previous.timer); }
    }
    currentNotice = result.warning || '';
    applyTheme(state.settings.theme);
    render();
  }

  function applyTheme(theme) {
    document.documentElement.dataset.theme = theme === 'system' ? (systemTheme.matches ? 'dark' : 'light') : (theme || 'light');
  }

  function render() {
    if (!state) return;
    if (window.FokusZeitLocale.language !== appLocale()) window.FokusZeitLocale.apply(appLocale());
    updateConnection();
    const notice = $('#warning-banner');
    if (!saveError) { text(notice, localizedServerNotice(currentNotice)); notice.hidden = !currentNotice; }
    renderClock();
    renderTasks();
    renderDaily();
    renderStats();
    const signature = JSON.stringify(state.subjects);
    if (signature !== lastSubjectsSignature) {
      lastSubjectsSignature = signature;
      const list = $('#subject-list');
      list.replaceChildren(...state.subjects.map(subject => { const option = document.createElement('option'); option.value = subject; return option; }));
    }
    if (document.activeElement !== $('#subject-input')) $('#subject-input').value = state.timer.subject || loc('Lernen','Study');
    $('#subject-input').title = state.timer.subject || loc('Lernen','Study');
    if (!notesDirty && document.activeElement !== notesInput) notesInput.value = state.notes || '';
    text($('#today-date'), new Date().toLocaleDateString(numDateLocale(), { day: 'numeric', month: 'short' }));
  }

  function renderControls() {
    if (!state) return;
    const timer = state.timer;
    const locked = isLocked();
    const unavailable = !connected || timerActionCount > 0;
    for (const button of $$('[data-mode]')) {
      const selected = button.dataset.mode === timer.mode;
      button.classList.toggle('selected', selected);
      button.setAttribute('aria-pressed', String(selected));
      button.disabled = unavailable;
    }
    for (const button of $$('[data-minutes]')) {
      button.classList.toggle('selected', Number(button.dataset.minutes) * 60000 === timer.durationMs);
      button.disabled = locked || unavailable;
    }
    $('#subject-input').disabled = locked || unavailable;
    $('#subject-lock').hidden = !locked;
    $('#custom-minutes').disabled = locked || unavailable;
    $('#apply-duration').disabled = locked || unavailable;
    if (document.activeElement !== $('#custom-minutes')) $('#custom-minutes').value = Math.round(timer.durationMs / 60000);
    $('#duration-controls').hidden = timer.mode !== 'countdown';
    $('#pomodoro-description').hidden = timer.mode !== 'pomodoro';
    $('#stopwatch-description').hidden = timer.mode !== 'stopwatch';
    text($('#pomodoro-description'), `${state.settings.focusMinutes} ${loc('Min. Fokus', 'min focus')} · ${state.settings.shortBreakMinutes} ${loc('Min. Pause', 'min break')} · ${state.settings.rounds} ${loc('Runden','rounds')}`);
    const mainButton = $('#toggle-timer');
    mainButton.hidden = timer.completed && timer.mode === 'pomodoro';
    mainButton.disabled = unavailable;
    mainButton.classList.toggle('paused', !timer.running);
    $('use', mainButton).setAttribute('href', timer.completed ? '#i-check' : timer.running ? '#i-pause' : '#i-play');
    text($('span', mainButton), timer.completed ? loc('Neue Einheit','New session') : timer.running ? loc('Pausieren','Pause') : timer.elapsedMs > 0 ? loc('Fortsetzen','Resume') : loc('Starten','Start'));
    $('#next-phase').hidden = !(timer.completed && timer.mode === 'pomodoro');
    $('#next-phase').disabled = unavailable;
    text($('#next-phase span'), timer.phase === 'focus' ? loc('Zur Pause','Start break') : loc('Zur Fokusphase','Start focus'));
    $('#reset-timer').disabled = unavailable;
    $('#finish-session').hidden = !(locked && timer.phase === 'focus' && !timer.completed);
    $('#finish-divider').hidden = $('#finish-session').hidden;
    $('#finish-session').disabled = unavailable;
    $('#locked-hint').hidden = !locked;
    if (timer.completed && timer.mode !== 'pomodoro') text($('#locked-hint'), loc('Geschafft. Eine neue Einheit beginnt erst nach deiner Bestätigung.','Completed. Start a new session when you are ready.'));
    else if (timer.completed) text($('#locked-hint'), loc('Diese Phase ist beendet. Deine Zeit ist gespeichert.','Phase complete. Your time is saved.'));
    else text($('#locked-hint'), loc('Modus und Dauer bleiben für diese Einheit erhalten.','Mode and duration stay fixed for this session.'));
  }

  function renderClock(updateDetails = true) {
    if (!state || isLeaving) return;
    const timer = state.timer;
    const elapsed = currentElapsed();
    const displayed = timer.mode === 'stopwatch' ? elapsed : Math.max(0, timer.durationMs - elapsed);
    // Split the same integer milliseconds so a countdown never shows a rounded
    // second next to the fractional part of the previous second.
    const wholeMilliseconds = Math.floor(Math.max(0, displayed));
    const formatted = timeText(wholeMilliseconds);
    const milliseconds = String(wholeMilliseconds % 1000).padStart(3, '0');
    text(timerSeconds, formatted);
    text(timerMilliseconds, `${appLocale() === 'en' ? '.' : ','}${milliseconds}`);
    timerValue.classList.toggle('long-time', formatted.length > 5);
    timerValue.classList.toggle('many-hours', formatted.length > 8);
    // Screen readers and the native window title update at whole-second pace.
    const accessibleTime = `${timer.mode === 'stopwatch' ? loc('Vergangene','Elapsed') : loc('Verbleibende','Remaining')} ${loc('Zeit','time')}: ${formatted}${timer.running ? '' : ` ${loc('und','and')} ${milliseconds} ${loc('Millisekunden','milliseconds')}`}`;
    if (timerValue.getAttribute('aria-label') !== accessibleTime) timerValue.setAttribute('aria-label', accessibleTime);
    const title = `${formatted} · ${timer.running && connected ? 'FokusZeit' : timer.completed ? loc('Geschafft','Completed') : loc('Pausiert','Paused')} — FokusZeit`;
    if (!windowControlBusy && document.title !== title) document.title = title;
    if (!updateDetails) return;
    const ratio = timer.mode === 'stopwatch' ? (elapsed % 3600000) / 3600000 : Math.max(0, 1 - elapsed / Math.max(1, timer.durationMs));
    $('#ring-progress').style.strokeDashoffset = String(1036.7256 * (1 - ratio));
    $('#mini-progress-fill').style.width = `${Math.max(0, Math.min(100, ratio * 100))}%`;
    $('#mini-progress').setAttribute('aria-valuenow', String(Math.round(Math.max(0, Math.min(100, ratio * 100)))));
    const phaseName = timer.mode === 'pomodoro'
      ? `${timer.phase === 'short_break' ? loc('KURZE PAUSE','SHORT BREAK') : timer.phase === 'long_break' ? loc('LANGE PAUSE','LONG BREAK') : loc('FOKUS','FOCUS')} · ${loc('RUNDE','ROUND')} ${timer.round}`
      : timer.mode === 'stopwatch' ? loc('DEINE LERNZEIT','YOUR STUDY TIME') : loc('DEIN COUNTDOWN','YOUR COUNTDOWN');
    text($('#phase-label'), phaseName);
    const status = !connected ? loc('Verbindung wird wiederhergestellt …','Reconnecting …')
      : saveError ? loc('Speichern fehlgeschlagen.','Save failed.')
      : timer.completed ? (timer.phase === 'focus' ? loc('Geschafft. Gut gemacht.','Well done. Session complete.') : loc('Pause beendet. Bereit?','Break finished. Ready?'))
      : timer.running ? (timer.phase === 'focus' ? loc('Nur dieser eine Moment.','Focus on this moment.') : loc('Durchatmen. Du hast Zeit.','Breathe. Take your time.'))
      : elapsed > 0 ? loc('Pausiert. Dein Stand bleibt.','Paused. Your progress is safe.') : loc('Bereit, wenn du es bist.','Ready when you are.');
    text($('#timer-status'), status);
    const dots = $('#round-dots');
    dots.hidden = timer.mode !== 'pomodoro';
    if (timer.mode === 'pomodoro') {
      const rounds = state.settings.rounds;
      const round = ((Math.max(1, timer.round) - 1) % rounds) + 1;
      const sig = `${rounds}:${round}:${timer.phase}`;
      if (dots.dataset.signature !== sig) {
        dots.dataset.signature = sig;
        dots.replaceChildren(...Array.from({ length: rounds }, (_, i) => {
          const dot = document.createElement('span');
          dot.className = `round-dot${i + 1 < round || (i + 1 === round && timer.phase !== 'focus') ? ' done' : i + 1 === round ? ' current' : ''}`;
          return dot;
        }));
        dots.setAttribute('aria-label', `${loc('Runde', 'Round')} ${round} ${loc('von', 'of')} ${rounds}`);
      }
    }
  }

  function renderDaily() {
    const milliseconds = Number(state.daily[localDay()]) || 0;
    const minutes = Math.floor(milliseconds / 60000);
    const goal = Math.max(1, Number(state.settings.dailyGoalMinutes));
    const percent = Math.min(100, minutes / goal * 100);
    text($('#today-minutes'), minutes);
    text($('#goal-caption'), `${loc('Dein Ziel','Your goal')}: ${goal} ${loc('Min.','min')}`);
    $('#goal-fill').style.width = `${percent}%`;
    $('.goal-track').setAttribute('aria-valuenow', String(Math.round(percent)));
    text($('#goal-encouragement'), minutes >= goal ? loc('Tagesziel erreicht. Du hast dir eine Pause verdient.','Daily goal reached. Take a well-earned break.')
      : minutes > 0 ? `${goal - minutes} ${loc('Min. bis zu deinem Tagesziel','min until your daily goal')}.` : loc('Ein Anfang ist schon Fortschritt.','Starting is progress.'));
  }

  function taskCheckbox(task) {
    const checkbox = document.createElement('input');
    checkbox.type = 'checkbox';
    checkbox.className = 'task-checkbox';
    checkbox.checked = task.done;
    checkbox.setAttribute('aria-label', `${task.title} ${task.done ? loc('wieder öffnen', 'mark incomplete') : loc('als erledigt markieren','mark complete')}`);
    checkbox.addEventListener('change', async () => {
      checkbox.disabled = true;
      try { await action('task_toggle', { id: task.id }); }
      catch { checkbox.checked = task.done; }
      finally { checkbox.disabled = false; }
    });
    return checkbox;
  }

  const plannerTranslations = {
    de:{due:'Fällig',today:'Heute',overdue:'Überfällig',soon:'Demnächst',done:'Erledigt',created:'Erstellt',deadline:'Deadline',completed:'Abgeschlossen',noDue:'Ohne Deadline',notes:'Notiz',edit:'Bearbeiten',save:'Speichern',cancel:'Abbrechen',priority:'Priorität',note:'Notiz',add:'Hinzufügen',viewdate:'Datum',alldates:'Alle Daten',language:'Sprache',languageHint:'Die gesamte Oberfläche wechselt sofort. Mit Speichern bleibt die Sprache dauerhaft erhalten.',device:'Gerätekennung',startup:'Windows-Autostart',startupLabel:'Beim Windows-Anmelden automatisch öffnen',welcome:'Dein Lernplan für heute',everything:'Keine dringenden Aufgaben. Viel Erfolg beim Lernen!',high:'Hoch',low:'Niedrig',normal:'Normal'},
    tr:{due:'Son tarih',today:'Bugün',overdue:'Geciken',soon:'Yaklaşan',done:'Tamamlandı',created:'Oluşturuldu',deadline:'Son tarih',completed:'Tamamlandı',noDue:'Son tarih yok',notes:'Not',edit:'Düzenle',save:'Kaydet',cancel:'İptal',priority:'Öncelik',note:'Not',add:'Ekle',viewdate:'Tarih',alldates:'Tüm tarihler',language:'Dil',languageHint:'Tüm arayüz seçtiğin anda değişir. Kalıcı olması için Kaydet’e bas.',device:'Cihaz kimliği',startup:'Windows başlangıcı',startupLabel:'Windows açıldığında otomatik başlat',welcome:'Bugünün çalışma planı',everything:'Acil görevin yok. İyi çalışmalar!',high:'Yüksek',low:'Düşük',normal:'Normal'},
    en:{due:'Due date',today:'Today',overdue:'Overdue',soon:'Upcoming',done:'Completed',created:'Created',deadline:'Deadline',completed:'Completed',noDue:'No deadline',notes:'Note',edit:'Edit',save:'Save',cancel:'Cancel',priority:'Priority',note:'Note',add:'Add',viewdate:'Date',alldates:'All dates',language:'Language',languageHint:'The entire interface changes immediately. Press Save to keep your choice.',device:'Device ID',startup:'Windows startup',startupLabel:'Open automatically on Windows sign-in',welcome:'Your study plan for today',everything:'No urgent tasks. Happy studying!',high:'High',low:'Low',normal:'Normal'},
    fr:{due:'Échéance',today:"Aujourd’hui",overdue:'En retard',soon:'À venir',done:'Terminé',created:'Créé',deadline:'Échéance',completed:'Terminé',noDue:'Sans échéance',notes:'Note',edit:'Modifier',save:'Enregistrer',cancel:'Annuler',priority:'Priorité',note:'Note',add:'Ajouter',viewdate:'Date',alldates:'Toutes les dates',language:'Langue',languageHint:'Toute l’interface change aussitôt. Cliquez sur Enregistrer pour conserver votre choix.',device:'ID appareil',startup:'Démarrage Windows',startupLabel:'Ouvrir à la connexion Windows',welcome:'Votre programme du jour',everything:'Aucune tâche urgente.',high:'Haute',low:'Basse',normal:'Normale'},
    es:{due:'Vencimiento',today:'Hoy',overdue:'Atrasado',soon:'Próximamente',done:'Completado',created:'Creado',deadline:'Fecha límite',completed:'Completado',noDue:'Sin fecha límite',notes:'Nota',edit:'Editar',save:'Guardar',cancel:'Cancelar',priority:'Prioridad',note:'Nota',add:'Añadir',viewdate:'Fecha',alldates:'Todas las fechas',language:'Idioma',languageHint:'Toda la interfaz cambia de inmediato. Pulsa Guardar para conservar el idioma.',device:'ID del equipo',startup:'Inicio de Windows',startupLabel:'Abrir al iniciar sesión en Windows',welcome:'Tu plan de hoy',everything:'No hay tareas urgentes.',high:'Alta',low:'Baja',normal:'Normal'},
    it:{due:'Scadenza',today:'Oggi',overdue:'In ritardo',soon:'In arrivo',done:'Completato',created:'Creato',deadline:'Scadenza',completed:'Completato',noDue:'Nessuna scadenza',notes:'Nota',edit:'Modifica',save:'Salva',cancel:'Annulla',priority:'Priorità',note:'Nota',add:'Aggiungi',viewdate:'Data',alldates:'Tutte le date',language:'Lingua',languageHint:'L’intera interfaccia cambia subito. Premi Salva per mantenere la lingua.',device:'ID dispositivo',startup:'Avvio Windows',startupLabel:'Apri all’accesso Windows',welcome:'Il tuo piano di oggi',everything:'Nessuna attività urgente.',high:'Alta',low:'Bassa',normal:'Normale'}
  };
  plannerTranslations.de.open = 'offen';
  plannerTranslations.tr.open = 'açık';
  plannerTranslations.en.open = 'open';
  plannerTranslations.fr.open = 'ouvertes';
  plannerTranslations.es.open = 'abiertas';
  plannerTranslations.it.open = 'aperte';
  function tr(key) { return (plannerTranslations[appLocale()] || plannerTranslations.en)[key] || plannerTranslations.en[key] || key; }
  function taskDate(iso) { return iso ? new Date(iso).toLocaleString(numDateLocale(),{dateStyle:'medium',timeStyle:'short'}) : tr('noDue'); }
  function deadlineType(task) { if(task.done) return 'done'; if(!task.dueAt) return 'none';const due = Date.parse(task.dueAt);if(due < Date.now()) return 'overdue'; if(due < Date.now()+86400000) return 'today';return 'soon'; }
  function el(tag, className, value) { const node=document.createElement(tag);if(className)node.className=className;if(value!==undefined)node.textContent=value;return node; }
  function renderTasks(force = false) {
    const tasks = state.tasks || [];
    const signature = `${taskFilter}:${planDate}:${appLocale()}:${JSON.stringify(tasks)}:${new Date().getHours()}:${localDay()}`;
    if(!force && signature===lastTasksSignature) return;
    lastTasksSignature=signature;
    // Every static and dynamic UI surface shares the same active language.
    $$('[data-i18n]').forEach(node => {
      const value = tr(node.dataset.i18n);
      const directText = [...node.childNodes].find(child => child.nodeType === Node.TEXT_NODE && child.nodeValue.trim());
      if (directText) { if (directText.nodeValue.trim() !== value) directText.nodeValue = value; }
      else if (node.textContent !== value) node.textContent = value;
    });
    const openTasks = tasks.filter(t=>!t.done);
    text($('#task-counter'),`${openTasks.length} ${tr('open')}`);
    const preview=$('#task-preview');preview.replaceChildren();
    const ordered=[...openTasks].sort((a,b)=>(a.dueAt?Date.parse(a.dueAt):Infinity)-(b.dueAt?Date.parse(b.dueAt):Infinity));
    if(!ordered.length)preview.append(el('p','preview-empty',tr('everything')));
    for(const task of ordered.slice(0,3)){
      const row=el('label','preview-task');const span=el('span','',task.title);
      row.append(taskCheckbox(task),span);
      if(task.dueAt)row.append(el('small','task-date-inline',taskDate(task.dueAt)));
      preview.append(row);
    }
    const due=ordered.filter(t=>t.dueAt);
    const overdue=due.filter(t=>deadlineType(t)==='overdue');
    const today=due.filter(t=>{const d=new Date(t.dueAt);return localDay(d)===localDay();});
    const soon=due.filter(t=>deadlineType(t)==='soon');
    const summary=$('#planner-summary');summary.replaceChildren();
    for(const [name,items,cls] of [[tr('overdue'),overdue,'alert'],[tr('today'),today,'current'],[tr('soon'),soon,'upcoming'],[tr('done'),tasks.filter(t=>t.done),'completed']]){
      const tile=el('div','planner-tile '+cls);tile.append(el('strong','',String(items.length)),el('span','',name));summary.append(tile);
    }
    const filtered=tasks.filter(task=>(taskFilter==='all'||(taskFilter==='done'?task.done:!task.done))&&(!planDate||localDay(new Date(task.dueAt||task.completedAt||task.createdAt||0))===planDate));
    filtered.sort((a,b)=>(a.done===b.done?0:a.done?1:-1)||((a.dueAt?Date.parse(a.dueAt):Infinity)-(b.dueAt?Date.parse(b.dueAt):Infinity)));
    const list=$('#task-list');list.replaceChildren();
    for(const task of filtered){
      const row=el('li',`task-row task-rich ${task.done?'done':''}`);
      const main=el('div','task-main');const label=el('label','task-title');const title=el('span','',task.title);label.append(taskCheckbox(task),title);main.append(label);
      const meta=el('div','task-meta');meta.append(el('span','',`${tr('created')}: ${task.createdAt?taskDate(task.createdAt):'–'}`));
      meta.append(el('span',deadlineType(task)==='overdue'?'task-overdue':'',`${tr('deadline')}: ${taskDate(task.dueAt)}`));
      if(task.completedAt)meta.append(el('span','',`${tr('completed')}: ${taskDate(task.completedAt)}`));
      if(task.note)main.append(el('p','task-note',task.note));
      main.append(meta);
      const actions=el('div','task-row-actions');
      const edit=el('button','button button-quiet',tr('edit'));edit.type='button';edit.addEventListener('click',()=>{
        if(row.querySelector('.task-edit-form'))return;
        const form=el('form','task-edit-form');const titleField=el('input');titleField.required=true;titleField.maxLength=300;titleField.value=task.title;
        const dueField=el('input');dueField.type='datetime-local';if(task.dueAt){const d=new Date(task.dueAt);const local=new Date(d.getTime()-d.getTimezoneOffset()*60000);dueField.value=local.toISOString().slice(0,16);}
        const noteField=el('textarea');noteField.maxLength=8000;noteField.value=task.note||'';
        const priority=el('select');for(const key of ['low','normal','high']){const option=el('option','',tr(key));option.value=key;priority.append(option);}priority.value=task.priority||'normal';
        const save=el('button','button button-primary',tr('save'));save.type='submit';const cancel=el('button','button button-secondary',tr('cancel'));cancel.type='button';cancel.addEventListener('click',()=>form.remove());
        form.append(titleField,dueField,priority,noteField,save,cancel);
        form.addEventListener('submit',async event=>{event.preventDefault();try{await action('task_edit',{id:task.id,title:titleField.value,dueAt:dueField.value?new Date(dueField.value).toISOString():'',note:noteField.value,priority:priority.value});}catch{}});
        row.append(form);titleField.focus();
      });
      const remove=el('button','icon-button');remove.setAttribute('aria-label',`${loc('Aufgabe löschen','Delete task')}: ${task.title}`);remove.innerHTML='<svg class="icon" aria-hidden="true"><use href="#i-trash"/></svg>';remove.addEventListener('click',()=>confirmTaskDelete(task));
      actions.append(edit,remove);row.append(main,actions);list.append(row);
    }
    $('#tasks-empty').hidden=filtered.length>0;
    text($('#tasks-empty h3'),tr('everything'));
    text($('#tasks-empty p'),'');
    if(!startupSummaryShown){startupSummaryShown=true;if(overdue.length||today.length)showToast(`${tr('welcome')}: ${today.length} ${tr('today').toLowerCase()}, ${overdue.length} ${tr('overdue').toLowerCase()}`);}
  }

  function renderStats() {
    const now = new Date();
    const days = [];
    for (let i = 6; i >= 0; i--) {
      const date = new Date(now.getFullYear(), now.getMonth(), now.getDate() - i, 12);
      days.push({ date, value: Number(state.daily[localDay(date)]) || 0, today: i === 0 });
    }
    text($('#stats-today'), durationText(days[6].value));
    text($('#stats-week'), durationText(days.reduce((sum, day) => sum + day.value, 0)));
    text($('#stats-total'), durationText(Object.values(state.daily).reduce((sum, value) => sum + (Number(value) || 0), 0)));
    const chart = $('#week-chart');
    const signature = `${appLocale()}:${JSON.stringify(days.map(day => [localDay(day.date), Math.floor(day.value / 60000)]))}`;
    if (chart.dataset.signature !== signature) {
      chart.dataset.signature = signature;
      const max = Math.max(60000, ...days.map(day => day.value));
      chart.replaceChildren(...days.map(day => {
        const column = document.createElement('div');
        column.className = `chart-column${day.today ? ' today' : ''}`;
        column.title = `${day.date.toLocaleDateString(numDateLocale())}: ${durationText(day.value)}`;
        const area = document.createElement('div');
        area.className = 'chart-bar-area';
        const value = document.createElement('span');
        value.className = 'chart-value';
        value.textContent = durationText(day.value);
        const bar = document.createElement('div');
        bar.className = 'chart-bar';
        bar.style.height = `${Math.max(2, day.value / max * 112)}px`;
        const label = document.createElement('span');
        label.className = 'chart-label';
        label.textContent = day.today ? loc('Heute','Today') : day.date.toLocaleDateString(numDateLocale(), { weekday: 'short' }).replace('.', '');
        area.append(value, bar);
        column.append(area, label);
        return column;
      }));
      chart.setAttribute('aria-label', days.map(day => `${day.date.toLocaleDateString(numDateLocale(), { weekday: 'long' })}: ${durationText(day.value)}`).join('. '));
    }
    const historySignature = `${appLocale()}:${JSON.stringify(state.history)}`;
    if (historySignature === lastHistorySignature) return;
    lastHistorySignature = historySignature;
    const history = [...state.history].sort((a, b) => (b.endedAt || '').localeCompare(a.endedAt || ''));
    text($('#history-count'), `${history.length} ${history.length === 1 ? loc('Einheit','session') : loc('Einheiten','sessions')}`);
    $('#history-empty').hidden = Boolean(history.length);
    $('.history-table-wrap').hidden = !history.length;
    $('#history-limit').hidden = history.length <= 100;
    const rows = history.slice(0, 100).map(entry => {
      const row = document.createElement('tr');
      const subject = document.createElement('td');
      subject.textContent = entry.subject || loc('Lernen','Study');
      const mode = document.createElement('span');
      mode.className = 'history-mode';
      mode.textContent = t(modeNames[entry.mode] || entry.mode);
      subject.append(mode);
      const date = document.createElement('td');
      const ended = new Date(entry.endedAt || entry.startedAt);
      date.textContent = Number.isNaN(ended.getTime()) ? '–' : ended.toLocaleDateString(numDateLocale(), { day: '2-digit', month: '2-digit', year: '2-digit' });
      if (!Number.isNaN(ended.getTime())) date.title = ended.toLocaleString(numDateLocale());
      const duration = document.createElement('td');
      duration.textContent = durationText(entry.focusMs);
      duration.title = timeText(entry.focusMs);
      const statusCell = document.createElement('td');
      const status = document.createElement('span');
      status.className = `history-status${entry.status === 'reset' ? ' partial' : ''}`;
      status.textContent = entry.status === 'reset' ? loc('Zurückgesetzt','Reset') : entry.status === 'finished' ? loc('Abgeschlossen','Completed') : loc('Geschafft','Done');
      statusCell.append(status);
      row.append(subject, date, duration, statusCell);
      return row;
    });
    $('#history-body').replaceChildren(...rows);
  }

  function switchView(view) {
    if (!['timer', 'plan', 'stats'].includes(view)) return;
    activeView = view;
    if (view !== 'timer') setFocus(false);
    for (const section of $$('.view')) { const active = section.id === `view-${view}`; section.hidden = !active; section.classList.toggle('active', active); }
    for (const button of $$('.navigation [data-view]')) {
      const active = button.dataset.view === view;
      button.classList.toggle('active', active);
      if (active) button.setAttribute('aria-current', 'page'); else button.removeAttribute('aria-current');
    }
    if (state && view === 'stats') renderStats();
    if (view === 'plan') setTimeout(() => $('#task-input').focus(), 50);
  }

  function setFocus(enabled) {
    if (enabled && miniMode) setMiniMode(false);
    document.body.classList.toggle('focus-mode', enabled);
    $('#exit-focus').hidden = !enabled;
    $('#focus-toggle').setAttribute('aria-pressed', String(enabled));
  }

  function renderWindowControls() {
    const busy = windowActionCount > 0;
    $('#mini-toggle').disabled = busy || !connected || quitting;
    $('#mini-enlarge').disabled = busy || quitting;
    $('#pin-toggle').disabled = busy || nativeWindowSupported === false || quitting;
    $('#mini-toggle').setAttribute('aria-pressed', String(miniMode));
    $('#pin-toggle').setAttribute('aria-pressed', String(alwaysOnTop));
    $('#pin-toggle').classList.toggle('pinned', alwaysOnTop);
    $('#pin-toggle').title = nativeWindowSupported === false
      ? loc('Immer im Vordergrund ist nur in der Windows-App verfügbar.','Always on top is available only in the Windows app.')
      : alwaysOnTop ? loc('Fenster nicht mehr im Vordergrund halten','Disable always on top') : loc('Fenster über anderen Fenstern halten','Keep window on top');
  }

  function applyMiniMode(enabled) {
    if (enabled) {
      switchView('timer');
      document.body.classList.remove('focus-mode');
      $('#exit-focus').hidden = true;
      $('#focus-toggle').setAttribute('aria-pressed', 'false');
    }
    miniMode = enabled;
    document.body.classList.toggle('mini-mode', enabled);
    for (const element of [$('#mini-toolbar'), $('#mini-footer'), $('#mini-progress')]) element.hidden = !enabled;
    renderWindowControls();
  }

  function controlWindow(mode, requestedPin, announce = true) {
    windowActionCount += 1;
    windowActionVersion += 1;
    renderWindowControls();
    const run = async () => {
      windowControlBusy = true;
      try {
        // Keep the native window title stable while Windows identifies this exact app window.
        await new Promise(resolve => requestAnimationFrame(resolve));
        const result = await request('/api/window', {
          method: 'POST', affectsConnection: false,
          body: JSON.stringify({ clientId, title: document.title, mode, alwaysOnTop: requestedPin })
        });
        nativeWindowSupported = Boolean(result.supported);
        alwaysOnTop = result.supported ? Boolean(result.alwaysOnTop) : false;
        if (!result.supported && announce) {
          showToast(mode === 'mini'
            ? loc('Mini-Ansicht aktiv. Fenstergröße kannst du manuell anpassen.','Mini view active. You can resize the window manually.')
            : loc('Normale Ansicht aktiv. Fenstergröße kannst du manuell anpassen.','Normal view active. You can resize the window manually.'));
        } else if (!result.supported && !announce) {
          showToast(loc('Immer im Vordergrund ist nur in der Windows-App verfügbar.','Always on top is available only in the Windows app.'));
        }
        return result;
      } catch (error) {
        showToast(`${loc('Die Fensterfunktion ist gerade nicht verfügbar.','Window control is currently unavailable.')} ${error.message}`, true);
        return null;
      } finally {
        windowControlBusy = false;
        windowActionCount -= 1;
        renderWindowControls();
        renderClock();
      }
    };
    const pending = windowQueue.then(run, run);
    windowQueue = pending.catch(() => {});
    return pending;
  }

  function setMiniMode(enabled) {
    if (isLeaving || quitting) return Promise.resolve();
    applyMiniMode(enabled);
    return controlWindow(enabled ? 'mini' : 'normal', enabled ? alwaysOnTop : false);
  }

  async function loadWindowState() {
    const before = windowActionVersion;
    try {
      const result = await request(`/api/window?clientId=${encodeURIComponent(clientId)}`, { affectsConnection: false });
      if (windowActionVersion !== before || isLeaving) return;
      nativeWindowSupported = Boolean(result.supported);
      alwaysOnTop = result.supported ? Boolean(result.alwaysOnTop) : false;
      if (result.mode === 'mini') applyMiniMode(true);
      renderWindowControls();
    } catch { /* A window capability failure must not interrupt a saved learning session. */ }
  }

  async function quitApp() {
    if (quitting || isLeaving) return;
    quitting = true;
    const button = $('#quit-app');
    button.disabled = true;
    renderWindowControls();
    try {
      await flushNotes();
      if (notesDirty) throw new Error(t('The latest notes have not been saved. Please try again.'));
      await actionQueue;
      await windowQueue;
      if (nativeWindowSupported === true) await controlWindow(miniMode ? 'mini' : 'normal', alwaysOnTop, false);
      const result = await request('/api/quit', { method: 'POST', body: JSON.stringify({ clientId }) });
      if (result.ok !== true || result.saved !== true || result.saveError) throw new Error(t('Saving did not finish. FokusZeit remains open.'));
      isLeaving = true;
      if (eventStream) eventStream.close();
      clearTimeout(notesTimeout);
      clearTimeout(toastTimeout);
      if (settingsDialog.open) settingsDialog.close();
      if (confirmDialog.open) confirmDialog.close();
      $('#toast').hidden = true;
      $('#completion-notice').hidden = true;
      document.body.classList.add('app-closed');
      $('#closed-panel').hidden = false;
      document.title = loc('Geschlossen – Fokuszeit', 'Closed — FokusZeit');
      setTimeout(() => { try { window.close(); } catch { /* The saved confirmation remains visible if the browser keeps the window open. */ } }, 150);
    } catch (error) {
      showToast(error.message, true);
      quitting = false;
      button.disabled = false;
      renderWindowControls();
    }
  }

  function ensureAudio() {
    if (!audioContext) {
      const AudioClass = window.AudioContext || window.webkitAudioContext;
      if (!AudioClass) return null;
      audioContext = new AudioClass();
    }
    if (audioContext.state === 'suspended') audioContext.resume().catch(() => {});
    return audioContext;
  }

  function playSound(volume = state?.settings.volume || 60) {
    try {
      const context = ensureAudio();
      if (!context) return;
      const start = context.currentTime + 0.02;
      [659.25, 783.99, 987.77].forEach((frequency, index) => {
        const oscillator = context.createOscillator();
        const gain = context.createGain();
        oscillator.type = 'sine';
        oscillator.frequency.value = frequency;
        const at = start + index * 0.14;
        gain.gain.setValueAtTime(0, at);
        gain.gain.linearRampToValueAtTime(Math.min(1, volume / 100) * 0.13, at + 0.025);
        gain.gain.exponentialRampToValueAtTime(0.0001, at + 1.6);
        oscillator.connect(gain);
        gain.connect(context.destination);
        oscillator.start(at);
        oscillator.stop(at + 1.65);
      });
    } catch { /* A disabled audio device must never interrupt the timer. */ }
  }

  function notifyCompletion(previousTimer) {
    const focus = previousTimer.phase === 'focus';
    text($('#completion-title'), focus ? loc('Gut gemacht.','Well done.') : loc('Deine Pause ist zu Ende.','Your break is over.'));
    text($('#completion-message'), focus ? loc('Deine Lernzeit ist gespeichert. Zeit zum Durchatmen.','Your focus time is saved. Take a breath.') : loc('Ein neuer kleiner Schritt wartet auf dich.','Your next small step is ready.'));
    $('#completion-notice').hidden = false;
    if (state.settings.sound && hasInteracted) playSound(state.settings.volume);
  }

  function openSettings() {
    if (!state) return;
    previewLanguage = window.FokusZeitLocale.normalize(state.settings.language);
    const form = $('#settings-form');
    for (const [key, value] of Object.entries(state.settings)) {
      const field = form.elements.namedItem(key);
      if (!field) continue;
      if (field.type === 'checkbox') field.checked = Boolean(value); else field.value = String(value);
    }
    text($('#volume-output'), `${state.settings.volume} %`);
    $('#device-id').value = state.deviceId || '—';
    settingsDialog.showModal();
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
  }

  function openConfirmation({ step, title, description, current, button = loc('Weiter','Continue'), dangerous = false, onAccept }) {
    modalAction = onAccept;
    text($('#confirm-step'), step);
    text($('#confirm-title'), title);
    text($('#confirm-description'), description);
    text($('#confirm-current'), current || '');
    $('#confirm-current').hidden = !current;
    text($('#confirm-accept'), button);
    $('#confirm-accept').disabled = false;
    confirmDialog.classList.toggle('final-step', dangerous);
    if (!confirmDialog.open) confirmDialog.showModal();
    $('#confirm-cancel').focus();
  }

  function closeConfirmation() {
    modalAction = null;
    pendingImport = null;
    if (confirmDialog.open) confirmDialog.close();
  }

  function beginReset(intent = 'reset') {
    if (!state || !connected) return;
    const finishing = intent === 'finish';
    const timer = state.timer;
    const current = `${timer.subject} · ${timeText(currentElapsed())} ${t(timer.phase === 'focus' ? 'Study time' : 'Break')}`;
    openConfirmation({
      step: loc('BESTÄTIGUNG 1 VON 2', 'CONFIRMATION 1 OF 2'),
      title: finishing ? loc('Einheit abschließen?','Finish session?') : loc('Timer zurücksetzen?','Reset timer?'),
      description: finishing ? loc('Deine Einheit wird im Verlauf abgelegt. Anschließend ist dein Timer bereit für eine neue Einheit.','Your session will be saved in history. The timer will then be ready for a new session.') : loc('Dein aktueller Timer wird auf seine Anfangszeit gesetzt. Deine bereits gelernte Zeit bleibt in der Statistik erhalten.','The timer will reset to its initial duration. Your already recorded focus time stays in statistics.'),
      current,
      onAccept: async () => {
        const response = await action('reset_prepare', { intent });
        if (!response.resetChallenge) throw new Error(t('The reset confirmation could not be prepared.'));
        openConfirmation({
          step: loc('BESTÄTIGUNG 2 VON 2', 'CONFIRMATION 2 OF 2'),
          title: finishing ? loc('Jetzt abschließen?','Finish now?') : loc('Wirklich zurücksetzen?','Reset now?'),
          description: finishing ? loc('Der aktuelle Timerstand wird beendet. Deine Lernminuten und die Einheit bleiben gespeichert. Der neue Timer beginnt erst, wenn du ihn startest.','Your current session will end and remain in history. The new timer will not start automatically.') : loc('Nur der aktuelle Timerstand wird zurückgesetzt. Aufgaben, Notizen und deine gesamte Lernstatistik bleiben erhalten.','Only the current timer position will reset. Tasks, notes and statistics will be preserved.'),
          current: `${state.timer.subject} · ${timeText(state.timer.elapsedMs)} ${t(state.timer.phase === 'focus' ? 'Study time' : 'Break')}`,
          button: finishing ? loc('Ja, Einheit abschließen','Yes, finish session') : loc('Ja, Timer zurücksetzen','Yes, reset timer'),
          dangerous: true,
          onAccept: async () => {
            await action('reset_confirm', { challenge: response.resetChallenge });
            closeConfirmation();
            $('#completion-notice').hidden = true;
            showToast(finishing ? t('Your session is complete. Study time was saved.') : t('Your timer was reset. Recorded study time is saved.'));
          }
        });
      }
    });
  }

  function beginModeSwitch(mode) {
    if (!state || !connected || mode === state.timer.mode) return;
    const current = `${t(modeNames[state.timer.mode])} → ${t(modeNames[mode])}`;
    openConfirmation({
      step: t('CONFIRMATION 1 OF 2'),
      title: t('Switch timer mode?'),
      description: t('Your current session will be saved before switching. Tasks, notes, and statistics stay intact.'),
      current,
      onAccept: async () => {
        const response = await action('reset_prepare', { intent: 'switch_mode', mode });
        if (!response.resetChallenge) throw new Error(t('The reset confirmation could not be prepared.'));
        openConfirmation({
          step: t('CONFIRMATION 2 OF 2'),
          title: t('Switch to selected mode?'),
          description: t('This ends the current session and changes the timer mode. Recorded study time remains in history.'),
          current,
          dangerous: true,
          button: t('Yes, switch mode'),
          onAccept: async () => {
            await action('reset_confirm', { challenge: response.resetChallenge });
            closeConfirmation();
            $('#completion-notice').hidden = true;
            showToast(t('Timer mode changed. Recorded study time was saved.'));
          }
        });
      }
    });
  }

  function confirmTaskDelete(task) {
    openConfirmation({
      step: loc('AUFGABE ENTFERNEN','DELETE TASK'), title: loc('Aufgabe löschen?','Delete task?'),
      description: loc('Diese Aufgabe wird aus deinem Lernplan entfernt.','This task will be removed from your plan.'), current: task.title,
      button: loc('Aufgabe löschen','Delete task'), dangerous: true,
      onAccept: async () => { await action('task_delete', { id: task.id }); closeConfirmation(); }
    });
  }

  async function flushNotes() {
    clearTimeout(notesTimeout);
    if (!notesDirty || !state) return;
    const version = notesVersion;
    const value = notesInput.value;
    text($('#notes-status'), loc('Wird gespeichert …','Saving …'));
    try {
      await action('notes', { notes: value }, { quiet: true });
      if (version === notesVersion) { notesDirty = false; text($('#notes-status'), loc('Gespeichert','Saved')); }
    } catch {
      text($('#notes-status'), loc('Noch nicht gespeichert','Not saved yet'));
    }
  }

  function download(path) {
    if (!state || !connected) { showToast(t('Please wait while FokusZeit reconnects.'), true); return; }
    const anchor = document.createElement('a');
    anchor.href = `${path}?token=${encodeURIComponent(token)}`;
    anchor.download = '';
    document.body.append(anchor);
    anchor.click();
    anchor.remove();
  }

  async function importBackup(file) {
    if (!file) return;
    if (file.size > 15 * 1024 * 1024) { showToast(loc('Diese Sicherung ist zu groß. Bitte eine Fokuszeit-JSON-Datei bis 15 MB wählen.','Backup is too large. Choose a FokusZeit JSON file up to 15 MB.'), true); return; }
    try {
      const backup = JSON.parse(await file.text());
      if (!backup || backup.version !== 1 || !backup.timer || !backup.settings) throw new Error(loc('Bitte eine gültige Fokuszeit-Sicherung auswählen.','Please select a valid FokusZeit backup.'));
      pendingImport = backup;
      if (settingsDialog.open) settingsDialog.close();
      openConfirmation({
        step: loc('WIEDERHERSTELLUNG 1 VON 2','RESTORE 1 OF 2'), title: loc('Sicherung laden?','Restore backup?'),
        description: loc('Dein aktueller Stand wird durch diese Sicherung ersetzt. Die App legt davor automatisch eine Kopie deines bisherigen Standes an.','Your current progress will be replaced with this backup. FokusZeit saves a backup of the existing state first.'),
        current: `${file.name} · ${backup.timer.subject || loc('Lernen','Study')}`,
        onAccept: async () => {
          await flushNotes();
          const response = await action('import_prepare', { backup: pendingImport });
          if (!response.importChallenge) throw new Error(t('The restore confirmation could not be prepared.'));
          openConfirmation({
            step: loc('WIEDERHERSTELLUNG 2 VON 2','RESTORE 2 OF 2'), title: loc('Jetzt wiederherstellen?','Restore now?'),
            description: loc('Timer, Lernplan, Notizen und Verlauf werden aus der gewählten Sicherung übernommen. Der wiederhergestellte Timer bleibt pausiert.','Timer, tasks, notes and history will be restored. The timer stays paused.'),
            current: file.name, button: loc('Ja, Sicherung laden','Yes, restore backup'), dangerous: true,
            onAccept: async () => {
              await action('import_confirm', { challenge: response.importChallenge });
              notesDirty = false;
              notesInput.value = state.notes || '';
              closeConfirmation();
              showToast(loc('Sicherung wiederhergestellt. Dein Timer bleibt pausiert.','Backup restored. Your timer stays paused.'));
            }
          });
        }
      });
    } catch (error) { showToast(error.message || loc('Diese Datei ist keine gültige Sicherung.','This file is not a valid backup.'), true); }
  }

  function openEventStream() {
    if (!('EventSource' in window) || isLeaving) return;
    eventStream = new EventSource(`/api/events?token=${encodeURIComponent(token)}&clientId=${encodeURIComponent(clientId)}`);
    eventStream.addEventListener('state', event => {
      try { const result = JSON.parse(event.data); if (result.state) acceptState(result); }
      catch { /* The next poll provides a complete, validated state. */ }
    });
  }

  function sendBeaconAction(name, payload = {}) {
    const body = new Blob([JSON.stringify({ action: name, ...payload, clientId })], { type: 'application/json' });
    navigator.sendBeacon(`/api/action?token=${encodeURIComponent(token)}`, body);
  }

  $$('[data-view]').forEach(button => button.addEventListener('click', () => switchView(button.dataset.view)));
  $('.brand').addEventListener('click', event => { event.preventDefault(); switchView('timer'); });
  $$('.settings-trigger').forEach(button => button.addEventListener('click', openSettings));
  $('#language-input').addEventListener('change', event => applyLanguagePreview(event.target.value));
  // Closing by Cancel, X, Esc or outside click must discard an unsaved preview.
  settingsDialog.addEventListener('close', restoreSavedLanguage);
  $$('.close-settings').forEach(button => button.addEventListener('click', () => settingsDialog.close()));
  $('#focus-toggle').addEventListener('click', () => setFocus(!document.body.classList.contains('focus-mode')));
  $('#mini-toggle').addEventListener('click', () => setMiniMode(!miniMode));
  $('#mini-enlarge').addEventListener('click', () => setMiniMode(false));
  $('#pin-toggle').addEventListener('click', () => controlWindow(miniMode ? 'mini' : 'normal', !alwaysOnTop, false));
  $('#exit-focus').addEventListener('click', () => setFocus(false));
  $('#toggle-timer').addEventListener('click', async () => {
    if (!state || timerActionCount || !connected) return;
    if (state.timer.completed) { beginReset('finish'); return; }
    ensureAudio();
    try { await action(state.timer.running ? 'pause' : 'start'); } catch { /* visible error from action */ }
  });
  $('#reset-timer').addEventListener('click', () => beginReset('reset'));
  $('#finish-session').addEventListener('click', () => beginReset('finish'));
  $('#next-phase').addEventListener('click', async () => {
    try { ensureAudio(); await action('next'); $('#completion-notice').hidden = true; } catch { /* visible error from action */ }
  });
  $$('[data-mode]').forEach(button => button.addEventListener('click', async () => {
    if (!state || !connected || timerActionCount || button.dataset.mode === state.timer.mode) return;
    const target = button.dataset.mode;
    if (isLocked()) {
      beginModeSwitch(target);
      return;
    }
    try { await action('set_mode', { mode: target }); } catch { /* visible error from action */ }
  }));
  $$('[data-minutes]').forEach(button => button.addEventListener('click', async () => {
    try { await action('set_duration', { minutes: Number(button.dataset.minutes) }); } catch { /* visible error from action */ }
  }));
  const applyDuration = async () => {
    const field = $('#custom-minutes');
    if (!field.reportValidity()) return;
    try { await action('set_duration', { minutes: Number(field.value) }); } catch { /* visible error from action */ }
  };
  $('#apply-duration').addEventListener('click', applyDuration);
  $('#custom-minutes').addEventListener('keydown', event => { if (event.key === 'Enter') { event.preventDefault(); applyDuration(); } });
  $('#subject-input').addEventListener('change', async event => {
    const subject = event.target.value.trim();
    if (!subject || subject === state?.timer.subject) { event.target.value = state?.timer.subject || loc('Lernen','Study'); return; }
    try { await action('set_subject', { subject }); }
    catch { event.target.value = state?.timer.subject || loc('Lernen','Study'); }
  });
  $('#subject-input').addEventListener('keydown', event => { if (event.key === 'Enter') { event.preventDefault(); event.target.blur(); } });
  $('#task-form').addEventListener('submit', async event => {
    event.preventDefault();
    const input = $('#task-input');
    const title = input.value.trim();
    if (!title) return;
    const submitted = title;
    try { await action('task_add', { title, dueAt: $('#task-due').value ? new Date($('#task-due').value).toISOString() : '', note: $('#task-note').value, priority: $('#task-priority').value }); if (input.value.trim() === submitted) { input.value = ''; $('#task-due').value = ''; $('#task-note').value = ''; } input.focus(); }
    catch { /* keep unsaved task text */ }
  });
  $('#plan-date').addEventListener('change',e=>{planDate=e.target.value;if(state)renderTasks(true);});
  $('#plan-date-reset').addEventListener('click',()=>{planDate='';$('#plan-date').value='';if(state)renderTasks(true);});
  $$('[data-filter]').forEach(button => button.addEventListener('click', () => {
    taskFilter = button.dataset.filter;
    $$('[data-filter]').forEach(item => { item.classList.toggle('selected', item === button); item.setAttribute('aria-pressed', String(item === button)); });
    if (state) renderTasks(true);
  }));
  notesInput.addEventListener('input', () => {
    notesDirty = true;
    notesVersion += 1;
    clearTimeout(notesTimeout);
    text($('#notes-status'), loc('Wird gespeichert …','Saving …'));
    notesTimeout = setTimeout(flushNotes, 450);
  });
  notesInput.addEventListener('blur', flushNotes);
  $('#settings-form').addEventListener('submit', async event => {
    event.preventDefault();
    if (!state) return;
    const form = event.target;
    const settings = { ...state.settings };
    for (const key of Object.keys(settings)) {
      const field = form.elements.namedItem(key);
      if (!field) continue;
      settings[key] = field.type === 'checkbox' ? field.checked : field.type === 'number' || field.type === 'range' ? Number(field.value) : field.value;
    }
    try { await action('settings', { settings }); settingsDialog.close(); showToast(t('Settings saved.')); }
    catch { showToast(t('The selected language could not be saved. Your preview is still active.'), true); }
  });
  $('#volume-input').addEventListener('input', event => text($('#volume-output'), `${event.target.value} %`));
  $('#test-sound').addEventListener('click', () => playSound(Number($('#volume-input').value)));
  $('#export-backup').addEventListener('click', async () => {
    await flushNotes();
    if (notesDirty) { showToast(loc('Deine neuesten Notizen sind noch nicht gespeichert. Bitte versuche die Sicherung nach dem Speichern erneut.','Your latest notes are not saved yet. Try exporting again after they are saved.'), true); return; }
    download('/api/export');
  });
  $('#export-csv').addEventListener('click', () => download('/api/history.csv'));
  $('#import-backup').addEventListener('click', () => $('#backup-input').click());
  $('#quit-app').addEventListener('click', quitApp);
  $('#backup-input').addEventListener('change', event => { const file = event.target.files[0]; event.target.value = ''; importBackup(file); });
  $('#confirm-cancel').addEventListener('click', closeConfirmation);
  confirmDialog.addEventListener('cancel', () => { modalAction = null; pendingImport = null; });
  $('#confirm-accept').addEventListener('click', async () => {
    if (!modalAction) return;
    const currentAction = modalAction;
    $('#confirm-accept').disabled = true;
    try { await currentAction(); }
    catch (error) { showToast(error.message, true); }
    finally { $('#confirm-accept').disabled = false; }
  });
  $('#dismiss-completion').addEventListener('click', () => { $('#completion-notice').hidden = true; });
  for (const dialog of [settingsDialog, confirmDialog]) {
    dialog.addEventListener('click', event => {
      if (event.target !== dialog) return;
      const rect = dialog.getBoundingClientRect();
      if (event.clientX < rect.left || event.clientX > rect.right || event.clientY < rect.top || event.clientY > rect.bottom) {
        if (dialog === confirmDialog) closeConfirmation(); else dialog.close();
      }
    });
  }
  document.addEventListener('pointerdown', () => { hasInteracted = true; }, { passive: true });
  document.addEventListener('keydown', event => {
    hasInteracted = true;
    const editing = /^(INPUT|TEXTAREA|SELECT)$/.test(event.target.tagName) || event.target.isContentEditable;
    if (settingsDialog.open || confirmDialog.open) return;
    if (event.key === 'Escape') { if (miniMode) setMiniMode(false); else setFocus(false); return; }
    if (editing || event.ctrlKey || event.metaKey || event.altKey || event.repeat) return;
    if (event.code === 'Space' && activeView === 'timer' && event.target.tagName !== 'BUTTON') { event.preventDefault(); $('#toggle-timer').click(); }
    if (event.key.toLowerCase() === 'm') { event.preventDefault(); if (!windowActionCount) setMiniMode(!miniMode); }
    if (event.key.toLowerCase() === 'f' && activeView === 'timer') { event.preventDefault(); setFocus(!document.body.classList.contains('focus-mode')); }
  });
  systemTheme.addEventListener('change', () => { if (state?.settings.theme === 'system') applyTheme('system'); });
  document.addEventListener('visibilitychange', () => { if (!document.hidden) { poll(); if (notesDirty) flushNotes(); } });
  window.addEventListener('pagehide', () => {
    if (isLeaving) return;
    isLeaving = true;
    clearTimeout(notesTimeout);
    if (notesDirty) sendBeaconAction('notes', { notes: notesInput.value });
    sendBeaconAction('pause');
    if (eventStream) eventStream.close();
  });
  window.addEventListener('pageshow', event => {
    if (event.persisted) { isLeaving = false; openEventStream(); poll(); setTimeout(() => animation(performance.now()), 50); }
  });
  setInterval(poll, 1000);
  setInterval(async () => {
    if (isLeaving) return;
    try { await fetch('/api/heartbeat', { method: 'POST', headers: { 'X-Fokus-Token': token, 'Content-Type': 'application/json' }, body: JSON.stringify({ clientId }), cache: 'no-store' }); }
    catch { /* state polling handles visible connection feedback */ }
  }, 3000);
  setInterval(() => { if (notesDirty && connected && !actionCount) flushNotes(); }, 4000);
  function animation(now) {
    if (isLeaving) return;
    const updateDetails = now - lastRenderTime >= 120;
    if (updateDetails) lastRenderTime = now;
    const visibleTimer = activeView === 'timer' && !document.hidden;
    if (visibleTimer && (updateDetails || state?.timer.running)) renderClock(updateDetails);
    setTimeout(() => animation(performance.now()), visibleTimer && state?.timer.running ? 40 : 600);
  }
  poll();
  loadWindowState();
  openEventStream();
  setTimeout(() => animation(performance.now()), 50);
})();
