const fs = require("fs");
const path = require("path");
const { JSDOM } = require("jsdom");

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const plain = (s) => s.replace(/\u00a0/g, " ");
const failures = [];
function check(name, actual, expected) {
  const ok = JSON.stringify(actual) === JSON.stringify(expected);
  console.log(`${ok ? "PASS" : "FAIL"}  ${name}${ok ? "" : ` (got ${JSON.stringify(actual)}, want ${JSON.stringify(expected)})`}`);
  if (!ok) failures.push(name);
}

const YEAR = new Date().getFullYear();
const WORDS = {
  en: { day: "December 17, 17:31", old: `December 8, ${YEAR - 1}, 16:34`, min: "23 min", long: "1 h 5 min", decided: "decided 2", todo: "to do 1", open: "questions 1", make: "Write a summary", again: "Try again", none: "No summary yet", redo: "Write it again", copy: "Copy", del: "Delete the meeting", tr: "translation", orig: "original", talk: "Conversation", sum: "Summary", brief: "In short", sections: ["In short", "Decided", "To do", "Open questions", "What was talked about"], queue: "waiting for its turn…", model: "waiting for the model…", subs: "waiting for subtitles to end…", load: "loading the model…", read: "reading the conversation…", write2: "writing the summary, part 2 of 3…", empty: "Conversations that subtitles save to a file will appear here.", memory: "The summary did not work out: not enough free memory on the graphics card.", server: "The summary did not work out: the server answered with an error (500).", window: "The summary did not work out: the context of the model on your server is too small for this conversation.", need: "A summary needs the model Gemma 4 E4B, 4.8 GB.", getting: "Downloading Gemma 4 E4B · 40%", card: "A summary needs a graphics card with 4 GB of memory, and this computer has none.", nosave: "The transcript is not saved, no new meetings will appear here.", same: "The summary is written by Gemma 4 E4B, the model that translates subtitles. The conversation stays on this computer.", other: "The summary is written by Gemma 4 E4B. The conversation stays on this computer.", own: "The summary is written by your server, the one that translates subtitles. The text of the conversation goes to it.", bin: "go to the Windows Recycle Bin.", gone: "this drive has no Recycle Bin.", busy: "This meeting cannot be deleted now: its summary is still being written.", nofound: "none" },
  ru: { day: "17 декабря, 17:31", old: `8 декабря ${YEAR - 1} г., 16:34`, min: "23 мин", long: "1 ч 5 мин", decided: "решили 2", todo: "сделать 1", open: "вопросы 1", make: "Сделать сводку", again: "Попробовать ещё раз", none: "Сводки ещё нет", redo: "Сделать заново", copy: "Скопировать", del: "Удалить встречу", tr: "перевод", orig: "оригинал", talk: "Разговор", sum: "Сводка", brief: "Коротко", sections: ["Коротко", "Решили", "Сделать", "Вопросы без ответа", "О чём говорили"], queue: "ждёт очереди…", model: "ждёт модель…", subs: "ждёт конца субтитров…", load: "загружает модель…", read: "читает разговор…", write2: "пишет сводку, часть 2 из 3…", empty: "Здесь появятся разговоры, которые субтитры сохранят в файл.", memory: "Сводка не получилась: на видеокарте не хватает свободной памяти.", server: "Сводка не получилась: сервер ответил ошибкой (500).", window: "Сводка не получилась: окно модели на вашем сервере слишком мало для этого разговора.", need: "Для сводки нужна модель Gemma 4 E4B, 4.8 ГБ.", getting: "Скачивается Gemma 4 E4B · 40%", card: "Для сводки нужна видеокарта с 4 ГБ памяти, а на этом компьютере такой нет.", nosave: "Расшифровка не сохраняется, новых встреч здесь не будет.", same: "Сводку пишет Gemma 4 E4B, та же модель, что переводит субтитры. Разговор остаётся на этом компьютере.", other: "Сводку пишет Gemma 4 E4B. Разговор остаётся на этом компьютере.", own: "Сводку пишет ваш сервер, тот же, что переводит субтитры. Текст разговора уходит на него.", bin: "уйдут в корзину Windows.", gone: "на этом диске нет корзины.", busy: "Эту встречу сейчас нельзя удалить: её сводка ещё пишется.", nofound: "ничего" },
};

