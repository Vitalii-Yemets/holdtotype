const fs = require("fs");
const path = require("path");
const { JSDOM } = require("jsdom");

const html = fs.readFileSync(path.join(__dirname, "page.html"), "utf8");
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const EVIL_FILE = 'q4" data-evil="1.gguf';
function meterMoves(d, id) {
  const bars = [...d.querySelectorAll(`#${id} i`)];
  if (!bars.length) return false;
  return bars.some((b) => b.classList.contains("on"));
}
function searchFinds(w, d, needle) {
  const hits = w.searchMatches(needle.toLowerCase());
  return hits.some((el) => el.closest("#p-help"));
}

let llmState = {
  installed: [{ file: "model.gguf", size: 4929, active: true, loaded: true }],
  downloads: [],
  ram: 16384,
  ram_free: 9000,
};

const dom = new JSDOM(html, {
  runScripts: "dangerously",
  beforeParse(window) {
    window.appLLM = async () => JSON.stringify(llmState);
    let micBadge = "Realtek";
    let micFails = false;
    let ruState = "ready";
    let otherState = "ready";
    let remote = false;
    window.micSelectCalls = 0;
    window.setMicFails = (v) => { micFails = v; };
    window.setModelStates = (ru, other) => { ruState = ru; otherState = other; };
    window.setRemote = (v) => { remote = v; };
    let sttBroken = false, whisperNow = false;
    window.setSttDown = (broken, whisper) => { sttBroken = broken; whisperNow = whisper; };
    let lastAt = 0;
    window.setLastAt = (v) => { lastAt = v; };
    let backendErr = "";
    window.setBackendErr = (v) => { backendErr = v; };
    window.retryCalls = 0;
    window.appRetryBackend = async () => { window.retryCalls++; backendErr = ""; };
    window.autorunCalls = [];
    window.wizardDone = 0;
    let autorunNow = false;
    window.setAutorunNow = (v) => { autorunNow = v; };
    window.appAutorun = async () => autorunNow;
    window.appSetAutorun = async (on) => { window.autorunCalls.push(on); autorunNow = on; return on; };
    let engineReady = true;
    window.setReady = (v) => { engineReady = v; };
    window.appWizardDone = async () => { window.wizardDone++; };
    const postFields = () => {
      const act = llmState.installed.find(m => m.active);
      return { post_on: !window.lastSaveForm || window.lastSaveForm.post_enabled !== false,
        post_model: act ? act.file.replace(/\.gguf$/, "") : "", post_size: act ? act.size : 0,
        post_installed: llmState.installed.length, post_remote: false, post_prompts: 0 };
    };
    window.removeLLMByHand = (f) => { llmState.installed = llmState.installed.filter(m => m.file !== f); };
    window.appState = async () =>
      JSON.stringify({ ...postFields(), subtitles: window.subsState, subs_tr: window.subsTr, subs_place: window.subsPlace, hotkey: "ctrl+win", mic: "Realtek", engine: "sherpa · gigaam-v3", llm: "model.gguf",
        ram: "8000 MB free", last: "hello", last_meta: "just now · 5 characters", ready: engineReady, status: "Ready",
        status_line: "Ready · gigaam-v3 + ggml-small.bin · 7.8 GB free",
        active_model: "GigaAM v3", active_state: ruState, active_lang: "RU",
        assigned: [
          { model: "GigaAM v3", langs: "RU", state: ruState, current: true },
          { model: "Small", langs: "Detect itself, EN", state: otherState, current: false },
        ],
        installed_models: ["Small", "my-model"],
        loaded_now: "GigaAM v3",
        llm_ok: true, mic_ok: true, last_at: lastAt, last_app: "chrome.exe",
        remote: remote, backend_err: backendErr, post_err: postErr,
        stt_broken: sttBroken, whisper_now: whisperNow,
        enabled: true, autostart: false, disk_mb: 3400, ram_mb: 16384, ram_free_mb: 9000,
        stats: window.statsCard(),
        badges: { mic: micBadge, models: "2", system: "" } });
    const sDay = (k) => { const p = k.split("-").map(Number); return new Date(p[0], p[1] - 1, p[2]); };
    const sKey = (t) => t.getFullYear() + "-" + String(t.getMonth() + 1).padStart(2, "0") + "-" + String(t.getDate()).padStart(2, "0");
    const sAdd = (t, n) => new Date(t.getFullYear(), t.getMonth(), t.getDate() + n);
    const STATS_TODAY = "2026-11-22", STATS_FIRST = "2026-06-09";
    const statsDayOf = (k) => {
      const back = Math.round((sDay(STATS_TODAY) - sDay(k)) / 864e5);
      if (k < STATS_FIRST || back < 0) return { words: 0, dictations: 0 };
      if (back < 30) { const i = 29 - back; return i === 3 ? { words: 0, dictations: 0 } : { words: 100 * (i + 1), dictations: i + 1 }; }
      return sDay(k).getDay() === 0 ? { words: 0, dictations: 0 } : { words: 50, dictations: 1 };
    };
    const STATS_LEN = { w: 7, m: 30, q: 90, h: 180, y: 365 };
    const statsChoice = (period, from, to) => {
      period = String(period || "").trim().toLowerCase();
      if (!STATS_LEN[period] && period !== "all" && period !== "custom") period = "m";
      const ok = (s) => /^\d{4}-\d{2}-\d{2}$/.test(s || "") && sKey(sDay(s)) === s;
      if (!ok(from) || !ok(to)) return { period: period === "custom" ? "m" : period, from: "", to: "" };
      return from > to ? { period, from: to, to: from } : { period, from, to };
    };
    window.statsRequests = [];
    window.statsPeriodOf = (period, from, to, empty) => {
      const c = statsChoice(period, from, to);
      const today = sDay(STATS_TODAY);
      let a = sAdd(today, 1 - (STATS_LEN[c.period] || 0)), b = today;
      if (c.period === "all") a = sDay(empty ? STATS_TODAY : STATS_FIRST);
      if (c.period === "custom") { a = sDay(c.from); b = sDay(c.to); if (b > today) b = today; if (a > b) a = b; }
      const days = Math.round((b - a) / 864e5) + 1;
      const unit = c.period === "all" ? "month" : days <= 31 ? "day" : days <= 186 ? "week" : "month";
      const bars = [];
      let words = 0, dictations = 0;
      for (let t = a, end = sAdd(a, -1); t <= b; t = sAdd(t, 1)) {
        if (t > end) {
          end = unit === "day" ? t : unit === "week" ? sAdd(t, (7 - t.getDay()) % 7) : new Date(t.getFullYear(), t.getMonth() + 1, 0);
          if (end > b) end = b;
          bars.push({ from: sKey(t), to: sKey(end), words: 0, dictations: 0 });
        }
        const d = empty ? { words: 0, dictations: 0 } : statsDayOf(sKey(t));
        bars[bars.length - 1].words += d.words; bars[bars.length - 1].dictations += d.dictations;
        words += d.words; dictations += d.dictations;
      }
      const hasToday = !empty && sKey(b) === STATS_TODAY;
      return {
        key: c.period, unit, from: sKey(a), to: sKey(b), bars, words, dictations, speech_ms: hasToday ? 60000 * 7 : 0, today_words: empty ? 0 : 3000,
        langs: empty ? [] : [{ code: "ru", words: 2 }, { code: "en", words: 1 }],
        apps: empty ? [] : [{ name: "Telegram Desktop", words: 6 }, { name: "Google Chrome", words: 3 }, { name: "", words: 1, other: true }],
        models: empty ? [] : [{ key: "nemotron-3.5", name: "Nemotron 3.5", dictations: 4, wait_ms: 1200 }, { key: "large-v3-turbo-q5_0", name: "Whisper Large v3 Turbo (q5)", dictations: 2, wait_ms: 3600 }],
        subs_ms: !empty && c.period === "m" ? 400 * 60000 : 0, tr_ms: !empty && c.period === "m" ? 310 * 60000 : 0,
        pairs: !empty && c.period === "m" ? [{ from: "en", to: "ru", ms: 250 * 60000 }, { from: "de", to: "ru", ms: 60 * 60000 }] : [],
      };
    };
    window.statsFull = () => ({ empty: false });
    window.statsEmpty = () => ({ empty: true });
    window.statsCard = () => {
      const f = window.lastSaveForm || {};
      const empty = window.statsReport.empty;
      const p = window.statsPeriodOf(f.stats_period || "m", f.stats_from, f.stats_to, empty);
      return { any: !empty, today: STATS_TODAY, today_words: empty ? 0 : 3000, today_dictations: empty ? 0 : 30, period: p.key, unit: p.unit, from: p.from, to: p.to, words: p.words, dictations: p.dictations, speech_ms: p.speech_ms, bars: p.bars };
    };
    window.statsReport = window.statsEmpty();
    window.statsResets = 0;
    window.appStats = async (period, from, to) => {
      window.statsRequests.push([period, from, to]);
      const empty = window.statsReport.empty;
      return JSON.stringify({ empty, today: STATS_TODAY, first: empty ? STATS_TODAY : STATS_FIRST, period: window.statsPeriodOf(period, from, to, empty) });
    };
    window.appStatsReset = async () => { window.statsResets++; window.statsReport = window.statsEmpty(); };
    let modelStates = { base: "absent", small: "active", "medium-q5_0": "absent", "gigaam-v3": "absent", "nemotron-3.5": "absent", "moonshine-uk": "absent" };
    const modelErrs = {};
    const modelPcts = {};
    window.setDlPct = (id, pct) => { modelPcts[id] = pct; };
    window.dlCalls = [];
    window.cancelCalls = [];
    window.appModelDl = async (id) => { window.dlCalls.push(id); modelStates[id] = "downloading"; delete modelErrs[id]; };
    window.finishDl = (id) => { modelStates[id] = "installed"; };
    window.failDl = (id, why) => { modelStates[id] = "absent"; modelErrs[id] = why; };
    window.setModelState = (id, st) => { modelStates[id] = st; };
    window.appModelCancel = async (id) => { window.cancelCalls.push(id); modelStates[id] = "absent"; return true; };
    window.unloadCalls = 0;
    window.appUnloadEngines = async () => { window.unloadCalls++; };
    window.unloadRecCalls = 0;
    window.appUnloadRecognition = async () => { window.unloadRecCalls++; };
    window.histAimed = [];
    window.appHistoryAim = async (at) => { window.histAimed.push(at); return JSON.stringify({ ok: true, text: "click the field to paste into" }); };
    window.histDeleted = [];
    window.appHistoryDelete = async (at) => { window.histDeleted.push(at); histItems = histItems.filter(h => h.at !== at); };
    window.appOpenApps = async () => JSON.stringify([
      { exe: "chrome.exe", title: "Inbox — Google Chrome" },
      { exe: "keepass.exe", title: "Database.kdbx — KeePass" },
      { exe: "Telegram.exe", title: "Telegram (12)" },
    ]);
    window.postKeys = [];
    let postKeySet = false;
    let postErr = "";
    window.setPostErr = (v) => { postErr = v; };
    window.postTests = [];
    let postTestOK = true;
    window.setPostTestOK = (v) => { postTestOK = v; };
    window.appPostTest = async (url, model, key, timeout) => {
      window.postTests.push([url, model, key, timeout]);
      if(!postTestOK){
        postErr = "no credits left";
        return JSON.stringify({ ok: false, severity: "error", message: "no credits left" });
      }
      postErr = "";
      return JSON.stringify({ ok: true, severity: "ok", message: "The server answered" });
    };
    window.appSetPostKey = async (k) => { window.postKeys.push(k); postKeySet = !!k; return JSON.stringify({ ok: true, severity: "ok", message: "Saved" }); };
    window.appPostKeySet = async () => postKeySet;
    window.folderOpens = 0;
    window.appOpenModelsFolder = () => { window.folderOpens++; };
    window.linkOpens = [];
    window.appModelLink = (id) => { window.linkOpens.push(id); };
    window.appModels = async () =>
      JSON.stringify([
        { id: "base", name: "Base", desc: "fast", size: 142, state: modelStates.base, err: modelErrs.base, pct: 12, engine: "whisper", langs: "*", auto: true, translate: true, speed: 5, accuracy: 2 },
        { id: "small", name: "Small", desc: "balanced", size: 466, ram: 921, state: modelStates.small, engine: "whisper", langs: "*", auto: true, translate: true, serves: ["auto"], loaded: true, speed: 3, accuracy: 3 },
        { id: "medium-q5_0", name: "Medium (q5)", desc: "recommended", size: 539, state: modelStates["medium-q5_0"], err: modelErrs["medium-q5_0"], pct: 5, engine: "whisper", langs: "*", auto: true, translate: true, speed: 2, accuracy: 4 },
        { id: "gigaam-v3", name: "GigaAM v3", desc: "russian", size: 232, state: modelStates["gigaam-v3"], err: modelErrs["gigaam-v3"], pct: modelPcts["gigaam-v3"] || 5, engine: "sherpa", langs: "ru", punct: true, serves: ["ru"], speed: 5, accuracy: 5 },
        { id: "nemotron-3.5", name: "Nemotron 3.5", desc: "streaming", size: 651, state: modelStates["nemotron-3.5"], err: modelErrs["nemotron-3.5"], pct: modelPcts["nemotron-3.5"] || 0, engine: "stream", langs: "ar,bg,cs,da,de,el,en,es,et,fi,fr,he,hi,hr,hu,it,ja,ko,lt,lv,mt,nb,nl,nn,pl,pt,ro,ru,sk,sl,sv,th,tr,uk,vi,zh", auto: true, punct: true, speed: 3, accuracy: 5 },
        { id: "moonshine-uk", name: "Moonshine Base uk", desc: "ukrainian", size: 135, state: modelStates["moonshine-uk"], engine: "sherpa", langs: "uk", manual: true, link: "https://example.com/moonshine", speed: 5, accuracy: 3 },
        { id: "local:my-model", name: "my-model", desc: "found in the models folder", size: 900, state: "installed", engine: "whisper", langs: "*", custom: true },
      ]);
    window.appLLMSearch = async () =>
      JSON.stringify({ repos: [{ id: "org/Repo-GGUF", downloads: 1234, updated: "2026-01-01" }] });
    window.appLLMFiles = async () =>
      JSON.stringify({ files: [{ file: EVIL_FILE, size: 4000, fit: "ok", need: 6166 }, { file: "q8.gguf", size: 9000, fit: "bad", need: 13000 }] });
    window.llmUnloads = 0;
    window.appLLMUnload = async () => {
      window.llmUnloads++;
      llmState.installed.forEach(m => { m.loaded = false; });
    };
    window.llmDeleted = [];
    window.appLLMDel = async (f) => {
      window.llmDeleted.push(f);
      llmState = { installed: llmState.installed.filter(m => m.file !== f), downloads: [], ram: 16384, ram_free: 9000 };
      return "deleted";
    };
    window.appAdvise = async () => JSON.stringify({
      primary: "gigaam-v3", companion: "small", text: "I recommend GigaAM v3.", ram: "8000 MB free",
      need: 232,
      plan: [
        { id: "gigaam-v3", name: "GigaAM v3", size: 232, installed: false },
        { id: "small", name: "Small", size: 466, installed: true },
      ],
    });
    for (const name of [
      "appLLMDlFile", "appLLMTest", "appHFPage", "appHFHome", "appRepoLink",
      "appAuthorLink", "appReload", "appDepLink",
      "appPreviewSound", "appMin", "appClose",
      "appReady", "appJSError",
    ]) {
      window[name] = () => {};
    }
    window.updTabs = [];
    window.appDoUpdate = (tab) => { window.updTabs.push(tab); };
    window.widthCalls = [];
    window.appWindowWidth = async (w) => { window.widthCalls.push(w); return JSON.stringify({ prev: 700, width: w }); };
    window.mailOpens = 0;
    window.mailCopies = 0;
    window.issuesOpens = 0;
    window.appMailLink = () => { window.mailOpens++; };
    window.appIssuesLink = () => { window.issuesOpens++; };
    window.repoOpens = 0;
    window.appRepoLink = () => { window.repoOpens++; };
    window.appMailCopy = async () => { window.mailCopies++; return JSON.stringify({ ok: true, severity: "ok", message: "Copied" }); };
    window.captureCalls = 0;
    window.appCapture = () => { window.captureCalls++; };
    window.appCaptureCombo = () => { window.captureCalls++; };
    window.subsCalls = [];
    window.subsState = { phase: "off" };
    window.subsTr = { choice: "fast", missing: "packs", pair: "", model: { name: "Gemma 3 4B", state: "absent", size: 2374, fits: true }, fast: { exe: true, pairs: [], offer: [], used: 0 } };
    window.subsPlace = { position: "bottom", custom: {} };
    window.trCalls = [];
    window.appTrModel = async (action) => { window.trCalls.push(action); return action === "delete" ? "Deleted" : ""; };
    window.fastCalls = [];
    window.appFastPack = async (action, pair) => { window.fastCalls.push(action + ":" + pair); return action === "remove" ? "Deleted" : ""; };
    window.appSubtitles = (action) => {
      window.subsCalls.push(action);
      window.subsState = action === "start" ? { phase: "loading", mode: "live", model: "Nemotron 3.5", lang: "en" } : { phase: "off" };
    };
    window.subsModels = {
      en: { lang: "en", id: "nemotron-3.5", name: "Nemotron 3.5", engine: "stream", mode: "live", installed: true, whisper: false, remote: false },
      de: { lang: "de", id: "medium-q5_0", name: "Whisper Medium (q5)", engine: "whisper", mode: "phrases", installed: true, whisper: true, remote: false },
      fr: { lang: "fr", id: "canary-180m", name: "Canary 180M Flash", engine: "sherpa", mode: "phrases", installed: false, whisper: false, remote: false },
      es: { lang: "es", id: "medium-q5_0", name: "Whisper Medium (q5)", engine: "whisper", mode: "phrases", installed: true, whisper: true, remote: true },
    };
    window.appSubtitlesModel = async (lang) => JSON.stringify(window.subsModels[lang] || { lang, id: "parakeet-v3", name: "Parakeet TDT 0.6B v3", engine: "sherpa", mode: "phrases", installed: true, whisper: false, remote: false });
    window.transcriptOpens = 0;
    window.appOpenTranscripts = () => { window.transcriptOpens++; };
    window.dragCalls = 0;
    window.appDrag = () => { window.dragCalls++; };
    window.resizeCalls = 0;
    window.maximized = false;
    window.resizeEdges = [];
    window.appResizeEdge = (edge) => { window.resizeCalls++; window.resizeEdges.push(edge); };
    window.appMaxRestore = async () => { window.maximized = !window.maximized; return window.maximized; };
    window.appMaximized = async () => window.maximized;
    window.saveCalls = 0;
    window.saveForms = [];
    window.lastSave = {};
    window.appSave = async (json) => {
      window.saveCalls++;
      const f = JSON.parse(json);
      micBadge = f.mic_device_name ? f.mic_device_name.split(" ")[0] : "Realtek";
      const message = Number(f.server_port) === 8910 ? "Saved" : "Restarting the recognizer…";
      window.lastSaveForm = f;
      if (window.subsPlace && f.subtitles_position) window.subsPlace = { ...window.subsPlace, position: f.subtitles_position };
      if (window.subsPlace && f.subtitles_custom) window.subsPlace = { ...window.subsPlace, custom: f.subtitles_custom };
      const keys = Object.values(f.lang_hotkeys || {});
      if (f.subtitles_hotkey) keys.push(f.subtitles_hotkey);
      if (keys.includes(f.hotkey) || new Set(keys).size !== keys.length) {
        window.lastSave = { ok: false, severity: "error", message: "The \"" + f.hotkey + "\" shortcut is assigned twice" };
        return JSON.stringify(window.lastSave);
      }
      window.saveForms.push(f);
      window.lastSave = { ok: true, severity: "ok", message };
      return JSON.stringify(window.lastSave);
    };
    let histItems = [{ at: 1700000000000, text: "выложи на GitHub", app: "chrome.exe" }, { at: 1699999000000, text: "привет команде", app: "Telegram.exe" }];
    window.histQueries = [];
    window.histCopied = [];
    window.appHistory = async (q) => { window.histQueries.push(q); return JSON.stringify(histItems.filter(i => !q || i.text.includes(q) || i.app.includes(q))); };
    window.appHistoryClear = async () => { histItems = []; };
    window.copyFails = false;
    window.setCopyFails = (v) => { window.copyFails = v; };
    window.appHistoryCopy = async (at) => { window.histCopied.push(at);
      return JSON.stringify(window.copyFails ? { ok: false, text: "Could not copy: clipboard busy" } : { ok: true, text: "Copied" }); };
    window.lastCopied = 0;
    window.appCopyLast = async () => { window.lastCopied++;
      return JSON.stringify(window.copyFails ? { ok: false, text: "Could not copy: clipboard busy" } : { ok: true, text: "Copied" }); };
    window.histInserted = [];
    window.appHistoryInsert = async (at) => { window.histInserted.push(at); return JSON.stringify({ ok: true, text: "pasted into “Editor”" }); };
    window.modelChecks = 0;
    window.appCheckModels = async () => { window.modelChecks++; return JSON.stringify({ ok: false, text: "Damaged files: Small (ggml-small.bin)", rows: [] }); };
    window.listsExported = [];
    window.appListsExport = async (payload) => { window.listsExported.push(JSON.parse(payload)); return JSON.stringify({ ok: true, text: "saved to lists.json" }); };
    window.listsImported = [];
    window.appListsImport = async (payload) => {
      window.listsImported.push(JSON.parse(payload));
      return JSON.stringify({ ok: true, text: "added: 2, skipped: 0",
        replacements: [{ id: "r1", from: "git hub", to: "GitHub", whole: true, match_case: false }],
        commands: [{ id: "c1", phrase: "новая строка", action: "newline", text: "" }] });
    };
    window.micChecks = 0;
    window.appMicCheck = async () => { window.micChecks++; return JSON.stringify({ verdict: "quiet", text: "Too quiet: peak -32 dB", peak_db: -32, voice: 0.8, clip: 0 }); };
    window.delCalls = [];
    window.appModelDel = async (id, force) => { window.delCalls.push([id, force]); if(force) modelStates[id] = "absent"; return "ok"; };
    window.appMics = async () =>
      JSON.stringify([
        { id: "dev1", name: "Headset (USB)", default: false },
        { id: "dev2", name: "Webcam microphone", default: false },
      ]);
    window.appMicLevel = async () => 0.42;
    window.appMicSelect = async () => {
      window.micSelectCalls++;
      if(micFails) return JSON.stringify({ ok: false, severity: "error", message: "Microphone busy" });
      return JSON.stringify({ ok: true, severity: "ok" });
    };
    window.appUpdateStatus = async () => JSON.stringify({ current: "0.0.0", latest: "", url: "" });
    window.appCheckUpdate = async () => JSON.stringify({ current: "0.0.0", latest: "v0.0.0", newer: false });
  },
});

const w = dom.window;
const d = w.document;
const failures = [];

function check(name, actual, expected) {
  const ok = JSON.stringify(actual) === JSON.stringify(expected);
  console.log(`${ok ? "PASS" : "FAIL"}  ${name}${ok ? "" : ` (got ${JSON.stringify(actual)}, want ${JSON.stringify(expected)})`}`);
  if (!ok) failures.push(name);
}