const T0 = 17 * 3600 + 31 * 60;
const EVIL = '<img src=x onerror="window.pwned=1">';
function meetings() {
  return {
    a: {
      id: "a", at: new Date(YEAR, 11, 17, 17, 31).getTime(), minutes: 23,
      sum: {
        title: "Remote control " + EVIL, brief: "Brief " + EVIL, lang: "en", by: "Gemma 4 E4B",
        decided: [{ text: "No teletext " + EVIL, at: T0 + 65 }, { text: "Yellow", at: -1 }],
        todo: [{ text: "Send the notes", by: "Jessica · Friday", at: T0 + 130 }],
        open: [{ text: "Who pays?", at: T0 + 200 }],
        topics: [{ name: "Agenda " + EVIL, text: "What they came for", at: T0 }, { name: "Price", text: "How much", at: T0 + 130 }],
      },
      versions: [
        { kind: "tr", lang: "ru", lines: [[T0, "раз " + EVIL], [T0 + 62, "два"], [T0 + 128, "три"], [T0 + 190, "четыре"]] },
        { kind: "orig", lang: "en", lines: [[T0, "one"], [T0 + 20, "one more"], [T0 + 60, "two"], [T0 + 64, "two more"], [T0 + 129, "three"], [T0 + 199, "four"], [T0 + 260, "five"]] },
      ],
    },
    b: {
      id: "b", at: new Date(YEAR - 1, 11, 8, 16, 34).getTime(), minutes: 65, sum: null,
      versions: [{ kind: "orig", lang: "en", lines: [[60000, "first words " + EVIL], [60070, "second"]] }],
    },
    c: {
      id: "c", at: new Date(YEAR, 10, 3, 9, 5).getTime(), minutes: 12,
      sum: { title: "Short one", brief: "Nothing came of it", lang: "en", by: "x", decided: [], todo: [], open: [], topics: [] },
      versions: [{ kind: "orig", lang: "en", lines: [[32700, "hello"]] }],
    },
  };
}
const rowOf = (m) => ({ id: m.id, at: m.at, minutes: m.minutes, title: m.sum ? m.sum.title : "", brief: m.sum ? m.sum.brief : "", decided: m.sum ? m.sum.decided.length : 0, todo: m.sum ? m.sum.todo.length : 0, open: m.sum ? m.sum.open.length : 0, first: m.versions[0].lines.map((l) => l[1]).join(" "), sum: !!m.sum });

function pageFor(lang, patch) {
  const html = fs.readFileSync(path.join(__dirname, lang === "en" ? "page.html" : "page-" + lang + ".html"), "utf8");
  const at = html.indexOf("const CFG = ") + "const CFG = ".length, end = html.indexOf("\n", at);
  const cfg = Object.assign(JSON.parse(html.slice(at, end).replace(/;\s*$/, "")), { subtitles_translate_on: true, subtitles_translator: "quality" }, patch);
  return html.slice(0, at) + JSON.stringify(cfg) + ";" + html.slice(end);
}

async function open(lang, setup, patch) {
  const html = pageFor(lang, patch);
  const names = [...new Set(html.match(/\bapp[A-Z][A-Za-z]*/g) || [])];
  const S = { all: meetings(), order: ["a", "b", "c"], width: 760, calls: [], saves: [], queries: [], errors: [], hold: {}, choice: "quality", chosen: "gemma-4-e4b",
    meet: { rev: 1, work: [], errs: {}, server: false, bin: true }, trm: { state: "ready", pct: 0, fits: true, reason: "", err: "" }, makes: "", deletes: "", opens: true };
  if (setup) setup(S);
  const json = (v) => JSON.stringify(v);
  const model = () => {
    const r = Object.assign({ id: "gemma-4-e4b", name: "Gemma 4 E4B", file: "g.gguf", size: 4916, vram: 3015, card_need: 4096, topic: true, terms: true, rec: true, accuracy: 5, speed: 5, own: false, running: false, chosen: S.chosen === "gemma-4-e4b" }, S.trm);
    const other = { id: "gemma-3-4b", name: "Gemma 3 4B", file: "h.gguf", size: 2374, vram: 3022, card_need: 4096, topic: true, terms: true, rec: false, accuracy: 3, speed: 5, own: false, running: false, state: "ready", pct: 0, fits: true, reason: "", err: "", chosen: S.chosen === "gemma-3-4b" };
    const shown = r.chosen ? r : other;
    return Object.assign({}, shown, { card: "", card_mb: 8192, need_mb: 4096, down: "", models: [r, other] });
  };
  const dom = new JSDOM(html, {
    runScripts: "dangerously",
    beforeParse(window) {
      Object.defineProperty(window.HTMLElement.prototype, "clientWidth", { configurable: true, get() { return this.classList.contains("content") ? S.width : 0; } });
      window.addEventListener("error", (e) => S.errors.push(e.message));
      window.addEventListener("unhandledrejection", (e) => S.errors.push(String(e.reason)));
      const stubs = {
        appState: async () => json({ subtitles: { phase: "off" }, subs_tr: { choice: S.choice, missing: "", pair: "", model: model(), fast: { exe: true, pairs: [], offer: [], used: 0 } },
          subs_place: { position: "bottom", custom: {} }, hotkey: "ctrl+win", mic: "Mic", ready: true, status: "Ready", status_line: "Ready", assigned: [], installed_models: [], enabled: true, ram_mb: 16384, ram_free_mb: 9000, badges: {}, meet: S.meet }),
        appMeetings: async (q) => {
          S.queries.push(q);
          const rev = S.meet.rev, items = S.order.map((id) => S.all[id]).filter((m) => !q || json(m).toLowerCase().includes(q)).map(rowOf);
          if (S.hold[q]) await S.hold[q];
          return json({ rev, total: S.order.length, items });
        },
        appMeeting: async (id) => json(S.order.includes(id) ? S.all[id] : null),
        appMeetingMake: async (id, again) => {
          S.calls.push(`make:${id}:${again}`);
          if (S.holdMake) await S.holdMake;
          if (!S.makes) S.meet = Object.assign({}, S.meet, { work: S.meet.work.concat([{ id, stage: S.meet.work.length ? "queue" : S.trm.state === "ready" ? "load" : "model", part: 0, parts: 0 }]), errs: {} });
          return S.makes;
        },
        appMeetingStop: async (id) => { S.calls.push("stop:" + id); S.meet = Object.assign({}, S.meet, { work: S.meet.work.filter((j) => j.id !== id) }); },
        appMeetingDelete: async (id) => {
          S.calls.push("delete:" + id);
          if (!S.deletes) { S.order = S.order.filter((x) => x !== id); S.meet = Object.assign({}, S.meet, { rev: S.meet.rev + 1 }); }
          return S.deletes;
        },
        appMeetingOpen: async (id, kind) => { S.calls.push(`open:${id}:${kind}`); return S.opens; },
        appMeetingCopy: async (text) => { S.copied = text; return json(S.copyFails ? { ok: false, text: "No clipboard" } : { ok: true, text: "Copied!" }); },
        appTrModel: async (a) => { S.calls.push("trm:" + a); if (a.startsWith("download")) S.trm.state = "downloading"; if (a.startsWith("cancel")) S.trm.state = "absent"; return ""; },
        appSave: async (f) => { S.saves.push(JSON.parse(f)); return json({ ok: true, severity: "ok", message: "Saved" }); },
        appModels: async () => "[]", appLLM: async () => json({ installed: [], downloads: [], ram: 1, ram_free: 1 }), appMics: async () => "[]", appMicLevel: async () => 0, appHistory: async () => "[]",
        appSubtitlesModel: async (l) => json({ lang: l, id: "n", name: "N", engine: "stream", mode: "live", installed: true }), appUpdateStatus: async () => json({ current: "0", latest: "", url: "" }),
        appAutorun: async () => false, appPostKeySet: async () => false, appMaximized: async () => false, appWindowWidth: async (w) => json({ prev: 700, width: w }),
      };
      for (const n of names) window[n] = stubs[n] || (async () => "{}");
    },
  });
  await sleep(500);
  const w = dom.window, d = w.document;
  const v = { dom, w, d, S,
    one: (s) => d.querySelector(s), all: (s) => [...d.querySelectorAll(s)], text: (s) => { const e = d.querySelector(s); return e ? plain(e.textContent) : null; }, texts: (s) => [...d.querySelectorAll(s)].map((e) => plain(e.textContent)),
    nav: async (p) => { d.querySelector(`.nav[data-p="${p}"]`).click(); await sleep(60); },
    press: async (s) => { const e = typeof s === "string" ? d.querySelector(s) : s; if (!e) { check("there is something to press: " + s, false, true); return; } e.click(); await sleep(60); },
    key: async (key, on) => { const e = new w.KeyboardEvent("keydown", { key, bubbles: true, cancelable: true }); (on || d.activeElement || d.body).dispatchEvent(e); await sleep(60); return e; },
    poll: async () => { await w.refreshState(); await sleep(60); },
    card: (id) => `#meet_list [data-id="${id}"]`,
    shown: (id) => d.getElementById(id).style.display !== "none",
    type: async (q, wait) => { const i = d.getElementById("meet_find"); i.value = q; i.dispatchEvent(new w.Event("input", { bubbles: true })); await sleep(wait === undefined ? 330 : wait); },
  };
  await v.nav("meetings");
  return v;
}