(async () => {
  const errors = [];
  w.addEventListener("error", (e) => errors.push(e.message));
  await sleep(500);

  check("page script executed", d.getElementById("ver").textContent, "0.0.0-test");
  check("an ordinary start says nothing about an update", d.getElementById("st_saved").textContent.includes("Updated"), false);

  const tab = (p) => d.querySelector(`.nav[data-p="${p}"]`).click();
  const shown = (p) => d.getElementById(`p-${p}`).classList.contains("active");

  check("opens on the status screen", shown("state"), true);
  check("status hotkey shown", d.getElementById("state_hotkey").textContent, "ctrl+win");
  for (const id of ["hotkey"]) {
    const el = d.getElementById(id);
    check("the " + id + " shortcut is one control, not a chip beside a button", el.tagName, "BUTTON");
    check("and " + id + " says what pressing it does", !!el.dataset.tip, true);
    const before = w.captureCalls;
    el.click();
    check("and pressing " + id + " asks for a new combination", w.captureCalls > before, true);
  }
  check("no separate set button is left beside them", [...d.querySelectorAll("[id60_set]")].map(e=>e.id), []);
  check("the summary says it is ready", d.getElementById("state_hero_title").textContent, "Ready to dictate");
  check("quick settings are five cards", d.querySelectorAll("#state_quick .stcard").length, 5);
  check("the first names the microphone", d.querySelector("#state_quick .stcard .stval span").textContent, "Realtek");
  check("every card offers a way to its own tab", d.querySelectorAll("#state_quick .stcard .iconbtn.stgo").length, 5);
  check("the models block holds recognition and post-processing", d.querySelectorAll("#state_models .stcard").length, 2);
  check("the working model is badged", d.querySelector("#state_models .stbdg").textContent, "active");
  check("memory is summed up in its own plate", d.getElementById("state_mem_title").textContent, "8.8 GB free of 16");
  check("and it says what sits in memory", d.getElementById("state_mem_sub").textContent.includes("GigaAM v3"), true);
  check("the update plate names the version", d.getElementById("state_upd_title").textContent, "Version 0.0.0-test");
  check("and marks it as the latest with a badge", d.getElementById("state_upd_badge").textContent, "latest");
  const statsCardShown = () => [d.getElementById("state_stats_empty").style.display, d.getElementById("state_stats_figs").style.display];
  check("the statistics card stands right after the update and memory plates", d.getElementById("state_stats").previousElementSibling.className, "stpair");
  check("before the first dictation it says what will appear there", statsCardShown(), ["", "none"]);
  check("its arrow leads to the statistics tab", d.querySelector("#state_stats .sthead .iconbtn.stgo").dataset.goto, "stats");
  const histSw = d.getElementById("history");
  histSw.checked = true; histSw.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);
  w.statsReport = w.statsFull();
  await w.refreshState(); await sleep(50);
  check("after dictations the card shows its three figures", statsCardShown(), ["none", ""]);
  check("today in words and dictations", [d.getElementById("state_stats_today").textContent, d.getElementById("state_stats_today_u").textContent], ["3,000 words", "30 dictations"]);
  check("the chosen period under its own name, a month by default", [d.getElementById("state_stats_per").textContent, d.getElementById("state_stats_words").textContent, d.getElementById("state_stats_words_u").textContent], ["Past month", "46,100 words", "461 dictations"]);
  check("and the time saved in it at the typing speed", [d.querySelector("#state_stats_figs .statfig:nth-child(3) .statk").textContent, d.getElementById("state_stats_saved").textContent, d.getElementById("state_stats_saved_u").textContent].map((s) => s.replace(/[\u00a0\u202f]/g, " ")), ["S_STATS_F_SAVED", "≈ 19 h 6 min", "at 40 words a minute"].map((s) => s.replace(/[\u00a0\u202f]/g, " ")));
  check("the header holds the seven period chips of the tab, the month on", [[...d.querySelectorAll("#state_stats_chips .statchip")].map((b) => b.dataset.v + (b.classList.contains("on") ? "*" : "")), d.getElementById("state_stats_chips").getAttribute("role"), d.getElementById("state_stats_chips").style.display], [["w", "m*", "q", "h", "y", "all", "custom"], "radiogroup", ""]);
  check("the chips are compact in the header", [html.includes(".sthchips .cmdchip.appchip.statchip{font-size:11.5px;padding:2px 6px;line-height:1.35}"), html.includes(".sthchips{flex:none;flex-wrap:nowrap;gap:5px}"), html.includes(".ststats .sthead.wrap .sthchips{order:3;flex:1 1 100%;flex-wrap:wrap}")], [true, true, true]);
  const miniCols = [...d.querySelectorAll("#state_stats_chart .statcol")];
  check("under the figures the chart of the month, today highlighted, without guide or dates", [miniCols.length, miniCols[29].classList.contains("cur"), d.querySelectorAll("#state_stats_chart .statcol.cur").length, d.querySelectorAll("#state_stats_chart .statguide").length, d.querySelectorAll("#state_stats_chart .statdates").length, miniCols[0].dataset.tip], [30, true, 1, 0, 0, "October 24: 100 words"]);
  check("the card's chart spans the card and its bars are capped", [html.includes(".statchart.statmini{grid-column:1/-1;margin-top:2px;--axis:0px}"), html.includes(".statmini .statplot{height:44px}"), html.includes(".statcol i{display:block;flex:none;width:var(--bw,100%);")], [true, true, true]);
  histSw.checked = false; histSw.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);
  check("the card stays with the history switched off", [d.getElementById("state_stats").style.display, statsCardShown()], ["", ["none", ""]]);
  histSw.checked = true; histSw.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(500);
  check("status screen meter follows the microphone", meterMoves(d, "state_mic_bar"), true);
  check("the status meter is drawn as bars", d.querySelectorAll("#state_mic_bar i").length, 7);
  const micCard = d.querySelector("#state_quick .stcard");
  check("and the whole name waits under the pointer", micCard.querySelector(".stval span").dataset.tip, "Realtek");
  w.showTip(micCard.querySelector(".stval span"));
  check("the hint shows what it was given", d.getElementById("tip").textContent, "Realtek");
  check("and it is dressed like the rest of the window", d.getElementById("tip").classList.contains("on"), true);
  w.hideTip();
  check("it goes away when the pointer leaves", d.getElementById("tip").classList.contains("on"), false);
  const micBar = d.getElementById("state_mic_bar");
  const lit = (el) => [...el.querySelectorAll("i")].filter(b=>b.classList.contains("on")).length;
  const settle = (el, lvl) => { for (let i = 0; i < 14; i++) w.paintMeter(el, lvl); };
  settle(micBar, 0.005);
  check("a quiet room leaves the meter dark", lit(micBar), 0);
  w.paintMeter(micBar, 0.6);
  check("a loud phrase lights it up", lit(micBar), micBar.querySelectorAll("i").length);
  check("silence never leaves the floor", w.micHeard(0.004), 0);
  check("room noise barely stirs it", w.micHeard(0.012) < 0.2, true);
  check("a quiet voice already shows", w.micHeard(0.05) > 0.35, true);
  check("an ordinary one reaches the middle", w.micHeard(0.15) > 0.7, true);
  check("a loud one nearly fills the meter", w.micHeard(0.5) > 0.85, true);
  check("the status meter is told to fill its card", micBar.classList.contains("grow"), true);
  Object.defineProperty(micBar, "clientWidth", { value: 200, configurable: true });
  settle(micBar, 0.05);
  check("a wider card gets more bars, not wider ones", micBar.querySelectorAll("i").length, 33);
  check("the meter fills to the loudness instead of drawing a wave", lit(micBar), Math.round(w.micHeard(0.05) * 33));
  check("and what is lit is one run from the left", [...micBar.querySelectorAll("i")].findIndex(b=>!b.classList.contains("on")), lit(micBar));
  const held = lit(micBar);
  w.paintMeter(micBar, 0);
  check("it lets go slowly rather than blinking out", lit(micBar) > 0 && lit(micBar) < held, true);
  settle(micBar, 0);
  check("and goes dark when the room falls quiet", lit(micBar), 0);
  Object.defineProperty(micBar, "clientWidth", { value: 60, configurable: true });
  w.paintMeter(micBar, 0.3);
  check("a narrower card gives the bars back", micBar.querySelectorAll("i").length, 10);
  const rowBar = d.getElementById("mic_bar");
  check("the meter on the microphone screen fills its row too", rowBar.classList.contains("grow"), true);
  check("and its row is the one marked for it", rowBar.closest(".row").classList.contains("lvlrow"), true);
  check("the word for a quiet room stands before the meter, not after it", [...rowBar.closest(".row").children].map(el=>el.id || el.tagName.toLowerCase()), ["label", "mic_hint", "mic_bar"]);
  Object.defineProperty(rowBar, "clientWidth", { value: 320, configurable: true });
  w.paintMeter(rowBar, 0.05);
  check("so it counts its own segments as well", rowBar.querySelectorAll("i").length, 53);
  for (const edge of ["t", "b", "l", "r", "tl", "tr", "bl", "br"]) {
    d.querySelector(".rsz." + edge).dispatchEvent(new w.MouseEvent("mousedown", { button: 0, bubbles: true }));
  }
  check("every edge and corner asks the window to resize", w.resizeCalls, 8);
  check("and each asks for its own direction", w.resizeEdges, [12, 15, 10, 11, 13, 14, 16, 17]);
  d.getElementById("cap_max").click();
  await sleep(150);
  check("the button fills the screen", w.maximized, true);
  check("and turns into a restore button", d.getElementById("cap_max").title, "Back to the previous size");
  d.getElementById("cap_max").click();
  await sleep(150);
  check("pressing it again gives the size back", w.maximized, false);
  check("status bar names both models", d.getElementById("st_main").textContent, "Ready · gigaam-v3 + ggml-small.bin · 7.8 GB free");
  check("sidebar badges filled", [d.getElementById("badge_mic").textContent, d.getElementById("badge_models").textContent], ["Realtek", "2"]);
  check("status bar led lit", d.getElementById("st_led").classList.contains("on"), true);
  check("post-processing carries its own on-off badge", d.querySelectorAll("#state_models .stcard")[1].querySelector(".stbdg").textContent, "on");
  check("the models badge explains itself", d.getElementById("badge_models").dataset.tip, "Installed models");
  check("icon buttons carry a name for screen readers", d.getElementById("mic_refresh").getAttribute("aria-label"), "S_MIC_REFRESH");
  check("and the same words are the hover hint", d.getElementById("mic_refresh").dataset.tip, "S_MIC_REFRESH");
  check("the browser's own tooltip is out of the way", d.getElementById("mic_refresh").hasAttribute("title"), false);
  check("the open section is announced", d.querySelector(".nav[data-p=state]").getAttribute("aria-selected"), "true");

  tab("system"); await sleep(200);
  const themeSel = d.getElementById("theme");
  const skinSel = d.getElementById("skin");
  check("design and colour are two separate choices", [!!skinSel, !!themeSel], [true, true]);
  check("seven designs are offered, in the agreed order", [...skinSel.options].map(o=>o.value), ["editor", "fluent", "studio", "soft", "paper", "neon", "terminal"]);
  check("the terminal closes the list", [...skinSel.options].slice(-1).map(o=>o.value), ["terminal"]);
  for (const light of ["soft", "paper"]) {
    w.applyThemeVars(light);
    const root = d.documentElement.style;
    const lum = (v) => { const h = v.trim().replace("#",""); return 0.2126*parseInt(h.slice(0,2),16) + 0.7152*parseInt(h.slice(2,4),16) + 0.0722*parseInt(h.slice(4,6),16); };
    check(`the ${light} design paints a light ground`, lum(root.getPropertyValue("--bg")) > 140, true);
    check(`and writes on it in dark ink`, lum(root.getPropertyValue("--green")) < 110, true);
    check(`and asks for no halo`, [root.getPropertyValue("--glow"), root.getPropertyValue("--higlow"), root.getPropertyValue("--amberglow"), root.getPropertyValue("--badglow")], ["none", "none", "none", "none"]);
    check(`and tells the system controls it is light`, root.getPropertyValue("--scheme"), "light");
    check(`and no scanlines`, root.getPropertyValue("--scan"), "0");
    check(`and still fills in the warning surfaces`, /^#[0-9a-f]{6}$/.test(root.getPropertyValue("--badbg").trim()), true);
  }
  w.applyThemeVars("terminal:green");
  check("the colours are the terminal's four", [...themeSel.options].map(o=>o.value), ["green", "amber", "blue", "pink"]);
  check("the terminal design is the one in use", [skinSel.value, themeSel.value], ["terminal", "green"]);
  check("every colour has a swatch", d.querySelectorAll("#theme_swatches .swatch").length, 4);
  check("the swatch of the current colour is marked", d.querySelector("#theme_swatches .swatch.on").dataset.theme, "green");

  d.querySelector('#theme_swatches .swatch[data-theme="amber"]').click();
  await sleep(200);
  check("picking a swatch picks the colour", themeSel.value, "amber");
  check("the window repaints at once", d.documentElement.style.getPropertyValue("--green"), "#ff9e2c");
  check("and the warning colour comes with it", d.documentElement.style.getPropertyValue("--amber"), "#ffd24a");
  check("the design stays the terminal one", d.documentElement.style.getPropertyValue("--font").includes("Consolas"), true);

  skinSel.value = "editor";
  skinSel.dispatchEvent(new w.Event("change", { bubbles: true }));
  await sleep(200);
  check("every design keeps the terminal face", d.documentElement.style.getPropertyValue("--font").includes("IBM Plex Mono"), true);
  check("and its own corners", d.documentElement.style.getPropertyValue("--r"), "8px");
  check("buttons and fields take the editor radius outright", [d.documentElement.style.getPropertyValue("--btnr"), d.documentElement.style.getPropertyValue("--fieldr")], ["6px", "6px"]);
  check("the switch fills with the editor blue when on", [d.documentElement.style.getPropertyValue("--swonbg"), d.documentElement.style.getPropertyValue("--swknob")], ["#2f81c8", "#ffffff"]);
  check("with rounder dots and pill badges, as the editor draws them", [d.documentElement.style.getPropertyValue("--dotr"), d.documentElement.style.getPropertyValue("--badger")], ["50%", "6px"]);
  check("its secondary buttons sit on the editor grey", d.documentElement.style.getPropertyValue("--btn2bg"), "#262c34");
  check("and the focus ring is the editor blue", d.documentElement.style.getPropertyValue("--focus"), "#4fc1ff");
  check("and turns the halo off", d.documentElement.style.getPropertyValue("--glow"), "none");
  check("and its own colours, not the picked one", d.documentElement.style.getPropertyValue("--green"), "#d7dce2");
  check("with its accent kept apart from its text", d.documentElement.style.getPropertyValue("--hi"), "#4fc1ff");
  check("and no capitals shouted at the buttons", d.documentElement.style.getPropertyValue("--caps"), "none");
  check("controls take their height from the design", d.documentElement.style.getPropertyValue("--fieldpad"), "6px 11px");
  check("and one type size for every field", d.documentElement.style.getPropertyValue("--ctlfs"), "12.5px");
  check("down to the surfaces you type into", d.documentElement.style.getPropertyValue("--field"), "#161a1f");
  check("so the colour row steps aside", d.getElementById("colour_row").style.display, "none");

  skinSel.value = "terminal";
  skinSel.dispatchEvent(new w.Event("change", { bubbles: true }));
  await sleep(200);
  check("back on the terminal the colour row returns", d.getElementById("colour_row").style.display, "");
  check("with the colour that was picked", d.documentElement.style.getPropertyValue("--green"), "#ff9e2c");
  check("square corners", d.documentElement.style.getPropertyValue("--r"), "0px");
  check("and its own window border", d.documentElement.style.getPropertyValue("--wborder"), "1px solid #4a3018");
  check("the surfaces follow the colour too", d.documentElement.style.getPropertyValue("--field"), "#120c07");
  await sleep(700);
  check("both choices are written into the settings", w.saveForms.some(f=>f.theme === "amber" && f.skin === "terminal"), true);
  {
    const TH = w.eval("THEMES");
    const box = d.getElementById("skin_cards");
    const cards = () => [...box.querySelectorAll(".stlay")];
    const picks = () => cards().map((c) => c.querySelector("input"));
    const varOf = (vars, k) => (vars.match(new RegExp("(?:^|;)" + k + ":([^;]*)")) || [])[1];
    const onCards = () => cards().filter((c) => c.classList.contains("on")).map((c) => [c.dataset.v, c.querySelector("input").checked]);
    const key = (el, k) => el.dispatchEvent(new w.KeyboardEvent("keydown", { key: k, bubbles: true }));
    const term = () => box.querySelector('[data-v="terminal"] .dthumb').style.getPropertyValue("--green");
    check("the design is seven small cards in one radio group named by the row, and the list itself is hidden", [cards().length, box.getAttribute("role"), box.getAttribute("aria-label"), skinSel.hidden, cards().map((c) => c.dataset.v), cards().every((c) => !!c.querySelector(".dthumb") && c.querySelector("input").type === "radio" && c.querySelector("input").name === "skin_pick" && c.querySelector(".dname").textContent === skinSel.querySelector('option[value="' + c.dataset.v + '"]').textContent && c.querySelector("input").getAttribute("aria-label") === c.querySelector(".dname").textContent)], [7, "radiogroup", "S_SKIN", true, ["editor", "fluent", "studio", "soft", "paper", "neon", "terminal"], true]);
    check("the chosen card is the design in the list", onCards(), [["terminal", true]]);
    const others = cards().filter((c) => c.dataset.v !== "terminal");
    check("each picture wears the colours, corners and type size of its own design", others.map((c) => ["--bg", "--hi", "--cardr", "--fs"].map((k) => c.querySelector(".dthumb").style.getPropertyValue(k))), others.map((c) => ["--bg", "--hi", "--cardr", "--fs"].map((k) => varOf(TH[c.dataset.v].vars, k))));
    check("the terminal picture wears the colour picked for it", term(), varOf(TH["terminal:amber"].vars, "--green"));
    let changes = 0;
    const count = () => { changes++; };
    skinSel.addEventListener("change", count);
    cards()[5].click(); await sleep(250);
    check("a click on a card picks that design, tells the list and repaints the window at once", [skinSel.value, changes, d.documentElement.dataset.skin, d.documentElement.style.getPropertyValue("--bg"), onCards()], ["neon", 1, "neon", varOf(TH.neon.vars, "--bg"), [["neon", true]]]);
    await sleep(700);
    check("and the design is saved", w.lastSaveForm.skin, "neon");
    key(picks()[5], "ArrowRight"); await sleep(150);
    check("the right arrow moves the choice to the next card and its focus", [skinSel.value, d.activeElement === picks()[6], onCards()], ["terminal", true, [["terminal", true]]]);
    key(picks()[6], "ArrowRight"); await sleep(150);
    check("and from the last card round to the first", skinSel.value, "editor");
    key(picks()[0], "ArrowLeft"); await sleep(150);
    check("the left arrow goes back", skinSel.value, "terminal");
    d.querySelector('#theme_swatches .swatch[data-theme="blue"]').click(); await sleep(200);
    check("a new colour repaints the terminal picture", term(), varOf(TH["terminal:blue"].vars, "--green"));
    d.querySelector('#theme_swatches .swatch[data-theme="amber"]').click(); await sleep(200);
    key(picks()[6], "ArrowDown"); await sleep(150);
    key(picks()[0], "Enter"); await sleep(150);
    check("the down arrow and Enter pick too", [skinSel.value, onCards()], ["editor", [["editor", true]]]);
    picks()[6].focus(); key(picks()[6], " "); await sleep(150);
    check("and so does the space bar", skinSel.value, "terminal");
    check("the cards take the rules of the small layout cards", [html.includes("#subs_hero .stlay,#skin_cards .stlay{position:relative;"), html.includes("#subs_hero .stlay.on,#skin_cards .stlay.on{border-color:var(--hi);box-shadow:var(--higlow)}"), html.includes("#subs_hero .stlay:has(input:focus-visible),#skin_cards .stlay:has(input:focus-visible){outline:1px solid var(--green);outline-offset:2px}")], [true, true, true]);
    check("names are never cut: every column is as wide as the longest name and the cards wrap instead", [html.includes("display:grid;grid-template-columns:repeat(auto-fit,minmax(var(--dmin,68px),1fr));gap:6px;font-size:11px}"), box.style.getPropertyValue("--dmin"), html.includes("#skin_cards .dname{display:block;text-align:center;color:var(--dim);white-space:nowrap}")], [true, "calc(" + Math.max(...[...skinSel.options].map((o) => [...o.textContent].length)) + "ch + 10px)", true]);
    check("in a wide window the row stops where seven cards of 84 px end", [html.includes("#skin_cards{flex:1 1 100%;min-width:0;max-width:calc(var(--dcount) * 84px + (var(--dcount) - 1) * 6px);"), box.style.getPropertyValue("--dcount"), String(skinSel.options.length)], [true, "7", "7"]);
    check("outside the terminal design the cards stand at the right edge of the row and the free space goes to their left", [html.includes('html:not([data-skin="terminal"]) #skin_cards{margin-left:auto}'), (html.match(/#skin_cards\{[^}]*margin/g) || []).length], [true, 1]);
    check("the terminal design keeps the cards on the left", [/html\[data-skin="terminal"\][^{]*#skin_cards[^{]*\{/.test(html), /(^|[}\n])#skin_cards\{[^}]*margin/.test(html)], [false, false]);
    check("the scanlines and the paper top edge come with the pictures", [html.includes(".dt-scan{position:absolute;inset:0;pointer-events:none;opacity:var(--scan);"), html.includes('.dthumb[data-skin="paper"] .dt-card{border-top-width:2px}')], [true, true]);
    skinSel.removeEventListener("change", count);
    check("the search still finds the design row", w.searchMatches("s_skin").some((el) => el.closest(".dsrow")), true);
    w.jumpTo("system:skin"); await sleep(150);
    check("and a jump to it lights the whole row with its cards", [d.querySelector(".page.active").id, !!d.querySelector(".dsrow.jumphit"), !!d.querySelector(".dsrow.jumphit #skin_cards")], ["p-system", true, true]);
    await sleep(700);
  }
  d.querySelector('#theme_swatches .swatch[data-theme="green"]').click();
  await sleep(700);
  check("the closed sections are not", d.querySelector(".nav[data-p=models]").getAttribute("aria-selected"), "false");
  check("each screen is a panel with a name", [d.getElementById("p-state").getAttribute("role"), d.getElementById("p-state").getAttribute("aria-label")], ["tabpanel", "S_NAV_STATE"]);
  w.setHotkey("win+l", "win+l is taken by Windows: lock the computer. Dictation may never start");
  check("a shortcut Windows already uses is called out", d.getElementById("st_saved").textContent, "win+l is taken by Windows: lock the computer. Dictation may never start");
  check("and it is marked as a warning", d.getElementById("st_saved").className, "stsaved warn");
  w.setHotkey("ctrl+win", "");

  check("fifteen sections in the sidebar", d.querySelectorAll(".nav").length, 15);
  check("in three groups", d.querySelectorAll(".ngrp").length, 3);
  check("in the agreed order", [...d.querySelectorAll(".nav")].map(b=>b.dataset.p),
    ["state", "system", "library", "mic", "history", "dictation", "models", "text", "post", "subs", "meetings", "stats", "help", "about", "contacts"]);
  check("statistics open the info group", d.querySelector('.nav[data-p="stats"]').previousElementSibling.textContent, "S_GRP_INFO");
  check("the models tab carries its own name", d.querySelector('.nav[data-p="library"] .nlabel').textContent, "S_NAV_LIBRARY");
  check("no mode switch in the header", !!d.querySelector(".lvlsw"), false);
  check("no disclosure buttons anywhere", d.querySelectorAll(".moreb").length, 0);
  check("nothing is folded away", d.querySelectorAll("[data-adv].hidden").length, 0);

  tab("about"); await sleep(200);
  const toc = d.querySelector("#p-help .helptoc");
  const helpCard = d.getElementById("helpbody");
  check("the help carries a table of contents beside it", !!toc, true);
  check("every help heading is listed", toc ? toc.querySelectorAll("a").length : 0, helpCard ? helpCard.querySelectorAll(".wh").length : -1);
  check("the contents link to the headings", toc ? toc.querySelector("a").getAttribute("href") : "", "#" + (helpCard ? helpCard.querySelector(".wh").id : ""));
  check("and the list stands to the right of the text, not above it", !!d.querySelector("#p-help .helpwrap > .helptoc"), true);
  const wideBtn = d.getElementById("help_wide");
  check("the contents have a button of their own, always in the corner", [!!wideBtn, wideBtn.style.display], [true, ""]);
  check("with the contents in sight it offers to hide them", wideBtn.title, "Hide the contents and restore the window width");
  wideBtn.click(); await sleep(220);
  check("one press hides the column without touching the window", [d.getElementById("p-help").classList.contains("tochidden"), w.widthCalls.length], [true, 0]);
  check("and the button turns into the one that brings them back", wideBtn.title, "Show the contents — the window gets wider");
  wideBtn.click(); await sleep(220);
  check("the next press brings the column back", d.getElementById("p-help").classList.contains("tochidden"), false);
  w.innerWidth = 800; w.dispatchEvent(new w.Event("resize")); await sleep(120);
  check("on a narrow window it offers to widen instead", wideBtn.title, "Show the contents — the window gets wider");
  wideBtn.click(); await sleep(260);
  check("and that press asks the window to grow", w.widthCalls.length, 1);
  w.innerWidth = 1024; w.dispatchEvent(new w.Event("resize")); await sleep(120);
  check("the help is reachable from search", searchFinds(w, d, "config.json"), true);

  tab("history"); await sleep(300);
  check("history is a screen of its own", shown("history"), true);
  d.getElementById("history").checked = false; d.getElementById("history").dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(400);
  check("history can be switched off again", d.getElementById("history").checked, false);
  check("the programs to skip are never folded away", !!d.querySelector("#hist_skip_card[data-adv]"), false);
  check("how long to keep is typed by hand, in any unit", [d.getElementById("history_keep").value, d.getElementById("history_unit").value], ["7", "day"]);
  check("both retention fields carry the arrows", d.querySelectorAll("#p-history .numwrap .numspin").length, 2);
  check("and the blocks are parted by a line", (() => { const c = [...d.querySelectorAll("#p-history .card")]; return c.length; })(), 3);
  const keepBox = d.getElementById("history_keep");
  const unitBox = d.getElementById("history_unit");
  unitBox.value = "min"; unitBox.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);
  keepBox.value = "5"; keepBox.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);
  check("five minutes is five minutes, not five days", w.lastSaveForm.history_keep_min, 5);
  check("the arrows step by one, whatever the unit", [keepBox.step, d.getElementById("history_max").step], ["1", "1"]);
  const maxBox = d.getElementById("history_max");
  maxBox.value = "1234"; maxBox.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);
  check("any number of entries can be typed", w.lastSaveForm.history_max, 1234);
  unitBox.value = "day"; unitBox.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(200);
  keepBox.value = "7"; keepBox.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);
  check("the dictations are listed", d.querySelectorAll("#histbody .histrow").length, 2);
  check("each entry names the program", d.querySelector("#histbody .histmeta").textContent.includes("chrome.exe"), true);
  check("each entry carries the text", d.querySelector("#histbody .histtext").textContent, "выложи на GitHub");
  check("the whole text waits in a tooltip", d.querySelector("#histbody .histtext").dataset.tip, "выложи на GitHub");
  check("and the entry says when it goes", !!d.querySelector("#histbody .histlife"), true);
  check("the row acts are icons now, not worded buttons", d.querySelectorAll("#histbody .histrow")[0].querySelectorAll(".histacts .iconbtn").length, 3);
  d.querySelector("#histbody .histacts .iconbtn").click(); await sleep(200);
  check("an entry can be copied", w.histCopied, [1700000000000]);
  check("copying says it copied", d.getElementById("st_saved").textContent, "Copied");
  w.setCopyFails(true);
  d.querySelectorAll("#histbody .histrow")[0].querySelectorAll(".histacts .iconbtn")[0].click(); await sleep(250);
  check("a failed copy says so instead of success", d.getElementById("st_saved").textContent, "Could not copy: clipboard busy");
  check("and it is marked as an error", d.getElementById("st_saved").className.includes("bad"), true);
  w.setCopyFails(false);
  d.querySelectorAll("#histbody .histrow")[0].querySelectorAll(".histacts .iconbtn")[1].click(); await sleep(250);
  check("the paste icon arms the aim instead of guessing a window", w.histAimed, [1700000000000]);
  const histRowsBefore = d.querySelectorAll("#histbody .histrow").length;
  d.querySelectorAll("#histbody .histrow")[0].querySelectorAll(".histacts .iconbtn")[2].click(); await sleep(300);
  check("the cross drops that one entry", w.histDeleted, [1700000000000]);
  check("and the list loses a row", d.querySelectorAll("#histbody .histrow").length, histRowsBefore - 1);
  const hfind = d.getElementById("hist_find");
  hfind.value = "Telegram"; hfind.dispatchEvent(new w.Event("input", { bubbles: true })); await sleep(400);
  check("search reaches the program itself", w.histQueries[w.histQueries.length - 1], "Telegram");
  check("search narrows the list", d.querySelectorAll("#histbody .histrow").length, 1);
  hfind.value = ""; hfind.dispatchEvent(new w.Event("input", { bubbles: true })); await sleep(400);
  d.getElementById("hist_clear").click(); await sleep(150);
  check("clearing the history asks first", !!d.querySelector(".modal-bg"), true);
  d.querySelector(".modal .btn.yes").click(); await sleep(400);
  check("after clearing the list says it is empty", d.querySelector("#histbody .histempty").textContent, "No history yet");
  const everySetting = [
    "hotkey", "silence_stop", "silence_stop_ms", "min_record_ms", "max_record_seconds", "auto_enter", "restore_clipboard",
    "type_mode", "overlay", "overlay_position", "overlay_text", "mic_device", "mic_bar", "beep", "sound_theme",
    "langlist", "mcheck", "language", "threads", "punctuation", "dictbody", "profbody",
    "tr_default", "translate_target", "translate_ask", "translate_ask_seconds",
    "tl_en", "ui_language", "upd_check", "check_updates", "server_autostart", "server_port",
    "srv_local_edit", "server_url", "llm_sum", "lib_have_list", "lib_get_list", "proc-search", "ver2", "autorun", "post_enabled",
  ];
  const missing = everySetting.filter((id) => !d.getElementById(id));
  check("every setting is present in the new window", missing, []);

  tab("models"); await sleep(80);
  check("models section shown", shown("models"), true);
  const rowFor = (lang) => d.querySelector('#langlist .lrow[data-lang="'+lang+'"]');
  check("every language owns a row", d.querySelectorAll("#langlist .lrow").length, 9);
  check("no old library, filters or advisor are left", [d.getElementById("models"), d.getElementById("presets"), d.getElementById("mlang"), d.getElementById("mfind"), d.getElementById("advisor")].filter(Boolean).length, 0);
  check("a language with its own model is bright and names it", !rowFor("ru").className.includes("dim") && rowFor("ru").querySelector(".lmodel").textContent === "GigaAM v3", true);
  check("a language without its own model is dim", rowFor("de").className.includes("dim"), true);
  check("and says honestly whom it follows", rowFor("de").querySelector(".lmodel").textContent, "as Auto-detect · Nemotron 3.5");
  check("no picker is open before a click", d.querySelectorAll("#langlist .lpick").length, 0);
  w.setModelState("base", "installed"); w.setModelState("medium-q5_0", "installed"); await w.refreshModels(); await sleep(80);
  rowFor("ru").click(); await sleep(120);
  check("clicking a language unfolds the choice under it", d.querySelectorAll("#langlist .lpick").length, 1);
  const cards = () => [...d.querySelectorAll("#langlist .lpick .pcard")];
  check("only installed models that serve this language are offered, and the assigned missing one", cards().map(c=>c.dataset.id).sort().join("+"), "base+gigaam-v3+local:my-model+medium-q5_0+small");
  check("the missing one stands last and says it is not installed", [cards().pop().dataset.id, cards().pop().querySelector(".psize").textContent], ["gigaam-v3", "not installed · 232 MB"]);
  check("the cards carry no download, unload or delete icons", d.querySelectorAll('#langlist .lpick button[data-a="dl"], #langlist .lpick button[data-a="unload"], #langlist .lpick button[data-a="del"]').length, 0);
  check("a plate under the cards leads to the models to download", d.querySelector("#langlist .lpick .jumpline .hfhome.jump").textContent, "Models: Models to download →");
  check("no radio buttons anywhere in the choice", d.querySelectorAll('#langlist input[type="radio"]').length, 0);
  const ruOrder = cards().map(c=>c.dataset.id).join("+");
  check("the assigned model wears the mark", d.querySelector('#langlist .pcard[data-id="gigaam-v3"]').className.includes("cur"), true);
  check("no chip claims assignment — the switch says it", d.querySelector('#langlist .pcard[data-id="gigaam-v3"] .pchip').textContent, "recommended");
  check("only the model the rule picks for the language wears the chip", cards().filter(c => c.querySelector(".pchip")).map(c => c.dataset.id), ["gigaam-v3"]);
  check("the model story hides behind an info badge", d.querySelector('#langlist .pcard[data-id="gigaam-v3"] .pinfo').dataset.tip, "russian");
  check("and is no longer printed on the card", d.querySelector('#langlist .pcard[data-id="gigaam-v3"] .ptop').textContent.includes("russian"), false);
  check("every catalog model carries the badge", cards().filter(c => c.dataset.id !== "local:my-model").every(c => c.querySelector(".pinfo")), true);
  check("every known model measures itself in two bars", d.querySelectorAll("#langlist .mbar").length, 8);
  check("the bars are filled to the model, not all alike", [...d.querySelector('#langlist .pcard[data-id="base"]').querySelectorAll(".mtrack i")].map(i=>i.style.width), ["40%", "100%"]);
  check("a hand-copied model shows no bars — its powers are unknown", d.querySelector('#langlist .pcard[data-id="local:my-model"]').querySelectorAll(".mbar").length, 0);
  check("and admits its languages are unknown", d.querySelector('#langlist .pcard[data-id="local:my-model"] .pmeta').textContent.includes("languages: unknown"), true);
  check("a multilingual model counts its languages in words", d.querySelector('#langlist .pcard[data-id="small"] .pmeta').textContent.includes("languages: 99"), true);
  check("a model that translates counts the languages it reaches", d.querySelector('#langlist .pcard[data-id="small"] .pmeta').textContent.includes("translates into 99 languages"), true);
  check("the words recognition-only are gone from the page", d.getElementById("p-models").textContent.includes("recognition only"), false);
  check("ram is estimated where it is known", d.querySelector('#langlist .pcard[data-id="small"] .pmeta').textContent.includes("≈921 MB RAM"), true);
  check("the models folder can be opened for hand-copied files", !!d.querySelector('#p-library button[onclick="appOpenModelsFolder()"]'), true);
  check("and nothing of the upkeep is left on the languages tab", ["mcheck", "munload"].map(id=>!!d.querySelector("#p-models #" + id)), [false, false]);
  tab("library"); await sleep(200);
  const eject = d.querySelector('#lib_have_list .librow[data-key="asr:small"] button[data-lib="unload"]');
  check("the loaded model offers to leave the memory from its row on the models tab", !!eject, true);
  eject.click(); await sleep(150);
  check("and the program is asked to unload recognition only", [w.unloadRecCalls, w.unloadCalls], [1, 0]);
  tab("models"); await sleep(120);
  check("the plain unload row is gone: the model itself carries the button", !!d.getElementById("munload"), false);
  const saveBefore = w.saveCalls;
  d.querySelector('#langlist .pcard[data-id="small"]').click(); await sleep(200);
  check("a click on the card itself chooses nothing", w.saveCalls, saveBefore);
  const flick = async (id) => { const s = d.querySelector('#langlist .pcard[data-id="'+id+'"] input.psw'); s.checked = true; s.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(200); };
  await flick("small");
  check("the switch is the choice", w.saveCalls > saveBefore, true);
  check("and it pins the model to this language", w.lastSaveForm.lang_models.ru, "small");
  check("the picker stays open and the mark moves", d.querySelector('#langlist .pcard.cur').dataset.id, "small");
  check("but the list keeps its order", cards().map(c=>c.dataset.id).join("+"), ruOrder);
  const backBtn = d.querySelector("#langlist .lpick button.mini:last-child");
  check("the way back to Auto-detect is offered", backBtn.textContent, "Back to Auto-detect");
  backBtn.click(); await sleep(200);
  check("taking it clears the language's own model", "ru" in (w.lastSaveForm.lang_models || {}), false);
  check("and the row dims to the inherited truth", rowFor("ru").className.includes("dim"), true);
  await flick("small");
  check("choosing again is one flick of the switch", w.lastSaveForm.lang_models.ru, "small");
  const swFor = (id) => d.querySelector('#langlist .pcard[data-id="'+id+'"] input.psw');
  check("every model card carries a switch", d.querySelectorAll('#langlist .pcard input.psw').length, 5);
  check("the chosen card's switch is on and the others are off", [swFor("small").checked, swFor("base").checked, swFor("local:my-model").checked], [true, false, false]);
  swFor("local:my-model").checked = true; swFor("local:my-model").dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(200);
  check("a switch turned on is the choice too", w.lastSaveForm.lang_models.ru, "local:my-model");
  const swOff = swFor("local:my-model");
  swOff.checked = false; swOff.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(200);
  check("turning it off returns the language to Auto-detect", "ru" in (w.lastSaveForm.lang_models || {}), false);
  check("and the row dims to the inherited truth again", rowFor("ru").className.includes("dim"), true);
  await flick("small");
  check("the choice comes back with the switch", w.lastSaveForm.lang_models.ru, "small");
  rowFor("uk").click(); await sleep(120);
  check("switching languages swaps the picker", cards().map(c=>c.dataset.id).includes("nemotron-3.5"), true);
  check("a model the licence keeps out is not offered in the language", cards().map(c=>c.dataset.id).includes("moonshine-uk"), false);
  check("the recommended model that is missing comes last and says so", [cards().pop().dataset.id, cards().pop().querySelector(".psize").textContent], ["nemotron-3.5", "not installed · 651 MB"]);
  check("it offers no download arrow — the switch asks instead", !!d.querySelector('#langlist .pcard[data-id="nemotron-3.5"] button[data-a="dl"]'), false);
  tab("library"); await sleep(200);
  const moon = () => d.querySelector('#lib_get_list .librow[data-key="asr:moonshine-uk"]');
  check("the licensed model waits among the models to download", !!moon(), true);
  check("it offers no download button", !!moon().querySelector('button[data-lib="dl"]'), false);
  check("it explains the licence instead", moon().textContent.includes("licence forbids"), true);
  moon().querySelector('button[data-lib="link"]').click(); await sleep(60);
  check("the link opens the model page", w.linkOpens, ["moonshine-uk"]);
  tab("models"); await sleep(120);
  rowFor("ru").click(); await sleep(120);
  check("a language without a shortcut shows no key chip", !!rowFor("ru").querySelector(".lkey"), false);
  check("a language with a shortcut wears it as a chip", rowFor("en").querySelector(".lkey").textContent, "ctrl+alt+e");
  const keyRow = () => d.querySelector("#langlist .lpick .lkeyrow");
  check("the unfolded language offers a shortcut of its own", !!keyRow(), true);
  check("without one, the button invites to assign", keyRow().querySelector('[data-k="cap"]').textContent, "Assign…");
  check("and there is nothing to remove yet", !!keyRow().querySelector('[data-k="clear"]'), false);
  const capBefore = w.captureCalls;
  keyRow().querySelector('[data-k="cap"]').click(); await sleep(60);
  check("the button asks the program to capture the keys", w.captureCalls, capBefore + 1);
  w.comboCaptured("ctrl+alt+r", ""); await sleep(200);
  check("the captured combination is saved for this language", w.lastSaveForm.lang_hotkeys.ru, "ctrl+alt+r");
  check("while the other language keeps its own", w.lastSaveForm.lang_hotkeys.en, "ctrl+alt+e");
  check("the row shows the new chip", rowFor("ru").querySelector(".lkey").textContent, "ctrl+alt+r");
  check("the button now shows the combination", keyRow().querySelector('[data-k="cap"]').textContent, "ctrl+alt+r");
  check("and a cross offers to remove it", !!keyRow().querySelector('[data-k="clear"]'), true);
  keyRow().querySelector('[data-k="cap"]').click(); await sleep(60);
  w.comboCaptured("ctrl+win", ""); await sleep(200);
  check("a combination that repeats the main shortcut is refused", w.lastSave.severity, "error");
  check("and the language keeps the one it had", rowFor("ru").querySelector(".lkey").textContent, "ctrl+alt+r");
  keyRow().querySelector('[data-k="clear"]').click(); await sleep(200);
  check("the cross removes the shortcut", "ru" in (w.lastSaveForm.lang_hotkeys || {}), false);
  check("and the chip goes with it", !!rowFor("ru").querySelector(".lkey"), false);
  check("the picker stays open through the change", !!d.querySelector("#langlist .lpick"), true);
  check("a stray capture result touches nothing", (() => { const before = w.saveCalls; w.comboCaptured("ctrl+alt+z", ""); return w.saveCalls === before; })(), true);
  check("the mark carries both shapes", [d.querySelectorAll(".mk.mic").length, d.querySelectorAll(".mk.face").length], [2, 2]);
  w.applyThemeVars("soft");
  check("the soft design shows the microphone like the rest", [d.documentElement.style.getPropertyValue("--markmic"), d.documentElement.style.getPropertyValue("--markface")], ["block", "none"]);
  w.applyThemeVars("terminal:green");
  check("and every other one keeps the microphone", [d.documentElement.style.getPropertyValue("--markmic"), d.documentElement.style.getPropertyValue("--markface")], ["block", "none"]);

  const recLangs = [...d.getElementById("language").options].map(o=>o.value);
  check("italian can be dictated too", recLangs.includes("it"), true);
  check("the routing table is gone", !!d.getElementById("routing"), false);
  check("the language moved in with the models", !!d.querySelector("#p-models #language"), true);
  check("the threads moved in with the server", !!d.querySelector("#p-system #threads"), true);
  check("the engine hint line is gone with the manual", !!d.getElementById("tr_engine"), false);
  d.getElementById("mcheck").click(); await sleep(250);
  check("installed models can be checked", w.modelChecks, 1);
  check("the check says what it found", d.getElementById("mcheck_out").textContent, "Damaged files: Small (ggml-small.bin)");
  check("a damaged model is marked as bad", d.getElementById("mcheck_out").className.includes("bad"), true);

  w.setModelState("base", "absent"); w.setModelState("medium-q5_0", "absent"); await w.refreshModels(); await sleep(80);
  tab("mic"); await sleep(120);
  const mic = d.getElementById("mic_device");
  check("microphone list has default plus devices", mic.options.length, 3);
  check("default option is localized", mic.options[0].textContent, "System default");
  check("system default selected initially", mic.value, "");
  mic.value = "dev1"; mic.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(30);
  check("microphone selection kept", mic.value, "dev1");
  await sleep(260);
  check("input level meter moves", meterMoves(d, "mic_bar"), true);
  check("sidebar badge follows the chosen microphone", d.getElementById("badge_mic").textContent, "Headset");

  const micBtn = d.getElementById("mic_check");
  micBtn.click(); await sleep(300);
  check("the microphone can be checked on demand", w.micChecks, 1);
  check("the verdict is shown in words", d.getElementById("mic_verdict").textContent, "Too quiet: peak -32 dB");
  check("a bad verdict is marked as such", d.getElementById("mic_verdict").className, "micverdict bad");

  mic.value = ""; mic.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(30);
  tab("text"); await sleep(30);
  check("the dictionary shows its words as chips", d.querySelectorAll("#dictbody .cmdchip").length, 2);
  check("a word chip carries no pencil", d.querySelector("#dictbody .cmdchip .redit"), null);
  check("with a whisper model no warning shows", d.getElementById("dict_warn").style.display, "none");
  d.getElementById("dict_add").click(); await sleep(120);
  check("adding a word opens a titled dialog", d.querySelector(".modal .mtitle").textContent, "Adding a word");
  const dw = d.querySelector(".modal .dword");
  dw.value = "endpoint, webhook, Docker"; dw.dispatchEvent(new w.Event("input", { bubbles: true }));
  d.querySelector(".modal .btn.yes").click(); await sleep(300);
  check("commas bring several words at once, without duplicates", d.querySelectorAll("#dictbody .cmdchip").length, 4);
  check("and the whole set is saved as the prompt", w.lastSaveForm.whisper_prompt, "GitHub, Docker, endpoint, webhook");
  d.querySelectorAll("#dictbody .cmdchip .rdel")[3].click(); await sleep(300);
  check("the cross removes a word and saves", w.lastSaveForm.whisper_prompt, "GitHub, Docker, endpoint");
  w.setModelState("small", "installed"); w.setModelState("gigaam-v3", "active"); await w.refreshModels(); await sleep(80);
  check("a non-whisper model raises the yellow warning", d.getElementById("dict_warn").style.display, "");
  check("and it names the model", d.getElementById("dict_warn").textContent.includes("GigaAM v3"), true);
  w.setModelState("gigaam-v3", "absent"); w.setModelState("small", "active"); await w.refreshModels(); await sleep(80);
  check("bringing whisper back clears the warning", d.getElementById("dict_warn").style.display, "none");
  check("punctuation modes offered", d.getElementById("punctuation").options.length, 3);

  tab("dictation"); await sleep(60);
  const zones = d.querySelectorAll("#ovscheme .ovzone");
  check("the screen is divided into nine places", zones.length, 9);
  check("the plate settings live under one heading", [!!d.querySelector("#ovcard .blklbl"), !!d.querySelector("#ovcard .hint")], [true, true]);
  const ovMaster = d.getElementById("overlay");
  ovMaster.checked = false; ovMaster.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);
  check("turning the plate off disables the rest of the block", [d.getElementById("ov_free").disabled, d.getElementById("ov_caret").disabled, d.getElementById("overlay_text").disabled], [true, true, true]);
  check("and dims their rows", d.getElementById("ov_free").closest(".row").className.includes("dimmed"), true);
  check("the screen steps aside as well", d.getElementById("ovscheme").className.includes("off"), true);
  ovMaster.checked = true; ovMaster.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);
  check("turning it back on wakes them up", [d.getElementById("ov_free").disabled, d.getElementById("ov_free").closest(".row").className.includes("dimmed")], [false, false]);
  check("the plate starts at the bottom of the screen", d.getElementById("ovmini").style.top, "85%");
  check("the screen is drawn as a monitor with a stand", [!!d.querySelector("#ovscheme .ovcase"), !!d.querySelector("#ovscheme .ovneck"), !!d.querySelector("#ovscheme .ovbase")], [true, true, true]);
  check("the pause option is gone", [!!d.getElementById("pause_hotkey"), !!d.getElementById("pause_clear")], [false, false]);
  const silSw = d.getElementById("silence_stop"), silMs = d.getElementById("silence_stop_ms"), hkMode = d.getElementById("hotkey_mode");
  const silState = () => [silSw.closest(".row").className.includes("dimmed"), silMs.closest(".row").className.includes("dimmed"), silSw.disabled, silMs.disabled];
  check("in hold mode stop on silence is dimmed and out of reach", silState(), [true, true, true, true]);
  check("the pause before stopping offers one to five seconds", [...silMs.options].map((o) => o.value), ["1000", "1500", "2000", "2500", "3000", "4000", "5000"]);
  check("and starts at two seconds", silMs.value, "2000");
  hkMode.value = "toggle"; hkMode.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);
  check("toggle mode wakes the switch while the pause waits for it", silState(), [false, true, false, true]);
  check("and the mode is saved", w.lastSaveForm.hotkey_mode, "toggle");
  silSw.checked = true; silSw.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);
  check("turning stop on silence on is saved", w.lastSaveForm.silence_stop, true);
  check("and the pause can be chosen", [silMs.disabled, silMs.closest(".row").className.includes("dimmed")], [false, false]);
  silMs.value = "3000"; silMs.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);
  check("the chosen pause is saved as a number", w.lastSaveForm.silence_stop_ms, 3000);
  hkMode.value = "hold"; hkMode.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);
  check("back in hold mode both rows step aside", silState(), [true, true, true, true]);
  check("and keep their values", [w.lastSaveForm.hotkey_mode, w.lastSaveForm.silence_stop, w.lastSaveForm.silence_stop_ms], ["hold", true, 3000]);
  const silFind = d.getElementById("omni");
  silFind.value = "S_SILENCE"; silFind.dispatchEvent(new w.Event("input")); await sleep(120);
  check("the search still reaches the dimmed rows", [shown("dictation"), silSw.closest(".row").classList.contains("hit"), w.searchMatches("s_silence").filter((el) => el.closest("#p-dictation")).length], [true, true, 2]);
  silFind.value = ""; silFind.dispatchEvent(new w.Event("input")); await sleep(60);
  d.querySelector('#ovscheme .ovzone[data-pos="top-right"]').click(); await sleep(300);
  check("clicking a place moves the plate and saves itself", w.lastSaveForm.overlay_position, "top-right");
  check("the miniature follows the chosen place", d.getElementById("ovmini").style.left, "88%");
  d.querySelector('#ovscheme .ovzone[data-pos="center"]').click(); await sleep(300);
  check("the middle of the screen is offered too", [w.lastSaveForm.overlay_position, d.getElementById("ovmini").style.left, d.getElementById("ovmini").style.top], ["center", "50%", "50%"]);
  const caretBox = d.getElementById("ov_caret");
  caretBox.checked = true; caretBox.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);
  check("following the cursor is the ninth choice", w.lastSaveForm.overlay_position, "caret");
  check("and the scheme steps aside while it is on", d.getElementById("ovscheme").className.includes("off"), true);
  caretBox.checked = false; caretBox.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);
  const crt = d.getElementById("ovcrt");
  const mini = d.getElementById("ovmini");
  crt.getBoundingClientRect = () => ({ left: 0, top: 0, width: 156, height: 80 });
  const freeBox = d.getElementById("ov_free");
  check("a spot of your own is offered as a switch", freeBox.type, "checkbox");
  check("and it is off while a place is chosen", freeBox.checked, false);
  check("dragging does nothing while the switch is off", (() => { const before = w.saveCalls; crt.dispatchEvent(new w.MouseEvent("pointerdown", { clientX: 40, clientY: 20 })); return w.saveCalls === before; })(), true);
  freeBox.checked = true; freeBox.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);
  check("turning it on hands the screen over to you", w.lastSaveForm.overlay_position, "custom");
  check("the places step aside", d.getElementById("ovcrt").className.includes("free"), true);
  check("and the hint changes to say so", d.getElementById("ovpos_sub").textContent, "drag the plate with the mouse — it lands anywhere");
  crt.dispatchEvent(new w.MouseEvent("pointerdown", { clientX: 39, clientY: 20 }));
  crt.dispatchEvent(new w.MouseEvent("pointermove", { clientX: 39, clientY: 20 }));
  crt.dispatchEvent(new w.Event("pointerup")); await sleep(300);
  check("dragging remembers the fraction for this screen", w.lastSaveForm.overlay_custom["1920x1080"], { x: 0.25, y: 0.25 });
  freeBox.checked = false; freeBox.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);
  check("turning it off returns the last chosen place", w.lastSaveForm.overlay_position, "center");
  freeBox.checked = true; freeBox.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);
  check("and your spot is not lost while it was off", [w.lastSaveForm.overlay_position, d.getElementById("ovmini").style.left], ["custom", "25%"]);
  freeBox.checked = false; freeBox.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);
  d.querySelector('#ovscheme .ovzone[data-pos="bottom"]').click(); await sleep(300);
  check("with two monitors the screen choice appears", d.getElementById("ovmon_row").style.display, "");
  check("the cursor screen is the first offer", d.getElementById("overlay_monitor").options[0].textContent, "The screen with the cursor");
  check("a monitor goes by the name it reports", d.getElementById("overlay_monitor").options[1].textContent, "DELL U2720Q (1920×1080) ★");
  check("a nameless one keeps its number", d.getElementById("overlay_monitor").options[2].textContent, "Screen 2 (2560×1440)");
  const ovtext = d.getElementById("overlay_text");
  check("showing the text on the plate is a switch", ovtext.type, "checkbox");
  ovtext.checked = false; ovtext.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);
  check("turning it off is saved", w.lastSaveForm.overlay_text, false);
  ovtext.checked = true; ovtext.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);

  tab("dictation"); await sleep(60);
  check("the app-rules block is gone", [!!d.getElementById("rulesbody"), !!d.getElementById("rule_add"), !!d.getElementById("rule_last")], [false, false, false]);

  tab("system"); await sleep(30);
  check("service settings shown", [shown("system"), !!d.getElementById("server_url")], [true, true]);
  check("settings are grouped, not lined one by one", d.querySelectorAll("#p-system .grp").length, 3);
  check("the maintenance buttons share one width", [...d.querySelectorAll("#p-system .grp button.mini")].every(b=>b.classList.contains("eq")), true);
  check("the recognition server stands as two cards", d.querySelectorAll("#stt_srv_card .srccard").length, 2);
  check("the local one is the working one", [d.getElementById("srv_local").classList.contains("on"), d.getElementById("srv_remote").classList.contains("idle")], [true, true]);
  check("and its summary carries the port", [...d.querySelectorAll("#srv_local_sum .sumv")].map(e=>e.textContent).includes("8910"), true);
  check("no whisper-server settings are left on the page itself", d.querySelectorAll("#p-system .row #threads, #p-system .row #server_port").length, 0);
  d.getElementById("srv_local_edit").click(); await sleep(200);
  check("the local server is edited in a window", !!d.querySelector(".modal-bg"), true);
  const portBox = [...d.querySelectorAll(".modal .fmrow input[type=text]")].pop();
  portBox.value = "9100";
  check("the path lives in the same window, with a cross to wipe it", !!d.querySelector(".modal .fmfield .clearwrap .clearx"), true);
  d.querySelector(".modal .btn.yes").click(); await sleep(350);
  check("the new port is saved", w.lastSaveForm.server_port, 9100);
  check("and the summary shows it", [...d.querySelectorAll("#srv_local_sum .sumv")].map(e=>e.textContent).includes("9100"), true);
  const savesBeforeURL = w.saveCalls;
  d.getElementById("srv_remote_edit").click(); await sleep(200);
  const addr = d.querySelector(".modal .fmfield input[type=text]");
  check("the remote server is edited in a window too", !!addr, true);
  addr.value = "http://192.168.0.5:9000"; addr.dispatchEvent(new w.Event("input", { bubbles: true }));
  d.querySelector(".modal .btn.yes").click(); await sleep(300);
  check("the remote address asks before it is applied", !!d.querySelector(".modal-bg"), true);
  check("and nothing is saved while the question is open", w.saveCalls, savesBeforeURL);
  d.querySelector(".modal .btn.ghost").click(); await sleep(350);
  check("saying no saves nothing", w.saveCalls, savesBeforeURL);
  check("and the local server stays the working one", d.getElementById("srv_local").classList.contains("on"), true);
  d.getElementById("srv_remote_edit").click(); await sleep(200);
  const addr2 = d.querySelector(".modal .fmfield input[type=text]");
  addr2.value = "http://192.168.0.5:9000"; addr2.dispatchEvent(new w.Event("input", { bubbles: true }));
  d.querySelector(".modal .btn.yes").click(); await sleep(300);
  d.querySelector(".modal .btn.yes").click(); await sleep(400);
  check("saying yes applies the address", w.lastSaveForm.server_url, "http://192.168.0.5:9000");
  check("but the working server changes by the switch alone", d.getElementById("srv_local").classList.contains("on"), true);
  const beepBox = d.getElementById("beep");
  beepBox.checked = !beepBox.checked; beepBox.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(350);
  check("another setting saves the confirmed address, nothing else", w.lastSaveForm.server_url, "http://192.168.0.5:9000");
  beepBox.checked = !beepBox.checked; beepBox.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(350);
  d.getElementById("pick_srv_remote").click(); await sleep(350);
  check("the switch flips the pair at once, without questions", [!!d.querySelector(".modal-bg"), d.getElementById("srv_remote").classList.contains("on"), d.getElementById("srv_local").classList.contains("idle")], [false, true, true]);
  check("and the chosen source is saved", w.lastSaveForm.stt_source, "remote");
  check("the warning about leaving the machine is shown", d.getElementById("remote_warn").textContent.length > 0, true);
  d.getElementById("pick_srv_local").click(); await sleep(350);
  check("switching back keeps the address for next time", [d.getElementById("srv_local").classList.contains("on"), w.lastSaveForm.server_url], [true, "http://192.168.0.5:9000"]);
  check("and local is saved as the source", w.lastSaveForm.stt_source, "local");
  d.getElementById("srv_remote_edit").click(); await sleep(200);
  const addr3 = d.querySelector(".modal .fmfield input[type=text]");
  addr3.value = ""; addr3.dispatchEvent(new w.Event("input", { bubbles: true }));
  d.querySelector(".modal .btn.yes").click(); await sleep(350);
  check("clearing the address needs no question", [!!d.querySelector(".modal-bg"), w.lastSaveForm.server_url], [false, ""]);
  d.getElementById("pick_srv_remote").click(); await sleep(350);
  check("with no address the card warns instead of refusing the switch", [d.getElementById("srv_remote").classList.contains("on"), d.getElementById("remote_warn").textContent.includes("address is not set")], [true, true]);
  w.setSttDown(true, true); await sleep(1700);
  check("the summary card says recognition is unavailable", d.getElementById("state_hero_title").textContent, "Recognition is unavailable");
  check("and spells out why underneath", d.getElementById("state_hero_sub").textContent.includes("not set up"), true);
  check("the shortcut gives way to a way out", [d.getElementById("state_keys").style.display, d.getElementById("state_srv_go").style.display], ["none", ""]);
  check("the way out is a red button, like the other dangerous ones", d.getElementById("state_srv_go").classList.contains("danger"), true);
  check("the whole card is red, text and all", [d.getElementById("state_hero").classList.contains("bad"), d.getElementById("state_hero_led").classList.contains("bad")], [true, true]);
  d.getElementById("state_srv_go").click(); await sleep(200);
  check("and it takes you to the server settings", shown("system"), true);
  tab("state"); await sleep(120);
  check("no alert repeats what the card already says", d.querySelectorAll("#state_alerts .stalert").length, 0);
  check("the system badge turns red", d.getElementById("badge_system").classList.contains("bad"), true);
  w.setSttDown(false, false); await sleep(1700);
  check("and everything goes back when it is set up", [d.getElementById("state_hero_title").textContent, d.getElementById("badge_system").classList.contains("bad")], ["Ready to dictate", false]);
  d.getElementById("pick_srv_local").click(); await sleep(350);
  check("the two servers are one choice, not two switches", [...d.querySelectorAll("#stt_srv_card .srvpick")].map(i=>i.type + ":" + i.name), ["radio:srvsrc", "radio:srvsrc"]);
  check("post-processing picks the same way", [...d.querySelectorAll("#post_model_card .srcpick")].map(i=>i.type + ":" + i.name), ["radio:postsrc", "radio:postsrc"]);
  d.getElementById("srv_remote").click(); await sleep(350);
  check("a click anywhere on the card picks it", [d.getElementById("srv_remote").classList.contains("on"), w.lastSaveForm.stt_source], [true, "remote"]);
  d.getElementById("srv_local").click(); await sleep(350);
  check("and the same click brings it back", [d.getElementById("srv_local").classList.contains("on"), w.lastSaveForm.stt_source], [true, "local"]);
  check("only one of them can be picked at a time", (()=>{ const [a,b]=d.querySelectorAll("#stt_srv_card .srvpick"); a.checked=true; b.checked=true; return a.checked; })(), false);
  const autorun = d.getElementById("autorun");
  const autorunBefore = w.autorunCalls.length;
  autorun.checked = true; autorun.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(200);
  check("starting with Windows is a switch of its own", w.autorunCalls.length, autorunBefore + 1);
  check("it is not written into the config", w.autorunCalls[w.autorunCalls.length - 1], true);
  autorun.checked = false; autorun.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(200);
  check("and it can be turned back off", w.autorunCalls[w.autorunCalls.length - 1], false);

  tab("dictation"); await sleep(30);
  check("the old turbo warning is gone — honesty lives in the engine line", !!d.getElementById("tr_warn"), false);
  check("the target language carries the honest note", !!d.querySelector("#p-models .row label .sub.warn"), true);
  check("translation moved in with the languages", !!d.querySelector("#p-models #translate_target"), true);
  const trd = d.getElementById("tr_default");
  const ask = d.getElementById("translate_ask");
  const state = () => [
    trd.disabled,
    d.getElementById("translate_target").disabled,
    ask.disabled,
    d.getElementById("translate_ask_seconds").disabled,
    d.getElementById("tl_en").disabled,
    d.getElementById("tl_de").disabled,
  ];
  check("the switch is off out of the box and everything below sleeps", [trd.checked, ...state()], [false, false, true, true, true, true, true]);
  trd.checked = true; trd.dispatchEvent(new w.Event("change")); await sleep(100);
  check("turning it on wakes the block, quiet mode locks other langs", state(), [false, false, false, true, false, true]);
  ask.value = "always"; ask.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(120);
  check("ask-every-time frees the dialog langs", state(), [false, false, false, true, false, false]);
  check("whisper reaches every dialog language, not English alone", [...d.getElementById("translate_target").options].filter(o=>o.disabled).map(o=>o.value).includes("de"), false);
  ask.value = "timeout"; ask.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(120);
  check("timeout adds its seconds", state(), [false, false, false, false, false, false]);
  ask.value = "never"; ask.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(150);
  check("going quiet with several languages asks first", !!d.querySelector(".modal-bg"), true);
  d.querySelector(".modal .btn.ghost").click(); await sleep(200);
  check("saying no keeps the asking mode", ask.value, "timeout");
  ask.value = "never"; ask.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(150);
  d.querySelector(".modal .btn.yes").click(); await sleep(300);
  check("agreeing locks the list to the default language", [ask.value, d.getElementById("tl_ru").disabled, d.getElementById("tl_ru").checked, d.getElementById("tl_en").disabled], ["never", true, true, false]);
  check("and the quiet choice is saved as translate-right-away", [w.lastSaveForm.translate_default, w.lastSaveForm.translate_ask], [true, "never"]);
  ask.value = "always"; ask.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(120);
  const tlEn = d.getElementById("tl_en");
  tlEn.checked = false; tlEn.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(150);
  check("the default output language cannot be unchecked", !!d.querySelector(".modal-bg"), true);
  check("the guard speaks with a single button", d.querySelectorAll(".modal .btn").length, 1);
  d.querySelector(".modal .btn.yes").click(); await sleep(150);
  check("and the checkbox springs back", tlEn.checked, true);
  w.setModelState("gigaam-v3", "installed"); await w.refreshModels(); await sleep(80);
  const gflick = async () => { const s = d.querySelector('#langlist .pcard[data-id="gigaam-v3"] input.psw'); s.checked = true; s.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(150); };
  await gflick(); await sleep(200);
  check("a mute model no longer silences translation — Whisper stands in", !!d.querySelector(".modal-bg"), false);
  check("the model is assigned and the switch stays on", [w.lastSaveForm.lang_models.ru, trd.checked, trd.disabled], ["gigaam-v3", true, false]);
  const unav = () => d.getElementById("tr_unavail");
  check("an amber line names the mute model and the one standing in for it",
    [unav().style.display, unav().textContent.includes("GigaAM v3"), unav().textContent.includes("Small")],
    ["", true, true]);
  trd.checked = false; trd.dispatchEvent(new w.Event("change")); await sleep(150);
  check("with translation off the warning goes quiet", unav().style.display, "none");
  trd.checked = true; trd.dispatchEvent(new w.Event("change")); await sleep(150);
  check("and comes back when translation is on again", unav().style.display, "");
  check("English stays reachable through the stand-in", d.getElementById("tl_en").disabled, false);
  for (const id of ["base", "small", "medium-q5_0"]) w.setModelState(id, "absent");
  await w.refreshModels(); await sleep(200);
  check("with no Whisper left there is nothing to stand in, and the switch locks", trd.disabled, true);
  check("and the reason names the mute model", d.getElementById("tr_unavail").textContent.includes("GigaAM v3"), true);
  const getw = () => d.getElementById("tr_getw");
  const getwBtn = d.getElementById("tr_getw_btn");
  const getwErr = d.getElementById("tr_getw_err");
  check("with no Whisper installed the note offers to download Medium",
    [getw().style.display, getwBtn.textContent], ["", "Download Medium (q5) for translation (539 MB)"]);
  const dlKeep = w.dlCalls.length;
  getwBtn.click(); await sleep(200);
  check("the offer downloads Whisper Medium", w.dlCalls.slice(dlKeep), ["medium-q5_0"]);
  check("while it downloads the note shows the progress and the button steps aside",
    [unav().textContent.includes("Medium (q5)"), unav().textContent.includes("5%"), getw().style.display], [true, true, "none"]);
  w.failDl("medium-q5_0", "network is down"); await sleep(1100);
  check("a failed download brings the button back with the reason beside it",
    [getw().style.display, getwErr.textContent, trd.disabled], ["", "network is down", true]);
  getwBtn.click(); await sleep(200);
  check("so it can be tried again", w.dlCalls.slice(dlKeep), ["medium-q5_0", "medium-q5_0"]);
  w.finishDl("medium-q5_0"); await sleep(1100);
  check("once Medium is in, the switch unlocks", trd.disabled, false);
  check("and the amber line names Medium as the stand-in",
    [unav().style.display, unav().textContent.includes("GigaAM v3"), unav().textContent.includes("Medium (q5)"), getw().style.display],
    ["", true, true, "none"]);
  w.setModelState("base", "installed"); await w.refreshModels(); await sleep(150);
  check("with two Whispers in, the more accurate one stands in, as the app will use it",
    [unav().textContent.includes("Medium (q5)"), unav().textContent.includes("Base")], [true, false]);
  w.dlCalls.splice(dlKeep);
  w.setModelState("base", "absent"); w.setModelState("medium-q5_0", "absent");
  w.setModelState("small", "active"); await w.refreshModels(); await sleep(200);
  check("bringing a translating model back unlocks the switch", trd.disabled, false);
  const ssw = d.querySelector('#langlist .pcard[data-id="small"] input.psw');
  ssw.checked = true; ssw.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(250);
  check("and the language goes back to it", w.lastSaveForm.lang_models.ru, "small");
  w.setModelState("gigaam-v3", "absent"); await w.refreshModels(); await sleep(80);

  tab("text"); await sleep(80);
  check("with no replacements the list says so", d.querySelector("#replbody .ruleempty").textContent, "No replacements yet");
  d.getElementById("repl_add").click(); await sleep(120);
  check("adding opens a dialog with both sides", [!!d.querySelector(".modal .rfrom"), !!d.querySelector(".modal .rto")], [true, true]);
  check("the dialog introduces itself", d.querySelector(".modal .mtitle").textContent, "Adding a replacement");
  check("the fields come first in the form", !!d.querySelector(".modal .fmrow .rfrom") && d.querySelector(".modal .fmrow") === d.querySelector(".modal .rfrom").closest(".fmrow"), true);
  check("a new pair is added, not saved", d.querySelector(".modal .btn.yes").textContent, "Add");
  check("every label explains itself in plain words", d.querySelectorAll(".modal .fmrow label .sub").length, 3);
  check("and the explanations are real text", d.querySelector(".modal .fmrow label .sub").textContent.length > 0, true);
  check("whole words is on by default", d.querySelector(".modal .rwhole").checked, true);
  check("case is off by default", d.querySelector(".modal .rcase").checked, false);
  const rfx = d.querySelector(".modal .rfrom");
  check("an empty field hides its cross", rfx.parentNode.querySelector(".clearx").style.display, "none");
  rfx.value = "abc"; rfx.dispatchEvent(new w.Event("input", { bubbles: true })); await sleep(60);
  check("a filled field grows a cross inside", rfx.parentNode.querySelector(".clearx").style.display, "");
  rfx.parentNode.querySelector(".clearx").click(); await sleep(60);
  check("the cross empties the field", rfx.value, "");
  const rlang = d.querySelector(".modal .rlang");
  check("a rule can be pinned to a language", !!rlang, true);
  check("but serves every language by default", rlang.value, "");
  d.querySelector(".modal .rfrom").value = "гит хаб";
  d.querySelector(".modal .rto").value = "GitHub";
  rlang.value = "ru";
  d.querySelector(".modal .btn.yes").click(); await sleep(300);
  check("saving the dialog adds the pair", [w.lastSaveForm.replacements[0].from, w.lastSaveForm.replacements[0].to, w.lastSaveForm.replacements[0].lang], ["гит хаб", "GitHub", "ru"]);
  check("its flags are saved too", [w.lastSaveForm.replacements[0].whole, w.lastSaveForm.replacements[0].match_case], [true, false]);
  check("the pair stands as a chip with a pencil and a cross", [!!d.querySelector("#replbody .cmdchip .redit"), !!d.querySelector("#replbody .cmdchip .rdel")], [true, true]);
  d.querySelector("#replbody .cmdchip .redit").click(); await sleep(120);
  check("the pencil reopens the dialog filled", d.querySelector(".modal .rfrom").value, "гит хаб");
  check("an existing pair is saved, not added", d.querySelector(".modal .btn.yes").textContent, "Save");
  check("and the title says editing", d.querySelector(".modal .mtitle").textContent, "Editing the replacement");
  d.querySelector(".modal .rlang").value = "";
  d.querySelector(".modal .btn.yes").click(); await sleep(300);
  check("editing updates the pair", w.lastSaveForm.replacements[0].lang, "");
  check("the try-a-phrase field is gone", !!d.getElementById("repl_test"), false);
  d.querySelector("#replbody .rdel").click(); await sleep(250);
  check("a replacement can be deleted", w.lastSaveForm.replacements.length, 0);

  check("with no commands the list says so", d.querySelector("#cmdbody .ruleempty").textContent, "No commands yet");
  check("the preset button left the toolbar", !!d.getElementById("cmd_preset"), false);
  d.getElementById("cmd_add").click(); await sleep(120);
  check("the add dialog offers the usual ones as a third button", d.getElementById("fm_extra").textContent, "Add the usual ones");
  check("and grows wider to fit three buttons", d.querySelector(".modal").className.includes("wide"), true);
  d.getElementById("fm_extra").click(); await sleep(300);
  check("the usual commands can be added in one click", d.querySelectorAll("#cmdbody .cmdchip").length, 9);
  check("and the dialog closes itself", !!d.querySelector(".modal-bg"), false);
  check("they carry the phrases of this language", w.lastSaveForm.commands.map((c) => c.phrase),
    ["new line", "new paragraph", "cancel", "delete that", "as a heading", "as a list", "with a capital", "in quotes", "no full stop"]);
  check("and the actions that go with them", w.lastSaveForm.commands.map((c) => c.action),
    ["newline", "paragraph", "cancel", "undo", "heading", "list", "capital", "quotes", "nostop"]);
  check("the shaping ones come with their parameters", w.lastSaveForm.commands.map((c) => c.text), ["", "", "", "", "# ", "and", "", "“”", ""]);
  check("a chip shows the parameter after the action", [...d.querySelectorAll("#cmdbody .cpmeta")].slice(3, 8).map((m) => m.textContent),
    ["/ erase the last insertion", "/ make a heading · # ", "/ make a list · and", "/ capital first letter", "/ wrap in quotes · “”"]);
  d.getElementById("cmd_add").click(); await sleep(120);
  d.getElementById("fm_extra").click(); await sleep(300);
  check("adding them twice changes nothing", d.querySelectorAll("#cmdbody .cmdchip").length, 9);
  d.querySelector("#cmdbody .cmdchip .redit").click(); await sleep(120);
  const crow = () => d.querySelector(".modal .ctext").closest(".fmrow").style.display;
  const cph = () => d.querySelector(".modal .ctext").placeholder;
  const cnote = () => d.getElementById("cmd_note").textContent;
  check("a command with no text keeps its field hidden", crow(), "none");
  const cact = d.querySelector(".modal .caction");
  check("the action list offers ten actions", [...cact.options].map((o) => o.textContent),
    ["line break", "new paragraph", "insert text", "cancel the dictation", "erase the last insertion", "make a heading", "make a list", "capital first letter", "wrap in quotes", "drop the full stop"]);
  check("a line break carries no note", cnote(), "");
  const pickAct = async (v) => {
    const s = d.querySelector(".modal .caction");
    s.value = v; s.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(60);
  };
  await pickAct("undo");
  check("erasing keeps the field hidden", crow(), "none");
  check("and says when it works", cnote(), "Say it on its own. Erases what was inserted last if you have not typed or clicked since and the window is the same; text that was already there is never touched.");
  await pickAct("heading");
  check("a heading reveals the field with its own hint", [crow(), cph()], ["", "mark before the heading, e.g. #"]);
  check("and a shaping command says where to say it", cnote(), "Say it at the end of the dictation; said on its own, it shapes the next one.");
  await pickAct("list");
  check("a list asks for the joining words", [crow(), cph()], ["", "words that join the last item, e.g. and"]);
  await pickAct("quotes");
  check("quotes ask for the marks", [crow(), cph()], ["", "opening and closing marks, e.g. “”"]);
  await pickAct("nostop");
  check("dropping the full stop needs no field", [crow(), cnote()], ["none", "Say it at the end of the dictation; said on its own, it shapes the next one."]);
  await pickAct("text");
  check("choosing insert-text reveals the field", [crow(), cph(), cnote()], ["", "what to insert", ""]);
  d.querySelector(".modal .ctext").value = ":)";
  d.querySelector(".modal .btn.yes").click(); await sleep(300);
  check("the action is saved with its text", [w.lastSaveForm.commands[0].action, w.lastSaveForm.commands[0].text], ["text", ":)"]);
  d.querySelectorAll("#cmdbody .rdel")[0].click(); await sleep(300);
  check("a command can be deleted", w.lastSaveForm.commands.length, 8);
  d.querySelectorAll("#cmdbody .cmdchip .redit")[4].click(); await sleep(120);
  check("a list opens with its joining word", d.querySelector(".modal .ctext").value, "and");
  await pickAct("quotes");
  check("another action does not inherit it", d.querySelector(".modal .ctext").value, "");
  await pickAct("list");
  check("and coming back brings it back", d.querySelector(".modal .ctext").value, "and");
  d.querySelector(".modal .ctext").value = "and, or";
  d.querySelector(".modal .btn.yes").click(); await sleep(300);
  check("a list is saved with its parameter", [w.lastSaveForm.commands[4].action, w.lastSaveForm.commands[4].text], ["list", "and, or"]);
  check("and its chip shows it", d.querySelectorAll("#cmdbody .cpmeta")[4].textContent, "/ make a list · and, or");

  check("the file buttons are gone", [!!d.getElementById("lists_export"), !!d.getElementById("lists_import")], [false, false]);
  const cfilter = d.getElementById("cmd_filter");
  cfilter.value = "paragraph"; cfilter.dispatchEvent(new w.Event("input", { bubbles: true })); await sleep(80);
  check("the finder narrows the chips down", d.querySelectorAll("#cmdbody .cmdchip").length, 1);
  check("and shows its cross", d.getElementById("cmd_filter_clear").style.display, "");
  cfilter.value = "zzz"; cfilter.dispatchEvent(new w.Event("input", { bubbles: true })); await sleep(80);
  check("a fruitless search says so with the words used", d.querySelector("#cmdbody .ruleempty").textContent, "Nothing found: “zzz”");
  d.getElementById("cmd_filter_clear").click(); await sleep(80);
  check("the cross brings every chip back", d.querySelectorAll("#cmdbody .cmdchip").length, 8);
  check("and the not-found note is gone", !!d.querySelector("#cmdbody .ruleempty"), false);

  const pb = d.getElementById("profbody");
  check("prompts listed", pb.querySelectorAll("input.profcb").length, 2);

  const pencil = () => pb.querySelector('button[data-a="edit"]');
  pencil().click(); await sleep(150);
  check("the prompt editor opens as a titled dialog", d.querySelector(".modal .mtitle").textContent, "Editing the prompt");
  check("it carries name, prompt and a try-it field", [!!d.querySelector(".modal .pfname"), !!d.querySelector(".modal .pfprompt"), !!d.querySelector(".modal .pfsample")], [true, true, true]);
  d.querySelector(".modal .pfname").value = "Cleanup+";
  d.querySelector(".modal .pfprompt").value = "tidy the text";
  d.querySelector(".modal .btn.yes").click(); await sleep(350);
  check("saving keeps the new name and prompt", [w.lastSaveForm.profiles[0].name, w.lastSaveForm.profiles[0].prompt], ["Cleanup+", "tidy the text"]);
  check("and the list shows the new name", pb.querySelector(".prow .pnm").textContent, "Cleanup+");
  pencil().click(); await sleep(150);
  d.querySelector(".modal .btn.ghost").click(); await sleep(200);
  check("cancelling changes nothing", w.lastSaveForm.profiles[0].name, "Cleanup+");
  check("every prompt has a handle to drag it by", pb.querySelectorAll(".prow .grip").length, 2);
  const beforeOrder = w.lastSaveForm.profiles.map(p => p.id).join("+");
  const plist = pb.querySelector(".plist");
  const prows = [...pb.querySelectorAll(".prow")];
  prows.forEach((r, i) => { r.getBoundingClientRect = () => ({ top: 100 + i * 40, bottom: 140 + i * 40, height: 40, left: 0, width: 600 }); });
  plist.getBoundingClientRect = () => ({ top: 100, bottom: 180, height: 80, left: 0, width: 600 });
  prows[0].querySelector(".grip").dispatchEvent(new w.MouseEvent("pointerdown", { bubbles: true, clientY: 110, button: 0 }));
  check("dragging lifts a copy and shows where it lands", [d.querySelectorAll(".prow.ghost").length, d.querySelectorAll(".dropline").length], [1, 1]);
  d.dispatchEvent(new w.MouseEvent("pointermove", { bubbles: true, clientY: 175 }));
  d.dispatchEvent(new w.MouseEvent("pointerup", { bubbles: true })); await sleep(350);
  check("dropping swaps the order and saves it", w.lastSaveForm.profiles.map(p => p.id).join("+") !== beforeOrder, true);
  check("and the helpers are cleaned up", [d.querySelectorAll(".prow.ghost").length, d.querySelectorAll(".dropline").length], [0, 0]);
  d.getElementById("profadd").click(); await sleep(150);
  check("adding opens the same dialog, titled anew", d.querySelector(".modal .mtitle").textContent, "New prompt");
  d.querySelector(".modal .btn.ghost").click(); await sleep(200);

  const pdel = () => pb.querySelector('button[data-a="pdel"]');
  const profsBefore = w.lastSaveForm.profiles ? w.lastSaveForm.profiles.length : 2;
  pdel().click(); await sleep(200);
  check("deleting a prompt asks first", !!d.querySelector(".modal-bg"), true);
  d.querySelector(".modal .btn.ghost").click(); await sleep(250);
  check("saying no keeps the prompt", pb.querySelectorAll("input.profcb").length, 2);
  pdel().click(); await sleep(200);
  d.querySelector(".modal .btn.yes").click(); await sleep(400);
  check("saying yes removes it and saves at once", w.lastSaveForm.profiles.length, profsBefore - 1);

  tab("post"); await sleep(30);
  check("the local model is summed up in the card", !!d.querySelector("#p-post #llm_sum"), true);
  check("the catalog button is gone from the card", !!d.querySelector("#p-post #llm_catalog"), false);
  check("the model is chosen from a list of the installed ones", [d.getElementById("llm_pick").tagName, [...d.getElementById("llm_pick").options].map(o=>o.value), d.getElementById("llm_pick").value], ["SELECT", ["model.gguf"], "model.gguf"]);
  check("the card says the size and the memory", [...d.querySelectorAll("#llm_sum .sumk")].map(k=>k.textContent), ["model", "size", "memory"]);
  check("the card has no download, unload or delete icons of its own", d.querySelectorAll("#src_local .iconbtn").length, 0);
  check("the plates of the jump grid shrink in a narrow window instead of leaving the card", [html.includes(".jumpgrid{display:grid;grid-template-columns:minmax(0,max-content) minmax(0,max-content);"), html.includes(".jumpgrid .hfhome{margin-left:0;max-width:100%}")], [true, true]);
  check("two plates lead to the models tab, one under the other", [...d.querySelectorAll("#post_jump .jumpgrid > *")].map(e=>e.textContent), ["Find and download another model:", "Models: Search on Hugging Face →", "Delete one you do not need:", "Models: Installed models →"]);
  check("the Hugging Face link is gone from the card heading", !!d.querySelector("#src_local .srchead .hfhome"), false);
  tab("library"); await sleep(250);
  const llmRow = () => d.querySelector('#lib_have_list .librow[data-key="llm:model.gguf"]');
  check("the editor model has its row among the installed models", !!llmRow(), true);
  check("a warm model says it sits in memory", llmRow().querySelector(".pchip").textContent, "in memory");
  const ejectBtn = () => llmRow().querySelector('button[data-lib="unload"]');
  check("and offers to free it", !!ejectBtn(), true);
  ejectBtn().click(); await sleep(250);
  check("ejecting asks the program to drop the model", w.llmUnloads, 1);
  check("the chip and the button go with the model", [!!llmRow().querySelector(".pchip"), !!ejectBtn()], [false, false]);
  check("nothing is searched yet: only the field is shown", ["hf_ramline", "hf_fitline", "hf_results"].map(id=>d.getElementById(id).style.display), ["none", "none", "none"]);
  check("the count stays out of sight as well", d.querySelector("#proc-search .filtrow").style.display, "none");
  check("the result area still invites a search", !!d.querySelector("#hf_results .searchempty"), true);
  const del = () => llmRow().querySelector('button[data-lib="del"]');
  check("the editor model can be deleted", !!del(), true);
  del().click(); await sleep(60);
  check("deleting a model asks first", !!d.querySelector(".modal-bg"), true);
  const lastModal = () => [...d.querySelectorAll(".modal")].pop();
  check("the question is asked in the app style, not by the browser", lastModal().querySelectorAll(".btn").length, 2);
  check("the way out comes first, the action second", [...lastModal().querySelectorAll(".btn")].map(b=>b.className), ["btn ghost", "btn yes"]);
  check("the question keeps the focus on the way out", d.activeElement.className, "btn ghost");
  check("the question is a dialog for the reader", d.querySelector(".modal").getAttribute("aria-modal"), "true");
  check("the window behind is out of reach while it is open", !!d.querySelector(".content[inert]"), true);
  d.dispatchEvent(new w.KeyboardEvent("keydown", { key: "Tab", bubbles: true }));
  check("Tab moves between the two answers and no further", d.activeElement.className, "btn yes");
  d.dispatchEvent(new w.KeyboardEvent("keydown", { key: "Escape", bubbles: true }));
  await sleep(150);
  check("Escape closes it as a no", d.querySelectorAll(".modal").length, 0);
  check("and the model stays", !!llmRow(), true);
  del().click(); await sleep(150);
  d.querySelector(".modal .btn.yes").click(); await sleep(350);
  check("the question closes with the answer", d.querySelectorAll(".modal").length, 0);
  check("the deleted model leaves the list", !!llmRow(), false);
  d.getElementById("hf_q").value = "qwen";
  d.getElementById("hf_q").dispatchEvent(new w.Event("input", { bubbles: true }));
  d.getElementById("hf_find").click(); await sleep(300);
  check("the magnifier is the search button", d.getElementById("hf_find").tagName, "BUTTON");
  check("there is no separate search button", !!d.getElementById("hf_go"), false);
  check("a finished search counts what it found", d.getElementById("hf_count").textContent, "found 1");
  check("memory is spelled out in words", d.getElementById("hf_ramline").textContent, "Memory available: 8.8 GB of 16 GB");
  check("and the colour key sits on its own line", d.getElementById("hf_fitline").textContent, "●fits●tight●not enough RAM");
  const repo = d.querySelector(".hfrepo");
  check("a found repository is a button too", !!repo, true);
  check("and it says whether it is open", repo.getAttribute("aria-expanded"), "false");
  repo.click(); await sleep(300);
  check("opening it lists the files that fit this computer", d.querySelectorAll('#hf_results button[data-repo]').length, 1);
  check("and the button now says it is open", d.querySelector(".hfrepo").getAttribute("aria-expanded"), "true");
  check("the too-big files are counted, not silently dropped", d.getElementById("hf_results").textContent.includes("hidden: 1"), true);
  const fitBox = d.getElementById("hf_fit");
  check("the fit filter is a visible choice", !!fitBox && fitBox.checked, true);
  fitBox.checked = false; fitBox.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(100);
  check("turning it off shows everything", d.querySelectorAll('#hf_results button[data-repo]').length, 2);
  check("a file name cannot bring its own attributes along", d.querySelectorAll("#hf_results [data-evil]").length, 0);
  check("and the name is kept whole", d.querySelector("#hf_results button[data-file]").dataset.file, EVIL_FILE);
  fitBox.checked = true; fitBox.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(100);
  d.getElementById("hf_clr").click(); await sleep(150);
  check("the cross clears the search and leaves only the field", [d.getElementById("hf_q").value, d.getElementById("hf_results").style.display], ["", "none"]);


  tab("models"); await sleep(120);
  rowFor("en").click(); await sleep(150);
  const nemo = () => d.querySelector('#langlist .pcard[data-id="nemotron-3.5"]');
  const pickAbsent = async () => { const s = nemo().querySelector("input.psw"); s.checked = true; s.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(80); };
  check("the recommended model is offered although it is not here", !!nemo(), true);
  const dl0 = w.dlCalls.length;
  await pickAbsent();
  check("picking a model that is not here asks first", !!d.querySelector(".modal-bg"), true);
  check("the question wears a title", d.querySelector(".modal .mtitle").textContent, "Downloading a model");
  check("the question names the model and its size", d.querySelector(".modal p").textContent.includes("Nemotron 3.5") && d.querySelector(".modal p").textContent.includes("651 MB"), true);
  d.querySelector(".modal .btn.ghost").click(); await sleep(250);
  check("saying no downloads nothing", w.dlCalls.length, dl0);
  check("saying no keeps the old choice", "en" in (w.lastSaveForm.lang_models || {}), false);

  await pickAbsent();
  d.querySelector(".modal .btn.yes").click(); await sleep(250);
  check("saying yes starts the download", w.dlCalls.slice(dl0), ["nemotron-3.5"]);
  check("agreeing pins the language to the model at once", w.lastSaveForm.lang_models.en, "nemotron-3.5");
  check("the running download is announced above the languages", d.querySelector("#langlist .dlline").textContent.includes("Nemotron 3.5"), true);
  check("the card shows the progress with a way to stop it", !!d.querySelector('#langlist button[data-a="cancel"][data-id="nemotron-3.5"]'), true);
  d.querySelector('#langlist button[data-a="cancel"][data-id="nemotron-3.5"]').click(); await sleep(250);
  check("stopping asks the program to stop", w.cancelCalls.slice(-1), ["nemotron-3.5"]);
  check("stopping puts the language back to what it had", "en" in (w.lastSaveForm.lang_models || {}), false);
  check("a stopped download says in words that the model is not here", nemo().querySelector(".psize").textContent, "not installed · 651 MB");
  check("and still offers no arrow", !!nemo().querySelector('button[data-a="dl"]'), false);
  await pickAbsent();
  d.querySelector(".modal .btn.yes").click(); await sleep(250);
  w.finishDl("nemotron-3.5"); await sleep(1400);
  check("and the program says the model is ready", d.getElementById("st_saved").textContent, "Model downloaded — pick it to switch");
  check("the language keeps the model it asked for", w.lastSaveForm.lang_models.en, "nemotron-3.5");
  d.querySelector("#langlist .lpick button.mini:last-child").click(); await sleep(250);

  // a download that fails must leave its reason on the card and must not leave
  // the language pointing at a model that never arrived
  w.setModelState("nemotron-3.5", "absent"); await w.refreshModels(); await sleep(120);
  await pickAbsent();
  d.querySelector(".modal .btn.yes").click(); await sleep(250);
  check("agreeing pins the language while the download runs", w.lastSaveForm.lang_models.en, "nemotron-3.5");
  w.failDl("nemotron-3.5", "the disk is full"); await sleep(1400);
  check("a failed download says why, in the toast", d.getElementById("st_saved").textContent, "the disk is full");
  check("and the reason stays on the card", nemo().querySelector(".pdesc.perr").textContent, "the disk is full");
  check("and the language goes back to what it had", "en" in (w.lastSaveForm.lang_models || {}), false);
  nemo().querySelector("input.psw").click(); await sleep(150);
  d.querySelector(".modal .btn.yes").click(); await sleep(250);
  w.finishDl("nemotron-3.5"); await sleep(1400);
  check("and a second try clears it", !nemo().querySelector(".pdesc.perr"), true);

  tab("library"); await sleep(250);
  const activeDel = () => d.querySelector('#lib_have_list .librow[data-key="asr:small"] button[data-lib="del"]');
  check("the model in use can be removed too — that is the way out of a full disk", !!activeDel(), true);
  activeDel().click(); await sleep(150);
  check("removing a model in use says what it serves and what follows", d.querySelector(".modal p").textContent, "The “Small” model is used for dictation: русский. Delete it? The Auto-detect model will work in its place.");
  d.querySelector(".modal .btn.yes").click(); await sleep(400);
  check("and the program is told this was meant", w.delCalls[w.delCalls.length - 1], ["small", true]);
  check("the language it served goes back to Auto-detect", "ru" in (w.lastSaveForm.lang_models || {}), false);
  w.setModelState("nemotron-3.5", "absent"); await w.refreshModels(); await sleep(80);
  tab("about"); await sleep(60);
  check("about section shown", shown("about"), true);
  check("about holds the version and the modules it is built from", d.querySelectorAll("#p-about .card").length, 2);
  check("every external module is listed", d.querySelectorAll("#p-about #deps .deprow").length >= 12, true);
  check("each one names its licence", d.querySelector("#p-about #deps .deprow .dl").textContent, "MIT");
  check("and says what it is used for here", d.querySelector("#p-about #deps .deprow .dw").textContent.length > 20, true);
  check("every dependency shows its address", d.querySelectorAll("#p-about #deps .deprow .du").length, d.querySelectorAll("#p-about #deps .deprow").length);
  check("the address opens the project page", d.querySelector("#p-about #deps .deprow .du").textContent.startsWith("github.com"), true);
  tab("help"); await sleep(60);
  check("the guide lives on its own page", shown("help") && d.querySelectorAll("#p-help .card").length === 1, true);
  tab("contacts"); await sleep(60);
  const ccards = [...d.querySelectorAll("#p-contacts #contact_cards .scard.ccard")];
  check("contacts is one card of three ways to reach out", shown("contacts") && ccards.length === 3, true);
  check("each card has a name, what it is for, an address and one button at its bottom", ccards.map((c) => [c.querySelector(".k").textContent, c.querySelector(".cwhy").textContent, !!c.querySelector(".cval"), c.querySelectorAll("button:not(.ccopy)").length, c.lastElementChild.classList.contains("cmain")]), [["S_CONTACT_MAIL", "S_CONTACT_MAIL_WHY", true, 1, true], ["S_CONTACT_REPO", "S_CONTACT_REPO_WHY", true, 1, true], ["S_CONTACT_ISSUES", "S_CONTACT_ISSUES_WHY", true, 1, true]]);
  check("the buttons say what they do", ccards.map((c) => c.querySelector("button.cmain").textContent), ["S_CONTACT_WRITE", "S_CONTACT_OPEN", "S_CONTACT_REPORT"]);
  check("the addresses are spelled out in full as plain text, not links", [d.getElementById("contact_mail").textContent, d.getElementById("contact_repo").textContent, d.getElementById("contact_issues").textContent, d.querySelectorAll("#p-contacts .lnk").length, [...d.querySelectorAll("#p-contacts .cval")].some((v) => !!v.onclick)], ["holdtotype@outlook.com", "github.com/Vitalii-Yemets/holdtotype", "github.com/Vitalii-Yemets/holdtotype/issues", 0, false]);
  check("they may break only after a slash and before the at sign", [...d.querySelectorAll("#p-contacts .cval")].map((v) => v.querySelectorAll("wbr").length), [1, 2, 3]);
  const copyBtn = d.getElementById("mail_copy");
  check("the copy button is a small icon beside the mail address, with a tip", [copyBtn.classList.contains("iconbtn"), copyBtn.parentElement === d.getElementById("contact_mail").parentElement, copyBtn.title || copyBtn.dataset.tip, copyBtn.getAttribute("aria-label"), !!copyBtn.querySelector("svg")], [true, true, "S_CONTACT_COPY", "S_CONTACT_COPY", true]);
  copyBtn.click(); await sleep(200);
  check("the address can be copied", w.mailCopies, 1);
  check("copying says it copied", d.getElementById("st_saved").textContent, "Copied");
  d.getElementById("contact_mail").click(); await sleep(120);
  check("the address itself opens nothing", w.mailOpens, 0);
  d.getElementById("mail_write").click(); await sleep(120);
  check("Write opens the mail program", w.mailOpens, 1);
  d.getElementById("repo_open").click(); await sleep(120);
  check("Open opens the repository", w.repoOpens, 1);
  d.getElementById("issues_open").click(); await sleep(120);
  check("Report opens the page of bugs and ideas", w.issuesOpens, 1);
  check("the three cards stand in one row of equal height with the buttons pressed to the bottom", [html.includes("#contact_cards{grid-template-columns:repeat(3,minmax(0,1fr));align-items:stretch;margin:0}"), html.includes(".scard.ccard .cmain{align-self:stretch;margin:auto 0 0;")], [true, true]);
  check("no biography is left on the tab", d.querySelectorAll("#p-contacts ul").length, 0);
  check("the prompts stand on their own page too", !!d.querySelector("#p-post #profbody"), true);
  check("out of the expert fold", !!d.querySelector("#p-post .card[data-adv]"), false);
  tab("post"); await sleep(60);
  const master = d.getElementById("post_enabled");
  check("post-processing has one master switch", master.type, "checkbox");
  check("with no model left the heading warns about it", d.getElementById("post_warn").textContent, "on, but no model is picked");
  master.checked = false; master.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(200);
  check("turning it off is saved", w.lastSaveForm.post_enabled, false);
  check("and the cards below dim out", d.getElementById("post_model_card").className.includes("offdim") && d.getElementById("post_prompts_card").className.includes("offdim"), true);
  master.checked = true; master.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(200);
  check("turning it back lights them up", d.getElementById("post_model_card").className.includes("offdim"), false);
  check("the local model is the source out of the box", d.getElementById("src_local").className.includes("on"), true);
  check("the external card is marked as the idle one", d.getElementById("src_api").className.includes("idle"), true);
  const flipSrc = async (id) => { const s = d.getElementById(id); s.checked = true; s.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(200); };
  check("each source card carries a switch", d.querySelectorAll("#p-post input.srcpick").length, 2);
  check("the local one is on out of the box", d.getElementById("pick_local").checked, true);
  await flipSrc("pick_api");
  check("flipping the switch moves the work to the server", w.lastSaveForm.post_source, "api");
  check("an unset server is flagged beside the heading", d.getElementById("post_warn").textContent, "on, but the server is not set up");
  await flipSrc("pick_local");
  check("back on local the warning names the missing model", d.getElementById("post_warn").textContent, "on, but no model is picked");
  await flipSrc("pick_api");
  check("and the marks trade places", d.getElementById("src_api").className.includes("on") && d.getElementById("src_local").className.includes("idle"), true);
  check("the switches follow the choice", [d.getElementById("pick_api").checked, d.getElementById("pick_local").checked], [true, false]);
  await flipSrc("pick_local");
  check("switching back is one flick too", w.lastSaveForm.post_source, "local");
  check("the external server is summed up, not spelled out", !!d.getElementById("api_sum"), true);
  check("while nothing is set the card says so", d.querySelector("#api_sum .sumv").textContent, "not set up — post-processing runs locally");
  check("and the button offers to set it up", d.getElementById("api_edit").textContent, "Set up");
  check("no warning shows while it is empty", d.getElementById("postapi_warn").textContent, "");
  d.getElementById("api_edit").click(); await sleep(150);
  check("the settings live in a titled dialog", d.querySelector(".modal .mtitle").textContent, "External server");
  d.querySelector(".modal .apiurl").value = "https://api.example.com/v1";
  d.querySelector(".modal .apimodel").value = "gpt-4.1-mini";
  d.querySelector(".modal .apikey").value = "sk-secret";
  d.querySelector(".modal .btn.yes").click(); await sleep(250);
  check("pointing the prompts outward asks first", !!d.querySelector(".modal-bg"), true);
  check("and the question names the address", d.querySelector(".modal p").textContent.includes("api.example.com"), true);
  d.querySelector(".modal .btn.ghost").click(); await sleep(250);
  check("saying no leaves the card untouched", [w.lastSaveForm.post_api_url, w.postKeys.length], ["", 0]);
  d.getElementById("api_edit").click(); await sleep(150);
  d.querySelector(".modal .apiurl").value = "https://api.example.com/v1";
  d.querySelector(".modal .apimodel").value = "gpt-4.1-mini";
  d.querySelector(".modal .apikey").value = "sk-secret";
  d.querySelector(".modal .btn.yes").click(); await sleep(250);
  d.querySelector(".modal .btn.yes").click(); await sleep(400);
  check("saying yes applies the address", w.lastSaveForm.post_api_url, "https://api.example.com/v1");
  check("the key goes to the program, not into the config form", w.postKeys, ["sk-secret"]);
  check("no later save carries the key along", Object.keys(w.lastSaveForm).includes("post_api_key"), false);
  check("the honest warning appears", d.getElementById("postapi_warn").textContent.includes("recognized text"), true);
  check("the summary now lists what is set", [...d.querySelectorAll("#api_sum .sumv")].map(e=>e.textContent), ["https://api.example.com/v1", "gpt-4.1-mini", "key saved (encrypted with Windows DPAPI)", "30 s"]);
  check("and the warning by the heading clears itself", d.getElementById("post_warn").style.display, "none");
  const pcb = () => d.querySelector("#profbody input.profcb");
  pcb().checked = false; pcb().dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(200);
  check("with no prompt checked the heading says the work is idle", d.getElementById("post_warn").textContent, "on, but no prompt is checked");
  pcb().checked = true; pcb().dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(200);
  check("checking one back clears it", d.getElementById("post_warn").style.display, "none");
  check("and the button switches to changing it", d.getElementById("api_edit").textContent, "Change");
  check("setting an address puts the work on that server", w.lastSaveForm.post_source, "api");
  check("the card offers a test beside Change, to its left", [...d.querySelectorAll("#src_api .acts button")].map(b => b.id), ["api_test", "api_clear", "api_edit"]);
  check("and with something saved, a way to wipe it", d.getElementById("api_clear").style.display, "");
  w.setPostTestOK(false);
  d.getElementById("api_test").click(); await sleep(300);
  check("a failed test says why, under the honest warning", d.getElementById("postapi_err").textContent, "no credits left");
  check("and the test goes to the address that is set", w.postTests[w.postTests.length - 1][0], "https://api.example.com/v1");
  w.setPostTestOK(true);
  d.getElementById("api_test").click(); await sleep(300);
  check("an answering server clears the red line", d.getElementById("postapi_err").textContent, "");
  w.setPostErr("Cleanup: no credits left");
  await w.refreshState(); await sleep(60);
  check("a failure during dictation shows up there too", d.getElementById("postapi_err").textContent, "Cleanup: no credits left");
  w.setPostErr("");
  await w.refreshState(); await sleep(60);
  check("and a later good run wipes it", d.getElementById("postapi_err").textContent, "");
  d.getElementById("api_edit").click(); await sleep(150);
  check("the dialog keeps the test out of it", !!d.getElementById("fm_test"), false);
  check("a saved key shows as dots, so it is clear one is there", d.querySelector(".modal .apikey").value, "••••••••••••");
  d.querySelector(".modal .btn.ghost").click(); await sleep(250);
  d.getElementById("api_edit").click(); await sleep(150);
  check("a saved key can be deleted from the dialog", d.getElementById("fm_extra").textContent, "Delete the key");
  d.querySelector(".modal .btn.ghost").click(); await sleep(200);
  d.getElementById("api_edit").click(); await sleep(150);
  d.querySelector(".modal .apiurl").value = "";
  d.querySelector(".modal .btn.yes").click(); await sleep(350);
  check("clearing the address needs no question", [!!d.querySelector(".modal-bg"), w.lastSaveForm.post_api_url], [false, ""]);
  check("a saved key alone still offers a cleanup", d.getElementById("api_clear").style.display, "");
  d.getElementById("api_clear").click(); await sleep(250);
  check("wiping the server asks first", !!d.querySelector(".modal-bg"), true);
  d.querySelector(".modal .btn.yes").click(); await sleep(400);
  check("saying yes drops the key and hands the work back to the local model", [w.postKeys[w.postKeys.length - 1], w.lastSaveForm.post_source], ["", "local"]);
  check("and with nothing left the button hides again", d.getElementById("api_clear").style.display, "none");

  const before = w.saveCalls;
  const sw = d.getElementById("auto_enter");
  sw.checked = !sw.checked; sw.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(220);
  check("a toggle applies itself, no Save needed", w.saveCalls > before, true);

  check("no permanent mode line in the status bar", !!d.getElementById("st_level"), false);
  check("no switching from the status bar", !!d.getElementById("st_levelbtn"), false);
  tab("contacts"); await sleep(30);
  check("the contacts page carries the mail address", d.getElementById("contact_mail").textContent, "holdtotype@outlook.com");
  check("no repository row is left on the about page", !!d.getElementById("about_repo"), false);
  tab("history"); await sleep(30);
  const skipStore = d.getElementById("history_skip");
  const savesBeforeSkip = w.saveCalls;
  d.getElementById("hist_skip_add").click(); await sleep(300);
  check("adding a program opens a titled dialog", d.querySelector(".modal .mtitle").textContent, "Adding a program");
  check("the name field stands under its own label", !!d.querySelector(".modal .fmfield input.skipname"), true);
  check("and the open programs are offered as switch chips", d.querySelectorAll(".modal .appchip").length, 3);
  check("each chip switch keeps its size: a 22 by 12 track and an 8 px knob that moves 10 px", [html.includes(".cmdchip.appchip i{width:22px;height:12px;"), html.includes(".cmdchip.appchip i::after{content:\"\";position:absolute;top:1px;left:1px;width:8px;height:8px;"), html.includes("transform:translateX(10px)}")], [true, true, true]);
  check("outside the terminal design the chip switch takes its shape and colours from the window's switch", [html.includes('html:not([data-skin="terminal"]) .cmdchip.appchip i{border-color:var(--dim);border-radius:var(--switchr);background:var(--swbg)}'), html.includes('html:not([data-skin="terminal"]) .cmdchip.appchip i::after{border-radius:var(--dotr,calc(var(--r) * .6))}'), html.includes('html:not([data-skin="terminal"]) .cmdchip.appchip.on i{border-color:var(--swonline);background:var(--swonbg)}'), html.includes('html:not([data-skin="terminal"]) .cmdchip.appchip.on i::after{background:var(--swknob)}')], [true, true, true, true]);
  check("the terminal design keeps its own chip switch", [html.includes(".cmdchip.appchip i{width:22px;height:12px;border:1px solid var(--btnline);border-radius:calc(var(--r) * .4);background:var(--field);"), html.includes(".cmdchip.appchip i::after{content:\"\";position:absolute;top:1px;left:1px;width:8px;height:8px;border-radius:calc(var(--r) * .3);background:var(--dim);"), html.includes(".cmdchip.appchip.on i{background:var(--on)}"), html.includes(".cmdchip.appchip.on i::after{background:var(--hi);box-shadow:var(--higlow);transform:translateX(10px)}"), /html\[data-skin="terminal"\][^{]*appchip/.test(html)], [true, true, true, true, false]);
  check("with nothing picked the count says so", d.querySelector(".modal .pickcount").textContent, "Nothing picked");
  [...d.querySelectorAll(".modal .appchip")].filter(c => c.textContent.includes("keepass"))[0].click(); await sleep(60);
  [...d.querySelectorAll(".modal .appchip")].filter(c => c.textContent.includes("Telegram"))[0].click(); await sleep(60);
  check("picking two counts them out of the offered", d.querySelector(".modal .pickcount").textContent, "2 of 3 picked");
  d.querySelector(".modal input.skipname").value = "game.exe";
  d.querySelector(".modal .btn.yes").click(); await sleep(300);
  check("the typed one and the picked ones all land in the list", skipStore.value, "game.exe, keepass.exe, Telegram.exe");
  check("and each is a chip", d.querySelectorAll("#hist_skip_list .cmdchip").length, 3);
  check("and the change saves itself", w.saveCalls > savesBeforeSkip, true);
  d.querySelector("#hist_skip_list .cmdchip .cbtn.redit").click(); await sleep(300);
  check("the pencil opens the same dialog, retitled", d.querySelector(".modal .mtitle").textContent, "Editing the program");
  check("with the name already in the field", d.querySelector(".modal input.skipname").value, "game.exe");
  check("and no program picker in the way", d.querySelectorAll(".modal .appchip").length, 0);
  d.querySelector(".modal input.skipname").value = "game2.exe";
  d.querySelector(".modal .btn.yes").click(); await sleep(300);
  check("editing renames it in place", skipStore.value, "game2.exe, keepass.exe, Telegram.exe");
  d.getElementById("skip_filter").value = "kee";
  d.getElementById("skip_filter").dispatchEvent(new w.Event("input", { bubbles: true })); await sleep(120);
  check("the filter narrows the chips", d.querySelectorAll("#hist_skip_list .cmdchip").length, 1);
  d.getElementById("skip_filter_clear").click(); await sleep(120);
  check("and the cross brings them back", d.querySelectorAll("#hist_skip_list .cmdchip").length, 3);
  d.querySelector("#hist_skip_list .cmdchip .cbtn.rdel").click(); await sleep(250);
  check("the chip's cross takes one away", skipStore.value, "keepass.exe, Telegram.exe");

  const omni = d.getElementById("omni");
  omni.value = "S_RELOAD_CFG"; omni.dispatchEvent(new w.Event("input")); await sleep(120);
  check("search jumps to the section", shown("system"), true);
  check("search highlights the row", d.querySelectorAll(".row.hit").length, 1);
  omni.value = "9100"; omni.dispatchEvent(new w.Event("input")); await sleep(120);
  check("what moved into a card is still findable", d.querySelectorAll("#srv_local_sum .sumrow.hit").length, 1);
  omni.value = "S_RELOAD_CFG"; omni.dispatchEvent(new w.Event("input")); await sleep(120);
  check("search says how many it found", /^1\/\d+$/.test(d.getElementById("ocount").textContent), true);
  const firstHit = d.querySelector(".hit");
  const total = Number(d.getElementById("ocount").textContent.split("/")[1]);
  omni.dispatchEvent(new w.KeyboardEvent("keydown", { key: "Enter", bubbles: true })); await sleep(120);
  check("Enter walks to the next match", total > 1 ? d.querySelector(".hit") !== firstHit : d.querySelector(".hit") === firstHit, true);
  omni.value = "zzzznothing"; omni.dispatchEvent(new w.Event("input")); await sleep(120);
  check("a search with no matches says so", d.getElementById("ocount").textContent, "none");
  check("a search with no matches highlights nothing", d.querySelectorAll(".hit").length, 0);
  omni.value = "S_SEC_CMD"; omni.dispatchEvent(new w.Event("input")); await sleep(200);
  check("search finds a heading, not only a setting row", shown("text"), true);
  check("and the heading itself is what is highlighted", !!d.querySelector("#p-text .blklbl.hit"), true);
  omni.value = ""; omni.dispatchEvent(new w.Event("input")); await sleep(60);

  check("no save button left", !!d.querySelector(".footer"), false);

  const drag0 = w.dragCalls;
  const down = (el) => el.dispatchEvent(new w.MouseEvent("mousedown", { bubbles: true, button: 0 }));
  down(d.getElementById("omni"));
  down(d.querySelector(".cap"));
  check("title bar controls are not swallowed by the window drag", w.dragCalls, drag0);
  down(d.querySelector(".header h1"));
  check("empty title bar still drags the window", w.dragCalls, drag0 + 1);
  check("version sits in the status bar", !!d.querySelector("#statusbar #ver"), true);
  check("version left the title bar", !!d.querySelector(".header #ver"), false);


  tab("mic"); await sleep(120);
  const micSel = d.getElementById("mic_device");
  micSel.value = "dev1"; micSel.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);
  const savesBefore = w.saveCalls;
  w.setMicFails(true);
  micSel.value = "dev2"; micSel.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);
  check("a microphone that refuses is rolled back", micSel.value, "dev1");
  check("the refusal stays on screen", d.getElementById("mic_err").textContent, "Microphone busy");
  check("a refused microphone is not saved", w.saveCalls, savesBefore);
  w.setMicFails(false);

  w.setBackendErr("the recognizer did not start"); await sleep(1700);
  check("a broken engine turns the summary amber", d.getElementById("state_hero").className.includes("warn"), true);
  check("and says what happened instead of «ready»", d.getElementById("state_hero_sub").textContent, "the recognizer did not start");
  check("the trouble is listed as an alert", d.querySelectorAll("#state_alerts .stalert").length, 1);
  w.setBackendErr(""); await sleep(1700);
  check("a working engine takes the warning back", d.getElementById("state_hero").className.includes("warn"), false);
  check("and the alerts are gone", d.querySelectorAll("#state_alerts .stalert").length, 0);

  w.setRemote(true); await sleep(1700);
  check("no badge is hung in the status bar", !!d.getElementById("st_remote"), false);
  w.setRemote(false); await sleep(1700);
  w.setSttDown(true, true); await sleep(1700);
  check("an unreachable remote server is spelled out in the status bar", d.getElementById("st_main").textContent.includes("unavailable"), true);
  check("and it is spelled out in red", [d.getElementById("st_main").classList.contains("bad"), d.getElementById("st_led").classList.contains("bad")], [true, true]);
  w.setSttDown(false, false); await sleep(1700);

  check("with everything working no alert is shown", d.querySelectorAll("#state_alerts .stalert").length, 0);
  w.setBackendErr("port 8910 is busy"); await sleep(1700);
  check("a recognizer that will not start says why", d.querySelector("#state_alerts .stalert .statext").textContent, "port 8910 is busy");
  d.querySelector("#state_alerts .stalert .mini").click(); await sleep(1800);
  check("the alert offers to try again, and it reaches the program", w.retryCalls, 1);
  w.setBackendErr(""); await sleep(1700);
  check("a recognizer that came up takes the alert away", d.querySelectorAll("#state_alerts .stalert").length, 0);

  tab("dictation"); await sleep(80);
  const enterRow = d.getElementById("auto_enter").closest(".row");
  check("the label is tied to its switch", enterRow.querySelector("label").htmlFor, "auto_enter");
  const wasOn = d.getElementById("auto_enter").checked;
  enterRow.querySelector("label").click(); await sleep(200);
  check("clicking the text flips the switch", d.getElementById("auto_enter").checked, !wasOn);
  enterRow.querySelector("label").click(); await sleep(200);
  check("no unsaved-changes dialog left", !!d.getElementById("modalbg"), false);

  tab("system"); await sleep(80);
  const port = d.getElementById("server_port");
  port.value = "8999"; port.dispatchEvent(new w.Event("change", { bubbles: true }));
  await sleep(400);
  check("changing the port restarts the recognizer instead of asking", w.lastSave.message, "Restarting the recognizer…");
  check("nothing in the status bar asks for a restart", !!d.getElementById("st_pend"), false);

  check("the wizard stays out of the way until it is asked for", d.getElementById("wiz").classList.contains("on"), false);
  w.wizStart(); await sleep(150);
  check("the wizard covers the window", d.getElementById("wiz").classList.contains("on"), true);
  check("the wizard opens on the welcome step", d.getElementById("wz0").classList.contains("on"), true);
  check("the wizard walks three steps", d.querySelectorAll("#wizdots i").length, 3);
  check("there is no way back from the first step", d.getElementById("wiz_back").style.display, "none");
  check("the dictation language starts from the settings", d.getElementById("wiz_lang").value, "ru");
  check("Russian gets GigaAM, with its size", d.getElementById("wiz_mname").textContent, "GigaAM v3 · 232 MB");
  check("the card describes the model", d.getElementById("wiz_mdesc").textContent, "russian");
  check("and says what it was chosen for", d.getElementById("wiz_mpick").textContent, "Chosen for Русский");
  check("the download starts by itself", w.dlCalls[w.dlCalls.length - 1], "gigaam-v3");
  check("there is no download button to press", !!d.getElementById("wiz_dl"), false);
  check("the wizard shows the download running", d.getElementById("wiz_dlrow").style.display, "");
  check("and says it runs in the background", d.getElementById("wiz_dlout").textContent, "Downloading in the background, you can go on");
  check("the download can be put off", d.getElementById("wiz_dl_skip").style.display, "");
  check("a running download does not hold the way on", d.getElementById("wiz_next").disabled, false);
  check("the interface language is offered when it differs from the dictation language", d.getElementById("wiz_uirow").style.display, "");
  check("the interface language is offered right away", d.getElementById("wiz_ui").value, "en");
  w.setDlPct("gigaam-v3", 40); await sleep(1000);
  check("the bar follows the download", [d.getElementById("wiz_dlpct").textContent, d.getElementById("wiz_dlbar").style.width], ["40%", "40%"]);
  w.failDl("gigaam-v3", "the disk is full"); await sleep(1000);
  check("a failed download says why", d.getElementById("wiz_dlout").textContent, "The download stopped: the disk is full");
  check("and offers to try again", [d.getElementById("wiz_retry").style.display, d.getElementById("wiz_retry").textContent], ["", "Try again"]);
  check("and warns that dictation needs a model", d.getElementById("wiz_skipnote").style.display, "");
  check("a failed download takes the bar away", d.getElementById("wiz_dlrow").style.display, "none");
  check("a failed download does not hold the way on either", d.getElementById("wiz_next").disabled, false);
  const dlRetry = w.dlCalls.length;
  d.getElementById("wiz_retry").click(); await sleep(150);
  check("trying again downloads again", [w.dlCalls.length, w.dlCalls[w.dlCalls.length - 1]], [dlRetry + 1, "gigaam-v3"]);
  check("and the bar is back", d.getElementById("wiz_dlrow").style.display, "");
  const cancelLang = w.cancelCalls.length;
  const wizLang = d.getElementById("wiz_lang");
  wizLang.value = "en"; wizLang.dispatchEvent(new w.Event("change")); await sleep(300);
  check("another language stops the download it no longer needs", w.cancelCalls.slice(cancelLang), ["gigaam-v3"]);
  check("English gets Nemotron", d.getElementById("wiz_mname").textContent, "Nemotron 3.5 · 651 MB");
  check("chosen for English", d.getElementById("wiz_mpick").textContent, "Chosen for English");
  check("and its download starts at once", w.dlCalls[w.dlCalls.length - 1], "nemotron-3.5");
  check("the new language is saved", w.lastSaveForm.language, "en");
  check("the interface language row hides when it matches", d.getElementById("wiz_uirow").style.display, "none");

  d.getElementById("wiz_next").click(); await sleep(300);
  check("the second step is the try-out", d.getElementById("wz1").classList.contains("on"), true);
  check("the try-out names the shortcut", d.getElementById("wiz_hot").textContent, "ctrl+win");
  check("the try-out offers the microphones", d.getElementById("wiz_mic").options.length, 3);
  await sleep(300);
  check("the wizard meter follows the microphone", meterMoves(d, "wiz_micbar"), true);
  w.setDlPct("nemotron-3.5", 30); await sleep(1000);
  check("the try-out waits for the model", d.getElementById("wiz_trytext").textContent, "The model is still downloading (30%). The field comes alive as soon as it is ready.");
  check("the try-out waits for a phrase", d.getElementById("wiz_tryout").textContent, "Waiting for the first phrase…");
  check("the try-out offers a place to dictate into", !!d.getElementById("wiz_try"), true);
  check("the try-out does not hold the way on", d.getElementById("wiz_next").disabled, false);
  w.setReady(false); w.finishDl("nemotron-3.5"); await sleep(1000);
  check("a downloaded model is loaded first", d.getElementById("wiz_trytext").textContent, "Loading the model…");
  w.setReady(true); await sleep(1000);
  check("a ready engine asks for a phrase", d.getElementById("wiz_trytext").textContent, "Put the caret in the field below, hold ctrl+win, say a phrase and let go.");
  w.setModelState("small", "installed"); w.setModelState("nemotron-3.5", "active"); await sleep(1000);
  check("a streaming model promises live text on the plate", d.getElementById("wiz_trytext").textContent.endsWith(" With Nemotron 3.5 the words appear on the plate while you are still speaking."), true);
  w.setLastAt(1700000000000); await sleep(1000);
  check("the wizard repeats what it heard", d.getElementById("wiz_tryout").textContent, "Heard: hello");

  d.getElementById("wiz_next").click(); await sleep(300);
  check("the last step offers to start with Windows", !!d.getElementById("wiz_auto"), true);
  check("the box starts from what the installer chose, not forced on", d.getElementById("wiz_auto").checked, false);
  check("a finished download leaves no download note", d.getElementById("wiz_donedl").style.display, "none");
  check("the last button finishes instead of going on", d.getElementById("wiz_next").textContent, "Finish");
  check("there is nothing left to skip", d.getElementById("wiz_skip").style.display, "none");
  w.setAutorunNow(true);
  d.getElementById("wiz_back").click(); await sleep(300);
  d.getElementById("wiz_next").click(); await sleep(300);
  check("an installer that chose autostart leaves the box on", d.getElementById("wiz_auto").checked, true);
  const autorunBeforeFinish = w.autorunCalls.length;
  d.getElementById("wiz_next").click(); await sleep(250);
  check("finishing hides the wizard", d.getElementById("wiz").classList.contains("on"), false);
  check("finishing is remembered", w.wizardDone, 1);
  check("the autostart answer is passed on", [w.autorunCalls.length, w.autorunCalls[w.autorunCalls.length - 1]], [autorunBeforeFinish + 1, true]);
  check("finishing lands on the status screen", shown("state"), true);
  w.setModelState("nemotron-3.5", "installed"); w.setModelState("small", "active");

  w.wizStart(); await sleep(250);
  check("a second run opens on the language step", d.getElementById("wz0").classList.contains("on"), true);
  check("and starts the Russian model again", w.dlCalls[w.dlCalls.length - 1], "gigaam-v3");
  const dlSecond = w.dlCalls.length;
  d.getElementById("wiz_next").click(); await sleep(1000);
  check("the try-out says the model is still on its way", d.getElementById("wiz_trytext").textContent.startsWith("The model is still downloading ("), true);
  d.getElementById("wiz_next").click(); await sleep(300);
  check("the last step says the model is still downloading", d.getElementById("wiz_donedl").style.display, "");
  d.getElementById("wiz_back").click(); await sleep(150);
  d.getElementById("wiz_back").click(); await sleep(300);
  check("coming back does not start a second download", w.dlCalls.length, dlSecond);
  check("and shows the one that runs", d.getElementById("wiz_dlrow").style.display, "");
  const cancelLater = w.cancelCalls.length;
  d.getElementById("wiz_dl_skip").click(); await sleep(150);
  check("download later stops the download", w.cancelCalls.slice(cancelLater), ["gigaam-v3"]);
  check("and warns that dictation needs a model", d.getElementById("wiz_skipnote").style.display, "");
  check("putting the download off takes the bar away", d.getElementById("wiz_dlrow").style.display, "none");
  check("putting the download off keeps the way on open", d.getElementById("wiz_next").disabled, false);
  check("the download can still be started by hand", [d.getElementById("wiz_retry").style.display, d.getElementById("wiz_retry").textContent], ["", "Download"]);
  d.getElementById("wiz_retry").click(); await sleep(150);
  check("and that starts it", [w.dlCalls.length, w.dlCalls[w.dlCalls.length - 1]], [dlSecond + 1, "gigaam-v3"]);
  const cancelSkip = w.cancelCalls.length;
  d.getElementById("wiz_skip").click(); await sleep(250);
  check("skipping closes the wizard too", d.getElementById("wiz").classList.contains("on"), false);
  check("skipping is remembered, so it does not ask again", w.wizardDone, 2);
  check("skipping leaves the running download alone", w.cancelCalls.length, cancelSkip);

  const styleAt = html.indexOf("<style>");
  const css = html.slice(html.indexOf("}", html.indexOf(":root{", styleAt)), html.indexOf("</style>"));
  const shaped = [
    [".scard{", "border-radius:var(--r)"],
    [".hero{", "border-radius:var(--r)"],
    [".modal{", "border-radius:var(--panelr)"],
    ["button.btn{", "border-radius:var(--btnr)"],
    ["button.mini{", "border-radius:var(--btnr)"],
    ['html[data-skin="terminal"] .row>button.mini.eq', "min-width:186px"],
    ["input[type=text],input[type=number],input[type=password],select{", "border-radius:var(--fieldr)"],
    ["input[type=checkbox]{", "background:var(--swbg)"],
    ["input[type=checkbox]:checked{", "background:var(--swonbg)"],
    ["input[type=checkbox]:checked::after{", "background:var(--swknob)"],
    [".herokey{", "color:var(--keyfg)"],
    [".herokey{", "border:1px solid var(--keyline)"],
    ["input[type=checkbox]{", "border-radius:var(--switchr)"],
  ];
  for (const [sel, want] of shaped) {
    const at = css.indexOf(sel);
    const rule = at < 0 ? "" : css.slice(at, css.indexOf("}", at));
    check(`${sel} takes its corners from the skin`, rule.includes(want), true);
  }
  check("the switch on a dimmed card still takes clicks", css.includes(".srccard.idle>.srchead .srcpick,.srccard.idle>.srchead .srvpick{pointer-events:auto}"), true);
  check("neither block dims the card you did not pick", [css.includes("#stt_srv_card .srccard.idle>*"), css.includes("#post_model_card .srccard.idle>*")], [true, true]);
  check("both pickers take the skin's dot shape: square on terminal, round elsewhere", css.includes("input.srcpick,input.srvpick{appearance:none;-webkit-appearance:none;width:15px;height:15px;border:1px solid var(--dim);border-radius:var(--dotr)"), true);
  check("and the mark inside follows the same shape", [css.includes("input.srcpick::after,input.srvpick::after{content:\"\";position:absolute;top:3px;left:3px;width:7px;height:7px;border-radius:var(--dotr)"), css.includes("input.srcpick:checked::after,input.srvpick:checked::after{border-radius:var(--dotr)")], [true, true]);
  const skinned = [
    ["body::after{", "opacity:var(--scan)"],
    [".header h1{", "animation:var(--flicker)"],
    [".header{", "background:var(--titlebg)"],
    [".snav{", "background:var(--sidebg)"],
    ["button.btn{", "background:var(--btnbg)"],
    ["button.btn{", "text-transform:var(--caps)"],
    [".modal-bg{", "background:var(--scrim)"],
    [".content{", "scrollbar-gutter:stable both-edges"],
    [".hotkey-val{", "background:var(--keybg)"],
    [".hotkey-val{", "color:var(--keyfg)"],
    [".badge{", "color:var(--tagfg)"],
    [".badge{", "border:1px solid var(--tagline)"],
    [".stbdg{flex", "background:var(--tagbg)"],
    [".scard .led.on{", "background:var(--ok)"],
    [".miclevel i{", "background:var(--soft)"],
    [".miclevel i{", "width:var(--lvlw,4px)"],
    [".miclevel i.on{", "background:var(--hi)"],
    [".wizlvl i.on{", "background:var(--hi)"],
    [".miclevel.grow{", "width:100%"],
    [".mock-dot{", "background:var(--rec)"],
    ["button.cap.close:hover{", "background:var(--badbg)"],
    ["button.mini.danger:hover{", "border-color:var(--badline)"],
    [".toast{", "text-shadow:var(--amberglow)"],
    ["button.iconbtn.danger:hover{", "filter:var(--badfilter)"],
    ["button.mini{", "border:1px solid var(--btn2line)"],
    ["button.mini::before{", "content:var(--btnbo)"],
    ["button.mini::after{", "content:var(--btnbc)"],
    ["button.btn::before{", "content:var(--btnbo)"],
    ["button.btn::after{", "content:var(--btnbc)"],
  ];
  for (const [sel, want] of skinned) {
    const at = css.indexOf(sel);
    const rule = at < 0 ? "" : css.slice(at, css.indexOf("}", at));
    check(`${sel} follows the skin (${want})`, rule.includes(want), true);
  }
  const fieldRules = css.match(/(?:input[type=text]|.row select|.rulerow input|.replrow input|.advq select|.wizrow select)[^}]*{[^}]*}/g) || [];
  const strays = fieldRules.filter(r => /(?:^|;|{)(?:padding|font-size):s*(?!var(--fieldpad)|var(--ctlfs))/.test(r));
  check("no field sets its own height", strays, []);
  const literals = [...new Set((css.match(/#[0-9a-f]{6}/g) || []))].sort();
  check("no colour is written into the stylesheet by hand", literals, []);
  check("no face is nailed to Consolas outside the skin", /font:[^;]*Consolas/.test(css), false);
  check("native dropdowns follow the skin", css.includes("color-scheme:var(--scheme,dark)"), true);
  check("and no dark scheme is nailed down", /color-scheme:s*dark/.test(css), false);

  tab("subs"); await sleep(200);
  const sv = (id) => d.getElementById(id);
  const change = async (el, v) => { if (typeof v === "boolean") el.checked = v; else el.value = v; el.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(450); };
  check("the subtitles tab opens", shown("subs"), true);
  check("its name is in the sidebar", d.querySelector('.nav[data-p="subs"]').textContent, "S_NAV_SUBS");
  check("the state line says they are off", [sv("subs_state").dataset.phase, sv("subs_state").textContent], ["off", "Subtitles are off"]);
  check("the main button offers to start them", sv("subs_go").textContent, "Start subtitles");
  check("and it is the main action of the section", sv("subs_go").classList.contains("pri"), true);
  check("the people you talk to are mentioned", sv("subs_notice").textContent, "S_SUBS_NOTICE");
  check("the controls carry the config", [sv("subtitles_language").value, sv("subtitles_save").checked, sv("subtitles_lines").value, sv("subtitles_size").value], ["en", true, "3", "m"]);
  check("the language list matches the other ones", [...sv("subtitles_language").options].map(o=>o.value), [...sv("language").options].map(o=>o.value));
  check("a streaming model says the words come as they are spoken", sv("subs_model").textContent, "Nemotron 3.5 will write it: the words appear as they are spoken.");
  check("and nothing to warn about", sv("subs_case_row").style.display, "none");
  await change(sv("subtitles_language"), "de");
  check("the speech language reaches the save form", w.lastSaveForm.subtitles_language, "de");
  check("a Whisper model gets its warning", sv("subs_case").textContent.startsWith("Whisper Medium (q5) is a Whisper model"), true);
  check("next to the model line", [sv("subs_case_row").style.display, sv("subs_model").textContent], ["", "Whisper Medium (q5) will write it: the text appears after each phrase ends."]);
  sv("subs_case_go").click(); await sleep(150);
  check("the button jumps to the language list", shown("models"), true);
  check("with that language unfolded", (d.querySelector("#langlist .lrow.open") || {dataset: {}}).dataset.lang, "de");
  tab("subs"); await sleep(150);
  await change(sv("subtitles_language"), "fr");
  check("a model that is not installed says so", sv("subs_case").textContent, "Canary 180M Flash is chosen for this language but is not installed.");
  check("and promises no mode", sv("subs_model").style.display, "none");
  sv("subs_case_go").click(); await sleep(150);
  check("its button unfolds that language too", [shown("models"), (d.querySelector("#langlist .lrow.open") || {dataset: {}}).dataset.lang], [true, "fr"]);
  tab("subs"); await sleep(150);
  await change(sv("subtitles_language"), "es");
  check("with recognition elsewhere the phrases are said to go there", sv("subs_remote").style.display, "");
  check("and the processor warning stays away", sv("subs_case_row").style.display, "none");
  await change(sv("subtitles_language"), "en");
  check("a local engine says nothing about a server", sv("subs_remote").style.display, "none");
  await change(sv("subtitles_save"), false);
  check("saving the transcript reaches the save form", w.lastSaveForm.subtitles_save, false);
  await change(sv("subtitles_lines"), "5");
  check("the rows reach the save form", w.lastSaveForm.subtitles_lines, 5);
  check("the rows of text go from two to eight", [...sv("subtitles_lines").options].map((o) => o.value), ["2", "3", "4", "5", "6", "7", "8"]);
  await change(sv("subtitles_lines"), "8");
  check("eight rows reach the save form", w.lastSaveForm.subtitles_lines, 8);
  check("an ordinary save leaves the remembered sizes alone", w.lastSaveForm.subtitles_box, null);
  sv("subs_box_reset").click(); await sleep(300);
  check("the size button forgets the remembered sizes", w.lastSaveForm.subtitles_box, {});
  check("and says the window goes back to its default size", d.getElementById("st_saved").textContent, "The window goes back to its default size");
  await change(sv("subtitles_lines"), "5");
  check("and only that once", w.lastSaveForm.subtitles_box, null);
  check("the size row explains the mouse and the rows", sv("subs_box_reset").closest(".row").querySelector(".sub").textContent, "S_SUBS_BOX_SUB");
  const tiles = () => [...d.querySelectorAll("#subs_size_tiles .sizetile")];
  check("the text size is three tiles of letters, the chosen one marked, the list hidden", [tiles().map((t) => [t.dataset.v, t.querySelector(".sizeaa").textContent, t.querySelector(".sizeaa").style.fontSize, t.querySelector("input").getAttribute("aria-label"), t.title || t.dataset.tip]), tiles().filter((t) => t.classList.contains("on")).map((t) => t.dataset.v), sv("subtitles_size").hidden],
    [[["s", "Aa", "15px", "S_SUBS_SIZE_S", "S_SUBS_SIZE_S"], ["m", "Aa", "19px", "S_SUBS_SIZE_M", "S_SUBS_SIZE_M"], ["l", "Aa", "25px", "S_SUBS_SIZE_L", "S_SUBS_SIZE_L"]], ["m"], true]);
  check("the tiles are a group of radio buttons named for screen readers", [sv("subs_size_tiles").getAttribute("role"), sv("subs_size_tiles").getAttribute("aria-label"), tiles().every((t) => t.querySelector('input[type="radio"]').name === "subs_size_pick")], ["radiogroup", "S_SUBS_SIZE", true]);
  check("the chosen size is named beside the tiles", sv("subs_size_name").textContent, "S_SUBS_SIZE_M");
  tiles()[2].click(); await sleep(450);
  check("a click on a tile chooses the size and saves it", [w.lastSaveForm.subtitles_size, sv("subtitles_size").value, sv("subs_size_name").textContent, tiles()[2].classList.contains("on"), tiles()[1].classList.contains("on")], ["l", "l", "S_SUBS_SIZE_L", true, false]);
  const sizeRadio = tiles()[0].querySelector("input");
  sizeRadio.checked = true; sizeRadio.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(450);
  check("the keys move the choice the same way: the radio that gets checked chooses", [w.lastSaveForm.subtitles_size, sv("subs_size_name").textContent], ["s", "S_SUBS_SIZE_S"]);
  tiles()[2].click(); await sleep(450);
  check("the text size reaches the save form", w.lastSaveForm.subtitles_size, "l");
  check("the focus on a tile is visible", css.includes("#subs_size_row .sizetile input:focus-visible+.sizebox{outline:1px solid var(--green);outline-offset:2px}"), true);
  check("an ordinary save leaves the window place alone", [w.lastSaveForm.subtitles_custom, w.lastSaveForm.subtitles_position], [null, null]);
  check("the button that forgot the place is gone", !!sv("subs_place"), false);
  const swZones = d.querySelectorAll("#swscheme .ovzone");
  check("the window card has the same picture of a screen with nine places", [swZones.length, !!d.querySelector("#swscheme .ovcase"), !!d.querySelector("#swscheme .ovneck"), !!d.querySelector("#swscheme .ovbase")], [9, true, true, true]);
  check("the picture is the plate's own, not a copy in the page", d.querySelectorAll(".ovscheme").length, 2);
  check("and the plate keeps its own picture", [d.querySelectorAll("#ovscheme .ovzone").length, !!d.getElementById("ovmini"), !!d.getElementById("swmini")], [9, true, true]);
  check("there is no at-the-cursor choice for the window", !!d.querySelector("#p-subs #ov_caret, #p-subs [id*=caret]"), false);
  check("the window starts at the bottom of the screen", [d.getElementById("swmini").style.left, d.getElementById("swmini").style.top], ["50%", "85%"]);
  check("its own spot is off", sv("subs_free").checked, false);
  d.querySelector('#swscheme .ovzone[data-pos="top-left"]').click(); await sleep(300);
  check("clicking a place moves the window and saves itself", w.lastSaveForm.subtitles_position, "top-left");
  check("the miniature follows the chosen place", [d.getElementById("swmini").style.left, d.getElementById("swmini").style.top], ["12%", "15%"]);
  check("the plate does not move with it", [w.lastSaveForm.overlay_position, d.getElementById("ovmini").style.left], ["bottom", "50%"]);
  await change(sv("subtitles_save"), true);
  check("the place is sent only when it changed", w.lastSaveForm.subtitles_position, null);
  const swCrt = d.getElementById("swcrt");
  swCrt.getBoundingClientRect = () => ({ left: 0, top: 0, width: 156, height: 80 });
  check("dragging does nothing while its own spot is off", (() => { const before = w.saveCalls; swCrt.dispatchEvent(new w.MouseEvent("pointerdown", { clientX: 40, clientY: 20 })); return w.saveCalls === before; })(), true);
  const swFree = sv("subs_free");
  swFree.checked = true; swFree.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);
  check("its own spot hands the screen over", [w.lastSaveForm.subtitles_position, d.getElementById("swcrt").className.includes("free")], ["custom", true]);
  check("starting from the place chosen before", w.lastSaveForm.subtitles_custom["1920x1080"], { x: 0.12, y: 0.15 });
  check("and the hint says the window itself can be dragged", sv("subspos_sub").textContent, "drag the mark or the window itself — it lands anywhere");
  swCrt.dispatchEvent(new w.MouseEvent("pointerdown", { clientX: 117, clientY: 60 }));
  swCrt.dispatchEvent(new w.MouseEvent("pointermove", { clientX: 117, clientY: 60 }));
  swCrt.dispatchEvent(new w.Event("pointerup")); await sleep(300);
  check("dragging the mark remembers the fraction for this screen", w.lastSaveForm.subtitles_custom["1920x1080"], { x: 0.75, y: 0.75 });
  swFree.checked = false; swFree.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300);
  check("turning it off returns the last chosen place", w.lastSaveForm.subtitles_position, "top-left");
  w.subsPlace = { position: "custom", custom: { "1920x1080": { x: 0.3, y: 0.4 } } };
  await w.refreshState(); await sleep(50);
  check("a drag of the window itself shows on the next poll", [sv("subs_free").checked, d.getElementById("swmini").style.left, d.getElementById("swmini").style.top], [true, "30%", "40%"]);
  w.subsPlace = { position: "bottom", custom: { "1920x1080": { x: 0.3, y: 0.4 } } };
  await w.refreshState(); await sleep(50);
  check("and so does a place chosen elsewhere", [sv("subs_free").checked, d.getElementById("swmini").style.top], [false, "85%"]);
  check("with two monitors the window gets its own screen choice", [sv("subsmon_row").style.display, sv("subtitles_monitor").options.length, sv("subtitles_monitor").options[0].textContent], ["", 3, "The screen with the cursor"]);
  await change(sv("subtitles_monitor"), "1");
  check("the chosen screen is saved", [w.lastSaveForm.subtitles_monitor, w.lastSaveForm.overlay_monitor], ["1", ""]);
  await change(sv("subtitles_monitor"), "");
  sv("subs_go").click(); await sleep(700);
  check("the button starts them when they are off", w.subsCalls, ["start"]);
  check("the state line follows the poll", [sv("subs_state").dataset.phase, sv("subs_state").textContent], ["loading", "Loading Nemotron 3.5…"]);
  check("and the button turns into stop", sv("subs_go").textContent, "Stop subtitles");
  w.subsState = { phase: "listening", mode: "live", model: "Nemotron 3.5", lang: "en" };
  await w.refreshState();
  check("listening names the model and the mode", sv("subs_state").textContent, "Listening to the computer's sound · Nemotron 3.5, words as they are spoken");
  w.subsState = { phase: "listening", mode: "phrases", model: "Parakeet TDT 0.6B v3", lang: "en" };
  await w.refreshState();
  check("phrase mode says the text comes after each phrase", sv("subs_state").textContent, "Listening to the computer's sound · Parakeet TDT 0.6B v3, text after each phrase");
  w.subsState = { phase: "restarting", mode: "phrases", model: "Parakeet TDT 0.6B v3", lang: "en" };
  await w.refreshState();
  check("a restart is said in words", sv("subs_state").textContent, "Recognition is restarting…");
  sv("subs_go").click(); await sleep(700);
  check("the button stops them when they run", w.subsCalls, ["start", "stop"]);
  check("and the line goes back to off", sv("subs_state").dataset.phase, "off");
  check("without a shortcut the button invites to assign, with no cross beside it", [sv("subs_key").textContent, !!sv("subs_key_clear"), sv("subs_key").closest(".row").querySelectorAll("button").length], ["Assign…", false, 1]);
  const capSubs = w.captureCalls;
  sv("subs_key").click(); await sleep(60);
  check("the shortcut button asks the program to capture keys", w.captureCalls, capSubs + 1);
  w.comboCaptured("ctrl+alt+s", ""); await sleep(300);
  check("the captured combination reaches the save form", w.lastSaveForm.subtitles_hotkey, "ctrl+alt+s");
  check("the button shows it, still alone in its row as on the dictation tab", [sv("subs_key").textContent, sv("subs_key").closest(".row").querySelectorAll("button").length], ["ctrl+alt+s", 1]);
  sv("subs_key").click(); await sleep(60);
  w.comboCaptured("ctrl+alt+e", ""); await sleep(300);
  check("a combination another shortcut has is refused", w.lastSave.severity, "error");
  check("and the subtitles keep theirs", sv("subs_key").textContent, "ctrl+alt+s");
  await w.setSubsKey(""); await sleep(300);
  check("a shortcut removed elsewhere brings the invitation back", [w.lastSaveForm.subtitles_hotkey, sv("subs_key").textContent], ["", "Assign…"]);
  sv("subs_folder").click(); await sleep(60);
  check("the folder button opens the transcripts", w.transcriptOpens, 1);
  await change(sv("subtitles_language"), "fr");
  check("before the model is installed the tab says so", sv("subs_case_row").style.display, "");
  w.subsModels.fr.installed = true;
  await w.refreshModels(); await sleep(250);
  check("a refreshed model list reads the model again", [sv("subs_model").textContent, sv("subs_case_row").style.display], ["Canary 180M Flash will write it: the text appears after each phrase ends.", "none"]);
  for (const id of w.eval("modelRowsCache.filter(m=>m.state==='downloading').map(m=>m.id)")) w.finishDl(id);
  await w.refreshModels(); await sleep(1200);
  check("no model list refresh is left running", w.eval("modelRowsCache.some(m=>m.state==='downloading') || !!pendingDl"), false);
  tab("about"); await sleep(100);
  w.subsModels.fr.installed = false;
  await sleep(1200);
  tab("subs"); await sleep(250);
  check("coming back to the tab reads it again too", [sv("subs_model").style.display, sv("subs_case_row").style.display], ["none", ""]);
  await change(sv("subtitles_language"), "en");
  tab("state"); await sleep(150);
  const hero = sv("subs_hero");
  check("the status tab has a subtitles card", !!hero && hero.classList.contains("sthero"), true);
  check("it stands right under the dictation card, before the alerts", [hero.previousElementSibling.id, hero.nextElementSibling.id], ["state_hero", "state_alerts"]);
  check("it is built from the same pieces", [!!hero.querySelector(".led"), !!hero.querySelector(".sthbig"), !!hero.querySelector(".sthsub"), !!hero.querySelector(".stkeys .stcombo"), !!hero.querySelector(".stkeys .iconbtn.stgo")], [true, true, true, true, true]);
  const heroLed = () => [sv("subs_hero_led").classList.contains("on"), sv("subs_hero_led").classList.contains("warn")];
  w.subsState = { phase: "off" };
  await w.refreshState();
  check("off: the card says so with a hint", [sv("subs_hero_title").textContent, sv("subs_hero_sub").textContent], ["Subtitles are off", "start them — a call or a video becomes text on the screen"]);
  check("off: the lamp is dark", heroLed(), [false, false]);
  check("off: the button offers to start, short, with the full words as its hint", [sv("subs_hero_go").textContent, sv("subs_hero_go").dataset.tip], ["Start manually", "Start subtitles"]);
  w.subsState = { phase: "loading", mode: "live", model: "Nemotron 3.5", lang: "en" };
  await w.refreshState();
  check("loading: the tab's sentence and the model", [sv("subs_hero_title").textContent, sv("subs_hero_sub").textContent], ["Loading Nemotron 3.5…", "Nemotron 3.5 · words as they are spoken"]);
  check("loading: the lamp warns", heroLed(), [false, true]);
  w.subsState = { phase: "listening", mode: "live", model: "Nemotron 3.5", lang: "en" };
  await w.refreshState();
  check("listening: on, with the model and the mode", [sv("subs_hero_title").textContent, sv("subs_hero_sub").textContent], ["Subtitles are on", "Nemotron 3.5 · words as they are spoken"]);
  check("listening: the lamp is lit", heroLed(), [true, false]);
  check("listening: the button offers to stop, short, with the full words as its hint", [sv("subs_hero_go").textContent, sv("subs_hero_go").dataset.tip], ["Stop", "Stop subtitles"]);
  w.subsState = { phase: "restarting", mode: "phrases", model: "Parakeet TDT 0.6B v3", lang: "en" };
  await w.refreshState();
  check("restarting: the tab's sentence and phrase mode", [sv("subs_hero_title").textContent, sv("subs_hero_sub").textContent], ["Recognition is restarting…", "Parakeet TDT 0.6B v3 · text after each phrase"]);
  check("restarting: the lamp warns", heroLed(), [false, true]);
  w.subsState = { phase: "off" };
  await w.refreshState();
  const heroKeys = sv("subs_hero_keys");
  check("the right side is two rows: the shortcut row, then the button", [...heroKeys.children].map(el => el.classList.contains("stkrow") ? "stkrow" : el.id), ["stkrow", "subs_hero_go"]);
  check("the row holds the chips, the assign control and the arrow", [...heroKeys.querySelector(".stkrow").children].map(el => el.id), ["subs_hero_combo", "subs_hero_assign", "subs_hero_goto"]);
  check("without a shortcut there are no chips", sv("subs_hero_combo").style.display, "none");
  check("and the assign control stands in their place", [sv("subs_hero_assign").style.display, sv("subs_hero_assign").textContent], ["", "Assign…"]);
  const capHero = w.captureCalls;
  sv("subs_hero_assign").click(); await sleep(60);
  check("clicking it asks for a capture for the subtitles", [w.captureCalls, w.eval("captureFor")], [capHero + 1, "subs"]);
  w.comboCaptured("ctrl+alt+s", ""); await sleep(300);
  check("the captured shortcut is saved", w.lastSaveForm.subtitles_hotkey, "ctrl+alt+s");
  check("with a shortcut the chips appear, drawn like the dictation keys", [sv("subs_hero_combo").style.display, [...sv("subs_hero_combo").querySelectorAll(".herokey")].map(k => k.textContent)], ["", ["ctrl", "alt", "s"]]);
  check("and the assign control hides", sv("subs_hero_assign").style.display, "none");
  await w.setSubsKey(""); await sleep(300);
  check("and they go when the shortcut is removed", sv("subs_hero_combo").style.display, "none");
  check("and the assign control is back", sv("subs_hero_assign").style.display, "");
  const callsBefore = w.subsCalls.length;
  sv("subs_hero_go").click(); await sleep(700);
  check("the card's button starts subtitles", w.subsCalls.slice(callsBefore), ["start"]);
  check("and then offers to stop them", sv("subs_hero_go").textContent, "Stop");
  sv("subs_hero_go").click(); await sleep(700);
  check("pressed again it stops them", w.subsCalls.slice(callsBefore), ["start", "stop"]);
  check("and the card says they are off", sv("subs_hero").dataset.phase, "off");
  w.subsState = { phase: "listening", mode: "live", model: "Nemotron 3.5", lang: "en" };
  await w.refreshState();
  check("a run started elsewhere turns the button to stop", sv("subs_hero_go").textContent, "Stop");
  const callsElsewhere = w.subsCalls.length;
  sv("subs_hero_go").click(); await sleep(700);
  check("and pressed it stops that run", w.subsCalls.slice(callsElsewhere), ["stop"]);
  sv("subs_hero_goto").click(); await sleep(150);
  check("the arrow opens the Subtitles tab", shown("subs"), true);
  check("the search finds the tab", w.searchMatches("s_subs_save").some((el) => el.closest("#p-subs")), true);

  const goSrc = fs.readFileSync(path.join(__dirname, "..", "client", "i18n.go"), "utf8") + fs.readFileSync(path.join(__dirname, "..", "client", "i18n_extra.go"), "utf8");
  const stringsOf = (lang) => {
    let start = goSrc.indexOf('settingsStrings["' + lang + '"] = map[string]string{');
    if (start < 0) {
      const t = goSrc.indexOf("var settingsStrings");
      start = goSrc.indexOf('\n\t"' + lang + '": {', t);
    }
    const end = goSrc.indexOf("\n\t}", start + 10);
    const out = {};
    for (const m of goSrc.slice(start, end).matchAll(/"(S_[A-Z0-9_]+)":\s*"((?:[^"\\]|\\.)*)"/g)) out[m[1]] = JSON.parse('"' + m[2] + '"');
    return out;
  };
  const pageCards = [...sv("p-subs").children].filter((c) => c.classList.contains("card"));
  check("the tab has the blocks of the mockup in its order", pageCards.map((c) => [c.id, !!c.querySelector("#subs_key"), !!c.querySelector("#subtitles_language"), !!c.querySelector("#subtitles_translate_on"), !!c.querySelector(".srccard"), !!c.querySelector("#subtitles_lines"), !!c.querySelector("#subtitles_save")]), [
    ["subs_main", true, false, false, false, false, false],
    ["subs_listen_card", false, false, false, true, false, false],
    ["", false, true, false, false, false, false],
    ["subs_tr_card", false, false, true, false, false, false],
    ["subs_who_card", false, false, false, true, false, false],
    ["subs_win_card", false, false, false, true, true, false],
    ["", false, false, false, false, false, true],
  ]);
  {
    const en = stringsOf("en");
    const card = sv("subs_listen_card");
    check("what to listen to: a heading, a line, two cards with a round pick and the microphone row, as in the mock-up", [card.querySelector(".blklbl").textContent, [...card.querySelectorAll(".srccard")].map((c) => c.id), [...card.querySelectorAll(".srccard input.srcpick")].length, !!sv("subs_listen_mic_row"), sv("subs_listen_mic_row").querySelector("label").firstChild.textContent], ["S_LISTEN_TITLE", ["subs_listen_all", "subs_listen_app"], 2, true, "S_LISTEN_MIC"]);
    check("the whole sound is chosen by default, the microphone is off and nothing is listed", [sv("subs_listen_pick_all").checked, sv("subs_listen_all").classList.contains("on"), sv("subtitles_mic").checked, sv("subs_listen_body").innerHTML], [true, true, false, ""]);
    w.listenCalls = [];
    w.listenAnswer = { capable: true, programs: [
      { file: "Zoom.exe", name: "Zoom Meetings", state: "play", icon16: "iVBORw0KGgo=", icon32: "iVBORw0KGgo=" },
      { file: "chrome.exe", name: "Google Chrome", state: "play", icon16: "iVBORw0KGgo=" },
      { file: "msedge.exe", name: "Microsoft Edge", state: "quiet" },
      { file: "slack.exe", name: "slack", state: "gone" },
    ] };
    w.appListen = async (fresh) => { w.listenCalls.push(fresh); return JSON.stringify(w.listenAnswer); };
    w.listenLevels = { "zoom.exe": { l: 0.3, a: true }, "chrome.exe": { l: 0.2, a: true }, "msedge.exe": { l: 0, a: false } };
    w.appListenLevels = async () => JSON.stringify(w.listenLevels);
    sv("subs_listen_app").querySelector(".hint").click(); await sleep(300);
    check("clicking the programs card chooses it and asks for the list once", [sv("subs_listen_pick_app").checked, sv("subs_listen_app").classList.contains("on"), w.listenCalls], [true, true, [false]]);
    check("and the choice is saved", w.lastSaveForm.subtitles_source, "apps");
    const cards = () => [...sv("subs_listen_body").querySelectorAll(".pcard")];
    check("each program is a card with a switch, its icon before the name and its state", cards().map((c) => [c.querySelector("input.psw").checked, c.querySelector(".pnm").firstElementChild.className, c.querySelector(".pnmt").textContent, c.querySelector(".lsnword").textContent]), [
      [false, "appico", "Zoom Meetings", en.S_LISTEN_PLAY], [false, "appico", "Google Chrome", en.S_LISTEN_PLAY], [false, "appico letter", "Microsoft Edge", en.S_LISTEN_QUIET], [false, "appico letter", "slack", en.S_LISTEN_GONE]]);
    check("a missing icon becomes a letter tile and the bigger icon is offered for sharp screens", [cards()[2].querySelector(".appico").textContent, cards()[0].querySelector("img").getAttribute("srcset").includes(" 2x")], ["M", true]);
    check("with nothing switched on the note asks to switch one on", [sv("subs_listen_note").textContent, sv("subs_listen_note").style.display], [en.S_LISTEN_NONE, ""]);
    cards()[0].querySelector("input.psw").click(); await sleep(50);
    cards()[2].querySelector(".pnmt").click(); await sleep(300);
    check("switches are independent and a click on the card flips its switch", [w.eval("listenApps"), cards().map((c) => c.querySelector("input.psw").checked)], [["Zoom.exe", "msedge.exe"], [true, false, true, false]]);
    check("and the chosen programs are saved", w.lastSaveForm.subtitles_apps, ["Zoom.exe", "msedge.exe"]);
    await w.listenTick();
    check("the meter of a program that is on plays in the highlight colour, of one that sounds but is off in the dim colour, none for one that is not running", cards().map((c) => { const m = c.querySelector(".appmeter"); return [m.classList.contains("idle"), m.classList.contains("gone"), m.querySelectorAll("i.on").length > 0]; }), [[false, false, true], [true, false, true], [false, false, false], [true, true, false]]);
    check("the dim look takes the window's dim colour without a glow", css.includes("#subs_listen_apps .appmeter.idle i.on{background:var(--dim);border-color:var(--dim);box-shadow:none}"), true);
    cards()[0].querySelector("input.psw").click(); await sleep(300);
    check("switching the last playing one off leaves a silent choice, and the note says subtitles will wait", [w.eval("listenApps"), sv("subs_listen_note").textContent], [["msedge.exe"], en.S_LISTEN_WAIT]);
    cards()[2].querySelector("input.psw").click(); await sleep(300);
    check("the last switch can go off too", [w.eval("listenApps"), sv("subs_listen_note").textContent], [[], en.S_LISTEN_NONE]);
    w.listenLevels = { "msedge.exe": { l: 0.4, a: true } };
    await w.listenTick();
    check("the levels bring the state up to date without a new list", cards()[2].querySelector(".lsnword").textContent, en.S_LISTEN_PLAY);
    sv("subs_listen_refresh").click(); await sleep(300);
    check("the refresh button asks for a fresh list", w.listenCalls, [false, true]);
    w.listenAnswer = { capable: true, programs: [] };
    sv("subs_listen_refresh").click(); await sleep(300);
    check("with no program with sound the empty state offers to refresh", [!!sv("subs_listen_reread"), sv("subs_listen_body").querySelector(".postnone .nonote").textContent], [true, en.S_LISTEN_EMPTY]);
    w.listenAnswer = { capable: false, reason: "no", programs: [] };
    sv("subs_listen_reread").click(); await sleep(300);
    check("where Windows cannot, the card is dimmed, cannot be picked, says why and the whole sound is heard", [sv("subs_listen_app").classList.contains("nofit"), sv("subs_listen_pick_app").disabled, sv("subs_listen_cant").style.display, sv("subs_listen_pick_all").checked], [true, true, "", true]);
    w.listenAnswer = { capable: true, programs: [] };
    await w.listenLoad(true);
    sv("subtitles_mic").click(); await sleep(300);
    check("the microphone row is saved", w.lastSaveForm.subtitles_mic, true);
    const hero = async (st) => { w.subsState = st; await w.refreshState(); return sv("subs_hero_sub").textContent; };
    const ls = (o) => Object.assign({ source: "apps", whole: false, capable: true, mic: "off", chosen: [], playing: [], waiting: false }, o);
    const on = { phase: "listening", mode: "live", model: "Nemotron 3.5", lang: "en" };
    const base = en.S_SUBS_HERO_LIVE.replace("%s", "Nemotron 3.5");
    check("the status card names one, two and several programs and the microphone last", [
      await hero({ ...on, listen: ls({ chosen: ["Zoom Meetings"], playing: ["Zoom Meetings"] }) }),
      await hero({ ...on, listen: ls({ chosen: ["Zoom Meetings", "Google Chrome"], playing: ["Zoom Meetings", "Google Chrome"], mic: "on" }) }),
      await hero({ ...on, listen: ls({ chosen: ["A", "B", "C"], playing: ["Zoom Meetings", "Google Chrome", "Microsoft Edge"], mic: "on" }) }),
      await hero({ ...on, listen: ls({ whole: true, mic: "on", source: "all" }) }),
      await hero({ ...on, listen: ls({ whole: true, source: "all" }) }),
    ], [
      "listening to Zoom Meetings · " + base,
      "listening to Zoom Meetings, Google Chrome and the microphone · " + base,
      "listening to Zoom Meetings, 2 more programs and the microphone · " + base,
      en.S_LISTEN_ON_ALL + " · " + base,
      base,
    ]);
    check("off, it says what will be heard, and while waiting it says for whom", [
      await hero({ phase: "off", listen: ls({ chosen: ["Zoom Meetings", "Google Chrome", "Microsoft Edge"] }) }),
      await hero({ phase: "off", listen: ls({}) }),
      await hero({ ...on, listen: ls({ chosen: ["Zoom Meetings"], waiting: true }) }),
      await hero({ ...on, listen: ls({ chosen: ["Zoom Meetings", "Google Chrome"], waiting: true }) }),
      sv("subs_hero_led").classList.contains("warn"),
      sv("subs_state").textContent,
    ], [
      "start them — speech from Zoom Meetings and 2 more programs becomes text on the screen",
      "switch programs on in the “Subtitles & translation” tab — subtitles will listen only to them",
      "waiting for Zoom Meetings: the program is not playing sound yet",
      "waiting for Zoom Meetings and Google Chrome: none of them is playing sound yet",
      true,
      "Subtitles are waiting for Zoom Meetings and Google Chrome: none of them is playing sound yet",
    ]);
    check("with the microphone on and the programs silent, the card says the microphone is heard and does not wait", [
      await hero({ ...on, listen: ls({ chosen: ["Zoom Meetings"], mic: "on", quiet: true }) }),
      sv("subs_hero_led").classList.contains("warn"),
      sv("subs_state").textContent,
      await hero({ ...on, listen: ls({ chosen: ["Zoom Meetings", "Google Chrome"], mic: "on", quiet: true }) }),
      await hero({ ...on, listen: ls({ mic: "on", quiet: true }) }),
    ], [
      "listening to the microphone; Zoom Meetings is not playing sound yet · " + base,
      false,
      en.S_SUBS_LISTEN_LIVE.replace("%s", "Nemotron 3.5"),
      "listening to the microphone; the chosen programs are not playing sound yet · " + base,
      "listening to the microphone; no programs are chosen · " + base,
    ]);
    check("Ukrainian joins with й between a vowel and a consonant and with і otherwise, in both alphabets", [
      w.ukAnd("програми", "мікрофон"), w.ukAnd("Zoom Meetings", "Google Chrome"), w.ukAnd("Zoom Meetings", "мікрофон"), w.ukAnd("Spotify", "мікрофон"),
      w.ukAnd("ще 2 програми", "Google Chrome"), w.ukAnd("програми", "оперу"), w.ukAnd("Zoom", "Edge"), w.ukAnd("Teams 2", "мікрофон"),
    ], [" й ", " і ", " і ", " й ", " й ", " і ", " і ", " і "]);
    w.listenAnswer = { capable: true, programs: [{ file: "Zoom.exe", name: "Zoom Meetings", state: "gone", icon16: "iVBORw0KGgo=", icon32: "iVBORw0KGgo=" }] };
    w.eval("listenApps = ['Zoom.exe']");
    await w.listenLoad(true);
    {
      const gone = sv("subs_listen_body").querySelector(".pcard");
      check("a chosen program that is not running keeps its own name and icon and says it is not running", [gone.querySelector(".pnmt").textContent, gone.querySelector(".pnm").firstElementChild.tagName, gone.querySelector(".lsnword").textContent, gone.querySelector(".appmeter").classList.contains("gone")], ["Zoom Meetings", "IMG", en.S_LISTEN_GONE, true]);
    }
    w.subsState = { phase: "off" }; await w.refreshState();
    check("the translation block loses its inner lines in every design but the terminal one", [css.includes('html:not([data-skin="terminal"]) #subs_tr_lang_row{border-bottom:0}'), css.includes('html:not([data-skin="terminal"]) #p-subs #subs_who_card{border-top:0}')], [true, true]);
  }
  check("the start button stands below the heading, after the notice, and the shortcut row closes the block", [sv("subs_go").previousElementSibling.id, sv("subs_key").closest(".row").previousElementSibling.id, sv("subs_key").closest(".row") === sv("subs_main").lastElementChild, sv("subs_state").closest(".row").contains(sv("subs_go"))], ["subs_notice", "subs_go", true, false]);
  check("the start button sits on the right of the text, over the shortcut field", css.includes("#subs_main>#subs_go{grid-column:2;grid-row:1/4;align-self:end;margin-bottom:6px}"), true);
  check("blocks are divided as on Post-processing, and the translators are a block of their own now", [css.includes("#p-subs .card+.card{margin-top:18px;border-top:1px solid var(--soft);padding-top:18px}"), css.includes("#p-subs #subs_who_card{margin-top:0;border-top:0;padding-top:0}")], [true, false]);
  check("the translators carry the heading of their block", [sv("subs_who_card").firstElementChild.className, sv("subs_who_card").querySelector(".whohead .blklbl").textContent], ["row noline whohead", "S_SUBS_WHO_TITLE"]);
  check("the translation block holds its heading, the language row and the whole-sentences row with its empty state", [...sv("subs_tr_card").children].map((e) => e.id || e.className), ["row noline", "subs_tr_lang_row", "subs_sent"]);
  check("the window block starts with the layout, then the rows, the size and the rest, with no switch for the translation alone", [...sv("subs_win_card").children].filter((e) => !e.hidden).map((e) => e.id || (e.querySelector("label") ? e.querySelector("label").firstChild.textContent : e.className)).slice(0, 5), ["blklbl", "subs_lay_row", "S_SUBS_ROWS", "subs_size_row", "S_SUBS_BOX"]);
  check("the switch for the translation alone is gone from every tab, its key lives on in a hidden field", [!!sv("subs_tr_only_row"), !!sv("st_tr_only"), sv("subtitles_translation_only").hidden, sv("p-subs").textContent.includes("S_SUBS_TR_ONLY\u0020")], [false, false, true, false]);
  check("no line between the speech language and its explanation", sv("subtitles_language").closest(".row").classList.contains("noline"), true);
  check("the original text switch is gone", !!sv("subtitles_original"), false);
  check("so is the list of who translates", [!!sv("subtitles_translator"), !!sv("subs_who_row"), !!sv("subs_tr_none_row")], [false, false, false]);
  check("the rows of text say they count for each part", sv("subtitles_lines").closest(".row").querySelector(".sub").textContent, stringsOf("en").S_SUBS_ROWS_SUB);
  {
    const lays = sv("subs_lays");
    const layCards = () => [...lays.querySelectorAll(".lay")];
    const layState = () => [layCards().map((c) => [c.dataset.v, c.classList.contains("on"), c.querySelector("input").checked, c.querySelector("input").disabled]), lays.classList.contains("off")];
    const pick = (c) => [c[0][0][1], c[0][1][1], c[0][2][1]];
    check("the layout is a labelled row of three picture cards with a mark, one group of radio buttons", [sv("subs_lay_row").querySelector("label").textContent, lays.getAttribute("role"), lays.getAttribute("aria-label"), layCards().map((c) => [c.dataset.v, c.classList.contains("srccard"), !!c.querySelector("svg.laythumb"), c.querySelector("input.srcpick").type, c.querySelector("input").name, c.querySelector(".srchead").textContent, c.title || c.dataset.tip])],
      ["S_SUBS_LAYOUT", "radiogroup", "S_SUBS_LAYOUT", [["rows", true, true, "radio", "subtitles_layout", "S_SUBS_LAYOUT_ROWS", "S_SUBS_LAYOUT_TIP"], ["columns", true, true, "radio", "subtitles_layout", "S_SUBS_LAYOUT_COLS", "S_SUBS_LAYOUT_TIP"], ["only", true, true, "radio", "subtitles_layout", "S_SUBS_LAYOUT_ONLY", "S_SUBS_TR_ONLY_SUB"]]]);
    const only = layCards()[2].querySelector("svg").innerHTML;
    check("the third picture has only bright bars of the translation, no dim bars, no border and no grip", [/var\(--green\)/.test(only), /var\(--dim\)/.test(only.replace(/stroke:var\(--dim\)[^"]*/, "")), (only.match(/fill:var\(--line\)/g) || []).length, (only.match(/fill:var\(--green\)/g) || []).length], [true, false, 1, 4]);
    check("off: two rows are chosen, all three cards are dim and cannot be picked", layState(), [[["rows", true, true, true], ["columns", false, false, true], ["only", false, false, true]], true]);
    check("dim cards take no clicks, and the focus on a mark is visible", [css.includes("#p-subs .lays.off{opacity:.38;pointer-events:none}"), css.includes("#p-subs .lay input.srcpick:focus-visible{outline:1px solid var(--green);outline-offset:2px}")], [true, true]);
    await change(sv("subtitles_translate_on"), true);
    check("with translation on the cards wake up", layState(), [[["rows", true, true, false], ["columns", false, false, false], ["only", false, false, false]], false]);
    const layBefore = w.saveCalls;
    layCards()[1].click(); await sleep(450);
    check("a click on the columns card chooses it and saves it", [pick(layState()), w.lastSaveForm.subtitles_layout, w.lastSaveForm.subtitles_translation_only, w.saveCalls > layBefore], [[false, true, false], "columns", false, true]);
    check("the rows of text then say that the columns hold twice as many", sv("subs_rows_sub").textContent, stringsOf("en").S_SUBS_ROWS_SUB_COLS);
    layCards()[2].click(); await sleep(450);
    check("translation only sets its key and keeps the layout as it was", [pick(layState()), w.lastSaveForm.subtitles_translation_only, w.lastSaveForm.subtitles_layout], [[false, false, true], true, "columns"]);
    check("the rows of text then say the window is not split", sv("subs_rows_sub").textContent, stringsOf("en").S_SUBS_ROWS_SUB_ONLY);
    const rowsRadio = layCards()[0].querySelector("input");
    rowsRadio.checked = true; rowsRadio.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(450);
    check("the keys move the choice the same way, and a layout card takes the translation alone off", [pick(layState()), w.lastSaveForm.subtitles_layout, w.lastSaveForm.subtitles_translation_only, sv("subs_rows_sub").textContent], [[true, false, false], "rows", false, stringsOf("en").S_SUBS_ROWS_SUB]);
    layCards()[1].click(); await sleep(450);
    await change(sv("subtitles_translate_on"), false);
    check("translation off dims them while the choice stays", [layState(), w.lastSaveForm.subtitles_layout], [[[["rows", false, false, true], ["columns", true, true, true], ["only", false, false, true]], true], "columns"]);
    check("the search finds the layout row", w.searchMatches("s_subs_layout").some((el) => el.closest("#subs_lay_row")), true);
    await change(sv("subtitles_translate_on"), true);
    rowsRadio.checked = true; rowsRadio.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(450);
    await change(sv("subtitles_translate_on"), false);
  }

  const trOn = sv("subtitles_translate_on"), trLang = sv("subtitles_translate"), whoCard = sv("subs_who_card");
  const warnLine = () => sv("subs_tr_warn").style.display === "none" ? "" : sv("subs_tr_warn").textContent;
  check("the heading is a switch built like the one on Post-processing", [trOn.type, trOn.closest(".row").classList.contains("noline"), trOn.closest(".row").querySelector("label.blklbl").firstChild.textContent, trOn.closest(".row").nextElementSibling.id], ["checkbox", true, "S_SUBS_TR", "subs_tr_lang_row"]);
  check("the warning lives in the heading label, where Post-processing keeps its own", sv("subs_tr_warn").parentElement.classList.contains("blklbl") && sv("subs_tr_warn").classList.contains("warn"), true);
  check("the translation language lists the eight languages and nothing else", [...trLang.options].map((o) => o.value), ["de", "en", "es", "fr", "it", "pl", "uk", "ru"]);
  check("the languages carry their own names in the order of the speech language list", [...trLang.options].map((o) => o.textContent), [...sv("subtitles_language").options].slice(1).map((o) => o.textContent));
  check("the three translators are cards with a mark", [...whoCard.querySelectorAll(".srccard")].map((c) => [c.dataset.who, c.querySelector("input.srcpick").name]), [["quality", "subssrc"], ["fast", "subssrc"], ["server", "subssrc"]]);
  check("the controls carry the config", [trOn.checked, trLang.value], [false, "de"]);
  check("off: the language row is dimmed and its list disabled", [trLang.closest(".row").classList.contains("dimmed"), trLang.disabled], [true, true]);
  check("off: the cards dim as a whole and their marks are disabled", [whoCard.classList.contains("offdim"), [...whoCard.querySelectorAll("input.srcpick")].every((p) => p.disabled)], [true, true]);
  check("there is no hint under the translation heading", [[...sv("subs_tr_card").querySelectorAll(".hint")].filter((h) => !h.closest("#subs_sent")).length, sv("p-subs").textContent.includes("S_SUBS_TR_HINT")], [0, false]);
  const savesOff = w.saveCalls;
  sv("subs_src_api").click(); await sleep(300);
  check("off: a click on a card chooses nothing", [w.saveCalls, sv("subs_src_api").classList.contains("on")], [savesOff, false]);

  const card = "NVIDIA GeForce RTX 3070 Ti Laptop GPU";
  const model = (o) => {
    const m = { id: "gemma-3-4b", name: "Gemma 3 4B", state: "absent", pct: 0, err: "", size: 2374, fits: true, card, reason: "", card_mb: 8017, need_mb: 4096, down: "", running: false, ...o };
    m.models = [
      { id: "gemma-4-e4b", name: "Gemma 4 E4B", file: "gemma-4-E4B_q4_0-it.gguf", state: "absent", pct: 0, err: "", size: 4916, vram: 3015, card_need: 4096, fits: m.fits, reason: m.fits ? "" : m.reason, topic: true, terms: true, rec: true, accuracy: 5, speed: 5, own: false, chosen: false, running: false },
      { id: "gemma-3-4b", name: "Gemma 3 4B", file: "gemma-3-4b-it-Q4_K_M.gguf", state: m.state, pct: m.pct, err: m.err, size: 2374, vram: 3022, card_need: 4096, fits: m.fits, reason: m.fits ? "" : m.reason, topic: true, terms: true, rec: false, accuracy: 3, speed: 5, own: false, chosen: m.state === "ready", running: m.running },
    ];
    return m;
  };
  const viaEn = (from, to) => from !== "en" && to !== "en";
  const pair = (from, to, o) => ({ key: from + "-" + to, from, to, packs: viaEn(from, to) ? [from + "-en", "en-" + to] : [from + "-" + to], size: viaEn(from, to) ? 74 : 37, need: 0, state: "ready", pct: 0, err: "", ...o });
  const fast = (o) => ({ exe: true, pairs: [], offer: [], used: 0, ...o });
  const setTr = async (choice, missing, o) => { w.subsTr = { choice, missing, pair: "", model: model(), fast: fast(), ...(o || {}) }; await w.refreshState(); await sleep(30); };
  await setTr("fast", "packs");
  check("off: the warning line is hidden", warnLine(), "");
  await change(trOn, true);
  check("turning it on is saved as its own key", [w.lastSaveForm.subtitles_translate_on, w.lastSaveForm.subtitles_translate], [true, "de"]);
  check("on: the language row and the cards wake up", [trLang.disabled, trLang.closest(".row").classList.contains("dimmed"), whoCard.classList.contains("offdim")], [false, false, false]);
  await change(trLang, "ru");
  await change(trOn, false);
  check("turning it off keeps the language", [w.lastSaveForm.subtitles_translate_on, w.lastSaveForm.subtitles_translate], [false, "ru"]);
  await change(trOn, true);
  check("and turning it on again returns to it", [w.lastSaveForm.subtitles_translate_on, w.lastSaveForm.subtitles_translate, trLang.value], [true, "ru", "ru"]);
  const onlyBox = sv("subtitles_translation_only");
  check("the search finds the translator block", w.searchMatches("s_subs_who_title").some((el) => el.closest("#subs_who_card")), true);
  check("and the text size row", w.searchMatches("s_subs_size").some((el) => el.closest("#subs_win_card #subs_size_row")), true);
  tab("state"); await sleep(150);
  const stTr = sv("st_tr_on"), stLays = sv("st_lays");
  const stCards = () => [...stLays.querySelectorAll(".stlay")];
  const stPick = () => stCards().map((c) => c.classList.contains("on"));
  const tabPick = () => [...d.querySelectorAll("#subs_lays .lay")].map((c) => c.classList.contains("on"));
  check("status: the subtitles block carries the translation switch, the three cards of the tab in a smaller size and the save switch", [[...d.querySelectorAll("#subs_hero .stsubsw .stsw span")].map((s) => s.textContent), stLays.getAttribute("role"), stLays.getAttribute("aria-label"), stCards().map((c) => [c.dataset.v, c.title || c.dataset.tip, c.querySelector("input").type, c.querySelector("input").name, c.querySelector("input").getAttribute("aria-label"), !!c.querySelector("svg.laythumb")])],
    [["S_SUBS_TR", "S_SUBS_SAVE"], "radiogroup", "S_SUBS_LAYOUT", [["rows", "S_SUBS_LAYOUT_ROWS", "radio", "st_layout", "S_SUBS_LAYOUT_ROWS", true], ["columns", "S_SUBS_LAYOUT_COLS", "radio", "st_layout", "S_SUBS_LAYOUT_COLS", true], ["only", "S_SUBS_LAYOUT_ONLY", "radio", "st_layout", "S_SUBS_LAYOUT_ONLY", true]]]);
  check("status: the small cards are drawn small, the chosen one framed, dim ones take no clicks, the focus is visible", [css.includes("#subs_hero .stlay svg{display:block;width:64px;height:auto}"), css.includes("#subs_hero .stlay.on,#skin_cards .stlay.on{border-color:var(--hi);box-shadow:var(--higlow)}"), css.includes("#subs_hero .stlays.off{opacity:.38;pointer-events:none}"), css.includes("#subs_hero .stlay:has(input:focus-visible),#skin_cards .stlay:has(input:focus-visible){outline:1px solid var(--green);outline-offset:2px}")], [true, true, true, true]);
  check("status: they show the settings as they are", [stTr.checked, stPick(), stLays.classList.contains("off")], [true, [true, false, false], false]);
  const saveSt = w.saveCalls;
  stCards()[2].click(); await sleep(450);
  check("status: translation only picked here is picked on the tab and saved", [stPick(), tabPick(), onlyBox.checked, w.lastSaveForm.subtitles_translation_only, w.saveCalls > saveSt], [[false, false, true], [false, false, true], true, true, true]);
  const stCol = stCards()[1].querySelector("input");
  stCol.checked = true; stCol.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(450);
  check("status: the keys pick a layout here the same way", [stPick(), tabPick(), w.lastSaveForm.subtitles_layout, w.lastSaveForm.subtitles_translation_only], [[false, true, false], [false, true, false], "columns", false]);
  stTr.click(); await sleep(450);
  check("status: translation off here is off on the tab, saved, and the small cards are dimmed and disabled", [stTr.checked, trOn.checked, w.lastSaveForm.subtitles_translate_on, stLays.classList.contains("off"), stCards().every((c) => c.querySelector("input").disabled)], [false, false, false, true, true]);
  const stSave = sv("st_save_on");
  check("status: the two switches stand in a column, translation over saving, and the small cards come after the column", [[...d.querySelectorAll("#subs_hero .stsubsw > *")].map((e) => e.id || e.className), [...d.querySelectorAll("#subs_hero .stsubsw > .stswcol > *")].map((e) => e.className + ":" + e.querySelector("input").id)], [["stswcol", "st_lays"], ["stsw:st_tr_on", "stsw:st_save_on"]]);
  check("status: the keyboard goes translation, saving, then the small cards", [...d.querySelectorAll("#subs_hero .stsubsw input")].map((i) => i.id || i.name + ":" + i.value), ["st_tr_on", "st_save_on", "st_layout:rows", "st_layout:columns", "st_layout:only"]);
  check("status: the save switch looks like the translation switch and shows the setting", [stSave.closest("label").className, stSave.type, stSave.checked, sv("subtitles_save").checked], ["stsw", "checkbox", true, true]);
  check("status: outside the terminal design the cards grow up to the height of the switch column and shrink when the width runs out", [
    css.includes("#subs_hero .stswcol{display:flex;flex-direction:column;align-items:flex-start;gap:8px;flex:none}"),
    css.includes('html:not([data-skin="terminal"]) #subs_hero>.stsubsw{flex-wrap:nowrap}'),
    css.includes('html:not([data-skin="terminal"]) #subs_hero .stsubsw>.stlays{flex:0 1 auto;min-width:0;margin-left:auto;justify-content:flex-end}'),
    css.includes('html:not([data-skin="terminal"]) #subs_hero .stlay{flex:0 1 var(--cardw,74px);min-width:0}'),
    css.includes('html:not([data-skin="terminal"]) #subs_hero .stlay svg{width:100%}')], [true, true, true, true, true]);
  check("status: outside the terminal design the small cards stand at the right edge of the row and the free space goes between the switch column and them", [css.includes('html:not([data-skin="terminal"]) #subs_hero .stsubsw>.stlays{flex:0 1 auto;min-width:0;margin-left:auto;justify-content:flex-end}'), (css.match(/#subs_hero[^{}]*\.stlays\{[^}]*margin/g) || []).length], [true, 1]);
  check("status: the terminal design keeps the small cards right after the switches", [/html\[data-skin="terminal"\][^{]*\.stlays\{[^}]*margin/.test(css), /(^|[}\n])#subs_hero \.stlays\{[^}]*margin/.test(css)], [false, false]);
  check("status: the terminal design keeps the old order: translation, the small cards, saving", [
    css.includes('html[data-skin="terminal"] #subs_hero .stswcol{display:contents}'),
    css.includes('html[data-skin="terminal"] #subs_hero .stsubsw>.stlays{order:1}'),
    css.includes('html[data-skin="terminal"] #subs_hero .stswcol>.stsw+.stsw{order:2}')], [true, true, true]);
  const stColumn = d.querySelector("#subs_hero .stswcol");
  const realRect = stColumn.getBoundingClientRect;
  stLays.style.removeProperty("--cardw");
  stColumn.getBoundingClientRect = () => ({ top: 0, left: 0, right: 200, bottom: 0, width: 200, height: 0 });
  w.fitStateLays();
  const hiddenWidth = stLays.style.getPropertyValue("--cardw");
  stColumn.getBoundingClientRect = () => ({ top: 0, left: 0, right: 200, bottom: 46, width: 200, height: 46 });
  w.fitStateLays();
  const cardW = stLays.style.getPropertyValue("--cardw");
  stColumn.getBoundingClientRect = realRect;
  const cardCs = w.getComputedStyle(stCards()[0]);
  const cssPx = (k) => parseFloat(cardCs[k]) || 0;
  const wantW = Math.round((46 - cssPx("paddingTop") - cssPx("paddingBottom") - cssPx("borderTopWidth") - cssPx("borderBottomWidth")) * 251 / 60 + cssPx("paddingLeft") + cssPx("paddingRight") + cssPx("borderLeftWidth") + cssPx("borderRightWidth"));
  check("status: the card width follows the height of the switch column by the proportions of the drawing and stays unset while the column is hidden", [hiddenWidth, cardW, cssPx("paddingTop")], ["", wantW + "px", 4]);
  check("status: the save switch stays awake while translation is off", [stSave.disabled, stSave.closest(".stsw").classList.contains("dimmed")], [false, false]);
  const savesSv = w.saveCalls;
  stSave.click(); await sleep(450);
  check("status: saving turned off here is off on the tab and saved once", [stSave.checked, sv("subtitles_save").checked, w.lastSaveForm.subtitles_save, w.saveCalls - savesSv], [false, false, false, 1]);
  stSave.click(); await sleep(450);
  check("status: and turned on again here is on there and saved", [stSave.checked, sv("subtitles_save").checked, w.lastSaveForm.subtitles_save], [true, true, true]);
  tab("subs"); await sleep(150);
  await change(sv("subtitles_save"), false);
  tab("state"); await sleep(150);
  check("status: saving turned off on the tab is off here without a reload", [stSave.checked, w.lastSaveForm.subtitles_save], [false, false]);
  tab("subs"); await sleep(150);
  await change(sv("subtitles_save"), true);
  tab("state"); await sleep(150);
  check("status: and on again", [stSave.checked, w.lastSaveForm.subtitles_save], [true, true]);
  tab("subs"); await sleep(150);
  check("the tab shows the same", [sv("subs_lays").classList.contains("off"), tabPick()], [true, [false, true, false]]);
  await change(trOn, true);
  [...d.querySelectorAll("#subs_lays .lay")][0].click(); await sleep(450);
  tab("state"); await sleep(150);
  check("status: a card picked on the tab follows there without a reload", [stTr.checked, stPick(), stLays.classList.contains("off")], [true, [true, false, false], false]);
  w.subsState = { phase: "listening", mode: "live", model: "Nemotron 3.5", lang: "en" };
  await w.refreshState(); await sleep(150);
  check("status: with subtitles running the block keeps its switch and cards", [sv("subs_hero").dataset.phase, !!d.querySelector("#subs_hero .stsubsw #st_lays"), stPick()], ["listening", true, [true, false, false]]);
  stCards()[2].click(); await sleep(450);
  check("status: and they still work", [stPick(), w.lastSaveForm.subtitles_translation_only], [[false, false, true], true]);
  stCards()[0].click(); await sleep(450);
  check("status: the arrow of the subtitles card still jumps to the subtitles block", (() => { d.querySelector('[data-goto="subs:subs_main"]').click(); return [d.querySelector(".page.active").id, !!d.querySelector("#subs_main .jumphit")]; })(), ["p-subs", true]);
  tab("state"); await sleep(100);
  w.subsState = { phase: "off" };
  await w.refreshState(); await sleep(150);
  tab("subs"); await sleep(150);
  await change(trLang, "de");

  const PL = w.eval("L");
  w.eval('subsWho = "quality"');
  await change(sv("subtitles_language"), "de");
  await setTr("quality", "");
  check("warning: a speech language equal to the translation language", warnLine(), "The translation language is the same as the speech language: there is nothing to translate.");
  await change(sv("subtitles_language"), "en");
  await setTr("quality", "card", { model: model({ fits: false, reason: "integrated" }) });
  check("warning: Quality on a card that does not fit", warnLine(), "Quality is chosen, but this computer's graphics card does not fit, so the text is shown as heard.");
  await setTr("quality", "model", { model: model() });
  check("warning: Quality without the model", warnLine(), "Quality is chosen, but the translation model is not downloaded, so the text is shown as heard.");
  await setTr("quality", "model", { model: model({ state: "bad" }) });
  check("warning: Quality with a damaged model", warnLine(), PL.subsmissmodel);
  await setTr("quality", "model", { model: model({ state: "error", err: "checksum" }) });
  check("warning: Quality after a failed download", warnLine(), PL.subsmissmodel);
  await setTr("quality", "model", { model: model({ state: "downloading", pct: 40 }) });
  check("warning: Quality while the model downloads", warnLine(), "Quality is chosen, but the translation model is still downloading, so for now the text is shown as heard.");
  await setTr("quality", "model", { model: model({ state: "checking" }) });
  check("warning: Quality while the model is checked", warnLine(), PL.subsmissmodelget);
  await setTr("quality", "start", { model: model({ state: "ready", down: "memory" }) });
  check("warning: Quality that did not start, with the reason", warnLine(), PL.subsmissstart + " Did not start: not enough free memory on the graphics card");
  await setTr("quality", "", { model: model({ state: "ready" }) });
  check("warning: Quality ready says nothing", warnLine(), "");
  w.eval('subsWho = "fast"');
  await change(sv("subtitles_language"), "fr");
  await setTr("fast", "pack", { pair: "fr-de", fast: fast({ pairs: [pair("fr", "de", { state: "absent" })] }) });
  check("warning: Fast with the pair of the speech language not ready", warnLine(), "“Fast” is chosen, but the language pack Français → Deutsch is not downloaded, so the text is shown as heard.");
  await setTr("fast", "pack", { pair: "fr-de" });
  check("warning: Fast with the pair not even added", warnLine(), PL.subsmisspack.replace("%s", "Français → Deutsch"));
  await setTr("fast", "pack", { pair: "fr-de", fast: fast({ pairs: [pair("fr", "de", { state: "downloading", pct: 40 })] }) });
  check("warning: Fast while that pair downloads", warnLine(), "“Fast” is chosen, but the language pack Français → Deutsch is still downloading, so for now the text is shown as heard.");
  await change(sv("subtitles_language"), "auto");
  await setTr("fast", "packs", { fast: fast({ pairs: [pair("en", "ru")] }) });
  check("warning: Fast with auto and no pair into the translation language", warnLine(), "“Fast” is chosen, but there is no language pack for this translation language, so the text is shown as heard.");
  await setTr("fast", "packs", { fast: fast({ pairs: [pair("en", "de", { state: "downloading", pct: 10 })] }) });
  check("warning: the same while one downloads", warnLine(), "“Fast” is chosen, but the language pack is still downloading, so for now the text is shown as heard.");
  await setTr("fast", "pack", { pair: "ru-de", fast: fast({ pairs: [pair("en", "de")] }) });
  check("warning: Fast with auto names the pair of the language heard", warnLine(), PL.subsmisspack.replace("%s", "Русский → Deutsch"));
  await setTr("fast", "lang");
  check("warning: Fast that did not recognize the language", warnLine(), PL.subsmisslang);
  await setTr("fast", "faststart");
  check("warning: Fast whose engine did not start", warnLine(), PL.subsmissfast);
  await setTr("fast", "", { fast: fast({ pairs: [pair("en", "de")] }) });
  check("warning: Fast ready says nothing", warnLine(), "");
  w.eval('subsWho = "server"');
  await setTr("server", "server");
  check("warning: the external server not set up", warnLine(), "“External server” is chosen, but it is not set up, so the text is shown as heard.");
  await setTr("server", "");
  check("warning: the server set up says nothing", warnLine(), "");
  await setTr("fast", "packs");
  check("warning: nothing is said while the poll still knows the previous translator", warnLine(), "");
  await change(trOn, false);
  w.eval('subsWho = "server"');
  await setTr("server", "server");
  check("warning: hidden while translation is off", warnLine(), "");
  await change(trOn, true);
  check("the old lines that named the translator are gone", [!!sv("subs_tr_hint"), !!sv("subs_tr_same"), !!sv("subs_trm_row"), !!sv("subs_fpk_row")], [false, false, false, false]);

  const mark = (who) => sv({ quality: "subs_pick_quality", fast: "subs_pick_fast", server: "subs_pick_api" }[who]);
  const chosen = () => ["quality", "fast", "server"].filter((who) => mark(who).checked);
  const dlg = () => d.querySelector(".modal-bg");
  check("the choice is drawn by the marks and the cards", [chosen(), sv("subs_src_api").classList.contains("on"), sv("subs_src_fast").classList.contains("idle")], [["server"], true, true]);
  check("an unchosen card is not dimmed", css.includes("#subs_who_card .srccard.idle>*,#subs_who_card .srccard.idle>.acts,#subs_who_card .srccard.idle>.srchead{opacity:1}"), true);
  await setTr("server", "", { fast: fast({ pairs: [pair("en", "de")] }) });
  sv("subs_src_fast").click(); await sleep(300);
  check("a click anywhere on an unchosen card chooses it and saves at once", [w.lastSaveForm.subtitles_translator, chosen(), !!dlg()], ["fast", ["fast"], false]);
  const flip = async (who) => { const m = mark(who); m.checked = true; m.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(300); };
  const postWas = w.lastSaveForm.post_source;
  await flip("server");
  check("a mark chooses too", [w.lastSaveForm.subtitles_translator, chosen()], ["server", ["server"]]);
  check("and the marks here leave the post-processing source alone", w.lastSaveForm.post_source, postWas);
  await setTr("server", "", { model: model({ fits: false, reason: "small", card_mb: 2048 }) });
  check("a card that does not fit cannot be chosen", [mark("quality").disabled, sv("subs_src_quality").classList.contains("nofit")], [true, true]);
  const savesNofit = w.saveCalls;
  sv("subs_src_quality").click(); await sleep(300);
  check("and a click on it does nothing", [w.saveCalls, chosen()], [savesNofit, ["server"]]);

  await setTr("server", "", { model: model() });
  const trBefore = w.trCalls.length;
  sv("subs_src_quality").click(); await sleep(250);
  check("Quality without the model asks before the download", [!!dlg(), d.querySelector(".modal .mtitle").textContent, d.querySelector(".modal p").textContent, d.querySelector(".modal .btn.yes").textContent], [true, "Downloading a model", "The \"Gemma 3 4B\" model is not downloaded (2.3 GB). Start downloading?", "Download"]);
  check("and the mark waits for the answer", chosen(), ["server"]);
  d.querySelector(".modal .btn.ghost").click(); await sleep(300);
  check("Cancel keeps the previous choice", [chosen(), w.lastSaveForm.subtitles_translator, w.trCalls.length], [["server"], "server", trBefore]);
  sv("subs_src_quality").click(); await sleep(250);
  d.dispatchEvent(new w.KeyboardEvent("keydown", { key: "Escape", bubbles: true })); await sleep(300);
  check("Esc keeps it too", [!!dlg(), chosen(), w.lastSaveForm.subtitles_translator], [false, ["server"], "server"]);
  await flip("quality");
  check("a mark asks the same question", !!dlg(), true);
  dlg().click(); await sleep(300);
  check("a click outside keeps it and redraws the marks", [!!dlg(), chosen(), w.lastSaveForm.subtitles_translator], [false, ["server"], "server"]);
  sv("subs_src_quality").click(); await sleep(250);
  d.querySelector(".modal .btn.yes").click(); await sleep(400);
  check("Download switches and downloads", [chosen(), w.lastSaveForm.subtitles_translator, w.trCalls.slice(trBefore)], [["quality"], "quality", ["download:gemma-3-4b"]]);

  await change(sv("subtitles_language"), "fr");
  await setTr("quality", "", { model: model({ state: "ready" }), fast: fast({ pairs: [pair("en", "de")], offer: [{ from: "fr", via: true, need: 37 }, { from: "es", via: true, need: 74 }] }) });
  const fastBefore = w.fastCalls.length;
  sv("subs_src_fast").click(); await sleep(250);
  check("Fast with a set speech language and no pack asks first", [d.querySelector(".modal .mtitle").textContent, d.querySelector(".modal p").textContent], ["Downloading a language pack", "The \"Français → Deutsch\" language pack is not downloaded (37 MB). Start downloading?"]);
  d.querySelector(".modal .btn.ghost").click(); await sleep(300);
  check("Cancel leaves Quality", [chosen(), w.fastCalls.length], [["quality"], fastBefore]);
  sv("subs_src_fast").click(); await sleep(250);
  d.querySelector(".modal .btn.yes").click(); await sleep(400);
  check("Download adds the pair and switches", [chosen(), w.lastSaveForm.subtitles_translator, w.fastCalls.slice(fastBefore)], [["fast"], "fast", ["add:fr-de"]]);
  await setTr("quality", "", { model: model({ state: "ready" }), fast: fast({ pairs: [pair("en", "de")], offer: [{ from: "fr", via: true, need: 0 }] }) });
  await flip("quality");
  const fastHave = w.fastCalls.length;
  sv("subs_src_fast").click(); await sleep(400);
  check("Fast whose packs are all on disk asks nothing, adds the pair and switches", [!!dlg(), chosen(), w.lastSaveForm.subtitles_translator, w.fastCalls.slice(fastHave)], [false, ["fast"], "fast", ["add:fr-de"]]);
  await setTr("fast", "", { model: model({ state: "ready" }), fast: fast({ pairs: [pair("en", "de"), pair("fr", "de", { state: "downloading", pct: 20 })] }) });
  await flip("server");
  await flip("fast");
  check("Fast whose pair already downloads switches at once", [!!dlg(), chosen()], [false, ["fast"]]);
  await change(sv("subtitles_language"), "auto");
  await flip("quality");
  await flip("fast");
  check("Fast with auto switches at once", [!!dlg(), chosen()], [false, ["fast"]]);

  const q = () => ({
    size: sv("subs_q_size").style.display === "none" ? "" : sv("subs_q_size").textContent,
    pct: sv("subs_q_pct").style.display === "none" ? "" : sv("subs_q_pct").textContent,
    state: sv("subs_q_state").style.display === "none" ? "" : sv("subs_q_state").textContent,
    x: sv("subs_q_x").style.display === "none" ? "" : sv("subs_q_x").dataset.tip,
  });
  const qcards = () => [...sv("subs_q_models").querySelectorAll(".pcard")].map((c) => [c.dataset.id, c.querySelector("input.psw").checked, c.querySelector("input.psw").disabled, (c.querySelector(".pdesc") || { textContent: "" }).textContent]);
  await setTr("fast", "", { model: model() });
  check("Quality: the hint and the line on the topic and the terms, then the models", [[...sv("subs_src_quality").querySelectorAll(":scope > .hint")].map((e) => e.textContent), !!sv("subs_q_models")], [["S_SUBS_Q_HINT", "S_SUBS_Q_AUTO"], true]);
  check("Quality has no download arrow of its own and no old plates", [!!sv("subs_q_dl"), !!sv("subs_q_name"), !!sv("subs_trm_terms"), !!sv("subs_q_note")], [false, false, false, false]);
  check("Quality absent: says in words that it is not installed, and its size", q(), { size: "not installed · 2.3 GB", pct: "", state: "", x: "" });
  check("and with no model the card offers the recommended one", [sv("subs_q_models").querySelector(".nonote").textContent, sv("subs_q_get").textContent], ["There is no translation model yet.", "Download Gemma 4 E4B · 4.8 GB"]);
  let tc = w.trCalls.length;
  sv("subs_q_get").click(); await sleep(150);
  check("the button downloads it", w.trCalls.slice(tc), ["download:gemma-4-e4b"]);
  check("the state stands on the right in its own line", !!sv("subs_q_size").closest(".plates .acts"), true);
  await setTr("fast", "", { model: model({ state: "downloading", pct: 42 }) });
  check("Quality downloading: the percent and a cross that cancels", q(), { size: "", pct: "42%", state: "", x: "Cancel" });
  check("and the model being downloaded is a card that cannot be switched on", qcards(), [["gemma-3-4b", false, true, ""]]);
  tc = w.trCalls.length;
  sv("subs_q_x").click(); await sleep(150);
  check("the cross cancels at once", w.trCalls.slice(tc), ["cancel:gemma-3-4b"]);
  await setTr("fast", "", { model: model({ state: "checking" }) });
  check("Quality checking: words and no control", q(), { size: "", pct: "", state: "Checking the file…", x: "" });
  await setTr("fast", "", { model: model({ state: "ready" }) });
  check("Quality ready: words and no cross — the model is deleted on the models tab", q(), { size: "", pct: "", state: "Ready", x: "" });
  check("and the ready model is the chosen card", qcards(), [["gemma-3-4b", true, false, ""]]);
  await setTr("fast", "", { model: model({ state: "ready", running: true }) });
  check("Quality loaded says so", q().state, "Ready, loaded on the graphics card");
  await setTr("fast", "", { model: model({ state: "bad" }) });
  check("Quality damaged: the cross removes the damaged file", q(), { size: "not installed · 2.3 GB", pct: "", state: "", x: PL.trmdel });
  await setTr("fast", "", { model: model({ fits: false, reason: "small", card_mb: 2048, state: "ready" }) });
  check("Quality on a card that does not fit: no size, the card says why", [q().size, qcards()], ["", [["gemma-3-4b", true, true, "does not fit: it needs a graphics card with 4 GB or more, yours has 2 GB"]]]);
  for (const [reason, cardMb, text] of [["small", 2048, "This computer cannot run it: it needs a graphics card with 4 GB of its own memory or more, yours has 2 GB."], ["small", 3900, "This computer cannot run it: it needs a graphics card with 4 GB of its own memory or more, yours has 3.8 GB."], ["integrated", 0, "This computer cannot run it: it has only integrated graphics, which share the computer's memory."], ["none", 0, "This computer cannot run it: Windows reports no graphics card."], ["unknown", 0, "This computer cannot run it: this version of Windows does not describe its graphics card."]]) {
    await setTr("fast", "", { model: model({ fits: false, reason, card_mb: cardMb }) });
    const none = sv("subs_q_models").querySelector(".postnone");
    check("no model and a card that does not fit (" + reason + ", " + cardMb + " MB): no download button, the reason instead", [!!sv("subs_q_get"), none.querySelector(".nowhy").textContent, !!none.querySelector(".jumpline")], [false, text, false]);
  }
  await setTr("fast", "", { model: model() });
  check("and with a card that fits the button and the plate to the models to download are back", [!!sv("subs_q_get"), !!sv("subs_q_models").querySelector(".nowhy"), !!sv("subs_q_models").querySelector(".jumpline .jump")], [true, false, true]);

  const entries = () => [...sv("subs_f_pairs").querySelectorAll(".flang")].map((e) => [e.querySelector(".fname").textContent, e.dataset.tip]);
  await setTr("fast", "", { fast: fast() });
  check("Fast: the hint", sv("subs_src_fast").querySelector(".hint").textContent, "S_SUBS_F_HINT");
  check("Fast without pairs says none and hides the used row", [sv("subs_f_pairs").textContent, sv("subs_f_used_row").style.display], ["none", "none"]);
  check("and with nothing to offer the button is disabled", sv("subs_f_add").disabled, true);
  await setTr("fast", "", { fast: fast({ pairs: [pair("en", "de"), pair("fr", "de", { state: "downloading", pct: 40 }), pair("es", "de", { state: "checking" }), pair("it", "de", { state: "bad" }), pair("pl", "de", { state: "error", err: "no network" }), pair("en", "ru")], used: 121, offer: [{ from: "uk", via: true, need: 59 }] }) });
  check("the pairs, the states next to them and the chain in the tooltip", entries(), [
    ["English → Deutsch", "English → Deutsch · 37 MB"],
    ["Français → Deutsch — downloading… 40%", "Français → English → Deutsch · 74 MB"],
    ["Español → Deutsch — Checking the files…", "Español → English → Deutsch · 74 MB"],
    ["Italiano → Deutsch — A file of the pack is damaged or incomplete", "Italiano → English → Deutsch · 74 MB"],
    ["Polski → Deutsch — Not downloaded: no network", "Polski → English → Deutsch · 74 MB"],
    ["English → Русский", "English → Русский · 37 MB"],
  ]);
  check("the used row shows the total size", [sv("subs_f_used_row").style.display, sv("subs_f_used").textContent], ["", "121 MB"]);
  check("only an absent, damaged or failed pair offers the download arrow", ["en-de", "fr-de", "es-de", "it-de", "pl-de", "en-ru"].map((k) => sv("subs_pair_" + k).querySelector("button[data-dl]").style.display !== "none"), [false, false, false, true, true, false]);
  let fc = w.fastCalls.length;
  sv("subs_pair_fr-de").querySelector("button[data-pair]").click(); await sleep(150);
  check("the cross of a downloading pair cancels and removes it at once", w.fastCalls.slice(fc), ["remove:fr-de"]);
  fc = w.fastCalls.length;
  sv("subs_pair_en-de").querySelector("button[data-pair]").click(); await sleep(150);
  check("the cross of a ready pair asks once more", [w.fastCalls.slice(fc), sv("subs_pair_en-de").querySelector("button[data-pair]").textContent], [[], "Delete?"]);
  sv("subs_pair_en-de").querySelector("button[data-pair]").click(); await sleep(150);
  check("and then removes the pair", w.fastCalls.slice(fc), ["remove:en-de"]);
  check("a click on a cross does not choose the card", chosen(), ["fast"]);
  w.eval('subsWho = "server"');
  await setTr("server", "", { fast: fast({ pairs: [pair("en", "ru"), pair("de", "ru", { state: "absent" }), pair("es", "ru", { state: "bad" }), pair("it", "ru", { state: "error", err: "no network" })] }) });
  check("a pair not on disk says so, like the other states", entries().map((e) => e[0]), ["English → Русский", "Deutsch → Русский — Not downloaded", "Español → Русский — A file of the pack is damaged or incomplete", "Italiano → Русский — Not downloaded: no network"]);
  check("absent, damaged and failed pairs show the arrow before the cross, with its tooltip", ["en-ru", "de-ru", "es-ru", "it-ru"].map((k) => { const b = sv("subs_pair_" + k).querySelector("button[data-dl]"); return [b.style.display !== "none", b.nextElementSibling === sv("subs_pair_" + k).querySelector("button[data-pair]"), b.dataset.tip, !!b.querySelector("svg")]; }), [[false, true, PL.trmdl, true], [true, true, PL.trmdl, true], [true, true, PL.trmdl, true], [true, true, PL.trmdl, true]]);
  for (const k of ["de-ru", "es-ru", "it-ru"]) {
    fc = w.fastCalls.length;
    sv("subs_pair_" + k).querySelector("button[data-dl]").click(); await sleep(250);
    check("the arrow of " + k + " downloads at once, without a question and without choosing the card", [w.fastCalls.slice(fc), !!dlg(), chosen()], [["add:" + k], false, ["server"]]);
  }
  w.eval('subsWho = "fast"');
  await setTr("fast", "");
  await setTr("fast", "", { fast: fast({ exe: false }) });
  check("a missing engine is said in the card", sv("subs_f_exe").style.display, "");
  const note = () => sv("subs_f_note").style.display === "none" ? "" : sv("subs_f_note").textContent;
  await change(sv("subtitles_language"), "auto");
  await setTr("fast", "", { fast: fast({ pairs: [pair("en", "de")] }) });
  check("note: auto with a pair into the translation language", note(), "The speech language is recognized from the first words; speech that has a pack is translated.");
  await setTr("fast", "", { fast: fast({ pairs: [pair("en", "ru")] }) });
  check("note: auto without one says nothing", note(), "");
  await change(sv("subtitles_language"), "fr");
  await setTr("fast", "", { fast: fast({ pairs: [pair("fr", "de")] }) });
  check("note: a pair through English, fully downloaded", note(), "Français → Deutsch is translated in two steps: first into English, then into German.");
  await setTr("fast", "", { fast: fast({ pairs: [pair("fr", "de", { state: "downloading", pct: 50 })] }) });
  check("note: not while it downloads", note(), "");
  await change(sv("subtitles_language"), "en");
  await setTr("fast", "", { fast: fast({ pairs: [pair("en", "de")] }) });
  check("note: not for a direct pair", note(), "");
  const ruL = stringsOf("ru");
  for (const [to, word] of [["de", "немецкий"], ["es", "испанский"], ["fr", "французский"], ["it", "итальянский"], ["pl", "польский"], ["uk", "украинский"], ["ru", "русский"]]) {
    check("Russian names the last step in lower case: " + to, ruL["S_SUBS_F_TO_" + to.toUpperCase()], word);
  }

  await setTr("fast", "", { fast: fast({ pairs: [pair("en", "de")], offer: [{ from: "fr", via: true, need: 37 }, { from: "en", via: false, need: 0 }, { from: "es", via: true, need: 74 }] }) });
  check("Add is enabled while a pair is still missing", sv("subs_f_add").disabled, false);
  sv("subs_f_add").click(); await sleep(200);
  check("the dialog has its title and one row per pair, the size or already downloaded on the right", [d.querySelector("#subs_add_dlg .mtitle").textContent, [...d.querySelectorAll("#subs_add_list .arow")].map((r) => [r.id, r.querySelector(".aname").textContent, r.querySelector(".asize").textContent])], ["Add a language pack", [["subs_add_fr", "Français → Deutsch", "37 MB"], ["subs_add_en", "English → Deutsch", "already downloaded"], ["subs_add_es", "Español → Deutsch", "74 MB"]]]);
  check("the rows do not say through English", /through English|via/.test(sv("subs_add_list").textContent), false);
  check("the hint under the list explains the two steps", [sv("subs_add_hint").style.display, sv("subs_add_hint").textContent], ["", "The light engine has packs only to and from English. Other pairs are translated in two steps — first into English, then out of it — and need both packs."]);
  fc = w.fastCalls.length;
  sv("subs_add_es").click(); await sleep(250);
  check("a row adds its pair and closes the dialog", [w.fastCalls.slice(fc), !!dlg()], [["add:es-de"], false]);
  await setTr("fast", "", { fast: fast({ offer: [{ from: "en", via: false, need: 37 }] }) });
  sv("subs_f_add").click(); await sleep(200);
  check("the hint stays away when every pair is direct", sv("subs_add_hint").style.display, "none");
  sv("subs_add_cancel").click(); await sleep(200);
  check("Cancel closes it without adding", [!!dlg(), w.fastCalls.slice(fc)], [false, ["add:es-de"]]);

  check("the server card has its own ids", [...sv("subs_src_api").querySelectorAll("[id]")].map((e) => e.id), ["subs_pick_api", "subs_api_sum", "subs_api_warn", "subs_api_err", "subs_api_test", "subs_api_clear", "subs_api_edit"]);
  check("its hint", sv("subs_src_api").querySelector(".hint").textContent, "S_SUBS_API_HINT");
  check("nothing set: just not set up, the button offers to set it up", [[...d.querySelectorAll("#subs_api_sum .sumv")].map((e) => e.textContent), sv("subs_api_edit").textContent, sv("subs_api_warn").textContent], [["not set up"], "Set up", ""]);
  const postSrc = w.eval("postSource");
  sv("subs_api_edit").click(); await sleep(150);
  d.querySelector(".modal .apiurl").value = "https://api.example.com/v1";
  d.querySelector(".modal .apimodel").value = "gpt-4.1-mini";
  d.querySelector(".modal .btn.yes").click(); await sleep(250);
  check("saving an address here asks the same question", d.querySelector(".modal p").textContent.includes("api.example.com"), true);
  d.querySelector(".modal .btn.yes").click(); await sleep(400);
  check("the address is saved", w.lastSaveForm.post_api_url, "https://api.example.com/v1");
  check("but post-processing does not move to the server", [w.eval("postSource"), w.lastSaveForm.post_source], [postSrc, postSrc]);
  check("both cards show the same server", [[...d.querySelectorAll("#subs_api_sum .sumv")].map((e) => e.textContent).slice(0, 2), [...d.querySelectorAll("#api_sum .sumv")].map((e) => e.textContent).slice(0, 2)], [["https://api.example.com/v1", "gpt-4.1-mini"], ["https://api.example.com/v1", "gpt-4.1-mini"]]);
  check("this card warns about the subtitles text", sv("subs_api_warn").textContent, "⚠ The recognized text of the subtitles will go to this address. Audio never leaves. The key is stored encrypted.");
  w.setPostTestOK(false);
  sv("subs_api_test").click(); await sleep(300);
  check("a failed test shows in this card's red line", sv("subs_api_err").textContent, "no credits left");
  w.setPostTestOK(true);
  sv("subs_api_test").click(); await sleep(300);
  check("and an answer clears it", sv("subs_api_err").textContent, "");
  await flip("server");
  sv("subs_api_clear").click(); await sleep(250);
  check("clearing from here with the server chosen says the subtitles lose their translation", d.querySelector(".modal p").textContent, "Delete the address, the model and the key of the external server? Post-processing goes back to the local model. The subtitles stay without translation until you choose another translator.");
  d.querySelector(".modal .btn.yes").click(); await sleep(400);
  check("and clears it as Post-processing does", [w.lastSaveForm.post_api_url, w.lastSaveForm.post_source, [...d.querySelectorAll("#subs_api_sum .sumv")].map((e) => e.textContent)], ["", "local", ["not set up"]]);
  await setTr("server", "", { fast: fast({ pairs: [pair("en", "de")] }) });
  await flip("fast");
  check("and the tab is left without an open dialog", !!dlg(), false);

  check("the search finds the new rows and cards", ["s_subs_tr_lang", "s_subs_who_quality", "s_subs_who_fast", "s_subs_who_server", "s_subs_fpk", "in each part of the window"].map((k) => w.searchMatches(k).some((el) => el.closest("#p-subs"))), [true, true, true, true, true, true]);
  check("and offers none of the removed ones", ["s_subs_orig", "s_subs_who_sub", "s_subs_trm_sub", "s_subs_tr_sub"].map((k) => w.searchMatches(k).filter((el) => el.closest("#p-subs") && !el.closest("#p-help")).length), [0, 0, 0, 0]);

  for (const lang of ["en", "ru", "uk", "de", "fr", "es", "it", "pl"]) {
    const t = stringsOf(lang);
    const qName = t.S_SUBS_WHO_QUALITY, fName = t.S_SUBS_WHO_FAST, sName = t.S_SUBS_WHO_SERVER;
    check(lang + ": the warnings quote the translator by the name on its card", [
      ["S_SUBS_TR_MISS_CARD", "S_SUBS_TR_MISS_MODEL", "S_SUBS_TR_MISS_MODEL_GET", "S_SUBS_TR_MISS_START"].filter((k) => !t[k].includes(qName)),
      ["S_SUBS_TR_MISS_PACK", "S_SUBS_TR_MISS_PACK_GET", "S_SUBS_TR_MISS_PACKS", "S_SUBS_TR_MISS_PACKS_GET", "S_SUBS_TR_MISS_LANG", "S_SUBS_TR_MISS_FAST"].filter((k) => !t[k].includes(fName)),
      ["S_SUBS_TR_MISS_SERVER"].filter((k) => !t[k].includes(sName)),
    ], [[], [], []]);
    check(lang + ": the texts keep their places for the values", [["S_SUBS_TR_MISS_PACK", 1], ["S_SUBS_TR_MISS_PACK_GET", 1], ["S_SUBS_F_TWO", 2], ["S_SUBS_PACK_ASK", 2], ["S_SUBS_F_GETTING", 1], ["S_SUBS_TRM_ERR", 1], ["S_SUBS_TRM_DOWN", 1], ["S_SUBS_TRM_SMALL", 2], ["S_TRM_NOFIT", 2]].filter(([k, n]) => typeof t[k] !== "string" || t[k].split("%s").length !== n + 1).map(([k]) => k), []);
    check(lang + ": the translation-only card has its texts", ["S_SUBS_LAYOUT_ONLY", "S_SUBS_TR_ONLY_SUB", "S_SUBS_ROWS_SUB_ONLY"].filter((k) => typeof t[k] !== "string" || !t[k]), []);
    check(lang + ": the layout has its texts", ["S_SUBS_LAYOUT", "S_SUBS_LAYOUT_ROWS", "S_SUBS_LAYOUT_COLS", "S_SUBS_LAYOUT_TIP", "S_SUBS_ROWS_SUB_COLS"].filter((k) => typeof t[k] !== "string" || !t[k]), []);
    check(lang + ": the removed texts are gone", ["S_SUBS_ORIG", "S_SUBS_WHO_AUTO", "S_SUBS_TR_NONE", "S_SUBS_TR_LOCAL", "S_SUBS_TRM_DOWN_NEXT", "S_SUBS_TR_FAST_ONE", "S_SUBS_FPK_SUB", "S_SUBS_Q_NEED", "S_TRM_NOFIT_NONE", "S_TRM_NOFIT_LIB", "S_LIB_FOR_TR"].filter((k) => k in t), []);
    check(lang + ": no text names the light engine's origin", Object.entries(t).filter(([k, v]) => /^S_SUBS_/.test(k) && /bergamot|firefox|mozilla|marian/i.test(v)).map(([k]) => k), []);
  }
  {
    const ru = stringsOf("ru");
    check("Russian: the texts of the task, letter for letter", [ru.S_NAV_SUBS, ru.S_SUBS_WHO_TITLE, ru.S_SUBS_TR_MISS_SERVER, ru.S_SUBS_TR_MISS_MODEL_GET, ru.S_SUBS_TR_MISS_PACK_GET, ru.S_SUBS_TR_MISS_PACKS, ru.S_SUBS_TR_MISS_PACKS_GET, ru.S_SUBS_PACK_DLG, ru.S_SUBS_PACK_ASK, ru.S_SUBS_Q_HINT, ru.S_SUBS_F_HINT, ru.S_SUBS_F_AUTO, ru.S_SUBS_ADD_HINT, ru.S_SUBS_API_HINT, ru.S_SUBS_API_NONE, ru.S_SUBS_API_WARN, ru.S_SUBS_API_CLEAR_MORE, ru.S_SUBS_ROWS_SUB, ru.S_SUBS_ROWS_SUB_COLS, ru.S_SUBS_LAYOUT, ru.S_SUBS_LAYOUT_ROWS, ru.S_SUBS_LAYOUT_COLS, ru.S_SUBS_LAYOUT_TIP], [
      "Субтитры и перевод",
      "Переводчик",
      "Выбран «Внешний сервер», но он не настроен, поэтому текст показывается так, как был услышан.",
      "Выбран «Качественный», но модель перевода ещё скачивается, поэтому пока текст показывается так, как был услышан.",
      "Выбран «Быстрый», но языковой пакет %s ещё скачивается, поэтому пока текст показывается так, как был услышан.",
      "Выбран «Быстрый», но для этого языка перевода нет ни одного языкового пакета, поэтому текст показывается так, как был услышан.",
      "Выбран «Быстрый», но языковой пакет ещё скачивается, поэтому пока текст показывается так, как был услышан.",
      "Загрузка языкового пакета",
      "Языковой пакет «%s» не загружен (%s). Начать загрузку?",
      "модель на видеокарте: перевод идёт фраза за фразой, через мгновение после речи",
      "лёгкий движок, работает без видеокарты: переводит за сотые доли секунды на фразу и дословнее модели",
      "Язык речи определяется по первым словам; переводится речь, для которой есть пакет.",
      "Пакеты у лёгкого движка есть только с английским. Остальные пары переводятся в два шага — сначала на английский, потом с него, — и для них нужны оба пакета.",
      "Субтитры переводит внешний сервер: OpenAI, Groq, свой vLLM — любой с совместимым API. Это тот же сервер, что у постобработки: если изменить его здесь, он изменится и там.",
      "не настроен",
      "⚠ Распознанный текст субтитров будет уходить на этот адрес. Звук не уходит никогда. Ключ хранится зашифрованным.",
      "Субтитры останутся без перевода, пока вы не выберете другого переводчика.",
      "при включённом переводе — в каждой части окна",
      "при включённом переводе в две колонки — вдвое больше: строки там вдвое короче",
      "Расположение",
      "в две строки",
      "в две колонки",
      "границу между частями можно тянуть мышью",
    ]);
    check("Russian: the three cards are called as in the mockup", [ru.S_SUBS_WHO_QUALITY, ru.S_SUBS_WHO_FAST, ru.S_SUBS_WHO_SERVER, ru.S_SUBS_TR_LANG, ru.S_SUBS_F_ADD, ru.S_SUBS_ADD_TITLE, ru.S_SUBS_ADD_HAVE, ru.S_SUBS_FPK, ru.S_SUBS_F_USED], ["Качественный", "Быстрый", "Внешний сервер", "Язык перевода", "Добавить пакет", "Добавить языковой пакет", "уже скачан", "языковые пакеты", "занято"]);
    w.eval("Object.assign(L, " + JSON.stringify({ ftwo: ru.S_SUBS_F_TWO, ftode: ru.S_SUBS_F_TO_DE }) + ")");
    await change(sv("subtitles_language"), "fr");
    await setTr("fast", "", { fast: fast({ pairs: [pair("fr", "de")] }) });
    check("Russian: the two steps name the last language in lower case", note(), "Français → Deutsch переводится в два шага: сначала на английский, потом на немецкий.");
    w.eval("Object.assign(L, " + JSON.stringify({ ftwo: stringsOf("en").S_SUBS_F_TWO, ftode: stringsOf("en").S_SUBS_F_TO_DE }) + ")");
  }
  await change(sv("subtitles_language"), "en");
  await change(trOn, false);
  w.subsTr = { choice: "fast", missing: "packs", pair: "", model: model(), fast: fast() };
  await w.refreshState();
  check("no dialog is left open by the tab", !!dlg(), false);

  const postCard = () => d.querySelectorAll("#state_models .stcard")[1];
  const postRow = () => [postCard().querySelector(".stnm").textContent, postCard().querySelector(".stnm .led").classList.contains("on")];
  const lastSum = () => { const p = d.getElementById("llm_pick"); if(p) return p.options[p.selectedIndex].textContent; const n = d.querySelector("#llm_sum .postnone .nonote"); return n ? n.textContent : ""; };
  llmState = { installed: [
    { file: "Qwen2.5-3B-Instruct-IQ2_M.gguf", size: 1300, active: true, loaded: false },
    { file: "other.gguf", size: 900, active: false, loaded: false },
    { file: "third.gguf", size: 700, active: false, loaded: false },
  ], downloads: [], ram: 16384, ram_free: 9000 };
  tab("state"); await w.refreshState(); await sleep(60);
  check("status: the editor model is named from the polled state", postRow(), ["Qwen2.5-3B-Instruct-IQ2_M", true]);
  tab("post"); await sleep(200);
  check("post-processing: showing the tab reads the models again", lastSum(), "Qwen2.5-3B-Instruct-IQ2_M.gguf");
  tab("library"); await sleep(250);
  d.querySelector('#lib_have_list .librow[data-key="llm:other.gguf"] button[data-lib="del"]').click(); await sleep(150);
  d.querySelector(".modal .btn.yes").click(); await sleep(250);
  tab("post"); await sleep(200);
  check("deleting a model that is not the chosen one deletes only that one", w.llmDeleted.slice(-1), ["other.gguf"]);
  check("post-processing: the chosen model stays chosen", lastSum(), "Qwen2.5-3B-Instruct-IQ2_M.gguf");
  await w.refreshState(); await sleep(60);
  check("status: the chosen model stays named", postRow(), ["Qwen2.5-3B-Instruct-IQ2_M", true]);
  tab("library"); await sleep(250);
  d.querySelector('#lib_have_list .librow[data-key="llm:Qwen2.5-3B-Instruct-IQ2_M.gguf"] button[data-lib="del"]').click(); await sleep(150);
  check("deleting the chosen model says what it is used for", d.querySelector(".modal p").textContent, "The “Qwen2.5-3B-Instruct-IQ2_M.gguf” model is used for post-processing. Delete it? Another model will have to be chosen there.");
  d.querySelector(".modal .btn.yes").click(); await sleep(250);
  tab("post"); await sleep(250);
  check("the cross on its row deletes the chosen model", w.llmDeleted.slice(-1), ["Qwen2.5-3B-Instruct-IQ2_M.gguf"]);
  check("post-processing: the summary no longer names it", lastSum(), "not picked");
  await w.refreshState(); await sleep(60);
  check("status: after the next poll, without a reload, the deleted model is gone", postRow(), ["model: not picked", false]);
  check("status: no size is left of it", postCard().querySelector(".stwu").textContent, "local");
  w.removeLLMByHand("third.gguf");
  await w.refreshState(); await sleep(60);
  check("status: with nothing left in the folder it says no model is installed", postRow(), ["model: not installed", false]);
  tab("state"); await sleep(30);
  tab("post"); await sleep(200);
  check("post-processing: the card says there is no editor model", lastSum(), "There is no editor model on this computer.");
  check("and leads to the search with one plate", [...d.querySelectorAll("#llm_sum .postnone .jumpgrid > *")].map(e=>e.textContent), ["Find and download a model:", "Models: Search on Hugging Face →"]);
  check("with no list and no lower plates", [!!d.getElementById("llm_pick"), d.getElementById("post_jump").textContent], [false, ""]);
  tab("state"); await sleep(60);
  check("status: the arrow to the Post-processing tab stays", !!postCard().querySelector(".iconbtn.stgo"), true);
  postCard().querySelector(".iconbtn.stgo").click(); await sleep(150);
  check("and opens it", shown("post"), true);
  llmState = { installed: [{ file: "keep.gguf", size: 800, active: true, loaded: false }], downloads: [], ram: 16384, ram_free: 9000 };
  const postSwitch = d.getElementById("post_enabled");
  postSwitch.checked = false; postSwitch.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(400);
  await w.refreshState(); await sleep(60);
  check("status: post-processing turned off on its tab shows as off after the next poll", [postCard().querySelector(".sthead .stbdg").textContent, postRow()[0]], ["off", "keepnot started"]);
  postSwitch.checked = true; postSwitch.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(400);
  await w.refreshState(); await sleep(60);
  check("and on again after the next one", [postCard().querySelector(".sthead .stbdg").textContent, postRow()], ["on", ["keep", true]]);

  tab("about"); await sleep(60);
  w.updShow("9.9.9", true);
  d.querySelector("#upd_out button").click(); await sleep(30);
  check("the update button on About tells the app which tab it was pressed on", w.updTabs.slice(-1), ["about"]);
  tab("state"); await sleep(60);
  sv("state_upd_btn").dataset.mode = "update";
  sv("state_upd_btn").click(); await sleep(30);
  check("and the one on the Status tab does too", w.updTabs.slice(-1), ["state"]);

  const appFns = Object.keys(w).filter((k) => /^app[A-Z]/.test(k));
  const updatedHtml = html.replace('"_tab":"general"', '"_tab":"post","_updated":"9.9.9"').replace('"subtitles_translation_only":false', '"subtitles_translation_only":true');
  check("the page for an updated start is built", updatedHtml !== html, true);
  const dom2 = new JSDOM(updatedHtml, { runScripts: "dangerously", beforeParse(win) {
    for (const k of appFns) win[k] = w[k];
    win.appState = w.appState;
  } });
  const errors2 = [];
  dom2.window.addEventListener("error", (e) => errors2.push(e.message));
  await sleep(600);
  const d2 = dom2.window.document;
  check("after an update the window opens on the tab it was closed on", d2.getElementById("p-post").classList.contains("active"), true);
  check("and says once that the program was updated, and to which version", [d2.getElementById("st_saved").textContent, d2.getElementById("st_saved").className], ["Updated to version 9.9.9", "stsaved"]);
  await sleep(2600);
  check("the notice stays longer than an ordinary one", d2.getElementById("st_saved").textContent, "Updated to version 9.9.9");
  check("the updated page has no errors", errors2, []);
  check("a saved translation-only switch comes back on the next opening", d2.getElementById("subtitles_translation_only").checked, true);
  dom2.window.close();

  const helpOf = (lang) => {
    let start = goSrc.indexOf('settingsStrings["' + lang + '"] = map[string]string{');
    if (start < 0) start = goSrc.indexOf('\n\t"' + lang + '": {', goSrc.indexOf("var settingsStrings"));
    const key = '"S_HELP_HTML":';
    const piece = /\s*(\+)?\s*"((?:[^"\\]|\\.)*)"/y;
    let at = goSrc.indexOf(key, start) + key.length, out = "";
    for (;;) {
      piece.lastIndex = at;
      const m = piece.exec(goSrc);
      if (!m || (out && !m[1])) break;
      out += JSON.parse('"' + m[2] + '"');
      at = piece.lastIndex;
    }
    return out;
  };
  const helpWas = helpCard.innerHTML;
  const realSrv = sv("srv_local");
  const shapeOf = (card) => [card.className, [...card.children].map((c) => c.tagName + "." + c.className), card.querySelector(".srchead").firstElementChild.tagName, [...card.querySelectorAll(".sum > .sumrow")].map((r) => [...r.children].map((c) => c.tagName + "." + c.className)), [...card.querySelectorAll(".acts > *")].map((b) => b.tagName + "." + b.className + "." + b.type)];
  const realShape = shapeOf(realSrv);
  realShape[2] = "SPAN";
  check("the real server card that the help copies is chosen and has four rows", [realSrv.className, realShape[3].length], ["srccard on", 4]);
  check("the help picture of the server card is drawn by the rules of the real one", [css.includes("#srv_local,#srv_remote,.hshot .srccard{min-height:150px;display:flex;flex-direction:column}"), css.includes("#srv_local .sum,#srv_remote .sum,.hshot .srccard .sum{flex:1;display:flex;flex-direction:column;gap:6px;margin:8px 0 10px}"), css.includes(".hshot .srccard{margin:0;pointer-events:none}"), css.includes("margin-top:2px}\n.hpick.on")], [true, true, true, false]);
  for (const lang of ["ru", "en", "de", "fr", "es", "it", "pl", "uk"]) {
    const S = stringsOf(lang);
    helpCard.innerHTML = helpOf(lang);
    const pics = [...helpCard.querySelectorAll(".hshot .srccard:not(.lay)")];
    check(`${lang}: the help has one picture of the server card`, pics.length, 1);
    const lays = [...helpCard.querySelectorAll(".hshot .lays .srccard.lay")];
    check(`${lang}: the help draws the window in two rows, in two columns and with the translation only, with the pictures of the tab, the names of the tab and the first one chosen`, [lays.length, lays.map((c) => c.querySelector("svg.laythumb") ? c.querySelector("svg.laythumb").outerHTML : ""), lays.map((c) => c.querySelector(".srchead").textContent), lays.map((c) => c.classList.contains("on") && !!c.querySelector(".hpick.on"))],
      [3, [...d.querySelectorAll("#subs_lays svg.laythumb")].map((s) => s.outerHTML), [S.S_SUBS_LAYOUT_ROWS, S.S_SUBS_LAYOUT_COLS, S.S_SUBS_LAYOUT_ONLY], [true, false, false]]);
    check(`${lang}: the help row of the window tells about the layout and the column border`, [S.S_SUBS_LAYOUT, S.S_SUBS_LAYOUT_ROWS, S.S_SUBS_LAYOUT_COLS].every((n) => helpCard.querySelector("#s-subs") && helpCard.innerHTML.includes(n)), true);
    const pic = pics[0];
    if (!pic) continue;
    check(`${lang}: the picture has the classes and order of the real card`, shapeOf(pic), realShape);
    check(`${lang}: its mark is a picture of the mark, not a field`, [pic.querySelector(".srchead > span").className, pic.querySelectorAll("input").length], ["hpick on", 0]);
    check(`${lang}: its name is the name of the real card`, pic.querySelector(".srchead").textContent, S.S_SRV_LOCAL);
    check(`${lang}: its rows say what the real card says`, [...pic.querySelectorAll(".sumrow")].map((r) => [r.querySelector(".sumk").textContent, r.querySelector(".sumv").textContent, r.querySelector(".sumv").classList.contains("off")]), [[S.S_SRV_K_THREADS, "4", false], [S.S_SRV_K_AUTO, S.S_SRV_ON, false], [S.S_SRV_K_PORT, "8910", false], [S.S_SRV_K_FILE, S.S_SRV_NEAR, true]]);
    const btn = pic.querySelector(".acts > button");
    check(`${lang}: its button is the real one and is not reached from the keyboard`, [btn.textContent, btn.getAttribute("tabindex"), btn.tabIndex], [S.S_PROF_EDIT, "-1", -1]);
    check(`${lang}: the search does not find the rows of the picture`, [S.S_SRV_K_THREADS, S.S_SRV_K_AUTO, S.S_SRV_K_FILE, S.S_SRV_NEAR, "8910"].map((s) => w.searchMatches(s.toLowerCase()).filter((el) => el.closest(".hshot")).length), [0, 0, 0, 0, 0]);
    omni.value = S.S_SRV_NEAR; omni.dispatchEvent(new w.Event("input")); await sleep(60);
    check(`${lang}: and highlights nothing in it`, d.querySelectorAll(".hshot .hit").length, 0);
  }
  omni.value = "9100"; omni.dispatchEvent(new w.Event("input")); await sleep(60);
  check("the real server card is still found with the picture in the help", d.querySelectorAll("#srv_local_sum .sumrow.hit").length, 1);
  omni.value = ""; omni.dispatchEvent(new w.Event("input")); await sleep(60);
  helpCard.innerHTML = helpWas;
  check("the help still reaches search after the picture checks", searchFinds(w, d, "config.json"), true);

  const stEl = (id) => d.getElementById(id);
  const stTxt = (id) => stEl(id).textContent;
  const NBS = " ";
  w.statsReport = w.statsEmpty();
  tab("stats"); await sleep(150);
  check("statistics: the tab opens", shown("stats"), true);
  check("statistics: before the first dictation it shows what will appear and the shortcut", [stEl("stats_hero").style.display, stEl("stats_per").style.display, stTxt("stats_combo")], ["", "none", "ctrl+win"]);
  check("statistics: the figures are zero in the faint colour", [stTxt("stats_count"), stEl("stats_count").classList.contains("faint"), stTxt("stats_saved"), stEl("stats_saved").classList.contains("faint")], ["0", true, "0" + NBS + "min", true]);
  check("statistics: the typing speed and the reset wait for the first dictation", [stEl("stats_typing_wpm").disabled, stEl("stats_reset").disabled], [true, true]);
  check("statistics: the other blocks stay hidden", ["stats_days", "stats_langs", "stats_apps", "stats_speed", "stats_subs"].map((id) => stEl(id).style.display), ["none", "none", "none", "none", "none"]);
  w.statsReport = w.statsFull();
  tab("state"); await sleep(50); tab("stats"); await sleep(150);
  const chipState = (sel) => [...d.querySelectorAll(sel + " .statchip")].map((b) => b.dataset.v + (b.classList.contains("on") ? "*" : ""));
  check("statistics: with dictations the seven period chips come, the month chosen", [stEl("stats_hero").style.display, stEl("stats_per").style.display, chipState("#stats_chips")], ["none", "", ["w", "m*", "q", "h", "y", "all", "custom"]]);
  check("statistics: the chips are the history's chips with the period names", [[...d.querySelectorAll("#stats_chips button")].map((b) => b.className), [...d.querySelectorAll("#stats_chips button")].map((b) => b.textContent)], [["cmdchip appchip statchip", "cmdchip appchip statchip on", "cmdchip appchip statchip", "cmdchip appchip statchip", "cmdchip appchip statchip", "cmdchip appchip statchip", "cmdchip appchip statchip"], ["S_STATS_PW", "S_STATS_PM", "S_STATS_PQ", "S_STATS_PH", "S_STATS_PY", "S_STATS_PALL", "Custom range"]]);
  check("statistics: the page asked for the month", w.statsRequests[w.statsRequests.length - 1], ["m", "", ""]);
  check("statistics: the dates of the period stand beside them", /October 24/.test(stTxt("stats_range")) && /November 22/.test(stTxt("stats_range")), true);
  check("statistics: the date row waits for a range of one's own", stEl("stats_daterow").style.display, "none");
  check("statistics: dictations, words and minutes of speech", [stTxt("stats_count"), stTxt("stats_count_u"), stTxt("stats_words"), stTxt("stats_words_u"), stTxt("stats_speech"), stTxt("stats_speech_u")],
    ["461", "≈" + NBS + "100 words each", "46,100", "3,000 today", "7", "6,586 words a minute"]);
  check("statistics: the time saved and both of its parts", [stTxt("stats_saved"), stTxt("stats_saved_u")].map((s) => s.replace(/[\u00a0\u202f]/g, " ")), ["≈" + NBS + "19" + NBS + "h 6" + NBS + "min", "typing 19" + NBS + "h 13" + NBS + "min − speech 7" + NBS + "min"].map((s) => s.replace(/[\u00a0\u202f]/g, " ")));
  check("statistics: the speed is the window's slider with its value", [stEl("stats_typing_wpm").type, stEl("stats_typing_wpm").min, stEl("stats_typing_wpm").max, stEl("stats_typing_wpm").step, stEl("stats_typing_wpm").value, stTxt("stats_wpm_v"), stEl("stats_typing_wpm").closest(".row").querySelector(".val") === stEl("stats_wpm_v")], ["range", "10", "150", "5", "40", "40 words a minute", true]);
  const cols = [...d.querySelectorAll("#stats_chart .statcol")];
  check("statistics: thirty bars for thirty days, only today highlighted", [cols.length, d.querySelectorAll("#stats_chart .statcol.cur").length, cols[29].classList.contains("cur"), stTxt("stats_days_lbl"), stTxt("stats_days_hint")], [30, 1, true, w.eval("L.statsbyday"), w.eval("L.statsdayhint")]);
  check("statistics: the bars share one scale", [cols[0].querySelector("i").style.height, cols[29].querySelector("i").style.height].map((h) => Math.round(parseFloat(h) * 100) / 100), [Math.round(100 / 3240 * 10000) / 100, Math.round(3000 / 3240 * 10000) / 100]);
  check("statistics: a day without words still has its place", cols[3].querySelector("i").style.height, "0%");
  const labels = () => [...d.querySelectorAll("#stats_chart .statdates span")].map((s) => s.textContent);
  check("statistics: every bar has its date label, the last one says today", [labels().length, labels()[0], labels()[29]], [30, "Oct 24", "today"]);
  check("statistics: labels are placed by the script so they never touch", [html.includes(".statdates span{position:absolute;top:0;font-size:10.5px;"), html.includes(".statdates span.end"), /function statsSize\(box\)/.test(html)], [true, false, true]);
  check("statistics: one guide value on the same scale", [d.querySelectorAll("#stats_chart .statguide").length, stEl("stats_chart").querySelector(".statguide span").textContent], [1, "3,000"]);
  check("statistics: a bar names its day and words under the pointer", cols[0].dataset.tip, "October 24: 100 words");
  const rowsOf = (id) => { const out = []; const kids = [...stEl(id).children]; for (let i = 0; i < kids.length;) { const r = [kids[i].textContent, kids[i + 1].querySelector("i").style.width, kids[i + 2].textContent]; i += 3; if (kids[i] && kids[i].className === "statcnt") { r.push(kids[i].textContent); i++; } out.push(r); } return out; };
  check("statistics: languages as the window names them, shares that add up to 100", rowsOf("stats_langs_rows"), [["Русский", "67%", "67%", "2 words"], ["English", "33%", "33%", "1 word"]]);
  check("statistics: programs by their own names, the rest as Other", rowsOf("stats_apps_rows"), [["Telegram Desktop", "60%", "60%", "6 words"], ["Google Chrome", "30%", "30%", "3 words"], ["Other", "10%", "10%", "1 word"]]);
  check("statistics: the Other row is drawn apart", d.querySelectorAll("#stats_apps_rows .mtrack.other").length, 1);
  check("statistics: the wait per model with the dictations it took", rowsOf("stats_speed_rows").map((r) => [r[0], Math.round(parseFloat(r[1])), r[2], r[3]]), [["Nemotron 3.5", 17, "0.3" + NBS + "s", "4 dictations"], ["Whisper Large v3 Turbo (q5)", 100, "1.8" + NBS + "s", "2 dictations"]]);
  check("statistics: subtitles listened and translated", [stEl("stats_subs").style.display, stTxt("stats_listen"), stTxt("stats_tr"), stTxt("stats_tr_u")], ["", "6" + NBS + "h 40" + NBS + "min", "5" + NBS + "h 10" + NBS + "min", "78% of the time"]);
  check("statistics: and the translation by language pair", rowsOf("stats_pairs").map((r) => [r[0], r[2]]), [["English → Русский", "4" + NBS + "h 10" + NBS + "min"], ["Deutsch → Русский", "1" + NBS + "h"]]);
  const slider = stEl("stats_typing_wpm");
  check("statistics: the slider is drawn from the design: the track and fill of the bars, the knob of a switched-on switch", [html.includes("input[type=range]{-webkit-appearance:none;appearance:none;width:150px;height:16px;"), html.includes("input[type=range]::-webkit-slider-runnable-track{height:4px;border:0;border-radius:var(--barr,0);background:linear-gradient(to right,var(--hi) 0 calc(var(--knob) / 2 + (100% - var(--knob)) * var(--p,0)),var(--line) 0)}"), html.includes("input[type=range]::-webkit-slider-thumb{-webkit-appearance:none;appearance:none;box-sizing:border-box;width:var(--knob);height:var(--knob);margin-top:calc((4px - var(--knob)) / 2);border:2px solid var(--swonbg);border-radius:var(--dotr,calc(var(--r) * .6));background:var(--swknob);box-shadow:var(--higlow)}"), html.includes("input[type=range]:focus-visible{outline:1px solid var(--green);outline-offset:2px}"), html.includes("accent-color:var(--dim)")], [true, true, true, true, false]);
  check("statistics: the filled part starts where the value is", slider.style.getPropertyValue("--p"), String(30 / 140));
  const stSaves = w.saveCalls;
  slider.value = "75"; slider.dispatchEvent(new w.Event("input", { bubbles: true })); await sleep(300);
  check("statistics: moving the slider recounts the saving at once", [stTxt("stats_wpm_v"), stTxt("stats_saved"), stTxt("stats_saved_u")].map((s) => s.replace(/[\u00a0\u202f]/g, " ")), ["75 words a minute", "≈" + NBS + "10" + NBS + "h 8" + NBS + "min", "typing 10" + NBS + "h 15" + NBS + "min − speech 7" + NBS + "min"].map((s) => s.replace(/[\u00a0\u202f]/g, " ")));
  check("statistics: and the card on the status screen with it", [stTxt("state_stats_saved"), stTxt("state_stats_saved_u")].map((s) => s.replace(/[\u00a0\u202f]/g, " ")), ["≈" + NBS + "10" + NBS + "h 8" + NBS + "min", "at 75 words a minute"].map((s) => s.replace(/[\u00a0\u202f]/g, " ")));
  check("statistics: and the filled part follows it", slider.style.getPropertyValue("--p"), String(65 / 140));
  check("statistics: moving it saves nothing yet", w.saveCalls, stSaves);
  slider.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(400);
  check("statistics: letting it go saves the typing speed once", [w.saveCalls - stSaves, w.lastSaveForm.stats_typing_wpm], [1, 75]);
  slider.value = "40"; slider.dispatchEvent(new w.Event("input", { bubbles: true })); slider.dispatchEvent(new w.Event("change", { bubbles: true })); await sleep(400);
  const pickSaves = w.saveCalls;
  d.querySelector('#stats_chips [data-v="w"]').click(); await sleep(150);
  check("statistics: a week gives seven bars, each with its date", [d.querySelectorAll("#stats_chart .statcol").length, labels()], [7, ["Nov 16", "Nov 17", "Nov 18", "Nov 19", "Nov 20", "Nov 21", "today"]]);
  check("statistics: a period without subtitles hides their block", stEl("stats_subs").style.display, "none");
  check("statistics: a chip saves the choice once and asks for that period", [w.saveCalls - pickSaves, w.lastSaveForm.stats_period, w.statsRequests[w.statsRequests.length - 1][0]], [1, "w", "w"]);
  await w.refreshState(); await sleep(50);
  check("statistics: the card follows the tab's choice", [chipState("#state_stats_chips"), stTxt("state_stats_per"), d.querySelectorAll("#state_stats_chart .statcol").length], [["w*", "m", "q", "h", "y", "all", "custom"], "Past week", 7]);
  d.querySelector('#stats_chips [data-v="q"]').click(); await sleep(150);
  const qBars = [...d.querySelectorAll("#stats_chart .statcol")];
  check("statistics: a quarter is drawn by weeks, the first one partial", [qBars.length, stTxt("stats_days_lbl"), stTxt("stats_days_hint"), qBars[0].dataset.tip.startsWith("Week of "), /August 25/.test(qBars[0].dataset.tip) && /30/.test(qBars[0].dataset.tip), qBars[12].classList.contains("cur"), labels()[0]], [13, "By week", w.eval("L.statsweekhint"), true, true, true, "Aug 25"]);
  d.querySelector('#stats_chips [data-v="h"]').click(); await sleep(150);
  check("statistics: half a year is drawn by weeks too", [d.querySelectorAll("#stats_chart .statcol").length, stTxt("stats_days_lbl")], [26, "By week"]);
  d.querySelector('#stats_chips [data-v="y"]').click(); await sleep(150);
  check("statistics: a year is drawn by months and its dates carry the year", [d.querySelectorAll("#stats_chart .statcol").length, stTxt("stats_days_lbl"), /2025/.test(stTxt("stats_range")) && /2026/.test(stTxt("stats_range"))], [13, "By month", true]);
  d.querySelector('#stats_chips [data-v="all"]').click(); await sleep(150);
  const allFirst = w.statsPeriodOf("all", "", "", false).bars[0].words;
  check("statistics: all time is drawn by months", [d.querySelectorAll("#stats_chart .statcol").length, labels(), stTxt("stats_days_hint")], [6, ["Jun", "Jul", "Aug", "Sep", "Oct", "Nov"], w.eval("L.statsmonthhint")]);
  check("statistics: a month names itself under the pointer", d.querySelector("#stats_chart .statcol").dataset.tip, "June 2026: " + allFirst + " words");
  check("statistics: the chips say which one is on", [...d.querySelectorAll("#stats_chips .statchip")].map((b) => b.getAttribute("aria-checked")), ["false", "false", "false", "false", "false", "true", "false"]);
  d.querySelector('#stats_chips [data-v="m"]').click(); await sleep(150);
  d.querySelector('#stats_chips [data-v="custom"]').click(); await sleep(150);
  const fromBtn = stEl("stats_from"), toBtn = stEl("stats_to");
  check("statistics: a range of one's own starts from the period that was on and shows two date fields", [stEl("stats_daterow").style.display, fromBtn.dataset.value, toBtn.dataset.value, fromBtn.querySelector("span").textContent, toBtn.querySelector("span").textContent, w.lastSaveForm.stats_period, w.lastSaveForm.stats_from, w.lastSaveForm.stats_to], ["", "2026-10-24", "2026-11-22", "10/24/2026", "11/22/2026", "custom", "2026-10-24", "2026-11-22"]);
  check("statistics: on the tab the custom chip keeps its name and is the chosen one", [d.querySelector('#stats_chips [data-v="custom"]').textContent, d.querySelector('#stats_chips [data-v="custom"]').classList.contains("on")], ["Custom range", true]);
  check("statistics: the date fields are the window's fields, named for a screen reader", [fromBtn.tagName, fromBtn.getAttribute("aria-haspopup"), fromBtn.getAttribute("aria-label"), d.querySelector('label[for="stats_from"]').textContent], ["BUTTON", "dialog", "Start of the period, October 24, 2026", "S_STATS_FROM"]);
  fromBtn.click(); await sleep(50);
  const cal = () => d.querySelector(".statcal");
  const calDays = () => [...cal().querySelectorAll(".statday")];
  const key = (k) => { d.activeElement.dispatchEvent(new w.KeyboardEvent("keydown", { key: k, bubbles: true })); };
  check("statistics: the field opens the window's own calendar on its month", [!!cal(), cal().querySelector(".statcaltitle").textContent, cal().getAttribute("role"), fromBtn.getAttribute("aria-expanded"), d.activeElement.dataset.d, calDays().length], [true, "October 2026", "dialog", "true", "2026-10-24", 42]);
  check("statistics: Monday first, the chosen day filled, the range banded, today outlined", [[...cal().querySelectorAll(".statcalwd span")].map((s) => s.textContent), cal().querySelector(".statday.sel").dataset.d, calDays().filter((b) => b.classList.contains("inrange")).length, calDays().filter((b) => b.classList.contains("today")).length], [["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"], "2026-10-24", 16, 0]);
  check("statistics: the calendar takes the list's look and the window's buttons", [html.includes(".statcal{position:fixed;z-index:9000;box-sizing:border-box;width:max-content;padding:8px;background:var(--bg);border:1px solid var(--line);border-radius:var(--fieldr);box-shadow:var(--shadow);"), [...cal().querySelectorAll(".statcalnav")].map((b) => b.className), cal().querySelector(".statcalfoot button").className, cal().querySelector(".statcalfoot button").textContent], [true, ["iconbtn statcalnav", "iconbtn statcalnav"], "mini", "Today"]);
  key("ArrowRight"); await sleep(20);
  const k1 = d.activeElement.dataset.d;
  key("ArrowDown"); await sleep(20);
  const k2 = d.activeElement.dataset.d;
  key("PageUp"); await sleep(20);
  check("statistics: arrows move by a day and a week, PageUp by a month", [k1, k2, d.activeElement.dataset.d, cal().querySelector(".statcaltitle").textContent], ["2026-10-25", "2026-11-01", "2026-10-01", "October 2026"]);
  const pickedSaves = w.saveCalls;
  d.activeElement.click(); await sleep(150);
  check("statistics: picking a day closes the calendar, gives the focus back and saves the range", [!!cal(), d.activeElement === fromBtn, fromBtn.getAttribute("aria-expanded"), w.lastSaveForm.stats_from, w.lastSaveForm.stats_to, w.saveCalls - pickedSaves, w.statsRequests[w.statsRequests.length - 1]], [false, true, "false", "2026-10-01", "2026-11-22", 1, ["custom", "2026-10-01", "2026-11-22"]]);
  check("statistics: fifty-three days are drawn by weeks", [stTxt("stats_days_lbl"), d.querySelectorAll("#stats_chart .statcol").length], ["By week", 8]);
  toBtn.click(); await sleep(50);
  check("statistics: the last month has no way forward and today is outlined", [cal().querySelector(".statcaltitle").textContent, cal().querySelectorAll(".statcalnav")[1].disabled, cal().querySelector(".statday.today").dataset.d, calDays().filter((b) => b.classList.contains("off") && b.dataset.d > "2026-11-22").length > 0], ["November 2026", true, "2026-11-22", true]);
  const after = calDays().find((b) => b.dataset.d === "2026-11-23");
  after.click(); await sleep(50);
  check("statistics: days after today cannot be picked", [!!cal(), w.lastSaveForm.stats_to], [true, "2026-11-22"]);
  key("PageUp"); await sleep(20); key("PageUp"); await sleep(20);
  d.activeElement.click(); await sleep(150);
  check("statistics: a «to» before «from» swaps them", [w.lastSaveForm.stats_from, w.lastSaveForm.stats_to, fromBtn.dataset.value, toBtn.dataset.value], ["2026-09-22", "2026-10-01", "2026-09-22", "2026-10-01"]);
  fromBtn.click(); await sleep(50);
  for (let i = 0; i < 4; i++) { key("PageUp"); await sleep(20); }
  check("statistics: the first month of the history has no way back and its earlier days are inert", [cal().querySelector(".statcaltitle").textContent, cal().querySelectorAll(".statcalnav")[0].disabled, calDays().find((b) => b.dataset.d === "2026-06-08").classList.contains("off"), calDays().find((b) => b.dataset.d === "2026-06-09").classList.contains("off")], ["June 2026", true, true, false]);
  key("PageUp"); await sleep(20);
  check("statistics: the keys stop at the first day of the history", d.activeElement.dataset.d, "2026-06-09");
  const escSaves = w.saveCalls;
  key("Escape"); await sleep(50);
  check("statistics: Esc closes it without a change and gives the focus back", [!!cal(), d.activeElement === fromBtn, w.saveCalls - escSaves, fromBtn.dataset.value], [false, true, 0, "2026-09-22"]);
  fromBtn.click(); await sleep(50);
  toBtn.click(); await sleep(50);
  check("statistics: only one calendar at a time", [d.querySelectorAll(".statcal").length, fromBtn.getAttribute("aria-expanded"), toBtn.getAttribute("aria-expanded")], [1, "false", "true"]);
  stEl("stats_range").dispatchEvent(new w.MouseEvent("mousedown", { bubbles: true })); await sleep(50);
  check("statistics: a click outside closes it", !!cal(), false);
  check("statistics: the window's normal state keeps the range", [w.statsNormal({ period: "custom", from: "2026-10-01", to: "2026-09-22" }), w.statsNormal({ period: "custom", from: "2026-02-30", to: "2026-03-01" }), w.statsNormal({ period: "decade" }), w.statsNormal({ period: "W", from: "", to: "" })], [{ period: "custom", from: "2026-09-22", to: "2026-10-01" }, { period: "m", from: "", to: "" }, { period: "m", from: "", to: "" }, { period: "w", from: "", to: "" }]);
  await w.refreshState(); await sleep(50);
  check("statistics: the card names the range by its dates and marks the custom chip", [stTxt("state_stats_per"), d.querySelector('#state_stats_chips [data-v="custom"]').textContent, d.querySelector('#state_stats_chips [data-v="custom"]').classList.contains("on")], [w.statsShort("2026-09-22", "2026-10-01"), w.statsShort("2026-09-22", "2026-10-01"), true]);
  tab("state"); await sleep(50);
  d.querySelector('#state_stats_chips [data-v="m"]').click(); await sleep(200);
  check("statistics: a chip in the card changes the tab too", [chipState("#stats_chips"), w.lastSaveForm.stats_period, w.lastSaveForm.stats_from], [["w", "m*", "q", "h", "y", "all", "custom"], "m", "2026-09-22"]);
  d.querySelector('#state_stats_chips [data-v="custom"]').click(); await sleep(300);
  check("statistics: the card's own range chip opens the tab at its top with the date row lit and the focus on «from»", [d.querySelector(".page.active").id, d.querySelector(".content").scrollTop, stEl("stats_daterow").classList.contains("jumphit"), d.activeElement === fromBtn, !!cal(), w.lastSaveForm.stats_period, w.lastSaveForm.stats_from], ["p-stats", 0, true, true, false, "custom", "2026-09-22"]);
  d.querySelector('#stats_chips [data-v="m"]').click(); await sleep(150);
  check("statistics: back on a month the date row hides", stEl("stats_daterow").style.display, "none");
  check("statistics: the search finds the tab's blocks and rows", ["s_stats_summary", w.eval("L.statsbyday").toLowerCase(), "s_stats_wpm_lbl", "s_stats_privacy"].map((q) => w.searchMatches(q).some((el) => el.closest("#p-stats"))), [true, true, true, true]);
  stEl("stats_reset").click(); await sleep(150);
  check("statistics: resetting asks first, the way clearing the history does", [!!d.querySelector(".modal-bg"), d.querySelector(".modal p").textContent, d.querySelector(".modal .btn.yes").textContent], [true, w.eval("L.statsresetask"), w.eval("L.statsreset")]);
  d.querySelector(".modal .btn.ghost").click(); await sleep(150);
  check("statistics: saying no keeps the numbers", [w.statsResets, stEl("stats_hero").style.display], [0, "none"]);
  stEl("stats_reset").click(); await sleep(150);
  d.querySelector(".modal .btn.yes").click(); await sleep(400);
  check("statistics: saying yes empties them", [w.statsResets, stEl("stats_hero").style.display, d.getElementById("state_stats_empty").style.display, d.getElementById("state_stats_chips").style.display], [1, "", "", "none"]);

  const stGoSrc = fs.readFileSync(path.join(__dirname, "..", "client", "i18n.go"), "utf8") + fs.readFileSync(path.join(__dirname, "..", "client", "i18n_extra.go"), "utf8");
  const localeStr = (lang, key) => {
    let s = stGoSrc.indexOf('settingsStrings["' + lang + '"] = map[string]string{');
    if (s < 0) s = stGoSrc.indexOf('\n\t"' + lang + '": {', stGoSrc.indexOf("var settingsStrings"));
    const m = new RegExp('"' + key + '":\\s*"((?:[^"\\\\]|\\\\.)*)"').exec(stGoSrc.slice(s));
    return m ? JSON.parse('"' + m[1] + '"') : null;
  };
  const inLang = (lang, fn) => { w.eval('CFG._ui_lang = "' + lang + '"'); try { return fn(); } finally { w.eval('CFG._ui_lang = "en"'); } };
  const plurals = (lang, key, ns) => inLang(lang, () => ns.map((n) => w.pluralOf(localeStr(lang, key), n)));
  check("plurals: Russian words take three forms", plurals("ru", "S_STATS_WORDS", [1, 2, 5, 11, 12, 14, 21, 22, 25, 101, 111, 1240]),
    ["1 слово", "2 слова", "5 слов", "11 слов", "12 слов", "14 слов", "21 слово", "22 слова", "25 слов", "101 слово", "111 слов", "1" + NBS + "240 слов"]);
  check("plurals: Russian dictations too", plurals("ru", "S_STATS_DICTS", [1, 3, 5, 23, 164]), ["1 диктовка", "3 диктовки", "5 диктовок", "23 диктовки", "164 диктовки"]);
  check("plurals: Russian speed after a preposition", plurals("ru", "S_STATS_AT_WPM", [21, 40, 45]), ["при 21 слове в минуту", "при 40 словах в минуту", "при 45 словах в минуту"]);
  check("plurals: Ukrainian words take three forms", plurals("uk", "S_STATS_WORDS", [1, 2, 5, 11, 21, 22, 25]), ["1 слово", "2 слова", "5 слів", "11 слів", "21 слово", "22 слова", "25 слів"]);
  check("plurals: Ukrainian dictations", plurals("uk", "S_STATS_DICTS", [1, 2, 5]), ["1 диктування", "2 диктування", "5 диктувань"]);
  check("plurals: Polish words take three forms, 21 among the many", plurals("pl", "S_STATS_WORDS", [1, 2, 5, 12, 21, 22, 25, 12345]), ["1 słowo", "2 słowa", "5 słów", "12 słów", "21 słów", "22 słowa", "25 słów", "12" + NBS + "345 słów"]);
  check("plurals: Polish dictations", plurals("pl", "S_STATS_DICTS", [1, 3, 5]), ["1 dyktowanie", "3 dyktowania", "5 dyktowań"]);
  check("plurals: English, German, Spanish and Italian take two", ["en", "de", "es", "it"].map((l) => plurals(l, "S_STATS_WORDS", [1, 2, 1240])),
    [["1 word", "2 words", "1,240 words"], ["1 Wort", "2 Wörter", "1.240 Wörter"], ["1 palabra", "2 palabras", "1240 palabras"], ["1 parola", "2 parole", "1240 parole"]]);
  check("plurals: French counts zero as one", plurals("fr", "S_STATS_DICTS", [0, 1, 2]), ["0 dictée", "1 dictée", "2 dictées"]);
  check("numbers: a decimal is written the way the language writes it", ["ru", "de", "en"].map((l) => inLang(l, () => w.fmtText(localeStr(l, "S_STATS_SEC"), w.statsNum(0.25, 1)))), ["0,3" + NBS + "с", "0,3" + NBS + "s", "0.3" + NBS + "s"]);
  check("numbers: hours and minutes in Russian", inLang("ru", () => { w.eval("L.statsh = " + JSON.stringify(localeStr("ru", "S_STATS_H")) + "; L.statsm = " + JSON.stringify(localeStr("ru", "S_STATS_M")) + "; L.statshm = " + JSON.stringify(localeStr("ru", "S_STATS_HM"))); return [w.statsHM(0), w.statsHM(59), w.statsHM(60), w.statsHM(130), w.statsHM(503)]; }),
    ["0" + NBS + "мин", "59" + NBS + "мин", "1" + NBS + "ч", "2" + NBS + "ч 10" + NBS + "мин", "8" + NBS + "ч 23" + NBS + "мин"]);
  w.eval("L.statsh = " + JSON.stringify(localeStr("en", "S_STATS_H")) + "; L.statsm = " + JSON.stringify(localeStr("en", "S_STATS_M")) + "; L.statshm = " + JSON.stringify(localeStr("en", "S_STATS_HM")));
  check("saved time: the mockup's week", JSON.parse(JSON.stringify(w.statsSaved(8930, 5595000, 40))), { typing: 223, speech: 93, saved: 130 });
  check("saved time: typing no slower than speech saves nothing and says so", [JSON.parse(JSON.stringify(w.statsSaved(100, 600000, 40))), w.statsWhy(w.statsSaved(100, 600000, 40))], [{ typing: 3, speech: 10, saved: 0 }, "typing 3" + NBS + "min is no longer than speech 10" + NBS + "min"]);
  check("saved time: a speed out of range is held to 10…150 in steps of 5", [0, -3, 7, 12, 13, 42, 43, 150, 151, 999].map((v) => w.statsClampWpm(v)), [40, 40, 10, 10, 15, 40, 45, 150, 150, 150]);
  const toMin = (t) => { const m = /^(?:(\d+) h)?\s*(?:(\d+) min)?$/.exec(t); return m ? (+(m[1] || 0)) * 60 + (+(m[2] || 0)) : NaN; };
  const bad = [];
  for (const words of [0, 1, 37, 999, 8930, 34421, 123457]) for (const ms of [0, 29999, 30000, 5595000, 21480000]) for (let wpm = 10; wpm <= 150; wpm += 5) {
    const sv = w.statsSaved(words, ms, wpm);
    if (sv.saved !== Math.max(0, sv.typing - sv.speech)) bad.push([words, ms, wpm, "rule"]);
    if (sv.speech !== Math.round(ms / 60000)) bad.push([words, ms, wpm, "speech figure"]);
    if ([sv.typing, sv.speech, sv.saved].some((m) => toMin(w.statsHM(m)) !== m)) bad.push([words, ms, wpm, "shown parts"]);
  }
  check("saved time: the shown parts always add up to the result", bad, []);
  check("no page errors", errors, []);

  if (failures.length) {
    console.error(`\n${failures.length} check(s) failed: ${failures.join(", ")}`);
    process.exit(1);
  }
  console.log("\nall UI checks passed");
  dom.window.close();
  process.exit(0);
})().catch((e) => {
  console.error("harness crashed:", e.message);
  process.exit(1);
});