async function listAndMeeting(lang) {
  const W = WORDS[lang], t = (n) => `${lang}: ${n}`;
  const v = await open(lang);
  const { w, d, S } = v;
  const title = "Remote control " + EVIL;
  check(t("every conversation has a card"), v.all("#meet_list .mtcard").map((e) => e.dataset.id), ["a", "b", "c"]);
  check(t("a card with a summary: title, date, length, the whole brief"), [v.text(v.card("a") + " .mtname"), v.text(v.card("a") + " .mtmeta"), v.text(v.card("a") + " .mtbrief")], [title, `${W.day} · ${W.min}`, "Brief " + EVIL]);
  check(t("its counts"), v.texts(v.card("a") + " .stbdg"), [W.decided, W.todo, W.open]);
  check(t("a count of nothing is left out"), v.texts(v.card("c") + " .stbdg, " + v.card("c") + " .mtfoot"), []);
  check(t("a card without a summary: date with its year, length, first words, the button"), [v.text(v.card("b") + " .mtname"), v.text(v.card("b") + " .mtmeta"), v.text(v.card("b") + " .mtfirst"), v.texts(v.card("b") + " button")], [W.old, W.long, "first words " + EVIL + " second", [W.make]]);
  check(t("two cards in a row from 700 px"), d.getElementById("meet_list").className, "mtcards two");
  check(t("who writes the summary"), [v.text("#meet_who"), v.text("#meet_notice")], [W.same, ""]);

  await v.press(v.card("a"));
  check(t("a press opens the meeting instead of the list"), [v.shown("meet_home"), v.shown("meet_open"), v.text(".mthead .sthbig"), v.text(".mthead .sthsub")], [false, true, title, `${W.day} · ${W.min}`]);
  check(t("in a narrower window it stands in one column with two chips"), [v.texts(".mttabs button"), v.texts(".mtsec > .blklbl"), !!v.one("[data-line]")], [[W.sum, W.talk], W.sections, false]);
  check(t("buttons of the meeting"), [v.text('[data-a="copy"]'), v.text('[data-a="redo"]'), v.text('[data-a="del"]'), v.one('[data-a="del"]').className], [W.copy, W.redo, W.del, "mini danger"]);
  check(t("an owner stands after the task"), v.text('[data-k="todo:0"] .mttext'), "Send the notes — Jessica · Friday");
  check(t("a row without a time is not pressable"), [v.one('[data-k="decided:1"]').tabIndex, v.text('[data-k="decided:1"] .mttime'), v.one('[data-k="decided:0"]').tabIndex, v.text('[data-k="decided:0"] .mttime')], [-1, "", 0, "17:32"]);
  await v.press('[data-k="decided:0"]');
  check(t("a press on a row opens the conversation at the line by time"), [v.one(".mttabs .on").textContent, v.texts(".mtflow .on .mttext"), v.texts(".mtver button")], [W.talk, ["два"], [W.tr, W.orig]]);
  await v.press('.mtver [data-v="orig"]');
  check(t("the other version keeps the place by time"), [v.texts(".mtflow .on .mttext"), v.text(".mtver .on")], [["two more"], W.orig]);
  check(t("the names of topics stand inside the conversation"), v.all(".mtflow > *").map((e) => (e.className === "mttopic" ? "# " + e.textContent : e.querySelector(".mttext").textContent)), ["# Agenda " + EVIL, "one", "one more", "two", "two more", "# Price", "three", "four", "five"]);
  check(t("a minute is written once, and always at the marked line"), v.texts(".mtflow .mttime"), ["17:31", "", "17:32", "17:32", "17:33", "17:34", "17:35"]);
  await v.press('[data-a="file"]');
  check(t("the arrow opens the file of the version on the screen"), S.calls.pop(), "open:a:orig");
  await v.press('.mttabs [data-v="sum"]');
  check(t("the pressed row stays marked"), v.all(".mtrow.on").map((e) => e.dataset.k), ["decided:0"]);

  S.width = 1120;
  w.eval("meetTab.update(" + JSON.stringify(S.meet) + ")");
  await v.nav("subs"); await v.nav("meetings");
  check(t("with room for it the conversation stands beside the summary"), [!!v.one(".mtsplit > .mttalk"), v.all(".mttabs").length, v.texts(".mttalk .on .mttext"), v.texts(".mtver button")], [true, 0, ["two more"], [W.tr, W.orig]]);
  await v.press('[data-k="topics:1"]');
  check(t("a press there only marks the row and the line"), [v.all(".mtsecs .on").map((e) => e.dataset.k), v.texts(".mttalk .on .mttext")], [["topics:1"], ["three"]]);
  v.one('[data-k="open:0"]').focus();
  await v.key("Enter");
  check(t("Enter does the same as a press"), [v.all(".mtsecs .on").map((e) => e.dataset.k), v.texts(".mttalk .on .mttext"), d.activeElement.dataset.k], [["open:0"], ["four"], "open:0"]);
  const select = (s) => { const r = d.createRange(); r.selectNodeContents(v.one(s)); const all = w.getSelection(); all.removeAllRanges(); all.addRange(r); return all.isCollapsed; };
  check(t("a sentence of the conversation can be selected"), select('.mttalk [data-line="0"] .mttext'), false);
  await v.press('[data-k="topics:1"]');
  check(t("text selected elsewhere does not swallow the press on a row"), v.all(".mtsecs .on").map((e) => e.dataset.k), ["topics:1"]);
  select('[data-k="open:0"] .mttext');
  await v.press('[data-k="open:0"]');
  check(t("selecting the text of a row is not a press on it"), v.all(".mtsecs .on").map((e) => e.dataset.k), ["topics:1"]);
  w.getSelection().removeAllRanges();
  await v.press('[data-k="open:0"]');
  check(t("without a selection the same row acts"), v.all(".mtsecs .on").map((e) => e.dataset.k), ["open:0"]);
  select('.mttalk [data-line="0"] .mttext');
  await v.press(".mtback");
  select("#meet_home .mttop .hint");
  await v.press(v.card("a"));
  check(t("nor does it swallow the press on a card"), v.shown("meet_open"), true);
  w.getSelection().removeAllRanges();
  await v.press('[data-a="copy"]');
  check(t("copying gives the words of the summary with the times"), [plain(S.copied || ""), v.text("#st_saved")], [[title, `${W.day} · ${W.min}`, "", W.sections[0], "Brief " + EVIL, "", W.sections[1], "- No teletext " + EVIL + " (17:32)", "- Yellow", "", W.sections[2], "- Send the notes — Jessica · Friday (17:33)", "", W.sections[3], "- Who pays? (17:34)", "", W.sections[4], "- Agenda " + EVIL + ". What they came for (17:31)", "- Price. How much (17:33)"].join("\n"), "Copied!"]);
  S.copyFails = true;
  await v.press('[data-a="copy"]');
  check(t("a refused copy is said in red"), [v.text("#st_saved"), v.one("#st_saved").className], ["No clipboard", "stsaved bad"]);

  for (const [how, act] of [["the arrow", () => v.press(".mtback")], ["Esc", () => v.key("Escape")], ["the menu", () => v.nav("meetings")]]) {
    if (!v.shown("meet_open")) await v.press(v.card("a"));
    await act();
    check(t(`back with ${how}`), [v.shown("meet_home"), v.shown("meet_open"), v.all("#meet_list .mtcard").length, d.activeElement.dataset.id], [true, false, 3, "a"]);
  }
  await v.press(v.card("b"));
  check(t("a meeting without a summary"), [v.text(".mthead .sthbig"), v.text(".mthead .sthsub"), v.text(".mtnone .blklbl"), v.texts(".mtnone button"), !!v.one('[data-a="copy"]'), !!v.one('[data-a="redo"]'), v.one(".mtsplit").className], [W.old, W.long, W.none, [W.make], false, false, "mtsplit bare"]);
  check(t("one version has no chips"), [v.all(".mtver").length, v.texts(".mttalk .mttext")], [0, ["first words " + EVIL, "second"]]);
  S.width = 700;
  await v.nav("subs"); await v.nav("meetings");
  check(t("in a narrow window its conversation stands under the button"), [v.all(".mttabs").length, v.all(".mtsecs > *").map((e) => e.className)], [0, ["stcard mtnone", "stcard mtflow", "mtend"]]);
  await v.key("Escape");
  check(t("one card in a row below 700 px"), d.getElementById("meet_list").className, "mtcards");
  check(t("nothing from a file or a model became a tag"), [w.pwned, v.all("#p-meetings img").length], [undefined, 0]);
  check(t("no script errors"), S.errors, []);
  v.dom.window.close();
}

async function work(lang) {
  const W = WORDS[lang], t = (n) => `${lang}: ${n}`;
  const v = await open(lang, (S) => { S.all.d = Object.assign({}, S.all.b, { id: "d" }); S.order = ["a", "b", "d"]; S.holdMake = new Promise((r) => { S.go = r; }); });
  const { w, d, S } = v;
  const stage = (id) => v.text(v.card(id) + " .mtstage");
  d.querySelector(v.card("b") + " button").click();
  check(t("the stage stands at once after the press, the meeting stays closed"), [stage("b"), v.shown("meet_home"), v.texts(v.card("b") + ' [data-a="make"]')], [W.load, true, []]);
  S.go(); S.holdMake = null;
  await sleep(80);
  check(t("the program was asked once, for a first summary"), S.calls, ["make:b:false"]);
  check(t("and the stage stays"), stage("b"), W.load);
  await v.press(v.card("d") + " button");
  check(t("another meeting goes into the queue"), [stage("b"), stage("d")], [W.load, W.queue]);
  const keep = v.one(v.card("b")), name = v.one(v.card("a"));
  for (const [job, want] of [[{ stage: "subs", part: 0, parts: 0 }, W.subs], [{ stage: "read", part: 1, parts: 1 }, W.read], [{ stage: "write", part: 2, parts: 3 }, W.write2]]) {
    S.meet = Object.assign({}, S.meet, { work: [Object.assign({ id: "b" }, job), S.meet.work[1]] });
    await v.poll();
    check(t(`the stage "${want}" changes only its words`), [stage("b"), v.one(v.card("b")) === keep, v.one(v.card("a")) === name], [want, true, true]);
  }
  await v.press(v.card("d") + ' [data-a="stop"]');
  check(t("the cross stops one meeting and leaves the other"), [S.calls.pop(), v.texts(v.card("d") + " button"), stage("b")], ["stop:d", [W.make], W.write2]);
  S.all.b = Object.assign({}, S.all.b, { sum: { title: "Fresh", brief: "New", lang, by: "x", decided: [], todo: [], open: [], topics: [] } });
  S.meet = { rev: 2, work: [], errs: {}, server: false, bin: true };
  await v.poll();
  check(t("a finished summary appears by itself"), [v.text(v.card("b") + " .mtname"), v.all(".mtstage").length], ["Fresh", 0]);

  S.meet = Object.assign({}, S.meet, { errs: { d: "memory" } });
  await v.poll();
  check(t("a failure says why and offers to try again"), [v.text(v.card("d") + " .mterr"), v.texts(v.card("d") + " button")], [W.memory, [W.again]]);
  for (const [code, want] of [["server:500", W.server], ["window", W.window], ["model", null], ["card", null]]) {
    S.meet = Object.assign({}, S.meet, { errs: { d: code } });
    await v.poll();
    check(t(`the failure "${code}"`), v.text(v.card("d") + " .mterr"), want);
  }
  S.meet = Object.assign({}, S.meet, { errs: { d: "memory" } });
  await v.poll();
  await v.press(v.card("d") + " button");
  check(t("trying again asks for another answer and takes the failure away"), [S.calls.pop(), v.text(v.card("d") + " .mterr")], ["make:d:true", null]);
  S.meet = Object.assign({}, S.meet, { work: [] });
  await v.poll();

  await v.press(v.card("a"));
  await v.press('[data-a="redo"]');
  check(t("writing again from an open meeting"), [S.calls.pop(), v.text(".mthead .mtstage"), !!v.one('[data-a="copy"]'), v.one('[data-a="redo"]').disabled, v.one('[data-a="del"]').disabled], ["make:a:true", W.load, false, true, true]);
  S.meet = Object.assign({}, S.meet, { work: [], errs: { a: "memory" } });
  await v.poll();
  check(t("a failed second writing leaves the old summary and says why"), [v.text(".mtend .mterr"), v.text(".mtsec .mtbrief"), !!v.one('[data-a="copy"]')], [W.memory, "Brief " + EVIL, true]);
  await v.nav("subs");
  S.all.a.sum.title = "Changed elsewhere";
  S.meet = Object.assign({}, S.meet, { rev: 9, errs: {} });
  await v.poll();
  await v.nav("meetings");
  check(t("the open meeting stays when another tab was looked at, with what changed meanwhile"), [v.shown("meet_open"), v.text(".mthead .sthbig")], [true, "Changed elsewhere"]);
  S.order = ["b"];
  S.meet = Object.assign({}, S.meet, { rev: 10 });
  await v.poll();
  check(t("a meeting whose files are gone closes"), [v.shown("meet_home"), v.all("#meet_list .mtcard").map((e) => e.dataset.id)], [true, ["b"]]);
  check(t("no script errors at work"), S.errors, []);
  w.close();
}

async function deleting(lang) {
  const W = WORDS[lang], t = (n) => `${lang}: ${n}`;
  const v = await open(lang);
  const { S, d } = v;
  await v.press(v.card("a"));
  await v.press('[data-a="del"]');
  check(t("the question names the meeting and the Recycle Bin"), [v.text(".modal p").includes(EVIL), v.text(".modal p").endsWith(W.bin), v.all(".modal img").length], [true, true, 0]);
  await v.key("Escape");
  check(t("Esc closes the question, not the meeting"), [v.all(".modal").length, v.shown("meet_open"), S.calls], [0, true, []]);
  S.deletes = "busy";
  await v.press('[data-a="del"]'); await v.press(".modal .yes");
  check(t("a refusal is said and the meeting stays"), [v.text("#st_saved"), v.one("#st_saved").className, v.shown("meet_open")], [W.busy, "stsaved bad", true]);
  S.deletes = "Access denied";
  await v.press('[data-a="del"]'); await v.press(".modal .yes");
  check(t("so is any other"), [v.text("#st_saved"), v.shown("meet_open")], ["Access denied", true]);
  S.deletes = "";
  S.meet = Object.assign({}, S.meet, { bin: false });
  await v.poll();
  await v.press('[data-a="del"]');
  check(t("without a Recycle Bin the question says so"), v.text(".modal p").endsWith(W.gone), true);
  await v.press(".modal .yes");
  check(t("a deleted meeting leaves the list"), [v.shown("meet_home"), v.all("#meet_list .mtcard").map((e) => e.dataset.id)], [true, ["b", "c"]]);
  S.order = [];
  S.meet = Object.assign({}, S.meet, { rev: 50 });
  await v.poll();
  check(t("an empty list says what will be here, without a search"), [v.text("#meet_list"), v.shown("meet_findbox"), v.shown("meet_set")], [W.empty, false, true]);
  check(t("no script errors at deleting"), [S.errors, d.querySelectorAll(".modal-bg").length], [[], 0]);
  v.w.close();
}

async function models(lang) {
  const W = WORDS[lang], t = (n) => `${lang}: ${n}`;
  let v = await open(lang, (S) => { S.trm.state = "absent"; });
  let S = v.S;
  check(t("without the model the tab says which and how big"), [v.texts("#meet_notice .statext"), v.shown("meet_who"), v.texts(v.card("b") + " button")], [[W.need], false, [W.make]]);
  await v.press(v.card("b") + " button");
  await v.press(".modal .ghost");
  check(t("a refused download changes nothing"), [S.calls, v.texts(v.card("b") + " button")], [[], [W.make]]);
  await v.press(v.card("b") + " button");
  await v.press(".modal .yes");
  await sleep(80);
  check(t("an accepted one starts and the meeting waits for the model"), [S.calls, v.text(v.card("b") + " .mtstage")], [["trm:download:gemma-4-e4b", "make:b:false"], W.model]);
  S.trm.pct = 40;
  await v.poll();
  const cross = v.one('#meet_notice [data-a="cancel"]');
  check(t("the download is seen at the top"), v.texts("#meet_notice .statext"), [W.getting]);
  S.trm.pct = 55;
  await v.poll();
  check(t("its cross is not built anew with every percent"), v.one('#meet_notice [data-a="cancel"]') === cross, true);
  await v.press(cross);
  check(t("and stops it"), [S.calls.pop(), v.texts("#meet_notice .statext")], ["trm:cancel:gemma-4-e4b", [W.need]]);
  check(t("no script errors without the model"), S.errors, []);
  v.w.close();

  v = await open(lang, (s) => { Object.assign(s.trm, { state: "absent", fits: false, reason: "small" }); });
  check(t("without a card the summary cannot be asked for, the meetings stay"), [v.texts("#meet_notice .statext"), v.all("#meet_notice button").length, v.texts(v.card("b") + " button"), v.one("#meeting_auto").disabled, v.one("#meeting_language").disabled, v.all("#meet_list .mtcard").length], [[W.card], 0, [], true, true, 3]);
  await v.press(v.card("a"));
  check(t("nor written again"), [!!v.one('[data-a="redo"]'), !!v.one('[data-a="copy"]'), !!v.one('[data-a="del"]')], [false, true, true]);
  v.S.meet = Object.assign({}, v.S.meet, { server: true });
  await v.poll();
  check(t("the own server needs no card"), [v.text("#meet_notice"), v.text("#meet_who"), !!v.one('[data-a="redo"]')], ["", W.own, true]);
  v.w.close();

  v = await open(lang, (s) => { s.chosen = "gemma-3-4b"; }, { subtitles_save: false, meeting_auto: true, meeting_language: "de" });
  S = v.S;
  check(t("another translator: only who writes the summary"), v.text("#meet_who"), W.other);
  check(t("the settings show what is saved"), [v.one("#meeting_auto").checked, v.one("#meeting_language").value], [true, "de"]);
  check(t("a transcript that is not saved is said at the top"), v.texts("#meet_notice .statext"), [W.nosave]);
  await v.press('#meet_notice [data-a="save"]');
  await sleep(200);
  check(t("its button turns saving on everywhere"), [v.text("#meet_notice"), v.one("#subtitles_save").checked, v.one("#st_save_on").checked, S.saves.pop().subtitles_save], ["", true, true, true]);
  const lng = v.one("#meeting_language");
  lng.value = "fr";
  lng.dispatchEvent(new v.w.Event("change", { bubbles: true }));
  await sleep(200);
  check(t("a chosen language is saved"), [S.saves[S.saves.length - 1].meeting_language, S.saves[S.saves.length - 1].meeting_auto], ["fr", true]);
  v.w.close();

  v = await open(lang, null, { meeting_language: "" });
  v.one("#meeting_auto").click();
  await sleep(200);
  check(t("a language nobody chose follows the interface and is not pinned by a save"), [v.one("#meeting_language").value, v.S.saves.pop().meeting_language], [lang, ""]);
  v.w.close();
}

async function searching(lang) {
  const W = WORDS[lang], t = (n) => `${lang}: ${n}`;
  const v = await open(lang);
  const { S, w, d } = v;
  const before = S.queries.length, saves = S.saves.length;
  await v.type("s", 60); await v.type("sh", 60); await v.type("short");
  check(t("the search asks once, after the last key"), S.queries.slice(before), ["short"]);
  check(t("and shows what it found"), v.all("#meet_list .mtcard").map((e) => e.dataset.id), ["c"]);
  d.getElementById("meet_find").dispatchEvent(new w.Event("change", { bubbles: true }));
  await sleep(200);
  check(t("the words of the search are no setting"), S.saves.length, saves);
  let free;
  S.hold.teletext = new Promise((r) => { free = r; });
  await v.type("teletext");
  await v.type("hello");
  free();
  await sleep(80);
  check(t("an answer to an older query does not replace a newer one"), v.all("#meet_list .mtcard").map((e) => e.dataset.id), ["c"]);
  await v.type("zzz");
  check(t("nothing found"), [v.text("#meet_list"), v.shown("meet_findbox")], [W.nofound, true]);
  d.getElementById("meet_find_clear").click();
  await sleep(330);
  check(t("the cross of the search brings everything back"), [v.all("#meet_list .mtcard").length, d.activeElement.id], [3, "meet_find"]);

  await v.press(v.card("a"));
  const omni = d.getElementById("omni");
  omni.focus();
  w.searchSettings(v.one("#meeting_language").closest(".row").querySelector("label").textContent);
  await sleep(60);
  check(t("the search of the settings finds a setting of the tab and shows the list view"), [v.shown("meet_home"), !!v.one("#meet_set .row.hit"), d.activeElement.id], [true, true, "omni"]);
  const names = w.searchMatches(v.text('.nav[data-p="meetings"]').toLowerCase());
  check(t("and the name of the tab"), names.some((e) => e.matches("#p-meetings .mttop .blklbl")), true);
  await v.press(v.card("a"));
  check(t("but never the texts of meetings"), [w.searchMatches("teletext").length, w.searchMatches("jessica").length, w.searchMatches(W.brief.toLowerCase()).filter((e) => e.closest("#p-meetings")).length], [0, 0, 0]);
  check(t("no script errors at searching"), S.errors, []);
  v.w.close();
}

(async () => {
  for (const lang of ["en", "ru"]) {
    await listAndMeeting(lang);
    await work(lang);
    await deleting(lang);
    await models(lang);
    await searching(lang);
  }
  if (failures.length) {
    console.error(`\n${failures.length} check(s) failed: ${failures.join(", ")}`);
    process.exit(1);
  }
  console.log("\nall meeting checks passed");
  process.exit(0);
})();
