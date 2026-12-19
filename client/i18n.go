package main

import (
	"strings"

	"fmt"
	"sync/atomic"

	"holdtotype/internal/appid"
)

var procGetUserDefaultUILanguage = kernel32.NewProc("GetUserDefaultUILanguage")

var curLang atomic.Value

var uiLangs = []string{"en", "ru", "uk", "de", "fr", "es", "it", "pl"}

func systemLang() string {
	langID, _, _ := procGetUserDefaultUILanguage.Call()
	switch langID & 0x3FF {
	case 0x19:
		return "ru"
	case 0x22:
		return "uk"
	case 0x07:
		return "de"
	case 0x0C:
		return "fr"
	case 0x0A:
		return "es"
	case 0x10:
		return "it"
	case 0x15:
		return "pl"
	}
	return "en"
}

func validUILang(l string) bool {
	for _, v := range uiLangs {
		if v == l {
			return true
		}
	}
	return false
}

func initLang(setting string) {
	if validUILang(setting) {
		curLang.Store(setting)
		return
	}
	curLang.Store(systemLang())
}

func lang() string {
	if v, ok := curLang.Load().(string); ok {
		return v
	}
	return "en"
}

var nameReplacer = strings.NewReplacer(
	"{app}", appid.Name,
	"{exe}", appid.Exe,
	"{setup}", appid.SetupExe,
	"{log}", appid.LogFile,
	"{zip}", appid.Portable,
)

func expandName(s string) string {
	if !strings.ContainsRune(s, '{') {
		return s
	}
	return nameReplacer.Replace(s)
}

func tr(key string) string {
	if s, ok := msgs[lang()][key]; ok {
		return expandName(s)
	}
	if s, ok := msgs["en"][key]; ok {
		return expandName(s)
	}
	return key
}

func trf(key string, args ...any) string {
	return fmt.Sprintf(tr(key), args...)
}

func strS(key string) string {
	if v := settingsStrings[lang()][key]; v != "" {
		return expandName(v)
	}
	return expandName(settingsStrings["en"][key])
}

var msgs = map[string]map[string]string{
	"ru": {
		"menu.sub.start": "Запустить субтитры",
		"menu.sub.stop": "Остановить субтитры",
		"sub.title": "Субтитры",
		"sub.title.tr": "Перевод",
		"sub.follow": "к последнему ↓",
		"sub.loading": "Загружаю модель…",
		"sub.listening": "Слушаю звук компьютера…",
		"sub.listening.apps": "Слушаю выбранные программы…",
		"sub.waiting": "Жду звука от выбранных программ…",
		"sub.restarting": "Распознавание перезапускается…",
		"sub.err.nomodel": "Субтитры: для их языка не установлена модель",
		"sub.err.engine": "Субтитры: движок распознавания не запустился",
		"sub.err.device": "Субтитры: нет устройства воспроизведения, которое можно слушать",
		"sub.err.lost": "Субтитры остановлены: движок распознавания раз за разом падал",
		"app.name":              "{app}",
		"already.running":       "Приложение уже запущено (иконка в трее).",
		"err.title":             "{app} — ошибка",
		"cfg.err.title":         "{app} — ошибка конфигурации",
		"err.details":           "\n\nПодробности в {log}",
		"err.hook":              "Не удалось установить хук клавиатуры: %s",
		"err.mic":               "Микрофон: %s",
		"err.hotkey.cfg":        "Сочетание клавиш в config.json: %s",
		"err.model.notfound":    "Файл модели не найден: %s\nСоберите проект (.\\build.ps1) или исправьте путь \"model\" в config.json",
		"err.server.repeat":     "whisper-server аварийно завершается раз за разом — подробности в {log}",
		"err.server.dead":       "сервер распознавания %s не отвечает (server_url/server_autostart в config.json)",
		"err.server.timeout":    "whisper-server не ответил за %s",
		"err.server.start":      "whisper-server завершился при старте (см. лог)",
		"err.srv.noaddr":       "удалённый сервер распознавания не настроен — задайте адрес в настройках",
		"err.webview":           "Для окна настроек нужен Microsoft WebView2 Runtime (входит в Windows 11).\nСейчас откроется страница загрузки — установите его и откройте настройки снова.",
		"status.loading":        "Загрузка модели…",
		"status.nomodel":        "Модель распознавания не скачана — выберите её в настройках",
		"tf.title": "%s не переводит. Перевести?",
		"tf.yes": "Да, через %s",
		"tf.no": "Как есть",
		"hk.lone": "%s — одиночная клавиша: пока она назначена, набрать её обычным способом не получится",
		"snd.ok": "уровень в норме",
		"snd.quiet": "тихо — говорите ближе к микрофону",
		"snd.clipped": "слишком громко, звук обрезался",
		"snd.silent": "тишина в записи",
		"status.parked": "Модели выгружены — следующая диктовка загрузит их заново",
		"status.nomodel.lang": "Для языка %s не установлена модель %s — откройте «Языки»",
		"status.ready":          "Готов — зажмите %s и говорите",
		"status.recording":      "Идёт запись…",
		"status.transcribing":   "Распознаю…",
		"status.disabled":       "Выключено",
		"status.server.restart": "Сервер распознавания упал, перезапускаю…",
		"status.cfg.err":        "Ошибка в config.json (см. лог)",
		"menu.settings":         "Настройки…",
		"menu.enable":           "Включить",
		"menu.disable":          "Выключить",
		"menu.open.config":      "Открыть config.json",
		"menu.open.log":         "Открыть лог",
		"menu.about":            "О приложении",
		"menu.quit":             "Выход",
		"menu.lastcopy":         "Копировать последний результат",
		"ov.copied":             "Скопировано в буфер обмена",
		"ov.kept":               "Отменено — текст в «Последнем результате»",
		"ov.llm.skipped":        "Вставлено без профиля «%s»",
		"fd.title":              "Фокус сменился — вставить?",
		"fd.here":               "Вставить сюда",
		"fd.copy":               "Копировать",
		"fd.keep":               "Оставить",
		"ov.speak":              "Говорите…",
		"err.port.busy":         "Порт %d занят другой программой. Смените порт в настройках.",
		"err.server.launch":     "Не удалось запустить %s — проверьте путь к серверу в разделе «Система»",
		"err.generic":           "Не получилось — подробности в логе",
		"err.cancelled":         "Отменено",
		"err.disk.full":         "На диске нет места",
		"err.file.denied":       "Нет доступа к файлу — закройте программу, которая его держит",
		"err.file.missing":      "Файл не найден",
		"err.answer":            "Сервер ответил непонятным образом — попробуйте позже",
		"err.net.cert":          "Соединение не защищено — проверьте дату и антивирус",
		"err.net.down":          "Не удалось соединиться — проверьте интернет",
		"err.net.timeout":       "Сервер не ответил вовремя — попробуйте ещё раз",
		"err.net.dns":           "Нет связи с %s — проверьте интернет",
		"ov.esc":                "1…9 · Enter · Esc — отмена",
		"ov.left":               "осталось %d с",
		"ov.transcribing":       "Распознаю",
		"ov.asking":             "Жду ответа",
		"ov.inserted":           "Вставлено: %d симв.",
		"ov.err.mic":            "Микрофон недоступен — проверьте устройство в настройках",
		"ov.err.recognize":      "Ошибка распознавания (см. лог)",
		"ov.err.paste":          "Не вставилось — текст в «Последнем результате»",
		"ov.moved":              "Окно сменилось — текст в буфере обмена",
		"copy.ok":               "Скопировано",
		"copy.none":             "Нечего копировать",
		"copy.fail":             "Не удалось скопировать: %s",
		"mic.busy":              "Идёт запись, проверка невозможна", "mic.check.ok": "Слышно хорошо: пик %.0f дБ, речь на %.0f%% записи",
		"mic.check.quiet": "Слишком тихо: пик %.0f дБ — прибавьте громкость микрофона в Windows или сядьте ближе", "mic.check.clipped": "Перегруз: обрезано %.1f%% отсчётов — убавьте громкость микрофона", "mic.check.silent": "Речи не слышно — проверьте, тот ли выбран микрофон и не выключен ли он",
		"ov.quiet": "Слишком тихо, почти ничего не слышно", "ov.clipped": "Перегруз — звук обрезан",
		"ov.cmd.cancelled":       "Отменено голосом",
		"ov.undo.done": "Стёрто: %d симв.", "ov.undo.none": "Нечего стирать", "ov.undo.typed": "Не стёрто: вы печатали или щёлкали после вставки",
		"ov.undo.window": "Не стёрто: другое окно", "ov.undo.sent": "Не стёрто: текст уже отправлен по Enter", "ov.undo.old": "Не стёрто: вставлено слишком давно",
		"ov.undo.breaks": "Не стёрто: в тексте были переносы строк", "ov.undo.long": "Не стёрто: текст слишком длинный", "ov.undo.moved": "Стирание прервано: окно сменилось",
		"ov.shape.next": "Следующая фраза: %s", "cmd.heading": "заголовок", "cmd.list": "список", "cmd.capital": "с заглавной", "cmd.quotes": "в кавычках", "cmd.nostop": "без точки",
		"ov.silence":             "Тишина — текст не распознан",
		"ov.stop.silence":        "Остановлено по тишине",
		"ov.tooshort":            "Слишком коротко — держите клавиши дольше",
		"ov.notranslate":         "Активная модель не переводит — вставлен исходный текст",
		"ov.engine.fallback":     "Второй движок не поднялся — распознаю текущим",
		"route.speech":           "Речь на %s",
		"route.other":            "Прочие языки",
		"route.translate":        "Перевод",
		"route.lang.auto":        "любом языке",
		"route.why.language":     "точнее на этом языке, с пунктуацией",
		"route.why.otherlang":    "99 языков",
		"route.why.translate":    "переводит только Whisper",
		"route.why.notinstalled": "русская модель не установлена",
		"route.why.unknownlang":  "язык не задан — только Whisper определит его сам",
		"route.why.forced":       "выбрано вручную в config.json",
		"status.line":            "Готов · %s · %.1f ГБ свободно", "state.ram.free": "свободно %d МБ",
		"ago.now":                "только что",
		"ago.min":                "%d мин назад",
		"ago.hour":               "%d ч назад",
		"chars":                  "%d символов",
		"inserted.into":          "вставлено в %s",
		"punct.prompt":           "Расставь знаки препинания и заглавные буквы. Не меняй слова, не переводи, не добавляй ничего от себя. Верни только исправленный текст.",
		"err.sherpa.notfound":    "Распознаватель sherpa не найден: %s",
		"err.sherpa.start":       "sherpa-server завершился при старте (см. лог)",
		"err.sherpa.translate":   "эта модель не умеет переводить",
		"err.sherpa.model":       "Файл модели не найден: %s — скачайте её в настройках или исправьте sherpa_model в config.json",
		"ov.server.loading":      "Сервер ещё загружается",
		"ov.cancelled":           "Отменено",
		"ov.editing":             "Редактирую: %s",
		"ov.translating":         "Перевожу",
		"ov.llm.needed":          "Для этого языка нужен LLM-модуль",
		"td.title":               "Переводить на:",
		"td.plain":               "Перевести на язык исходной речи",
		"cap.title":              "{app} — сочетание клавиш",
		"cap.prompt":             "Нажмите новое сочетание клавиш\n\nсейчас: %s   ·   Esc — отмена",
		"cap.selected":           "Выбрано: %s",
		"cap.cancelled":          "Отменено",
		"hk.taken":               "Сочетание %s занято Windows: %s. Диктовка может не начаться",
		"hk.lock":                "блокировка компьютера",
		"hk.desktop":             "показать рабочий стол",
		"hk.explorer":            "проводник",
		"hk.run":                 "окно «Выполнить»",
		"hk.settings":            "параметры Windows",
		"hk.search":              "поиск",
		"hk.center":              "центр уведомлений",
		"hk.menu":                "меню опытного пользователя",
		"hk.clipboard":           "журнал буфера обмена",
		"hk.gamebar":             "игровая панель",
		"hk.voice":               "голосовой ввод Windows",
		"hk.project":             "проецирование на экран",
		"hk.tasks":               "представление задач",
		"hk.layout":              "смена раскладки",
		"hk.newdesktop":          "новый рабочий стол",
		"hk.closedesktop":        "закрыть рабочий стол",
		"hk.snip":                "снимок экрана",
		"hk.switch":              "переключение окон",
		"hk.close":               "закрыть окно",
		"hk.cycle":               "перебор окон",
		"hk.start":               "меню «Пуск»",
		"hk.taskmgr":             "диспетчер задач",
		"hk.secure":              "экран безопасности",
		"err.hotkey.dup":         "Сочетание «%s» назначено дважды — хоткеи не должны совпадать",
		"cfg.err.recovered":      "config.json повреждён (%s).\nФайл сохранён как %s, настройки сброшены к значениям по умолчанию.",
		"err.disk.space":         "мало места на диске: свободно %d МБ, нужно ~%d МБ",
		"err.model.dir":         "не удалось создать папку %s — проверьте доступ к ней",
		"err.save":               "не удалось сохранить настройки: %s — оставил прежние",
		"err.port":               "порт %d не подходит: нужен номер от 1024 до 65535",
		"err.nolangs":            "оставьте хотя бы один язык в списке для вопроса о переводе",
		"ov.mic.lost":            "Микрофон отключён — запись прервана",
		"err.hash":               "скачанный файл повреждён — попробуйте ещё раз",
		"models.check.ok":        "Проверено моделей: %d — все файлы целы",
		"models.check.none":      "Проверять нечего — нет установленных моделей с эталонными хешами",
		"models.check.bad":       "Повреждены файлы: %s — скачайте модель заново",
		"hist.insert.gone":       "запись не найдена",
		"ov.aim": "Щёлкните поле, куда вставить · Esc — отмена",
		"hist.aim.armed": "щёлкните поле, куда вставить",
		"hist.aim.busy": "уже жду щелчка",
		"hist.aim.off": "вставка отменена",
		"hist.insert.nowin":      "некуда вставлять — текст скопирован в буфер",
		"hist.insert.ok":         "вставлено в «%s»",
		"lists.bad":              "файл не подходит",
		"lists.saved":            "сохранено в %s",
		"lists.added":            "добавлено: %d, пропущено: %d",
		"lists.save.title":       "Куда сохранить списки",
		"lists.open.title":       "Откуда загрузить списки",
		"un.title":               "{app} — удаление",
		"un.confirm":             "Удалить {app} с этого компьютера?",
		"un.data":                "Удалить также настройки, скачанные модели и расшифровки субтитров?",
		"un.done":                "{app} удалён.",
		"model.switching":        "Переключаю модель — распознаватель перезапускается…",
		"srv.restarting":         "Перезапускаю распознаватель с новыми настройками…",
		"model.del.active":       "Нельзя удалить активную модель",
		"model.del.ok":           "Модель удалена",
		"pack.del.ok": "Языковой пакет удалён",
		"pack.kept": "Пара убрана из списка, а её пакет остался: он нужен другой паре",
		"about.text": "{app} %s\n\n" +
			"Голос → текст в позицию курсора.\n" +
			"Поставьте курсор в поле ввода, зажмите %s, скажите фразу, отпустите — текст вставится сам.\n\n" +
			"Распознавание: whisper.cpp, полностью локально и офлайн — звук не покидает компьютер.\n" +
			"Модель: %s (язык: %s)\n\n" +
			"Настройки: клик по иконке в трее или config.json.\n" +
			"Логи: {log} (не больше ~2 МБ).",
	},
	"en": {
		"menu.sub.start": "Start subtitles",
		"menu.sub.stop": "Stop subtitles",
		"sub.title": "Subtitles",
		"sub.title.tr": "Translation",
		"sub.follow": "to the latest ↓",
		"sub.loading": "Loading the model…",
		"sub.listening": "Listening to the computer's sound…",
		"sub.listening.apps": "Listening to the chosen programs…",
		"sub.waiting": "Waiting for sound from the chosen programs…",
		"sub.restarting": "Recognition is restarting…",
		"sub.err.nomodel": "Subtitles: no model is installed for their language",
		"sub.err.engine": "Subtitles: the recognition engine did not start",
		"sub.err.device": "Subtitles: there is no playback device to listen to",
		"sub.err.lost": "Subtitles stopped: the recognition engine kept failing",
		"app.name":              "{app}",
		"already.running":       "The application is already running (tray icon).",
		"err.title":             "{app} — error",
		"cfg.err.title":         "{app} — configuration error",
		"err.details":           "\n\nDetails in {log}",
		"err.hook":              "Failed to install keyboard hook: %s",
		"err.mic":               "Microphone: %s",
		"err.hotkey.cfg":        "Hotkey in config.json: %s",
		"err.model.notfound":    "Model file not found: %s\nBuild the project (.\\build.ps1) or fix the \"model\" path in config.json",
		"err.server.repeat":     "whisper-server keeps crashing — see {log}",
		"err.server.dead":       "recognition server %s is not responding (server_url/server_autostart in config.json)",
		"err.server.timeout":    "whisper-server did not respond within %s",
		"err.server.start":      "whisper-server exited during startup (see log)",
		"err.srv.noaddr":       "the remote recognition server is not set up — set its address in the settings",
		"err.webview":           "The settings window requires Microsoft WebView2 Runtime (bundled with Windows 11).\nThe download page will open now — install it and open Settings again.",
		"status.loading":        "Loading model…",
		"status.nomodel":        "No recognition model downloaded — pick one in Settings",
		"tf.title": "%s can’t translate. Translate anyway?",
		"tf.yes": "Yes, via %s",
		"tf.no": "As recognized",
		"hk.lone": "%s is a single key: while it is the shortcut, it cannot be typed as usual",
		"snd.ok": "sound level fine",
		"snd.quiet": "quiet — speak closer to the microphone",
		"snd.clipped": "too loud, the sound clipped",
		"snd.silent": "silence in the recording",
		"status.parked": "Models unloaded — the next dictation loads them again",
		"status.nomodel.lang": "For %s the %s model is not installed — open Languages",
		"status.ready":          "Ready — hold %s and speak",
		"status.recording":      "Recording…",
		"status.transcribing":   "Transcribing…",
		"status.disabled":       "Disabled",
		"status.server.restart": "Recognition server crashed, restarting…",
		"status.cfg.err":        "Error in config.json (see log)",
		"menu.settings":         "Settings…",
		"menu.enable":           "Enable",
		"menu.disable":          "Disable",
		"menu.open.config":      "Open config.json",
		"menu.open.log":         "Open log",
		"menu.about":            "About",
		"menu.quit":             "Quit",
		"menu.lastcopy":         "Copy last result",
		"ov.copied":             "Copied to clipboard",
		"ov.kept":               "Cancelled — text kept in Last Result",
		"ov.llm.skipped":        "Inserted without the \"%s\" profile",
		"fd.title":              "Focus changed — insert?",
		"fd.here":               "Insert here",
		"fd.copy":               "Copy",
		"fd.keep":               "Keep it",
		"ov.speak":              "Speak…",
		"err.port.busy":         "Port %d is busy: another program is listening on it. Change the port in the settings.",
		"err.server.launch":     "Could not start %s — check the server path under System",
		"err.generic":           "It did not work — details are in the log",
		"err.cancelled":         "Cancelled",
		"err.disk.full":         "The disk is full",
		"err.file.denied":       "No access to the file — close the program holding it",
		"err.file.missing":      "File not found",
		"err.answer":            "The server answered in a way we do not understand — try later",
		"err.net.cert":          "The connection is not secure — check the date and the antivirus",
		"err.net.down":          "Could not connect — check the internet",
		"err.net.timeout":       "The server did not answer in time — try again",
		"err.net.dns":           "No connection to %s — check the internet",
		"ov.esc":                "1…9 · Enter · Esc cancels",
		"ov.left":               "%d s left",
		"ov.transcribing":       "Transcribing",
		"ov.asking":             "Waiting for your answer",
		"ov.inserted":           "Inserted: %d chars",
		"ov.err.mic":            "Microphone unavailable — check the device in Settings",
		"ov.err.recognize":      "Recognition error (see log)",
		"ov.err.paste":          "Not pasted — the text is in Last Result",
		"ov.moved":              "The window changed — the text is on the clipboard",
		"copy.ok":               "Copied",
		"copy.none":             "Nothing to copy",
		"copy.fail":             "Could not copy: %s",
		"mic.busy":              "A dictation is in progress, cannot check now", "mic.check.ok": "Sounds good: peak %.0f dB, speech in %.0f%% of the recording",
		"mic.check.quiet": "Too quiet: peak %.0f dB — raise the microphone level in Windows or sit closer", "mic.check.clipped": "Clipping: %.1f%% of samples cut off — lower the microphone level", "mic.check.silent": "No speech heard — check that the right microphone is picked and not muted",
		"ov.quiet": "Too quiet, almost nothing was heard", "ov.clipped": "Clipping — the sound was cut off",
		"ov.cmd.cancelled":       "Cancelled by voice",
		"ov.undo.done": "Erased: %d characters", "ov.undo.none": "Nothing to erase", "ov.undo.typed": "Not erased: you typed or clicked since",
		"ov.undo.window": "Not erased: a different window", "ov.undo.sent": "Not erased: it was already sent with Enter", "ov.undo.old": "Not erased: inserted too long ago",
		"ov.undo.breaks": "Not erased: the text had line breaks", "ov.undo.long": "Not erased: the text is too long", "ov.undo.moved": "Erasing stopped: the window changed",
		"ov.shape.next": "Next phrase: %s", "cmd.heading": "heading", "cmd.list": "list", "cmd.capital": "capital letter", "cmd.quotes": "in quotes", "cmd.nostop": "no full stop",
		"ov.silence":             "Silence — nothing recognized",
		"ov.stop.silence":        "Stopped on silence",
		"ov.tooshort":            "Too short — hold the keys longer",
		"ov.notranslate":         "The active model cannot translate — inserted as recognized",
		"ov.engine.fallback":     "The other engine did not start — using the current one",
		"route.speech":           "Speech in %s",
		"route.other":            "Other languages",
		"route.translate":        "Translation",
		"route.lang.auto":        "any language",
		"route.why.language":     "more accurate here, with punctuation",
		"route.why.otherlang":    "99 languages",
		"route.why.translate":    "only Whisper translates",
		"route.why.notinstalled": "the Russian model is not installed",
		"route.why.unknownlang":  "no language set — only Whisper detects it",
		"route.why.forced":       "forced in config.json",
		"status.line":            "Ready · %s · %.1f GB free", "state.ram.free": "%d MB free",
		"ago.now":                "just now",
		"ago.min":                "%d min ago",
		"ago.hour":               "%d h ago",
		"chars":                  "%d characters",
		"inserted.into":          "inserted into %s",
		"punct.prompt":           "Add punctuation and capital letters. Do not change the words, do not translate, do not add anything. Return only the corrected text.",
		"err.sherpa.notfound":    "sherpa recognizer not found: %s",
		"err.sherpa.start":       "sherpa-server exited during startup (see log)",
		"err.sherpa.translate":   "this model cannot translate",
		"err.sherpa.model":       "Model file not found: %s — download it in Settings or fix sherpa_model in config.json",
		"ov.server.loading":      "Server is still loading",
		"ov.cancelled":           "Cancelled",
		"ov.editing":             "Editing: %s",
		"ov.translating":         "Translating",
		"ov.llm.needed":          "This language requires the LLM module",
		"td.title":               "Translate to:",
		"td.plain":               "Translate into the source language",
		"cap.title":              "{app} — shortcut",
		"cap.prompt":             "Press a new key combination\n\nnow: %s   ·   Esc — cancel",
		"cap.selected":           "Selected: %s",
		"cap.cancelled":          "Cancelled",
		"hk.taken":               "%s is taken by Windows: %s. Dictation may never start",
		"hk.lock":                "lock the computer",
		"hk.desktop":             "show the desktop",
		"hk.explorer":            "File Explorer",
		"hk.run":                 "the Run box",
		"hk.settings":            "Windows Settings",
		"hk.search":              "search",
		"hk.center":              "notification centre",
		"hk.menu":                "the power user menu",
		"hk.clipboard":           "clipboard history",
		"hk.gamebar":             "Game Bar",
		"hk.voice":               "Windows voice typing",
		"hk.project":             "projecting to a screen",
		"hk.tasks":               "Task View",
		"hk.layout":              "switching the keyboard layout",
		"hk.newdesktop":          "a new virtual desktop",
		"hk.closedesktop":        "closing the virtual desktop",
		"hk.snip":                "the screenshot tool",
		"hk.switch":              "switching windows",
		"hk.close":               "closing the window",
		"hk.cycle":               "cycling windows",
		"hk.start":               "the Start menu",
		"hk.taskmgr":             "Task Manager",
		"hk.secure":              "the security screen",
		"err.hotkey.dup":         "The \"%s\" shortcut is assigned twice — hotkeys must be unique",
		"cfg.err.recovered":      "config.json is corrupted (%s).\nThe file was saved as %s and settings were reset to defaults.",
		"err.disk.space":         "low disk space: %d MB free, ~%d MB needed",
		"err.model.dir":         "could not create the folder %s — check access to it",
		"err.save":               "settings not saved: %s — the old ones are kept",
		"err.port":               "port %d will not do: pick a number between 1024 and 65535",
		"err.nolangs":            "leave at least one language for the translation question",
		"ov.mic.lost":            "The microphone is gone — recording stopped",
		"err.hash":               "the downloaded file is damaged — try again",
		"models.check.ok":        "Models checked: %d — all files intact",
		"models.check.none":      "Nothing to check — no installed model has a reference hash",
		"models.check.bad":       "Damaged files: %s — download the model again",
		"hist.insert.gone":       "entry not found",
		"ov.aim": "Click the field to paste into · Esc cancels",
		"hist.aim.armed": "click the field to paste into",
		"hist.aim.busy": "already waiting for a click",
		"hist.aim.off": "paste called off",
		"hist.insert.nowin":      "nowhere to paste — the text is on the clipboard",
		"hist.insert.ok":         "pasted into “%s”",
		"lists.bad":              "this file does not fit",
		"lists.saved":            "saved to %s",
		"lists.added":            "added: %d, skipped: %d",
		"lists.save.title":       "Where to save the lists",
		"lists.open.title":       "Which file to load",
		"un.title":               "{app} — Uninstall",
		"un.confirm":             "Remove {app} from this computer?",
		"un.data":                "Also delete settings, downloaded models and subtitle transcripts?",
		"un.done":                "{app} has been removed.",
		"model.switching":        "Switching model — the recognizer is restarting…",
		"srv.restarting":         "Restarting the recognizer with the new settings…",
		"model.del.active":       "Cannot delete the active model",
		"model.del.ok":           "Model deleted",
		"pack.del.ok": "Language pack deleted",
		"pack.kept": "The pair left the list, but its pack stays: another pair needs it",
		"about.text": "{app} %s\n\n" +
			"Voice → text at the cursor position.\n" +
			"Place the cursor in any input field, hold %s, say a phrase, release — the text is inserted automatically.\n\n" +
			"Recognition: whisper.cpp, fully local and offline — audio never leaves your computer.\n" +
			"Model: %s (language: %s)\n\n" +
			"Settings: click the tray icon, or edit config.json.\n" +
			"Logs: {log} (never exceeds ~2 MB).",
	},
}

var settingsStrings = map[string]map[string]string{
	"ru": {
		"S_SUBS_ON": "Субтитры идут",
		"S_SUBS_HERO_HINT": "запустите — звонок или видео станут текстом на экране",
		"S_SUBS_HERO_START": "Запустить вручную",
		"S_SUBS_HERO_STOP": "Остановить",
		"S_UPDATED_TO": "Программа обновлена до версии %s",
		"S_SUBS_HERO_LIVE": "%s · слова по ходу речи",
		"S_SUBS_HERO_PHRASES": "%s · текст после каждой фразы",
		"S_NAV_SUBS": "Субтитры и перевод",
		"S_SUBS_HINT": "Приложение записывает то, что звучит на компьютере, — звонок, видео — и показывает слова в окне поверх остальных.",
		"S_SUBS_NOTICE": "Собеседники должны знать, что их речь записывается текстом.",
		"S_SUBS_START": "Запустить субтитры",
		"S_SUBS_STOP": "Остановить субтитры",
		"S_SUBS_OFF": "Субтитры выключены",
		"S_SUBS_LOADING": "Загружаю %s…",
		"S_SUBS_LISTEN_LIVE": "Слушаю звук компьютера · %s, слова по ходу речи",
		"S_SUBS_LISTEN_PHRASES": "Слушаю звук компьютера · %s, текст после каждой фразы",
		"S_SUBS_RESTARTING": "Распознавание перезапускается…",
		"S_SUBS_LANG": "Язык речи",
		"S_SUBS_LANG_SUB": "Язык того, что вы слушаете, отдельно от языка диктовки",
		"S_SUBS_M_LIVE": "Писать будет %s: слова появляются по ходу речи.",
		"S_SUBS_M_PHRASES": "Писать будет %s: текст появляется после того, как закончится каждая фраза.",
		"S_SUBS_M_ABSENT": "Для этого языка выбрана модель %s, но она не установлена.",
		"S_SUBS_M_WHISPER": "%s — модель Whisper: на процессоре ей нужно много секунд на каждую фразу, и текст будет сильно отставать от речи. Для субтитров лучше подходит потоковая или быстрая модель.",
		"S_SUBS_GO_MODELS": "Открыть «Языки»",
		"S_SUBS_REMOTE": "Распознавание идёт на другом компьютере: каждая фраза отправляется на этот сервер.",
		"S_SUBS_TR": "Перевод",
		"S_SUBS_TR_ONLY_SUB": "услышанное скрыто, окно не делится на части",
		"S_SUBS_FPK_ABSENT": "Не скачан",
		"S_SUBS_TR_LANG": "Язык перевода",
		"S_SUBS_SENT": "Переводить целыми предложениями",
		"S_SUBS_SENT_SUB": "модель находит конец предложения по смыслу, и оно переводится целиком; перевод приходит чуть позже",
		"S_SUBS_SENT_NONE": "Модели для этого ещё нет.",
		"S_PUNCT_FOR": "для субтитров: находит конец предложения",
		"S_PUNCT_USED": "используется для субтитров: находит конец предложения",
		"S_PUNCT_TIP": "модель пунктуации на процессоре: по смыслу находит, где кончилось предложение, в 89 языках",
		"S_PUNCT_DEL_USED": "Модель «%s» сейчас %s. Удалить её? Перевод субтитров снова пойдёт по паузам в речи.",
		"S_SUBS_TR_MISS_MODEL_GET": "Выбран «Качественный», но модель перевода ещё скачивается, поэтому пока текст показывается так, как был услышан.",
		"S_SUBS_TR_MISS_PACK_GET": "Выбран «Быстрый», но языковой пакет %s ещё скачивается, поэтому пока текст показывается так, как был услышан.",
		"S_SUBS_TR_MISS_PACKS": "Выбран «Быстрый», но для этого языка перевода нет ни одного языкового пакета, поэтому текст показывается так, как был услышан.",
		"S_SUBS_TR_MISS_PACKS_GET": "Выбран «Быстрый», но языковой пакет ещё скачивается, поэтому пока текст показывается так, как был услышан.",
		"S_SUBS_Q_HINT": "модель на видеокарте: перевод идёт фраза за фразой, через мгновение после речи",
		"S_SUBS_F_HINT": "лёгкий движок, работает без видеокарты: переводит за сотые доли секунды на фразу и дословнее модели",
		"S_SUBS_F_USED": "занято",
		"S_SUBS_F_NONE": "нет",
		"S_SUBS_F_GETTING": "скачивается… %s %",
		"S_SUBS_F_AUTO": "Язык речи определяется по первым словам; переводится речь, для которой есть пакет.",
		"S_SUBS_F_TWO": "%s переводится в два шага: сначала на английский, потом на %s.",
		"S_SUBS_F_TO_DE": "немецкий",
		"S_SUBS_F_TO_ES": "испанский",
		"S_SUBS_F_TO_FR": "французский",
		"S_SUBS_F_TO_IT": "итальянский",
		"S_SUBS_F_TO_PL": "польский",
		"S_SUBS_F_TO_UK": "украинский",
		"S_SUBS_F_TO_RU": "русский",
		"S_SUBS_F_ADD": "Добавить пакет",
		"S_SUBS_ADD_TITLE": "Добавить языковой пакет",
		"S_SUBS_ADD_HAVE": "уже скачан",
		"S_SUBS_ADD_HINT": "Пакеты у лёгкого движка есть только с английским. Остальные пары переводятся в два шага — сначала на английский, потом с него, — и для них нужны оба пакета.",
		"S_SUBS_PACK_DLG": "Загрузка языкового пакета",
		"S_SUBS_PACK_ASK": "Языковой пакет «%s» не загружен (%s). Начать загрузку?",
		"S_SUBS_API_HINT": "Субтитры переводит внешний сервер: OpenAI, Groq, свой vLLM — любой с совместимым API. Это тот же сервер, что у постобработки: если изменить его здесь, он изменится и там.",
		"S_SUBS_API_NONE": "не настроен",
		"S_SUBS_API_WARN": "⚠ Распознанный текст субтитров будет уходить на этот адрес. Звук не уходит никогда. Ключ хранится зашифрованным.",
		"S_SUBS_API_CLEAR_MORE": "Субтитры останутся без перевода, пока вы не выберете другого переводчика.",
		"S_SUBS_ROWS_SUB": "при включённом переводе — в каждой части окна",
		"S_SUBS_ROWS_SUB_COLS": "при включённом переводе в две колонки — вдвое больше: строки там вдвое короче",
		"S_SUBS_LAYOUT": "Расположение",
		"S_SUBS_LAYOUT_ROWS": "в две строки",
		"S_SUBS_LAYOUT_COLS": "в две колонки",
		"S_SUBS_LAYOUT_ONLY": "только перевод",
		"S_SUBS_ROWS_SUB_ONLY": "окно не делится: столько строк во всём окне",
		"S_SUBS_LAYOUT_TIP": "границу между частями можно тянуть мышью",
		"S_SUBS_TR_SAME": "Язык перевода совпадает с языком речи: переводить нечего.",
		"S_SUBS_WHO_QUALITY": "Качественный",
		"S_SUBS_WHO_TITLE": "Переводчик",
		"S_LISTEN_TITLE": "Что слушать",
		"S_LISTEN_LEAD": "Субтитры слушают весь звук компьютера или только выбранные программы — например, только звонок, без музыки и уведомлений.",
		"S_LISTEN_ALL": "Весь звук компьютера",
		"S_LISTEN_ALL_HINT": "всё, что играет компьютер: звонки, видео, музыка, уведомления",
		"S_LISTEN_APPS": "Выбранные программы",
		"S_LISTEN_APPS_HINT": "только то, что играют программы, которые вы включите ниже",
		"S_LISTEN_HEAD": "Программы со звуком",
		"S_LISTEN_REFRESH": "Обновить",
		"S_LISTEN_PLAY": "играет звук",
		"S_LISTEN_QUIET": "молчит",
		"S_LISTEN_GONE": "не запущена",
		"S_LISTEN_WHOLE": "Выбирается программа целиком: вкладки браузера не разделить.",
		"S_LISTEN_EMPTY": "Сейчас ни одна программа не играет звук. Включите звук в нужной программе и нажмите «Обновить».",
		"S_LISTEN_WAIT": "Субтитры начнут слушать, когда хотя бы одна из выбранных программ заиграет звук.",
		"S_LISTEN_NONE": "Включите хотя бы одну программу — иначе субтитрам нечего слушать.",
		"S_LISTEN_CANT": "Windows на этом компьютере не отдаёт звук одной программы. Субтитры слушают весь звук.",
		"S_LISTEN_MIC": "Слышать и мой микрофон",
		"S_LISTEN_MIC_SUB": "ваш голос тоже попадёт в субтитры и перевод; нужны наушники, иначе микрофон услышит собеседников второй раз",
		"S_LISTEN_ON": "слушают %s",
		"S_LISTEN_ON_ALL": "слушают весь звук компьютера и микрофон",
		"S_LISTEN_OFF": "запустите — речь из %s станет текстом на экране",
		"S_LISTEN_OFF_ALL": "запустите — звук компьютера и микрофон станут текстом на экране",
		"S_LISTEN_OFF_NONE": "включите программы на вкладке «%s» — субтитры будут слушать только их",
		"S_LISTEN_WAIT1": "ждут %s: программа пока не играет звук",
		"S_LISTEN_WAITN": "ждут %s: ни одна пока не играет звук",
		"S_LISTEN_WAIT0": "ждут: включите хотя бы одну программу на вкладке «%s»",
		"S_LISTEN_STATE1": "Субтитры ждут %s: программа пока не играет звук",
		"S_LISTEN_STATEN": "Субтитры ждут %s: ни одна пока не играет звук",
		"S_LISTEN_STATE0": "Субтитры ждут: включите хотя бы одну программу ниже",
		"S_LISTEN_AND": " и ",
		"S_LISTEN_SEP": ", ",
		"S_LISTEN_MORE_ON": "one:ещё %d программу|few:ещё %d программы|many:ещё %d программ|other:ещё %d программы",
		"S_LISTEN_MORE_OFF": "one:ещё %d программы|few:ещё %d программ|many:ещё %d программ|other:ещё %d программы",
		"S_LISTEN_MORE_WAIT": "one:ещё %d программу|few:ещё %d программы|many:ещё %d программ|other:ещё %d программы",
		"S_LISTEN_MIC_ON": "микрофон",
		"S_LISTEN_MIC_OFF": "микрофона",
		"S_LISTEN_MICQ1": "слушают микрофон; %s пока не играет звук",
		"S_LISTEN_MICQN": "слушают микрофон; выбранные программы пока не играют звук",
		"S_LISTEN_MICQ0": "слушают микрофон; программы не выбраны",
		"S_SUBS_WHO_SERVER": "Внешний сервер",
		"S_SUBS_TRM_CHECKING": "Проверяется файл…",
		"S_SUBS_TRM_READY": "Готова",
		"S_SUBS_TRM_RUNNING": "Готова, загружена на видеокарту",
		"S_SUBS_TRM_BAD": "Файл в папке models повреждён или неполный",
		"S_SUBS_TRM_ERR": "Не скачана: %s",
		"S_SUBS_TRM_SMALL": "На этом компьютере она не заработает: нужна видеокарта от %s ГБ своей памяти, у вашей %s ГБ.",
		"S_SUBS_TRM_INTEGRATED": "На этом компьютере она не заработает: здесь только встроенная графика, которая делит память с компьютером.",
		"S_SUBS_TRM_NOCARD": "На этом компьютере она не заработает: Windows не сообщает ни об одной видеокарте.",
		"S_SUBS_TRM_UNKNOWN": "На этом компьютере она не заработает: эта версия Windows не описывает свою видеокарту.",
		"S_SUBS_TRM_DOWN": "Не запустилась: %s",
		"S_SUBS_TRM_DEL_SURE": "Удалить?",
		"S_SUBS_TRM_W_VULKAN": "драйвер видеокарты не поддерживает Vulkan",
		"S_SUBS_TRM_W_DEVICE": "движок не видит эту видеокарту",
		"S_SUBS_TRM_W_MEMORY": "на видеокарте не хватает свободной памяти",
		"S_SUBS_TRM_W_CRASH": "движок остановился во время загрузки",
		"S_SUBS_TRM_W_TIMEOUT": "движок не ответил вовремя",
		"S_SUBS_TRM_W_PORT": "его порт занят другой программой",
		"S_SUBS_TRM_W_EXE": "рядом с программой нет llama-server-gpu.exe",
		"S_NAV_MEET": "Встречи",
		"S_MEET_HINT": "разговоры длиннее минуты, которые субтитры сохранили в файл",
		"S_MEET_FIND": "Найти во встречах…",
		"S_MEET_EMPTY": "Здесь появятся разговоры, которые субтитры сохранят в файл.",
		"S_MEET_SUM": "Сводка",
		"S_MEET_AUTO": "Делать сводку сразу после встречи",
		"S_MEET_AUTO_SUB": "когда вы остановите субтитры, если разговор шёл дольше пяти минут",
		"S_MEET_LANG": "Язык сводки",
		"S_MEET_WHO": "Сводку пишет %s, та же модель, что переводит субтитры. Разговор остаётся на этом компьютере.",
		"S_MEET_WHO_ONLY": "Сводку пишет %s. Разговор остаётся на этом компьютере.",
		"S_MEET_WHO_SERVER": "Сводку пишет ваш сервер, тот же, что переводит субтитры. Текст разговора уходит на него.",
		"S_MEET_NEED": "Для сводки нужна модель %s, %s.",
		"S_MEET_GETTING": "Скачивается %s · %s",
		"S_MEET_NOCARD": "Для сводки нужна видеокарта с 4 ГБ памяти, а на этом компьютере такой нет.",
		"S_MEET_NOSAVE": "Расшифровка не сохраняется, новых встреч здесь не будет.",
		"S_MEET_SAVE_ON": "Включить сохранение",
		"S_MEET_MAKE": "Сделать сводку",
		"S_MEET_RETRY": "Попробовать ещё раз",
		"S_MEET_REDO": "Сделать заново",
		"S_MEET_DEL": "Удалить встречу",
		"S_MEET_BACK": "Все встречи",
		"S_MEET_STOP": "Остановить",
		"S_MEET_FILE": "Открыть файл расшифровки",
		"S_MEET_PLACE": "Показать это место разговора",
		"S_MEET_ST_QUEUE": "ждёт очереди…",
		"S_MEET_ST_SUBS": "ждёт конца субтитров…",
		"S_MEET_ST_MODEL": "ждёт модель…",
		"S_MEET_ST_LOAD": "загружает модель…",
		"S_MEET_ST_READ": "читает разговор…",
		"S_MEET_ST_WRITE": "пишет сводку…",
		"S_MEET_ST_READ_N": "читает разговор, часть %s из %s…",
		"S_MEET_ST_WRITE_N": "пишет сводку, часть %s из %s…",
		"S_MEET_BRIEF": "Коротко",
		"S_MEET_DECIDED": "Решили",
		"S_MEET_TODO": "Сделать",
		"S_MEET_OPEN": "Вопросы без ответа",
		"S_MEET_TOPICS": "О чём говорили",
		"S_MEET_N_DECIDED": "решили %s",
		"S_MEET_N_TODO": "сделать %s",
		"S_MEET_N_OPEN": "вопросы %s",
		"S_MEET_TALK": "Разговор",
		"S_MEET_TR": "перевод",
		"S_MEET_ORIG": "оригинал",
		"S_MEET_NONE": "Сводки ещё нет",
		"S_MEET_DEL_ASK": "Удалить встречу «%s»? Расшифровка и всё, что к ней относится, уйдут в корзину Windows.",
		"S_MEET_DEL_GONE": "Удалить встречу «%s»? Расшифровка и всё, что к ней относится, будут удалены насовсем: на этом диске нет корзины.",
		"S_MEET_DEL_TITLE": "Удаление встречи",
		"S_MEET_BUSY": "Эту встречу сейчас нельзя удалить: её сводка ещё пишется.",
		"S_MEET_ERR": "Сводка не получилась: %s.",
		"S_MEET_W_EMPTY": "модель вернула пустой ответ",
		"S_MEET_W_FILE": "файл не записался",
		"S_MEET_W_WINDOW": "окно модели на вашем сервере слишком мало для этого разговора",
		"S_MEET_W_NOSERVER": "сервер не ответил",
		"S_MEET_W_SERVER": "сервер ответил ошибкой (%s)",
		"S_SUBS_TRM_DL": "Скачать",
		"S_SUBS_TRM_CANCEL": "Отменить",
		"S_SUBS_TRM_DEL": "Удалить",
		"S_SUBS_TRM_TERMS": "Условия использования модели",
		"S_SUBS_Q_AUTO": "Тему разговора и его термины переводчик определяет сам — по тому, что уже прозвучало.",
		"S_TRM_F_G4": "точнее с терминами",
		"S_TRM_F_G3": "прежняя модель",
		"S_TRM_F_TG": "самый гладкий текст; тему разговора не учитывает",
		"S_TRM_F_EU": "европейские языки; нужна видеокарта от 8 ГБ",
		"S_TRM_OWN_TIP": "файл %s из папки models",
		"S_TRM_OWN_WARN": "не проверена: перевод может не получиться",
		"S_TRM_NOFIT": "не помещается: нужна видеокарта от %s ГБ, у вашей %s ГБ",
		"S_TRM_VRAM": "память видеокарты: %s ГБ",
		"S_TRM_NOTOPIC": "тему разговора не учитывает",
		"S_TRM_DISK": "%s на диске",
		"S_TRM_NONE": "Модели перевода ещё нет.",
		"S_TRM_GET": "Скачать %s · %s",
		"S_TRM_LIB_TIP": "модель перевода на видеокарте: %s",
		"S_TRM_LIB_FOR": "для перевода субтитров: %s",
		"S_TRM_REC": "рекомендуем",
		"S_TRM_FITS": "помещается в вашу видеокарту",
		"S_SUBS_TR_MISS_CARD": "Выбран «Качественный», но видеокарта этого компьютера не подходит, поэтому текст показывается так, как был услышан.",
		"S_SUBS_TR_MISS_MODEL": "Выбран «Качественный», но модель перевода не скачана, поэтому текст показывается так, как был услышан.",
		"S_SUBS_TR_MISS_START": "Выбран «Качественный», но модель перевода не запустилась на видеокарте, поэтому до следующего запуска субтитров текст показывается так, как был услышан.",
		"S_SUBS_TR_MISS_SERVER": "Выбран «Внешний сервер», но он не настроен, поэтому текст показывается так, как был услышан.",
		"S_SUBS_WHO_FAST": "Быстрый",
		"S_SUBS_FPK": "языковые пакеты",
		"S_SUBS_FPK_CHECKING": "Проверяются файлы…",
		"S_SUBS_FPK_BAD": "Файл пакета повреждён или неполный",
		"S_SUBS_FPK_ERR": "Не скачан: %s",
		"S_SUBS_FPK_EXE": "рядом с программой нет fast-translator.exe",
		"S_SUBS_TR_MISS_PACK": "Выбран «Быстрый», но языковой пакет %s не скачан, поэтому текст показывается так, как был услышан.",
		"S_SUBS_TR_MISS_LANG": "Выбран «Быстрый», но язык речи не удалось определить по словам, поэтому до следующего запуска субтитров текст показывается так, как был услышан.",
		"S_SUBS_TR_MISS_FAST": "Выбран «Быстрый», но лёгкий движок перевода не запустился, поэтому до следующего запуска субтитров текст показывается так, как был услышан.",
		"S_SUBS_KEY": "Сочетание клавиш",
		"S_SUBS_KEY_SUB": "Запускает и останавливает субтитры из любого окна",
		"S_SUBS_SAVE": "Сохранять расшифровку",
		"S_SUBS_SAVE_SUB": "Один текстовый файл на каждый запуск в папке transcripts рядом с программой, а при включённом переводе — второй, с переводом",
		"S_SUBS_FOLDER": "Папка расшифровок",
		"S_SUBS_WINDOW": "Окно субтитров",
		"S_SUBS_ROWS": "Строк текста",
		"S_SUBS_SIZE": "Размер текста",
		"S_SUBS_SIZE_S": "Мелкий",
		"S_SUBS_SIZE_M": "Средний",
		"S_SUBS_SIZE_L": "Крупный",
		"S_SUBS_BOX": "Размер окна",
		"S_SUBS_BOX_SUB": "окно растягивается мышью за края и углы; размер запоминается для каждого разрешения экрана, а «Строк текста» действует, пока его нет",
		"S_SUBS_BOX_BTN": "Вернуть размер",
		"S_SUBS_BOX_DONE": "Окно вернётся к размеру по умолчанию",
		"S_SUBS_FREE": "Своё место",
		"S_SUBS_FREE_SUB": "окно можно перетащить куда угодно, место запоминается для каждого разрешения экрана",
		"S_SUBS_POS": "Где показывать окно",
		"S_SUBS_POS_SCHEME_SUB": "щёлкните по экрану — окно встанет туда",
		"S_SUBS_POS_DRAG_SUB": "тащите отметку или само окно мышью — оно встанет где угодно",
		"S_SUBS_MON": "Экран",
		"S_SUBS_MON_SUB": "на каком мониторе показывать окно субтитров",
		"S_TITLE":          "{app} — настройки",
		"S_TR_DEFAULT":     "Изменить язык текстового вывода",
		"S_TR_TARGET":      "Язык текстового вывода по умолчанию",
		"S_SRCLANG_SUB": "на нём вы говорите; он определяет модель распознавания",
		"S_TR_LANGS_SUB": "эти языки будут кнопками на плашке при вставке",
		"S_TR_UNAVAIL": "%s не умеет переводить — текст будет на языке исходной речи",
		"S_TR_GET_WHISPER": "Скачать %s для перевода (%d МБ)",
		"S_TR_STANDIN": "%s не умеет переводить — на плашке предложит перевести %s",
		"S_TR_LOCK": "%s нельзя убрать из списка — он выбран языком текстового вывода по умолчанию. Выберите другой язык по умолчанию, и тогда %s можно будет исключить.",
		"S_TR_LOCK_OK": "Понятно",
		"S_TR_ONE": "В списке отмечено несколько языков, но без вопроса перевод всегда пойдёт в один — %s (язык текстового вывода по умолчанию). Остальные останутся отмеченными, но будут отключены.",
		"S_TR_NOMODEL": "%s не умеет переводить. Если продолжить, перевод будет выключен и недоступен, пока работает эта модель.",
		"S_TR_CONFIRM": "Подтвердить",
		"S_TR_ASK":         "Спрашивать язык текстового вывода",
		"S_TR_ASK_NEVER":   "Не спрашивать — переводить сразу",
		"S_TR_ASK_ALWAYS":  "Спрашивать каждый раз",
		"S_TR_ASK_TIMEOUT": "Спрашивать, с таймаутом",
		"S_TR_SECONDS":     "Таймаут, сек",
		"S_TR_LANGS":       "Языки в диалоге",
		"S_DICT_HINT":      "Термины, имена и аббревиатуры через запятую — подсказка слуху, не команды. Работает для Whisper; на русскую речь через GigaAM не влияет. Набор по умолчанию меняется вместе с языком распознавания, пока вы не впишете своё.",
		"S_LLM_HINT":       "Отмеченные профили применяются по очереди, сверху вниз, при обычной диктовке. Ничего не отмечено — текст вставляется как есть.",
		"S_UPDATED":        "Дата последнего обновления модели",
		"S_FIT_OK":         "поместится",
		"S_FIT_WARN":       "впритык",
		"S_FIT_BAD":        "не хватит памяти",
		"S_RAM":            "Память компьютера:",
		"S_HF_PH":          "Название модели — например, qwen2.5 instruct",
		"S_NO_LLM":         "Пока не установлено ни одной модели — найдите и скачайте в поле поиска ниже.",
		"S_NO_LLM_PROF":    "Промпты станут доступны после установки модели — блок «Модель» выше на этой вкладке.",
		"S_PROF_EDIT":      "Редактировать",
		"S_PROF_CLOSE":     "Свернуть",
		"S_CONFIRM_DEL":    "Удалить модель «%s»? Её можно будет скачать заново.",
		"S_FREE":           "свободно",
		"S_SUB_PROMPTS":    "Промпты",
		"S_SUB_DICT":       "Словарь",
		"S_PROF_ADD":       "Добавить",
		"S_PROF_NAME":      "Имя",
		"S_PROF_PROMPT":    "Промпт",
		"S_PROF_TEST":      "Проверка",
		"S_HOTKEY":         "Сочетание клавиш",
		"S_CHANGE":         "Изменить…",
		"S_UILANG":         "Язык интерфейса",
		"S_AUTO":           "Как в системе",
		"S_BEEP":           "Звуковые сигналы записи",
		"S_SEC_SOUND":      "Звук",
		"S_SOUND":          "Звук сигналов",
		"S_SND_SPEECH":     "Голос Windows",
		"S_SND_CHIME":      "Колокольчик",
		"S_SND_SOFT":       "Мягкий",
		"S_SND_MARIMBA":    "Маримба",
		"S_SND_BLIP":       "Блип",
		"S_SND_POP":        "Поп",
		"S_AUTOENTER":      "Нажимать Enter после вставки (автоотправка)",
		"S_RESTORE":        "Восстанавливать буфер обмена после вставки",
		"S_OVERLAY":        "Показывать плашку", "S_OVERLAY_SUB": "во время диктовки на экране видно, что идёт запись",
		"S_NAV_HISTORY":    "История", "S_HIST_ON": "Хранить историю диктовок", "S_HIST_ON_SUB": "только текст, на этом компьютере; звук не сохраняется никогда",
		"S_HIST_DAYS": "Сколько дней хранить", "S_HIST_MAX": "Сколько записей хранить",
		"S_HIST_SKIP": "Не записывать из программ", "S_HIST_SKIP_SUB": "через запятую: keepass.exe, 1password.exe", "S_SKIP_ADD_DLG": "Добавление программы", "S_SKIP_EDIT_DLG": "Изменение программы", "S_SKIP_NAME": "Имя программы", "S_SKIP_NAME_SUB": "Файл без пути: keepass.exe. Звёздочка в конце ловит все версии: 1password*", "S_SKIP_OPEN": "Открытые сейчас программы", "S_SKIP_REFRESH": "Обновить список", "S_SKIP_PICKED": "Выбрано %d из %d", "S_SKIP_NONE": "Ничего не выбрано", "S_SKIP_EMPTY": "Список пуст — история пишется из всех программ", "S_SKIP_ADD_BTN": "Добавить программу", "S_SKIP_HINT": "Что надиктовано в эти программы, в историю не попадёт. Сама вставка работает как обычно.",
		"S_HIST_LIST": "Записи", "S_HIST_CLEAR": "Очистить", "S_HIST_TILL": "до %s", "S_HIST_TILL1": "до завтра", "S_HIST_TILL_FULL": "Удалится %s — срок хранения %s", "S_HIST_LIST_HINT": "Что было надиктовано: скопировать, вставить в любое окно или удалить.", "S_HIST_COPY": "Копировать",
		"S_HIST_KEEP":       "Сколько хранить",
		"S_UNIT_MIN":        "минут",
		"S_UNIT_HOUR":       "часов",
		"S_UNIT_DAY":        "дней",
		"S_HIST_FIND": "Найти в истории…", "S_HIST_EMPTY": "Истории пока нет", "S_HIST_ASK": "Удалить всю историю диктовок?",
		"S_SEC_CMD": "Голосовые команды", "S_CMD_HINT": "Сказанное вслух превращается в перенос строки, знак, отмену, стирание последней вставки или оформление фразы вместо того, чтобы попасть в текст. Проверяются целыми словами, применяются сверху вниз, уже после замен; команды оформления работают в конце диктовки.",
		"S_CMD_ADD": "Добавить команду", "S_CMD_PRESET": "Добавить стандартные", "S_CMD_PH": "фраза, которую вы произнесёте",
		"S_CMD_NEWLINE": "перенос строки", "S_CMD_PARAGRAPH": "новый абзац", "S_CMD_TEXT": "подставить текст", "S_CMD_CANCEL": "отменить диктовку",
		"S_CMD_TEXT_PH": "что подставить", "S_CMD_EMPTY": "Команд пока нет", "S_CMD_DEL": "Удалить команду",
		"S_CMD_P_NEWLINE": "новая строка", "S_CMD_P_PARAGRAPH": "новый абзац", "S_CMD_P_CANCEL": "отмена",
		"S_CMD_UNDO": "стереть последнюю вставку", "S_CMD_HEADING": "сделать заголовком", "S_CMD_LIST": "сделать списком",
		"S_CMD_CAPITAL": "первая буква заглавная", "S_CMD_QUOTES": "взять в кавычки", "S_CMD_NOSTOP": "убрать точку в конце",
		"S_CMD_HEADING_PH": "знак перед заголовком, например #", "S_CMD_LIST_PH": "слова перед последним пунктом, например и", "S_CMD_QUOTES_PH": "открывающая и закрывающая кавычки, например «»",
		"S_CMD_END_NOTE": "Скажите в конце диктовки; сказанная отдельно, команда оформит следующую.",
		"S_CMD_UNDO_NOTE": "Скажите отдельно. Стирает последнюю вставку, если вы с тех пор ничего не печатали и не щёлкали, а окно то же; текст, который уже был в окне, не трогается никогда.",
		"S_CMD_P_UNDO": "удали это", "S_CMD_P_HEADING": "как заголовок", "S_CMD_P_LIST": "как список", "S_CMD_P_CAPITAL": "с большой буквы",
		"S_CMD_P_QUOTES": "в кавычках", "S_CMD_P_NOSTOP": "без точки", "S_CMD_P_AND": "и", "S_CMD_P_MARKS": "«»",
		"S_SEC_REPLACE": "Замены после распознавания", "S_REPLACE_HINT": "Что услышано неправильно, заменяется на правильное — сразу после распознавания, до промптов и перевода. Порядок сверху вниз.",
		"S_REPL_WHOLE_FULL": "Только целые слова", "S_REPL_CASE_FULL": "Учитывать регистр", "S_CMD_ACTION": "Действие",
		"S_FM_ADD": "Добавить",
		"S_TIP_REPL_LANG": "Правило работает, только когда диктовка идёт на выбранном языке. «все языки» — работает всегда.",
		"S_TIP_REPL_CASE": "Большие и маленькие буквы различаются: «гит» и «Гит» — разные слова. Выключено — регистр не важен.",
		"S_TIP_REPL_WHOLE": "Замена срабатывает, только если текст стоит отдельным словом. Выключено — ищется и внутри других слов: «кот» найдётся в «котлета».",
		"S_TIP_CMD_ACTION": "Что произойдёт, когда вы произнесёте фразу: перенос строки, новый абзац, подстановка своего текста, отмена диктовки, стирание последней вставки или оформление фразы — заголовком, списком, с заглавной буквы, в кавычках или без точки.",
		"S_LIST_FILTER_PH": "найти…",
		"S_REPL_DEL": "Удалить замену",
		"S_LIST_NOTHING": "Ничего не найдено: «%s»",
		"S_FM_T_REPL_ADD": "Добавление замены", "S_FM_T_REPL_EDIT": "Изменение замены",
		"S_FM_T_CMD_ADD": "Добавление команды", "S_FM_T_CMD_EDIT": "Изменение команды",
		"S_MT_DEL": "Удаление модели", "S_MT_DEL_PROMPT": "Удаление промпта", "S_MT_DL": "Загрузка модели",
		"S_MT_TR_OFF": "Отключение перевода", "S_MT_TR_ONE": "Перевод без вопроса", "S_MT_TR_LOCK": "Язык вывода по умолчанию",
		"S_MT_REMOTE": "Удалённый сервер", "S_MT_POST": "Внешний сервер", "S_MT_HIST": "Очистка истории",
		"S_MT_RESET": "Сброс настроек", "S_MT_EXE": "Путь к серверу",
		"S_DICT_ADD": "Добавить слово", "S_FM_T_DICT_ADD": "Добавление слова", "S_DICT_EMPTY": "Слов пока нет",
		"S_DICT_ADD_PH": "слово или несколько через запятую",
		"S_DICT_NOMODEL": "Текущая модель %s не поддерживает словарь — словарь читают только модели Whisper.",
		"S_OV_FREE": "Своё место", "S_OV_FREE_SUB": "плашку можно перетащить куда угодно",
		"S_OVPOS_DRAG_SUB": "тащите плашку мышью — она встанет где угодно",
		"S_OVMON_N": "Экран %d",
		"S_POST_ENABLE": "Включить постобработку",
		"S_API_SUM_URL": "адрес", "S_API_SUM_MODEL": "модель", "S_API_SUM_KEY": "ключ", "S_API_SUM_TIMEOUT": "ожидание",
		"S_API_SUM_STATE": "состояние", "S_API_NO_MODEL": "не указана",
		"S_API_NONE": "не настроен — постобработка идёт локально",
		"S_POSTAPI_SETUP": "Настроить", "S_API_EDIT": "Изменить", "S_API_KEY_DEL": "Удалить ключ", "S_API_DLG": "Внешний сервер",
		"S_LLM_BLOCK": "Установленные модели", "S_LLM_IN_MEM": "в памяти", "S_LLM_EJECT": "Выгрузить из памяти", "S_LLM_FOUND": "найдено %d", "S_LLM_NOSEARCH": "поиск не запускали", "S_LLM_SEARCH_HINT": "Введите название модели и нажмите «Найти»", "S_LLM_INSTALLED": "установлены",
		"S_LLM_SUM_MODEL": "модель", "S_LLM_SUM_SIZE": "размер", "S_LLM_SUM_COUNT": "установлено", "S_LLM_SUM_RAM": "память",
		"S_LLM_NOPICK": "не выбрана", "S_NO_PROMPTS": "Промптов пока нет", "S_PROF_DRAG": "перетащите, чтобы изменить порядок",
		"S_PROF_NAME_PH": "как назвать промпт", "S_PROF_TEST_PH": "напишите фразу для проверки",
		"S_PF_NEW": "Новый промпт", "S_PF_EDIT": "Изменение промпта",
		"S_POST_NO_MODEL": "включена, но модель не выбрана", "S_POST_NO_API": "включена, но сервер не настроен", "S_POST_BAD": "сервер не ответил: %s", "S_POST_NO_PROMPT": "включена, но не отмечен ни один промпт", "S_API_TEST": "Тест соединения", "S_API_TEST_RUN": "Проверяю…", "S_API_TEST_OK": "Сервер ответил", "S_API_CLEAR": "Очистить", "S_API_CLEAR_ASK": "Удалить адрес, модель и ключ внешнего сервера? Постобработка вернётся на локальную модель.", "S_RAM_AVAIL": "Доступно памяти %s ГБ из %s ГБ", "S_RAM_OF": "%s ГБ из %s ГБ",
		"S_REPL_ADD": "Добавить замену", "S_REPL_FROM_PH": "гит хаб", "S_REPL_TO_PH": "GitHub",
		"S_REPL_WHOLE": "целые слова", "S_REPL_CASE": "регистр", "S_REPL_EMPTY": "Замен пока нет",
		"S_PASTE_DELAY": "Задержка перед вставкой", "S_PASTE_DELAY_SUB": "если программа не успевает принять текст",
		"S_OVPOS": "Где показывать плашку", "S_OVPOS_SUB": "у курсора — рядом с местом ввода; если приложение его не показывает, рядом с указателем мыши",
		"S_OVPOS_CARET": "У курсора",
		"S_OVTEXT": "Показывать распознанный текст", "S_OVTEXT_SUB": "в плашке после вставки, вместо числа символов",
		"S_TYPEMODE":       "Вставлять посимвольно, а не через буфер",
		"S_RECLANG":        "Язык исходной речи",
		"S_RECAUTO":        "Автоопределение",
		"S_LANG_KEY":       "Своё сочетание",
		"S_LANG_KEY_SET":   "Назначить…",
		"S_LANG_KEY_CLEAR": "Убрать сочетание",
		"S_LANG_KEY_HINT":  "Удерживайте его, чтобы диктовать на этом языке его моделью. Основное сочетание по-прежнему использует язык исходной речи, выбранный выше.",
		"S_DL":             "Скачать",
		"S_DEL":            "Удалить",
		"S_M_BASE":         "быстрая, для слабых ПК",
		"S_M_SMALL":        "баланс скорости и точности",
		"S_M_MED":          "Whisper для любого языка; та, что переводит",
		"S_M_TURBO":        "максимум точности на CPU",
		"S_M_GIGAAM":       "точнее на русском, сама ставит знаки препинания",
		"S_M_PARAKEET":     "25 европейских языков, сама ставит знаки препинания",
		"S_PUNCT":          "Пунктуация и заглавные",
		"S_PUNCT_MODEL":    "из модели",
		"S_PUNCT_LLM":      "моделью-редактором",
		"S_PUNCT_OFF":      "убирать",
		"S_SEARCH":         "Найти настройку…",
		"S_HOTMODE":        "Режим",
		"S_HOTMODE_HOLD":   "удержание",
		"S_HOTMODE_TOGGLE": "фиксация",
		"S_SUB_HOTMODE":    "удерживать клавиши или включать и выключать нажатием",
		"S_SILENCE":        "Остановка по тишине",
		"S_SUB_SILENCE":    "режим «фиксация»: когда вы уже что-то сказали, пауза завершает запись, как будто вы снова нажали клавиши",
		"S_SILENCE_MS":     "Пауза до остановки, мс",
		"S_SUB_SILENCE_MS": "сколько можно молчать; до ваших первых слов запись не остановится",
		"S_GRP_GENERAL":    "Общее",
		"S_GRP_SPEECH":     "Обработка речи",
		"S_GRP_INFO":       "Сведения",
		"S_NAV_POST":       "Постобработка",
		"S_NAV_HELP":       "Справка",
		"S_HELP_TOC":      "На этой странице",
		"S_HELP_TOC_SHOW": "Показать оглавление — окно станет шире",
		"S_HELP_TOC_HIDE": "Скрыть оглавление и вернуть ширину окна",
		"S_NAV_CONTACTS":   "Контакты",
		"S_STATE_ACTIVE": "Распознаёт",
		"S_STATE_USED": "Задействованные модели",
		"S_STATE_INST": "Установлены локально",
		"S_STATE_INST_SUB": "модели на диске, готовые к назначению",
		"S_PRESETS": "Какая модель какому языку",
		"S_PRESETS_HINT": "Модель из строки «Автоопределение» работает для всех языков, которым не выбрана своя — в списке они серые. Щёлкните язык, чтобы дать ему отдельную модель. Она же определяет, на каком языке говорят, когда язык исходной речи не задан.",
		"S_MFOLDER": "Своя модель",
		"S_DICT_SAVE": "Сохранить",
		"S_OWNM_SUB": "Добавьте локальную модель распознавания речи",
		"S_OWNM_ONEFILE": "Один файл",
		"S_OWNM_FOLDERF": "Папка с файлами модели",
		"S_OWNM_S1": "Откройте папку моделей",
		"S_OWNM_S1S": "Папка назначения:",
		"S_OWNM_S2": "Скопируйте модель",
		"S_OWNM_S2S": "Выберите одну из поддерживаемых структур",
		"S_OWNM_S3": "Перезапустите приложение",
		"S_OWNM_S3S": "Модель появится для языков, которые она поддерживает",
		"S_AS_AUTO": "как Автоопределение",
		"S_REC_CHIP": "рекомендованный",
		"S_BACK_AUTO": "Вернуть как Автоопределение",
		"S_LANGS_COUNT": "языков: %d",
		"S_LANGS_UNKNOWN": "языки: неизвестны",
		"S_TR_EN": "переводит на %d языков",
		"S_TR_LIST": "переводит: %s",
		"S_DL_GOING": "скачивается:",
		"S_OPEN_FOLDER": "Открыть папку",
		"S_UNLOAD_GO": "Выгрузить",
		"S_UNLOADED": "Выгружено",
		"S_NOT_FOR_LANG": "%s не распознаёт этот язык",
		"S_MANUAL_NOTE": "Скачать из приложения нельзя — лицензия запрещает распространение. Скачайте архив по ссылке и распакуйте в models/moonshine-uk.",
		"S_MANUAL_LINK": "Скачать самому",
		"S_HF_FIT": "только подходящие этому компьютеру",
		"S_HF_HIDDEN": "скрыто: %s",
		"S_WIZ_SKIP_DL": "Скачать позже",
		"S_WIZ_SKIP_NOTE": "Без модели диктовка не заработает. Скачать можно на вкладке «Модели».",
		"S_M_GIGAAM2": "прежнее поколение русской модели: та же скорость, но без знаков препинания",
		"S_M_MOONUK": "украинская модель Moonshine: быстрая и лёгкая, без знаков препинания",
		"S_M_LOCAL": "найдена в папке models; характеристики неизвестны, поэтому полосок нет",
		"S_ALL_LANGS": "все языки",
		"S_NAV_LIBRARY": "Модели",
		"S_LIB_COUNT": "one:%d модель|few:%d модели|many:%d моделей|other:%d модели",
		"S_LIB_NONE": "Пока ничего не установлено.",
		"S_LIB_GET": "Доступные для скачивания модели",
		"S_LIB_GET_ASR": "Для диктовки и субтитров — модели, которые превращают голос в текст.",
		"S_LIB_GET_TRM": "Для перевода субтитров — модели перевода, рекомендуем %s.",
		"S_LIB_GET_MOVE": "Скачанная модель переезжает в «Установленные модели».",
		"S_LIB_GET_ALL": "Всё, что есть в списке программы, уже установлено.",
		"S_LIB_HF": "Поиск на Hugging Face",
		"S_LIB_HF_HINT": "Для постобработки — модели, которые редактируют текст. Найдите модель и скачайте: она появится в «Установленных моделях», а включают её на вкладке «Постобработка».",
		"S_LIB_USE_DICT": "используется для диктовки: %s",
		"S_LIB_USE_DICT_SUBS": "используется для диктовки: %s, и для субтитров",
		"S_LIB_USE_SUBS": "используется для субтитров",
		"S_LIB_USE_POST": "используется для постобработки",
		"S_LIB_USE_TR": "используется для перевода субтитров",
		"S_LIB_UNUSED": "не используется",
		"S_LIB_TURN_ON": "включить:",
		"S_LIB_DEL_USED": "Модель «%s» сейчас %s. Удалить её? Там придётся выбрать другую модель.",
		"S_LIB_DEL_LANGS": "Модель «%s» сейчас %s. Удалить её? Вместо неё будет работать модель «Автоопределения».",
		"S_LIB_DEL_NOAUTO": "Модель «%s» сейчас %s. Удалить её? Модель «Автоопределения» не установлена — диктовка на этих языках не заработает, пока вы её не скачаете.",
		"S_LIB_DEL_AUTO": "Модель «%s» сейчас %s. Удалить её? «Автоопределение» перейдёт на %s.",
		"S_LIB_DEL_LAST": "Модель «%s» сейчас %s. Удалить её? Другой модели распознавания на компьютере нет — диктовка не заработает, пока не скачаете новую.",
		"S_JUMP_BLOCK": "Вкладка «%s», блок «%s»",
		"S_JUMP_CARD": "Вкладка «%s», карточка «%s»",
		"S_TERMS_PLATE": "Условия использования ↗",
		"S_HF_CLEAR": "Очистить",
		"S_HF_HAVE": "установлена",
		"S_LANG_GET_OTHER": "Скачать другую модель:",
		"S_LANG_NONE": "Подходящих моделей на компьютере нет.",
		"S_NOT_INST_SIZE": "не установлена · %s",
		"S_POST_FIND": "Найти и скачать другую модель:",
		"S_POST_DROP": "Удалить ненужную:",
		"S_POST_NONE": "Модели-редактора на компьютере нет.",
		"S_POST_FIND_ONE": "Найти и скачать модель:",
		"S_RAM_ABOUT": "≈%s памяти",
		"S_OVPOS_SCHEME_SUB": "щёлкните по экрану — плашка встанет туда",
		"S_OVDRAG": "Перетащите, куда нужно",
		"S_OVMON": "Экран",
		"S_OVMON_SUB": "на каком мониторе показывать плашку",
		"S_OVMON_CURSOR": "Экран с курсором",
		"S_M_NEMOTRON": "печатает по ходу речи: текст появляется на плашке, пока вы говорите; 40 языков, знаки сама",
		"S_M_TINY": "самая маленькая и быстрая, для очень слабых машин; точность заметно ниже",
		"S_STATE_LOADED": "Сейчас в памяти",
		"S_STATE_WEEK": "За неделю",
		"S_ST_SUMMARY": "Сводка", "S_ST_OVERLAY": "Плашка на экране", "S_ST_BEEP": "Звуковой сигнал", "S_ST_AUTORUN": "Запуск с Windows", "S_ST_POST": "Постобработка", "S_ST_LOCAL": "локально", "S_ST_CHECKED": "проверено %s", "S_ST_GB": "%s ГБ", "S_ST_MB": "%s МБ", "S_ST_ON_M": "включён", "S_ST_OFF_M": "выключен", "S_ST_MIC_OK": "сигнал в норме", "S_ST_MIC_BAD": "микрофон не отвечает", "S_ST_CHECK": "Проверить", "S_ST_RECOG": "распознаёт %s", "S_ST_VER": "Версия %s", "S_ST_LATEST": "последняя", "S_ST_OUTDATED": "не последняя", "S_ST_UPD_OK": "у вас последняя версия", "S_ST_UPD_DL": "Загружаю обновление…",
		"S_ST_QUICK": "Быстрые настройки",
		"S_ST_MODELS": "Модели",
		"S_ST_READY": "Готово к диктовке",
		"S_ST_OFF": "Выключено в трее",
		"S_ST_OFF_SUB": "сочетание не работает, пока не включите обратно",
		"S_ST_ENABLE": "Включить",
		"S_ST_GOTO": "Открыть настройку на её вкладке",
		"S_NAV_STATS": "Статистика",
		"S_STATS_TODAY": "Сегодня",
		"S_STATS_CARD_EMPTY": "Пока ни одной диктовки. Здесь будет видно, сколько вы надиктовали и сколько времени сэкономили.",
		"S_STATS_AT_WPM": "one:при %d слове в минуту|few:при %d словах в минуту|many:при %d словах в минуту|other:при %d слова в минуту",
		"S_STATS_SUMMARY": "Итоги",
		"S_STATS_PERIOD": "Период",
		"S_STATS_PALL": "Всё время",
		"S_STATS_PW": "Неделя",
		"S_STATS_PM": "Месяц",
		"S_STATS_PQ": "Квартал",
		"S_STATS_PH": "Полгода",
		"S_STATS_PY": "Год",
		"S_STATS_PCUSTOM": "Свой период",
		"S_STATS_IN_W": "За неделю",
		"S_STATS_IN_M": "За месяц",
		"S_STATS_IN_Q": "За квартал",
		"S_STATS_IN_H": "За полгода",
		"S_STATS_IN_Y": "За год",
		"S_STATS_IN_ALL": "За всё время",
		"S_STATS_FROM": "с",
		"S_STATS_TO": "по",
		"S_STATS_FROM_A": "Начало периода",
		"S_STATS_TO_A": "Конец периода",
		"S_STATS_BYWEEK": "По неделям",
		"S_STATS_BYMONTH": "По месяцам",
		"S_STATS_BYWEEK_HINT": "Слов за неделю; текущая неделя выделена",
		"S_STATS_CAL": "Выбор даты",
		"S_STATS_CAL_PREV": "Предыдущий месяц",
		"S_STATS_CAL_NEXT": "Следующий месяц",
		"S_STATS_CAL_TODAY": "Сегодня",
		"S_STATS_WEEK_TIP": "Неделя %s: %s",
		"S_STATS_F_COUNT": "Диктовок",
		"S_STATS_F_WORDS": "Слов",
		"S_STATS_F_SPEECH": "Минут речи",
		"S_STATS_F_SAVED": "Сэкономлено",
		"S_STATS_PER": "one:≈ %d слово в каждой|few:≈ %d слова в каждой|many:≈ %d слов в каждой|other:≈ %d слова в каждой",
		"S_STATS_TODAY_N": "сегодня %s",
		"S_STATS_WPM": "one:%d слово в минуту|few:%d слова в минуту|many:%d слов в минуту|other:%d слова в минуту",
		"S_STATS_WPM_LBL": "Если печатать",
		"S_STATS_WPM_SUB": "время набора минус время речи",
		"S_STATS_WHY": "набор %s − речь %s",
		"S_STATS_WHY_NONE": "набор %s не дольше речи %s",
		"S_STATS_BYDAY": "По дням",
		"S_STATS_BYDAY_HINT": "Слов за день; сегодняшний день выделен",
		"S_STATS_BYMONTH_HINT": "Слов за месяц; текущий месяц выделен",
		"S_STATS_LANGS": "Языки",
		"S_STATS_LANGS_HINT": "Доля слов на каждом языке",
		"S_STATS_APPS": "Программы",
		"S_STATS_APPS_HINT": "Куда диктовали: доля слов",
		"S_STATS_OTHER": "Другие",
		"S_STATS_SPEED": "Скорость",
		"S_STATS_SPEED_HINT": "Сколько в среднем ждать текста после того, как отпустили клавишу",
		"S_STATS_SUBS": "Субтитры",
		"S_STATS_LISTENED": "Слушали",
		"S_STATS_TRANSLATED": "Переводили",
		"S_STATS_TR_SHARE": "%s времени",
		"S_STATS_PAIRS_HINT": "Перевод по парам языков",
		"S_STATS_PRIVACY": "Статистика хранится только на этом компьютере: числа по дням, без текста диктовок.",
		"S_STATS_RESET": "Сбросить статистику",
		"S_STATS_RESET_ASK": "Сбросить всю статистику? Числа за все дни будут удалены, вернуть их нельзя.",
		"S_MT_STATS": "Сброс статистики",
		"S_STATS_EMPTY_TITLE": "Пока ни одной диктовки",
		"S_STATS_EMPTY_SUB": "Зажмите сочетание клавиш и говорите. После первой диктовки здесь появятся слова по дням, языки, программы и скорость распознавания.",
		"S_STATS_WORDS": "one:%d слово|few:%d слова|many:%d слов|other:%d слова",
		"S_STATS_DICTS": "one:%d диктовка|few:%d диктовки|many:%d диктовок|other:%d диктовки",
		"S_STATS_SEC": "%s с",
		"S_STATS_H": "%s ч",
		"S_STATS_M": "%s мин",
		"S_STATS_HM": "%s ч %s мин",
		"S_ST_HOTKEY_GO": "Сменить сочетание",
		"S_ST_UPD_LAST": "Версия %s — последняя",
		"S_ST_UPD_HAVE": "Доступна версия %s",
		"S_ST_MEM": "Свободно %s ГБ из %s",
		"S_ST_MEM_SUB": "в памяти %s · на диске %s, %s ГБ",
		"S_ST_MEM_NONE": "ничего",
		"S_ST_LANG": "Язык речи",
		"S_ST_ASR": "Распознавание",
		"S_ST_ON": "включено",
		"S_ST_OFF_W": "выключено",
		"S_ST_ON_F": "включена",
		"S_ST_OFF_F": "выключена",
		"S_ST_ACTIVE": "активна",
		"S_ST_IDLE": "не запускается",
		"S_ST_DISK": "лежит на диске, %s",
		"S_ST_AUTORUN_SUB": "приложение не поднимется само",
		"S_ST_OVERLAY_SUB": "видна при записи",
		"S_REPL_LANG": "Язык правила",
		"S_REPL_LANG_ALL": "все языки",
		"S_M_CANARY": "английский, немецкий, испанский, французский — и переводит между ними сама",
		"S_M_QWEN3": "около 30 языков, сама ставит знаки; самая тяжёлая и точная в каталоге",
		"S_POSTAPI": "Внешний сервер",
		"S_POST_HINT": "Правит распознанный текст по промптам: убирает слова-паразиты, чинит пунктуацию, меняет стиль. Выключено — текст вставляется как распознан.",
		"S_POST_MODEL": "Модель",
		"S_SRC_LOCAL": "Локальная",
		"S_SRC_USED": "используется",
		"S_HF_GO": "Найти",
		"S_POSTAPI_HINT": "По умолчанию пусто — вся постобработка идёт локально. Впишите адрес, и промпты будет выполнять внешний сервер: OpenAI, Groq, свой vLLM — любой с совместимым API.",
		"S_POSTAPI_URL": "Адрес",
		"S_POSTAPI_URL_SUB": "пусто = локальная модель; пример: https://api.openai.com/v1",
		"S_POSTAPI_MODEL": "Модель",
		"S_POSTAPI_KEY": "Ключ API",
		"S_POSTAPI_KEY_SET": "ключ сохранён (зашифрован Windows DPAPI)",
		"S_POSTAPI_KEY_NONE": "ключа нет",
		"S_POSTAPI_SAVE": "Сохранить ключ",
		"S_POSTAPI_TIMEOUT": "Ожидание ответа", "S_SEC_SHORT": "сек",
		"S_POSTAPI_WARN": "⚠ Распознанный текст диктовок будет уходить на этот адрес. Звук не уходит никогда. Ключ хранится зашифрованным.",
		"S_POSTAPI_ASK": "Отправлять распознанный текст на %s? Звук останется на компьютере, но текст будет уходить наружу.",
		"S_POSTAPI_BADGE": "внешний сервер",
		"S_HIST_ADD":       "Добавить",
		"S_CONTACT_MAIL":   "Почта",
		"S_CONTACT_TITLE":   "Связаться",
		"S_ABOUT_DEPS":      "Внешние зависимости",
		"S_ABOUT_DEPS_HINT": "Библиотеки и программы, из которых собрано приложение, и их лицензии. Адрес под каждой открывает страницу проекта.",
		"S_DEP_WHISPER":     "Запускает модели Whisper. Работает отдельной программой whisper-server.exe рядом с приложением: приложение отдаёт ей записанный звук и получает текст. Нужна всегда, когда язык диктовки ведёт Whisper-модель, а также для перевода речи на английский.",
		"S_DEP_LLAMA":       "Запускает модель-редактор — ту, что переписывает распознанный текст по вашим промптам. Отдельная программа llama-server.exe; поднимается только когда нужна локальная модель-редактор. Вторая её сборка, llama-server-gpu.exe, запускает модель перевода на видеокарте — только пока субтитры переводятся в режиме «Качественный».",
		"S_DEP_VULKAN": "заголовки и библиотека импорта, с которыми собран движок для видеокарты; сама среда Vulkan приходит с драйвером видеокарты",
		"S_DEP_BERGAMOT": "лёгкий движок перевода на процессоре (fast-translator.exe) и его языковые пакеты",
		"S_DEP_SHERPA":      "Второй движок распознавания: на нём работают GigaAM, Parakeet, Canary, Qwen и Moonshine. Именно он разбирает русскую речь по умолчанию. Живёт в файлах sherpa-server.exe и sherpa-online-server.exe.",
		"S_DEP_GGML":        "Библиотека вычислений, на которой построены whisper.cpp и llama.cpp. Отдельно не запускается — считает матрицы внутри обоих движков, в том числе на инструкциях AVX вашего процессора.",
		"S_DEP_ONNX":        "Исполняет модели формата ONNX внутри sherpa-onnx — без неё не заработают GigaAM, Parakeet и остальные модели этого семейства, — а как onnxruntime.dll рядом с программой ведёт модель конца предложения в punct-engine.exe.",
		"S_DEP_WEBVIEW":     "Мост между Go и WebView2: через него открывается и живёт это самое окно настроек, а кнопки страницы вызывают код приложения.",
		"S_DEP_WV2RT":       "Компонент Windows, который и рисует окно настроек. Он же обычно уже стоит в системе вместе с Edge; приложение только просит его показать свою страницу.",
		"S_DEP_MALGO":       "Захват звука с микрофона из Go: открывает выбранное устройство, отдаёт поток во время записи и показывает уровень голоса на плашке.",
		"S_DEP_MINIAUDIO":   "Звуковая библиотека внутри malgo. Ею же проигрываются сигналы начала и конца записи.",
		"S_DEP_WS":          "Связь по websocket с sherpa-server: приложение отправляет туда звук и получает распознанный текст.",
		"S_DEP_XSYS":        "Доступ к системным вызовам Windows из Go: глобальные горячие клавиши, буфер обмена, окна, реестр, значок в трее.",
		"S_DEP_WINLOADER":   "Загружает библиотеки WebView2 в память процесса. Служебная часть go-webview2, отдельно не используется.",
		"S_DEP_PLEX":        "Шрифт интерфейса. Вшит в приложение, поэтому окно выглядит одинаково на любой машине, даже если такого шрифта в системе нет.",
		"S_DEP_HF":          "Каталог, откуда качаются модели распознавания и постобработки. Обращение к нему происходит только когда вы сами нажимаете «Скачать».",
		"S_CONTACT_HINT":    "Личный вопрос — на почту. Ошибку или идею лучше записать в репозитории: там её видно всем и видно, что с ней сделано.",
		"S_CONTACT_REPO":    "Репозиторий",
		"S_CONTACT_ISSUES":  "Ошибки и идеи",
		"S_CONTACT_WRITE":   "Написать",
		"S_CONTACT_OPEN":    "Открыть",
		"S_CONTACT_REPORT": "Сообщить",
		"S_CONTACT_COPY": "Скопировать",
		"S_CONTACT_MAIL_WHY": "Вопрос, который не для всех: настройка, работа, что-то личное.",
		"S_CONTACT_REPO_WHY": "Код программы, все версии и как собрать её самому.",
		"S_CONTACT_ISSUES_WHY": "Ошибка или идея на виду у всех, с ответом и тем, что сделано.",
		"S_DICT_MODEL":     "Модель распознавания",
		"S_LIB_ACC":        "точность",
		"S_LIB_SPD":        "скорость",
		"S_NAV_STATE":      "Состояние",
		"S_NAV_DICT":       "Управление и поведение",
		"S_NAV_MIC":        "Микрофон",
		"S_NAV_MODELS":     "Языки",
		"S_NAV_TEXT":       "Правила",
		"S_NAV_TR":         "Перевод",
		"S_NAV_SYSTEM":     "Система",
		"S_NAV_ABOUT":      "О программе",
		"S_STATE_HINT":     "зажмите и говорите — текст появится там, где курсор",
		"S_STATE_PROC":     "Обработка",
		"S_STATE_MEM":      "Память",
		"S_STATE_MEM_SUB":  "модели держатся загруженными, первая фраза без задержки",
		"S_SUB_MINMS":      "отсекает случайные нажатия",
		"S_SUB_ENTER":      "отправляет сообщение сразу",
		"S_SUB_CLIP":       "картинки и файлы возвращаются как были",
		"S_SUB_TYPE":       "помогает там, где поле запрещает вставку из буфера",
		"S_SUB_THREADS":    "больше потоков — не всегда быстрее, проверьте на своей машине",
		"S_SUB_PUNCT":      "откуда берутся знаки препинания и заглавные",
		"S_SUB_TRTARGET":   "в него переводится текст; в диалоге на плашке он предложен первым",
		"S_SUB_AUTOSTART":  "выключите, если сервер поднимаете сами",
		"S_SUB_PORT":       "распознаватель перезапустится сам",
		"S_SUB_UPD":        "единственный сетевой запрос, кроме загрузки моделей",
		"S_STATE_LAST":     "Последняя диктовка",
		"S_STATE_COPY":     "Копировать",
		"S_SEC_OVERLAY":    "Плашка на экране",
		"S_SEC_SERVICE":    "Служебное",
		"S_SEC_LLM":        "Модель-редактор",
		"S_NOT_INSTALLED":  "не установлена",
		"S_CHANGE_MODEL":   "Сменить",
		"S_RETRY":          "Повторить", "S_BERR_OPEN": "Открыть настройки сервера",
		"S_PICK_MODEL":  "Подобрать",
		"S_MIC":         "Микрофон",
		"S_MIC_DEFAULT": "Системный по умолчанию",
		"S_MIC_CHECK":   "Проверить микрофон", "S_MIC_CHECK_SUB": "три секунды записи и разбор: громкость, перегруз, есть ли речь", "S_MIC_CHECKING": "Проверяю…",
		"S_MCHECK": "Проверить установленные модели", "S_MCHECK_SUB": "сверяет файлы с эталонными суммами; повреждённую модель нужно удалить и скачать заново", "S_MCHECK_GO": "Проверить", "S_MCHECK_RUN": "Проверяю…",
		"S_IDLE_UNLOAD": "Выгружать модели при простое",
		"S_IDLE_UNLOAD_SUB": "если выбранное время не было ни диктовки, ни субтитров, модели освобождают память; следующая диктовка загрузит модель заново, и текст появится на несколько секунд позже",
		"S_IDLE_NEVER": "не выгружать",
		"S_IDLE_5": "через 5 минут",
		"S_IDLE_10": "через 10 минут",
		"S_IDLE_30": "через 30 минут",
		"S_IDLE_60": "через час",
		"S_HIST_INSERT": "Вставить",
		"S_MIC_REFRESH":     "Обновить список",
		"S_MIC_LEVEL":       "Уровень сигнала",
		"S_MIC_QUIET":       "тихо",
		"S_THREADS":         "Потоки CPU",
		"S_MINMS":           "Минимальная запись, мс",
		"S_MAXSEC":          "Максимальная запись, сек",
		"S_AUTOSTART":       "Запускать whisper-server автоматически",
		"S_PORT":            "Порт",
		"S_SERVEREXE":       "Путь к whisper-server",
		"S_THEME_PINK":      "Розовый",
		"S_THEME_BLUE":      "Синий",
		"S_THEME_AMBER":     "Янтарный",
		"S_THEME_GREEN":     "Зелёный",
		"S_THEME_SUB":       "цвет окна, плашки и значка в трее",
		"S_SKIN_TERMINAL": "Терминал",
		"S_SKIN_SOFT": "Мягкий",
		"S_SKIN_PAPER": "Документ",
		"S_SKIN_FLUENT": "Fluent",
		"S_SKIN_STUDIO": "Студия",
		"S_SKIN_SUB": "шрифт, форма, эффекты и анимация",
		"S_SKIN": "Дизайн",
		"S_WND_CLOSE":       "Закрыть окно",
		"S_WND_MIN":         "Свернуть в трей",
		"S_WND_RESTORE":     "Вернуть прежний размер",
		"S_WND_MAX":         "Развернуть на весь экран",
		"S_THEME_NEON":      "Неон",
		"S_THEME_EDITOR":    "Редактор",
		"S_THEME":           "Цвет",
		"S_UPD_FOUND":       "Есть версия %s",
		"S_RELOAD_CFG_BTN":  "Перечитать",
		"S_RELOAD_CFG_SUB":  "если правили файл руками",
		"S_RELOAD_CFG":      "Перечитать config.json",
		"S_RESET_ALL_ASK":   "Вернуть все настройки к заводским? Модели, история и промпты останутся на месте.",
		"S_RESET_ALL_BTN":   "Сбросить",
		"S_RESET_ALL_SUB":   "вернуть всё, кроме моделей и истории, к заводскому виду",
		"S_RESET_ALL":       "Сбросить настройки",
		"S_EXE_WARN":        "Приложение само находит whisper-server рядом с собой. Если вписать путь вручную, после переноса папки распознавание перестанет запускаться. Изменить?",
		"S_EXE_RESET":       "Сбросить",
		"S_SERVEREXE_SUB":   "заполняется сам; менять стоит, только если сервер лежит в другом месте",
		"S_SERVERURL":       "Удалённый сервер распознавания (URL)",
		"S_URLHINT":         "Если задан — свой сервер не запускается",
		"S_REMOTE_WARN":     "Звук будет уходить на этот сервер. Локальный режим выключен.",
		"S_REMOTE_ASK":      "Аудио перестанет обрабатываться на этом компьютере и будет отправляться на %s. Включить удалённый режим?",
		"S_STT_SRV":         "Сервер распознавания",
		"S_STT_SRV_HINT":    "Whisper-модели крутит отдельная программа. Она может работать на этом компьютере или на другом — выберите, какую использовать.",
		"S_SRV_LOCAL":       "На этом компьютере",
		"S_SRV_REMOTE":      "На другом компьютере",
		"S_SRV_REMOTE_HINT": "Тот же whisper-server, поднятый где-то ещё: домашний сервер, машина с видеокартой, соседний компьютер в сети.",
		"S_SRV_K_AUTO":      "автозапуск",
		"S_SRV_K_FILE":      "файл",
		"S_SRV_K_ADDR":      "адрес",
		"S_SRV_K_CHECK":     "проверка",
		"S_SRV_NEAR":        "whisper-server.exe рядом с приложением",
		"S_SRV_NOADDR":      "не задан",
		"S_SRV_NOCHECK":     "не проверяли",
		"S_SRV_LOCAL_DLG":   "Локальный сервер распознавания",
		"S_SRV_ADDR":        "Адрес сервера",
		"S_SRV_ADDR_SUB":    "адрес whisper-server на другой машине, вместе с портом",
		"S_SRV_ON":          "включён",
		"S_SRV_OFF":         "выключен",
		"S_SRV_K_THREADS":   "потоки CPU",
		"S_SRV_K_PORT":      "порт",
		"S_SRV_DOWN":       "Распознавание недоступно",
		"S_SRV_DOWN_WHY":   "удалённый сервер распознавания не настроен — задайте адрес в настройках",
		"S_SRV_DOWN_GO":    "Открыть настройки сервера",
		"S_SRV_WARN_NOW":    "Диктовка сейчас не работает: выбран удалённый сервер, а его адрес не задан.",
		"S_SRV_WARN_LATER":  "Как только будет выбрана модель Whisper, распознавание работать не будет: адрес удалённого сервера не задан.",
		"S_REMOTE_BADGE":    "УДАЛЁННО",
		"S_REMOTE_ABOUT":    "Сейчас задан удалённый сервер: звук уходит на него, и обещание выше не действует.",
		"S_SAVED":           "Сохранено",
		"S_STATE_GET":       "Скачать",
		"S_OK":              "Да",
		"S_CANCEL":          "Отмена",
		"S_DL_ASK":          "Модель «%s» не загружена (%s). Начать загрузку?",
		"S_DL_START":        "Загрузить",
		"S_DL_CANCEL":       "Отменить загрузку",
		"S_NOT_FOUND":       "ничего",
		"S_UPD":             "Обновления",
		"S_UPD_CHECK":       "Проверить обновления",
		"S_UPD_AUTO":        "Проверять при запуске",
		"S_UPD_NONE":        "Установлена последняя версия",
		"S_BADGE_MODELS":    "Установленные модели",
		"S_BADGE_MISS":      "Модель не скачана",
		"S_BADGE_SYSTEM":    "Предупреждения — нужно внимание",
		"S_BADGE_HIST":      "Записей в истории",
		"S_LOG_OPEN":        "Открыть лог",
		"S_LOG":             "Журнал работы",
		"S_LOG_SUB":         "весь текст, который приложение пишет о себе",
		"S_UPD_AVAIL":       "Доступна версия %s.",
		"S_UPD_GO":          "Обновить",
		"S_UPD_ERR":         "Не удалось проверить обновления",
		"S_UPD_DL":          "Скачиваю обновление…",
		"S_AUTHOR_HTML": "<p style=\"font-size:15px;letter-spacing:2px\"><b>Vitalii Yemets</b></p>" +
			"<p>Автор и разработчик {app} — локального диктовщика для Windows: голос превращается в текст прямо в позиции курсора, без облаков и подписок.</p>" +
			"<p>Проект открыт: исходный код, сборка и свежие версии — на GitHub.</p>" +
			"<ul>" +
			"<li>Репозиторий: <span class=\"lnk\" onclick=\"appRepoLink()\">github.com/Vitalii-Yemets/holdtotype</span></li>" +
			"<li>Профиль автора: <span class=\"lnk\" onclick=\"appAuthorLink()\">github.com/Vitalii-Yemets</span></li>" +
			"</ul>" +
			"<p>Нашли ошибку или есть идея — создайте issue в репозитории.</p>",
		"S_ABOUT_HTML": "<p><b>Голос → текст в позицию курсора.</b></p>" +
			"<p>Поставьте курсор в поле ввода, зажмите сочетание клавиш, скажите фразу, отпустите — текст вставится сам.</p>" +
			"<p>Всё работает полностью локально и офлайн: звук и текст не покидают компьютер.</p>" +
			"<p class=\"wh\">Технический стек</p>" +
			"<ul>" +
			"<li><b>Go + WinAPI</b> — клиент: трей, глобальные хоткеи, оверлей, вставка текста;</li>" +
			"<li><b>WebView2</b> — окно настроек;</li>" +
			"<li><b>whisper.cpp</b> — распознавание речи (модели Whisper, формат GGML);</li>" +
			"<li><b>llama.cpp</b> — постобработка и перевод (LLM-модели, формат GGUF);</li>" +
			"<li><b>miniaudio</b> — захват звука с микрофона;</li>" +
			"<li><b>Hugging Face</b> — каталог, откуда скачиваются модели.</li>" +
			"</ul>" +
			"<p>Логи ограничены ~2 МБ на диске.</p>",
		"S_HELP_HTML": "<p class=\"wh\" id=\"s-what\">Что это такое</p>" +
			"<p>Вы говорите — слова появляются там, где мигает курсор. Как будто вы их напечатали, только быстрее.</p>" +
			"<p class=\"hdim\">Выглядит это так. Вы щёлкаете в поле, куда обычно печатаете: в письмо, в чат, в строку поиска, в документ. Зажимаете две клавиши и говорите фразу обычным голосом. Отпускаете. Через секунду фраза стоит в поле. Никуда переключаться не надо, ничего копировать не надо — приложение работает поверх любых программ и ждёт своих клавиш в фоне.</p>" +
			"<p class=\"hdim\">Считает всё ваш компьютер. Голос не сохраняется: он живёт несколько секунд в памяти, превращается в текст и исчезает. В интернет приложение выходит, только когда вы скачиваете модель, модель перевода или языковой пакет, ищете модель на Hugging Face и когда оно проверяет, не вышла ли новая версия; проверку можно выключить. Остальное уходит в сеть, только если вы сами выбрали внешний сервер для распознавания, постобработки или перевода субтитров.</p>" +
			"<p class=\"hdim\">Слово «модель» дальше встретится часто. Это просто файл, который умеет разбирать речь. Он скачивается один раз и лежит в папке рядом с приложением; чем он больше, тем точнее слышит и тем медленнее работает. Модели скачивают, выгружают из памяти и удаляют на вкладке «Модели»; на вкладках «Языки», «Постобработка» и «Субтитры и перевод» их только выбирают из установленных.</p>" +
			"<p class=\"wh\" id=\"s-flow\">Что происходит, когда вы отпустили клавиши</p>" +
			"<div class=\"hflow\">" +
			"<span>запись</span><em>→</em><span>распознавание</span><em>→</em><span>замены</span><em>→</em><span>команды</span><em>→</em><span>перевод</span><em>→</em><span>правка</span><em>→</em><span>вставка</span>" +
			"</div>" +
			"<p>Обычно это одна-две секунды, и разбираться в шагах незачем. Но если текст однажды выйдет не таким, как вы ожидали, по этой цепочке легко понять, кто его изменил.</p>" +
			"<ul>" +
			"<li><b>Запись.</b> Пока клавиши зажаты, приложение слушает микрофон. Слишком короткое нажатие оно пропускает мимо ушей, чтобы случайно задетая клавиша не начинала диктовку.</li>" +
			"<li><b>Распознавание.</b> Голос превращается в буквы. Этим занимается модель. Для русского обычно работает GigaAM, для польского — Parakeet, для большинства остальных языков — Nemotron, а Whisper берёт на себя прочие языки и перевод; это просто названия, выбирать их вручную не обязательно.</li>" +
			"<li><b>Замены.</b> Ваш личный список «услышано → надо». Если модель упорно пишет «гит хаб» вместо «GitHub», вы поправляете это один раз, и дальше оно исправляется само.</li>" +
			"<li><b>Команды.</b> Несколько фраз работают как кнопки. Скажете «новая строка» — текст перейдёт на новую строку, а сами эти слова в поле не попадут.</li>" +
			"<li><b>Перевод.</b> Если вы его включили, вы говорите по-русски, а в поле встаёт английский текст.</li>" +
			"<li><b>Правка.</b> Необязательный шаг. Вторая модель причёсывает текст: убирает «эээ» и «ну как бы», расставляет запятые, делает формулировку деловой.</li>" +
			"<li><b>Вставка.</b> Текст попадает в поле. То, что лежало у вас в буфере обмена до диктовки, возвращается на место.</li>" +
			"</ul>" +
			"<p class=\"hdim\">Пока всё это идёт, внизу экрана видна узкая плашка с подписью текущего шага. По ней сразу понятно: приложение занято, а не зависло.</p>" +
			"<p class=\"hdim\">Если модели выгружены из памяти — кнопкой или после простоя, — запись всё равно начинается сразу по нажатию, а распознавание идёт, как только модель загрузится: плашка в это время показывает загрузку, и текст появляется на несколько секунд позже обычного.</p>" +
			"<p class=\"wh\" id=\"s-first\">Первый запуск</p>" +
			"<p>При первом старте приложение проводит вас через три шага. Это займёт минуту, и после них можно диктовать.</p>" +
			"<ul>" +
			"<li><b>На каком языке вы будете диктовать.</b> Самый важный вопрос: под ответ приложение само подберёт подходящую модель и скачает её в фоне, прогресс виден. Если этот язык отличается от языка окна, тут же появится строка, где можно сменить и язык интерфейса.</li>" +
			"<li><b>Проба.</b> Сочетание клавиш (по умолчанию Ctrl и клавиша Windows; чтобы сменить, нажмите то, что вам удобно держать одной рукой), микрофон с живой полоской уровня и поле, куда можно надиктовать пробную фразу. Если при речи полоска не шевелится, выбран не тот микрофон. Поле оживает, как только модель на месте.</li>" +
			"<li><b>Готово.</b> Переключатель «Запускать вместе с Windows» — и мастер завершён.</li>" +
			"</ul>" +
			"<p class=\"hdim\">Любой шаг можно пропустить и вернуться к нему позже: всё это есть в настройках. Модель докачивается в фоне, даже если вы пошли дальше или завершили мастер раньше, чем она скачалась. Если захотите пройти мастер заново, запустите приложение с добавкой <code>-wizard</code>. При обновлении он больше не появляется.</p>" +
			"<p class=\"wh\" id=\"s-overlay\">Плашка внизу экрана</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hpill\"><span class=\"hdot\"></span><span>Говорите…</span><span class=\"hbars\"><i style=\"height:6px\"></i><i style=\"height:13px\"></i><i style=\"height:9px\"></i><i style=\"height:16px\"></i><i style=\"height:7px\"></i><i style=\"height:12px\"></i></span><span>✕</span></div>" +
			"<div class=\"hcap\">так приложение показывает, что слышит вас</div>" +
			"</div>" +
			"<p>Во время диктовки это единственное, что видно на экране. Плашка маленькая, мышь не перехватывает и работать не мешает — она просто рассказывает, что сейчас происходит с вашей фразой.</p>" +
			"<ul>" +
			"<li><b>«Говорите…»</b> Идёт запись. Столбики рядом дёргаются в такт голосу. Если они лежат неподвижно, вас не слышно, и говорить дальше бессмысленно.</li>" +
			"<li><b>«Распознаю…»</b> Вы отпустили клавиши, работает модель. Обычно секунда-две. Самая первая диктовка после запуска дольше: модель в этот момент загружается в память.</li>" +
			"<li><b>«Перевожу…»</b> Идёт перевод.</li>" +
			"<li><b>«Редактирую: Чистка (1 из 2)»</b> Текст правит вторая модель. Видно, какое именно указание выполняется и сколько их всего.</li>" +
			"<li><b>«Вставлено: 128 симв.»</b> Готово, текст уже в поле. Плашка погаснет сама через пару секунд.</li>" +
			"<li><b>Крестик.</b> Передумали — нажмите его на любом шаге. Запись выбрасывается, в поле ничего не попадёт.</li>" +
			"</ul>" +
			"<p class=\"hdim\">Плашку можно выключить, поставить в любой угол, привязать к курсору или просто перетащить мышкой туда, где она не мешает. Это на вкладке «Управление и поведение».</p>" +
			"<p class=\"wh\" id=\"s-state\">Экран «Состояние»</p>" +
			"<p>Этот экран отвечает на один вопрос: можно ли прямо сейчас диктовать. Если нет — говорит почему и даёт кнопку, которая ведёт туда, где это чинится. Первый блок — «Сводка»: готовность к диктовке, субтитры, версия, память и статистика. Любой переход в окне настроек — кнопка, стрелка или плашка — открывает нужную вкладку и на пару секунд подсвечивает место, куда привёл, так же как поиск по настройкам подсвечивает найденное.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hcard\"><span class=\"hled\"></span><div class=\"ht\"><b>Готово к диктовке</b><span>зажмите и говорите — текст появится там, где курсор</span></div><span class=\"hkey\">ctrl</span><span style=\"color:var(--dim)\">+</span><span class=\"hkey\">win</span></div>" +
			"<div class=\"hcap\">зелёный квадрат означает, что приложение слушает клавиши</div>" +
			"</div>" +
			"<p>Верхняя карточка бывает трёх видов. <b>Зелёная</b> — всё в порядке, рядом напоминание про клавиши. <b>Жёлтая</b> — вы выключили приложение через значок у часов, клавиши не работают, пока не нажмёте «Включить» тут же на карточке. <b>Красная</b> — настройки противоречат друг другу: выбрано распознавание на другом компьютере, а адрес не указан. На красной карточке кнопка «Открыть настройки сервера» ведёт к выбору сервера на вкладке «Система».</p>" +
			"<p>Ниже — то, на что обычно смотрят мельком:</p>" +
			"<ul>" +
			"<li><b>Субтитры.</b> Карточка сразу под верхней: выключены ли субтитры, загружают модель, идут или перезапускаются, с моделью и тем, как приходит текст, их сочетание клавиш, если оно задано, кнопка, которая их запускает или останавливает, и стрелка на вкладку «Субтитры и перевод». Под строкой состояния — переключатели «Перевод» и «Сохранять расшифровку», а также три маленькие карточки расположения, те же, что на вкладке «Субтитры и перевод»: в две строки, в две колонки или только перевод. Пока переключатель «Сохранять расшифровку» включён, услышанное и перевод записываются в текстовые файлы. Он действует сразу, даже когда субтитры уже идут. Кнопка «Запустить вручную» запускает субтитры прямо отсюда; если своего сочетания у них нет, на его месте кнопка «Назначить…», которая его задаёт. Когда субтитры слушают выбранные программы или ещё и микрофон, строка под заголовком называет их — «слушают Zoom Meetings и микрофон», — а когда ни одна выбранная программа не играет звук, говорит, кого субтитры ждут.</li>" +
			"<li><b>Версия.</b> Номер сборки и кнопка «Проверить»: она спрашивает, не вышла ли версия новее. Если вышла, приложение скажет об этом здесь же.</li>" +
			"<li><b>Память.</b> Сколько её свободно, какая модель сейчас в ней сидит и сколько все модели весят на диске. Кнопка «Выгрузить» освобождает память немедленно — например, перед тяжёлой игрой. Следующая диктовка после выгрузки не теряется: запись начинается сразу, модель тем временем загружается, и текст появляется на несколько секунд позже.</li>" +
			"<li><b>Статистика.</b> Карточка под версией и памятью: сколько слов и диктовок сегодня и за выбранный период, сколько времени он сэкономил при вашей скорости набора, а под цифрами — столбики слов за этот период. Период выбирается кнопками в шапке карточки: «Неделя», «Месяц», «Квартал», «Полгода», «Год», «Всё время» и «Свой период»; это тот же выбор, что на вкладке «Статистика», и программа его запоминает. «Свой период» открывает вкладку, где задаются даты. До первой диктовки в карточке одна строка о том, что здесь появится. Стрелка открывает вкладку «Статистика».</li>" +
			"<li><b>Быстрые настройки.</b> Пять карточек с самым ходовым: микрофон, язык, плашка, звук, автозапуск. Показывают, как настроено сейчас, а стрелка ведёт на вкладку, где это меняется. Переключателей здесь намеренно нет, чтобы ничего не задеть мимоходом.</li>" +
			"<li><b>Модели.</b> Что установлено, что работает прямо сейчас, за какие языки отвечает и что просто лежит на диске.</li>" +
			"</ul>" +
			"<p class=\"wh\" id=\"s-system\">Вкладка «Система»</p>" +
			"<p>Внешний вид приложения, его отношения с Windows и несколько служебных кнопок. В обычной жизни сюда заходят раз в год.</p>" +
			"<p class=\"hsub\">Как приложение выглядит</p>" +
			"<p>Три строки: язык интерфейса, дизайн и цвет. На работу они не влияют совсем.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Язык интерфейса</td><td>Язык окна настроек и подписей на плашке. К языку диктовки отношения не имеет: окно может быть русским, а говорить вы будете по-английски.</td></tr>" +
			"<tr><td>Дизайн</td><td>Общий облик. Их семь: «Редактор» (по умолчанию: тёмно-серый с синим), «Fluent» (как в параметрах Windows 11), «Студия» (графит с оранжевым, почти без скруглений), «Мягкий» (светло-сиреневый, округлый), «Документ» (бумага с синим), «Неон» (фиолетовый с градиентом от розового к бирюзовому) и «Терминал» (зелёные буквы на чёрном, скобки вокруг кнопок). Все семь набраны одним шрифтом, IBM Plex Mono. Его выбирают карточкой: в каждой — маленькое окно в этом дизайне и его название, и окно настроек меняется сразу.</td></tr>" +
			"<tr><td>Цвет</td><td>Оттенок только для «Терминала»: зелёный, янтарный, синий, розовый. Тем же цветом будет плашка и значок у часов. У остальных дизайнов цвета свои, и строка прячется.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Запуск и обновления</p>" +
			"<p>Здесь решается, стартует ли приложение вместе с системой и следит ли оно за новыми версиями.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Запускать вместе с Windows</td><td>Приложение поднимется при входе в систему и будет ждать ваших клавиш. Это обычный ярлык в автозагрузке — такой же, какой вы могли бы положить туда сами.</td></tr>" +
			"<tr><td>Проверять при запуске</td><td>Один раз при старте приложение спрашивает, не вышла ли версия новее. Больше в интернет оно не ходит, если не считать скачивания моделей. Выключите — и о новых версиях будете узнавать сами.</td></tr>" +
			"<tr><td>Обновления</td><td>Кнопка «Проверить обновления» проверяет прямо сейчас. Если версия новее, приложение скачает и поставит её поверх: настройки, модели и история останутся на месте.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Служебное</p>" +
			"<p>Три кнопки на случай, когда что-то пошло не так.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Журнал работы</td><td>Кнопка «Открыть лог» открывает файл, куда приложение записывает, что оно делало: какая модель запустилась, сколько заняло распознавание, когда модели выгружались, где случилась ошибка. Причина обычно написана словами, а не кодами. Файл не разрастается — старое затирается новым.</td></tr>" +
			"<tr><td>Перечитать config.json</td><td>Все настройки лежат в одном текстовом файле рядом с приложением. Если вы правили его руками или принесли с другого компьютера, эта кнопка подхватит изменения без перезапуска.</td></tr>" +
			"<tr><td>Сбросить настройки</td><td>Возвращает всё как после установки. Скачанные модели и история остаются на месте — стираются только настройки.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Сервер распознавания</p>" +
			"<p>Речь разбирает отдельная маленькая программа. Обычно она лежит рядом с приложением, запускается сама, и вам про неё думать не нужно. Но её можно поставить и на другой компьютер: например, на домашний, где мощная видеокарта, а диктовать с лёгкого ноутбука. Выбор — отметкой на карточке.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"srccard on\"><h3 class=\"srchead\"><span class=\"hpick on\"></span>На этом компьютере</h3><div class=\"sum\"><div class=\"sumrow\"><span class=\"sumk\">потоки CPU</span><span class=\"sumv\">4</span></div><div class=\"sumrow\"><span class=\"sumk\">автозапуск</span><span class=\"sumv\">включён</span></div><div class=\"sumrow\"><span class=\"sumk\">порт</span><span class=\"sumv\">8910</span></div><div class=\"sumrow\"><span class=\"sumk\">файл</span><span class=\"sumv off\">whisper-server.exe рядом с приложением</span></div></div><div class=\"acts\"><button type=\"button\" class=\"mini\" tabindex=\"-1\">Редактировать</button></div></div>" +
			"<div class=\"hcap\">выбранная карточка подсвечена</div>" +
			"</div>" +
			"<p>Кнопка «Редактировать» открывает окно с четырьмя настройками. Все они со значениями по умолчанию, и почти всегда их можно не трогать.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Потоки CPU</td><td>Сколько ядер процессора отдать распознаванию. Больше ядер — быстрее, но только до какого-то предела: дальше выигрыша нет, а остальные программы начинают подтормаживать.</td></tr>" +
			"<tr><td>Запускать whisper-server автоматически</td><td>Приложение поднимает распознаватель само. Выключать это стоит в единственном случае: если вы запускаете его вручную и не хотите, чтобы приложение вмешивалось.</td></tr>" +
			"<tr><td>Порт</td><td>Номер, по которому приложение разговаривает с распознавателем внутри вашего же компьютера. Наружу он не виден. Менять нужно, только если этот номер заняла другая программа.</td></tr>" +
			"<tr><td>Путь к whisper-server</td><td>Где лежит распознаватель. Заполняется сам. Вписывать своё стоит, только если вы сознательно положили его в другое место: иначе после переноса папки диктовка перестанет запускаться.</td></tr>" +
			"</table>" +
			"<p>У второй карточки настройка одна — адрес компьютера в сети, например <code>http://192.168.1.50:8080</code>. Учтите: в этом варианте записанный голос уходит на ту машину, и по обычному адресу он идёт незашифрованным. Для домашней сети это нормально, через интернет так лучше не работать. Кнопка «Тест соединения» на этой карточке проверяет, отвечает ли тот компьютер.</p>" +
			"<div class=\"hbad\">Если выбрано «на другом компьютере», а адрес не вписан, и при этом ваш язык ведёт Whisper — диктовка работать не будет. Приложение скажет об этом красной карточкой на «Состоянии», красной меткой у «Системы» и строкой внизу окна.</div>" +
			"<p class=\"wh\" id=\"s-library\">Вкладка «Модели»</p>" +
			"<p>Здесь собраны все модели программы: те, что уже на компьютере, и те, что можно скачать. На остальных вкладках модель только выбирают из установленных.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Установленные модели</td><td>Каждая модель — одна строка: название, для чего она сейчас используется, точность и скорость, размер. Модель, которая сидит в памяти, носит плашку «в памяти» и значок выгрузки: у модели распознавания он выгружает распознавание, у модели-редактора — только её. Крестик удаляет модель, но сначала приложение спрашивает, и вопрос говорит, что будет дальше. Модель, которая нигде не используется, просто удаляется. Языки, которые вела модель, переходят на модель «Автоопределения»; если её на компьютере нет, вопрос предупредит, что диктовка на этих языках не заработает, пока вы её не скачаете. Если удаляется модель самого «Автоопределения», оно перейдёт на другую установленную модель, а если другой нет — диктовка не заработает, пока не скачаете новую. Неиспользуемая модель показывает плашку, которая ведёт туда, где её включают.</td></tr>" +
			"<tr><td>Доступные для скачивания модели</td><td>Модели распознавания для диктовки и субтитров, модели перевода субтитров и модель Horizon Punctuation Small, которая находит конец предложения для «Переводить целыми предложениями». У модели перевода видно, сколько памяти видеокарты она занимает и помещается ли в вашу; ту, что не помещается, скачать нельзя. Плашка «Условия использования» открывает условия именно этой модели. Стрелка скачивает модель, крестик отменяет загрузку; скачанная модель переезжает в «Установленные модели».</td></tr>" +
			"<tr><td>Поиск на Hugging Face</td><td>Модели-редакторы для постобработки. Введите название и нажмите Enter или лупу; крестик очищает поиск. Скачанная модель появится среди установленных, а включают её на вкладке «Постобработка».</td></tr>" +
			"<tr><td>Своя модель</td><td>Если у вас есть своя модель распознавания, положите её в папку моделей и перезапустите приложение — она появится в списках для тех языков, которые понимает. Кнопка «Открыть папку» открывает папку моделей; там же показано, какие файлы нужны для Whisper и для sherpa-onnx.</td></tr>" +
			"<tr><td>Выгружать модели при простое</td><td>Если выбранное время — 5, 10, 30 минут или час — не было ни диктовки, ни субтитров, программа выгружает из памяти все загруженные модели: распознавание и модель-редактор. Это то же, что кнопка «Выгрузить» на «Состояние»: следующая диктовка записывается сразу, модель тем временем загружается, и текст появляется на несколько секунд позже. По умолчанию модели не выгружаются.</td></tr>" +
			"<tr><td>Проверить установленные модели</td><td>Сверяет скачанные файлы с эталонными суммами. Пригодится, если связь обрывалась во время загрузки; повреждённую модель нужно удалить и скачать заново.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-mic\">Вкладка «Микрофон»</p>" +
			"<p>Больше половины неудачных диктовок — это не модель и не настройки, а микрофон: слушается не тот или вас почти не слышно. На этой вкладке всё, чтобы проверить это за полминуты.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Микрофон</td><td>Какое устройство слушать. Вариант «системный по умолчанию» означает «то же, что выбрано в Windows» — удобно, если вы то в наушниках, то без них: приложение поедет за системой само.</td></tr>" +
			"<tr><td>Обновить список</td><td>Нужна, если гарнитуру подключили уже после запуска приложения: список перечитается.</td></tr>" +
			"<tr><td>Уровень сигнала</td><td>Живая полоска. Скажите что-нибудь — столбики должны заметно двигаться. Не двигаются: микрофон приглушён в Windows или выбран не тот.</td></tr>" +
			"<tr><td>Проверить микрофон</td><td>Три секунды записи и разбор простыми словами: достаточно ли громко, нет ли перегруза (когда звук «квакает» от слишком близкого микрофона) и слышна ли вообще речь. Запускается кнопкой «Проверка».</td></tr>" +
			"<tr><td>Звуковые сигналы записи</td><td>Короткий звук в начале и в конце записи. Особенно полезно, если плашку вы выключили: тогда хотя бы слышно, что запись пошла.</td></tr>" +
			"<tr><td>Звук сигналов</td><td>Какой именно звук — голос Windows, колокольчик, маримба и ещё несколько. Кнопка рядом проигрывает выбранный, чтобы не гадать по названию.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-hist\">Вкладка «История»</p>" +
			"<p>История — это список того, что вы наговорили. Только текст: голос не сохраняется нигде и никогда. По умолчанию она выключена, и это осознанно — в диктовки часто попадает личное.</p>" +
			"<p>Включить её стоит, если вы хоть раз попадали в такую ситуацию: вставили текст не в то окно и он пропал; нужно повторить длинную фразу; хочется найти, что диктовали вчера, и отправить ещё раз.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hrow\"><label>Сколько хранить</label><span class=\"hnum\"><span class=\"hfld\">7</span><span class=\"hspin\"><i>▲</i><i>▼</i></span></span><span class=\"hfld\">дней</span></div>" +
			"<div class=\"hrow\"><label>Сколько записей хранить</label><span class=\"hnum\"><span class=\"hfld\">200</span><span class=\"hspin\"><i>▲</i><i>▼</i></span></span></div>" +
			"<div class=\"hcap\">срок можно задать в минутах, часах или днях — любым числом</div>" +
			"</div>" +
			"<table class=\"hopt\">" +
			"<tr><td>Хранить историю диктовок</td><td>Главный выключатель. Выключили — новые записи не появляются, а старые стираются.</td></tr>" +
			"<tr><td>Сколько хранить</td><td>Через сколько запись исчезнет сама. Можно поставить пять минут, если история нужна только на случай «вставилось не туда», а можно тридцать дней.</td></tr>" +
			"<tr><td>Сколько записей хранить</td><td>Второй предел, по количеству. Работает вместе с первым: что наступит раньше, то и сработает. При «7 дней и не больше 50» пятьдесят первая запись вытеснит самую старую, даже если неделя ещё не прошла.</td></tr>" +
			"<tr><td>Не записывать из программ</td><td>Список исключений. Всё, что вы диктуете в эти окна — банк, менеджер паролей, рабочий чат, — в историю не попадёт, а сама диктовка будет работать как обычно. Программу можно выбрать из списка открытых окон, не выискивая имя файла. Кнопка «Добавить программу» открывает окно: имя программы можно вписать, например keepass.exe, или выбрать среди тех, что сейчас открыты.</td></tr>" +
			"</table>" +
			"<p>С каждой записью можно сделать четыре вещи. <b>Скопировать</b> — текст ляжет в буфер обмена. <b>Вставить</b> — приложение попросит показать, куда именно: щёлкните по нужному полю в любой программе, и текст встанет туда. <b>Удалить</b> — уберёт одну запись. <b>Найти</b> — поиск идёт и по тексту, и по названию программы. Кнопка «Очистить» стирает всё сразу и поэтому спрашивает подтверждение.</p>" +
			"<p class=\"hdim\">Справа у каждой записи написано, когда она исчезнет: «до 7 сент.», а в последний день эта надпись становится жёлтой.</p>" +
			"<p class=\"wh\" id=\"s-dict\">Вкладка «Управление и поведение»</p>" +
			"<p>Как запускается диктовка и как текст попадает в поле. Сюда заходят, когда что-то работает не так, как хочется: клавиши неудобные, текст не встаёт, Enter нажимается сам.</p>" +
			"<p class=\"hsub\">Клавиши</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Сочетание клавиш</td><td>Нажмите «Изменить» и зажмите то, что вам удобно. Приложение перехватывает это сочетание во всей системе, поэтому не берите занятое — Ctrl+C, например. Реже всего заняты сочетания с клавишей Windows. У языка может быть и своё сочетание — оно назначается на вкладке «Языки».</td></tr>" +
			"<tr><td>Режим</td><td>«Удержание» — пишет, пока клавиши зажаты: отпустили, и фраза пошла в работу. «Фиксация» — первое нажатие включает запись, второе выключает. Второй режим удобен для длинных монологов, когда держать клавиши устаёт рука.</td></tr>" +
			"<tr><td>Остановка по тишине</td><td>Только в режиме «фиксация». Когда вы уже что-то сказали, пауза той длины, что задана в «Пауза до остановки, мс», сама завершает запись, как будто вы снова нажали сочетание клавиш, а на плашке появляется «Остановлено по тишине». До ваших первых слов запись не остановится, так что после нажатия можно спокойно собраться с мыслями; если вы не скажете ничего, запись всё равно закончится по пределу «Максимальная запись, сек». Если включено «Нажимать Enter после вставки (автоотправка)», пауза отправит сообщение, поэтому выберите паузу подлиннее.</td></tr>" +
			"<tr><td>Минимальная запись, мс</td><td>Насколько короткое нажатие считать случайным. Задели клавиши на долю секунды — приложение промолчит, вместо того чтобы вставлять обрывок слова.</td></tr>" +
			"<tr><td>Максимальная запись, сек</td><td>Страховка от забытой клавиши: запись оборвётся сама и не будет писать в пустоту полчаса.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Как вставляется текст</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Нажимать Enter после вставки</td><td>Текст не просто вставится, а сразу отправится: сообщение уйдёт, поиск выполнится. В мессенджере это экономит движение, в письме или документе — почти наверняка помешает.</td></tr>" +
			"<tr><td>Восстанавливать буфер обмена после вставки</td><td>Вставка идёт через буфер обмена, и приложение кладёт обратно то, что там лежало: картинку, файл, скопированный кусок текста. Оставьте включённым, если часто копируете что-то и не хотите это терять.</td></tr>" +
			"<tr><td>Вставлять посимвольно, а не через буфер</td><td>Вместо вставки одним куском приложение наберёт текст, как будто вы печатаете. Это медленнее, зато выручает там, где вставка из буфера запрещена: некоторые банковские формы, терминалы, старые программы.</td></tr>" +
			"<tr><td>Задержка перед вставкой</td><td>Небольшая пауза перед тем, как отдать текст окну. Нужна редко: бывает, программа не успевает принять текст, и начало фразы теряется.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Плашка на экране</p>" +
			"<p>Здесь решается, показывать ли её вообще и где именно.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Показывать плашку</td><td>Выключите, если она мешает или вам хватает звуковых сигналов.</td></tr>" +
			"<tr><td>Где показывать плашку</td><td>Схема экрана с девятью местами: щёлкните по тому углу, где плашка не будет мешать.</td></tr>" +
			"<tr><td>У курсора</td><td>Плашка появляется рядом с тем местом, куда вы диктуете. Если программа не сообщает, где курсор, — рядом с указателем мыши.</td></tr>" +
			"<tr><td>Своё место</td><td>Плашку можно просто перетащить мышью, и она запомнит точку.</td></tr>" +
			"<tr><td>Экран</td><td>На каком мониторе показывать, если их несколько.</td></tr>" +
			"<tr><td>Показывать распознанный текст</td><td>После вставки на плашке видно саму фразу, а не число символов. Удобно для проверки, но фразу увидит любой, кто смотрит на ваш экран.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-models\">Вкладка «Языки»</p>" +
			"<p>Здесь вы говорите, на каком языке будете диктовать, а приложение решает, чем это распознавать. Моделей несколько: одни быстрые, другие точные, третьи знают редкие языки.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Язык исходной речи</td><td>Язык, на котором вы говорите. Если языков несколько, поставьте «Автоопределение»: модель разберётся сама, хотя чуть медленнее и чуть менее точно, чем когда язык назван прямо.</td></tr>" +
			"<tr><td>Какая модель какому языку</td><td>Щёлкните по языку — раскроется список установленных моделей, которые его знают, с оценкой скорости, точности и памяти. Если рекомендованная модель ещё не скачана, она стоит последней: включите её, и приложение предложит её скачать. Остальные модели скачиваются на вкладке «Модели». Так можно оставить для русского быструю модель, а для английского выбрать точную. Отдельная строка «Автоопределение» — общая: её модель обслуживает все языки, которым своя не выбрана, и они стоят в списке серыми. Она же разбирает, на каком языке говорят, когда язык исходной речи не задан.</td></tr>" +
			"<tr><td>Своё сочетание</td><td>Внутри раскрытого языка есть место для его собственного сочетания клавиш. Удерживайте его — и диктовка идёт на этом языке его моделью, заменами и правилами, что бы ни стояло в языке исходной речи; основное сочетание по-прежнему использует язык, выбранный выше. Так английский диктуют одним сочетанием, а родной язык другим, не заходя в настройки. Пока идёт запись, плашка показывает код языка. Сочетание не может повторять основное или сочетание другого языка.</td></tr>" +
			"</table>" +
			"<div class=\"hshot\">" +
			"<div class=\"hrow\"><label>Русский<span class=\"hs\">GigaAM v3 · точность 5 из 5 · скорость 5 из 5 · 232 МБ</span></label><span class=\"hchip\"><i></i>активна</span></div>" +
			"<div class=\"hrow\"><label>English<span class=\"hs\">как Автоопределение · Nemotron 3.5</span></label><button class=\"hbtn\">Выбрать</button></div>" +
			"<div class=\"hcap\">видно, кто ведёт язык и чего это стоит по скорости и месту на диске</div>" +
			"</div>" +
			"<p class=\"hsub\">Перевод</p>" +
			"<p>Некоторые модели умеют не просто расшифровать речь, а сразу перевести её: вы говорите по-русски, в поле встаёт английский текст. Переводит Whisper: на английский — своей штатной задачей перевода, на остальные языки — тем, что ей называют язык результата как язык речи; на дальних парах качество неровное. Если выбранная модель переводить не умеет, рядом с переключателем появится оранжевая строка: при установленном Whisper плашка предложит перевести им, иначе текст останется на языке исходной речи.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Изменить язык текстового вывода</td><td>Включает перевод.</td></tr>" +
			"<tr><td>Язык текстового вывода по умолчанию</td><td>На какой язык переводить, если вы не выбрали другой прямо во время диктовки.</td></tr>" +
			"<tr><td>Спрашивать язык текстового вывода</td><td>Можно не спрашивать и всегда переводить на язык по умолчанию. Можно спрашивать каждый раз: после диктовки на плашке появятся кнопки с языками. А можно спрашивать с таймаутом — те же кнопки, но если вы не успели нажать, возьмётся язык по умолчанию. Строка «Таймаут, сек» — сколько секунд плашка ждёт выбора, прежде чем взять язык по умолчанию.</td></tr>" +
			"<tr><td>Языки в диалоге</td><td>Какие языки показывать этими кнопками. Оставьте два-три, которыми правда пользуетесь, иначе выбирать будет дольше, чем говорить.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-rules\">Вкладка «Правила»</p>" +
			"<p>Три списка, которые правят текст автоматически, ещё до того, как он попадёт в окно. Все три необязательные: без них приложение прекрасно работает.</p>" +
			"<p class=\"hsub\">Пунктуация и заглавные</p>" +
			"<p>Откуда в тексте берутся точки, запятые и большие буквы. Вариантов три: <b>из модели</b> — как услышала, так и расставила, быстро и обычно достаточно; <b>моделью-редактором</b> — знаки наводит вторая модель, аккуратнее, но каждая диктовка становится на несколько секунд длиннее; <b>убирать</b> — текст сплошной строкой без знаков, это нужно редко, например для строки поиска.</p>" +
			"<p class=\"hsub\">Словарь</p>" +
			"<p>Список слов, которых модель обычно не знает: фамилии, названия компаний, профессиональные термины. Это не приказ «пиши так», а подсказка: услышав что-то похожее, модель охотнее выберет ваш вариант.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hchips\"><span class=\"hchip\">GitHub</span><span class=\"hchip\">Docker</span><span class=\"hchip\">Kubernetes</span><span class=\"hchip\">HoldToType</span></div>" +
			"<div class=\"hcap\">слова добавляются по одному и живут отдельными карточками</div>" +
			"</div>" +
			"<p class=\"hdim\">Словарь читают только модели Whisper. Nemotron, Parakeet, GigaAM и остальные модели подсказок не принимают вовсе: для них инструмент — список замен ниже. Стандартный набор слов меняется вместе с языком, пока вы не впишете своё.</p>" +
			"<p class=\"hsub\">Замены после распознавания</p>" +
			"<p>Тоже список слов, но работает иначе: это уже не подсказка, а гарантия. Что встретилось слева — станет тем, что справа. У каждой замены три переключателя: <b>только целые слова</b> (тогда «код» не тронет «кодировку» — обычно это и нужно), <b>учитывать регистр</b> (тогда «Го» и «го» считаются разными) и <b>язык</b> (замена сработает только когда вы диктуете на нём).</p>" +
			"<p class=\"hsub\">Голосовые команды</p>" +
			"<p>Фразы, которые не попадают в текст, а выполняют действие. Перенос строки, новый абзац и своя команда находятся целыми словами в любом месте фразы. Отмена и команды оформления работают только в конце диктовки, стирание — только если сказано отдельно. Команда оформления, сказанная отдельно, применяется к следующей диктовке, и плашка показывает «Следующая фраза: …».</p>" +
			"<ul>" +
			"<li><b>«новая строка»</b> — перевести строку;</li>" +
			"<li><b>«новый абзац»</b> — оставить пустую строку между абзацами;</li>" +
			"<li><b>«отмена»</b> — выбросить фразу и ничего не вставлять;</li>" +
			"<li><b>«удали это»</b> — стереть то, что программа вставила последним;</li>" +
			"<li><b>«как заголовок»</b> — поставить перед фразой знак, по умолчанию #, а после неё пустую строку;</li>" +
			"<li><b>«как список»</b> — разбить фразу по запятым, точкам с запятой и союзу «и» на строки с дефисом в начале;</li>" +
			"<li><b>«с большой буквы»</b> — начать фразу с заглавной буквы;</li>" +
			"<li><b>«в кавычках»</b> — взять фразу в кавычки;</li>" +
			"<li><b>«без точки»</b> — убрать точку в конце;</li>" +
			"<li><b>своя команда</b> — вставить заготовку: подпись, адрес, дежурный ответ.</li>" +
			"</ul>" +
			"<p>Стирание убирает только то, что последним вставила сама программа, и только если с тех пор ничего не печатали и не щёлкали, окно то же, в тексте не было переносов строк, он не ушёл по Enter и прошло не больше пяти минут. Текст, который уже был в окне, не трогается никогда.</p>" +
			"<p class=\"hdim\">Кнопка «Добавить слово» открывает поле, куда можно вписать сразу несколько слов через запятую; слова, которые уже есть в словаре, пропускаются. «Добавить замену» открывает окно, где пишут, что слышится и что должно получиться, и выбирают три переключателя. «Добавить команду» открывает окно с фразой, действием из списка и, для своей команды, текстом, который она вставит.</p>" +
			"<p class=\"wh\" id=\"s-post\">Вкладка «Постобработка»</p>" +
			"<p>Постобработка — это вторая модель, которая переписывает распознанный текст по вашему указанию. Например: «убери слова-паразиты и повторы», «сделай из этого деловое письмо», «переведи в список». Указание пишется обычными словами и называется промптом.</p>" +
			"<p>По умолчанию она выключена, и вот почему: это единственный шаг, который заметно замедляет диктовку. Вместо секунды-двух вставка займёт несколько секунд, а на слабой машине и десяток.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Включить постобработку</td><td>Главный выключатель. Пока он выключен, остальное на вкладке не работает, и текст вставляется таким, как его распознали.</td></tr>" +
			"<tr><td>Модель · Локальная</td><td>Редактор, который работает на вашем компьютере. Никуда ничего не уходит, но нужна память: такие модели весят от гигабайта. Модель выбирается списком из установленных; найти и скачать другую, а ненужную удалить можно на вкладке «Модели».</td></tr>" +
			"<tr><td>Модель · Внешний сервер</td><td>Вместо своей модели текст отправляется в чужой сервис — OpenAI, Groq или ваш собственный сервер. Быстрее и умнее, но текст покидает компьютер. Ключ доступа хранится зашифрованным, а кнопка «Тест соединения» проверяет, что адрес и ключ рабочие. Кнопка «Настроить» открывает окно с адресом, моделью и ключом, а «Очистить» стирает их.</td></tr>" +
			"<tr><td>Промпты</td><td>Ваши указания редактору. Отмеченные применяются по очереди сверху вниз: сначала, скажем, чистка, потом деловой стиль. Если не отмечено ничего, постобработка не делает ничего — приложение предупредит об этом жёлтой строкой. Кнопка «Добавить» открывает окно, где пишут название нового промпта и его текст.</td></tr>" +
			"</table>" +
			"<div class=\"hwarn\">Голос на внешний сервер не уходит никогда — только распознанный текст. Но и он уходит, так что включайте это осознанно.</div>" +
			"<p>У каждого промпта есть <b>название</b> (по нему он виден на плашке во время работы), <b>текст указания</b> обычными словами, необязательное <b>своё сочетание клавиш</b> — диктовка им прогонит фразу только через этот промпт, минуя остальные, — и <b>проверка</b>: поле, где можно вписать фразу и посмотреть, что получится, ничего не диктуя.</p>" +
			"<p class=\"wh\" id=\"s-subs\">Вкладка «Субтитры и перевод»</p>" +
			"<p>Субтитры записывают то, что звучит на компьютере, — звонок, видео, лекцию — и показывают слова в небольшом окне поверх остальных окон. Это то же распознавание, что и для диктовки, только звук берётся из динамиков, а не с микрофона, и диктовка работает, пока идут субтитры. Звуки самого приложения не записываются.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"lays\"><div class=\"srccard lay on\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"188.50\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"30.35\" width=\"91.83\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"40.83\" width=\"217.49\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"51.30\" width=\"145.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"2.92\" y=\"38.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"116.50\" y=\"36.50\" width=\"18\" height=\"4\" rx=\"2\" style=\"fill:var(--bg);stroke:var(--dim);stroke-width:1\"/></svg><span class=\"srchead\"><span class=\"hpick on\"></span>в две строки</span></div><div class=\"srccard lay\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"107.33\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"30.35\" width=\"77.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"40.83\" width=\"97.99\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"51.30\" width=\"58.33\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"130.67\" y=\"19.87\" width=\"92.53\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"30.35\" width=\"108.72\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"40.83\" width=\"69.40\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"51.30\" width=\"83.28\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"126.00\" y=\"15.00\" width=\"1.00\" height=\"42.08\" style=\"fill:var(--line)\"/><rect x=\"124.50\" y=\"28.59\" width=\"4\" height=\"18\" rx=\"2\" style=\"fill:var(--bg);stroke:var(--dim);stroke-width:1\"/></svg><span class=\"srchead\"><span class=\"hpick\"></span>в две колонки</span></div><div class=\"srccard lay\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"217.49\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"30.35\" width=\"174.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"40.83\" width=\"203.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"51.30\" width=\"145.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/></svg><span class=\"srchead\"><span class=\"hpick\"></span>только перевод</span></div></div>" +
			"<div class=\"hcap\">окно субтитров с переводом: в две строки, в две колонки и только перевод</div>" +
			"</div>" +
			"<table class=\"hopt\">" +
			"<tr><td>Запустить субтитры</td><td>Запускает и останавливает их. Строка рядом говорит, что происходит: выключено, загружается модель, идёт прослушивание или распознавание перезапускается. То же делают меню в трее, своё сочетание клавиш и крестик на окне.</td></tr>" +
			"<tr><td>Сочетание клавиш</td><td>Запускает и останавливает субтитры из любого окна. Диктовку оно не начинает и не может повторять другое сочетание.</td></tr>" +
			"<tr><td>Что слушать</td><td>«Весь звук компьютера» — субтитры слышат всё, что играет компьютер, как раньше. «Выбранные программы» — только программы, которые вы включите в списке «Программы со звуком», например звонок без музыки и уведомлений. В списке программы, у которых сейчас есть звук, и выбранные раньше, даже если они не запущены; у каждой её значок, состояние — «играет звук», «молчит» или «не запущена» — и полоска уровня: яркая у включённых, тусклая у тех, что звучат, но субтитрам не слышны. Включить можно сразу несколько программ, «Обновить» перечитывает список. Программа выбирается целиком, со всеми своими процессами, поэтому одну вкладку браузера не отделить. Программа, запущенная из выбранной, может быть слышна вместе с ней: Windows отдаёт звук программы вместе со звуком программ, которые она запустила. Если ни одна включённая программа не играет звук и микрофон выключен, субтитры ждут и говорят об этом, а не переходят сами на весь звук; программы, которые начали или перестали звучать, подхватываются без перезапуска. Если Windows не умеет отдавать звук одной программы, эта карточка недоступна и субтитры слушают весь звук.</td></tr>" +
			"<tr><td>Слышать и мой микрофон</td><td>Добавляет к выбранному звуку микрофон, выбранный для диктовки; сама диктовка работает как обычно. Ваша речь идёт туда же, куда остальные субтитры: в окно субтитров, в перевод — в том числе на внешний сервер перевода, если выбран он, — и в расшифровку, если она сохраняется. Нужны наушники, иначе микрофон услышит собеседников второй раз. Если микрофон не открылся, субтитры идут без него, а журнал пишет почему. Пока микрофон слышен, субтитры не ждут молчащих программ: строка под их заголовком говорит, что слушают микрофон, а выбранные программы пока молчат.</td></tr>" +
			"<tr><td>Язык речи</td><td>Язык того, что вы слушаете, отдельно от языка диктовки. Модель — та, что этому языку дана на вкладке «Языки». Потоковая модель пишет слова по ходу речи, остальные — каждую фразу после её конца. Модели Whisper на процессоре нужно много секунд на фразу, и её текст сильно отстаёт от речи; накопившиеся фразы уходят к ней вместе и выходят одной строкой. Если модель этого языка не установлена или будет сильно отставать, рядом появляется кнопка «Открыть «Языки»».</td></tr>" +
			"<tr><td>Перевод</td><td>Переключатель в заголовке включает перевод, «Язык перевода» выбирает, на какой язык. С переводом окно делится на две части: сверху тусклым цветом то, что было сказано, снизу перевод; границу между ними можно тянуть мышью, а «Строк текста» тогда считается для каждой части. Заголовок окна говорит «Перевод» и языки, например EN → RU. Речь режется на фразы прямо по ходу, и каждая фраза сразу уходит на перевод; переводчик получает вместе с ней предыдущие фразы, так что предложение, разрезанное на части, переводится связно. Фраза, которую не удалось перевести, показывается так, как была услышана. Если перевод включён, но переводить нечем, под заголовком «Перевод» появляется строка, которая говорит почему, — это единственное место на вкладке, где сказано, что окно показывает текст без перевода. Перевод сохраняется отдельным файлом рядом с расшифровкой. Переводчика выбирают в блоке «Переводчик» ниже, одной из трёх карточек; сама программа его не меняет.</td></tr>" +
			"<tr><td>Переводить целыми предложениями</td><td>Режет речь для перевода не по паузам, а по концам предложений: небольшая модель пунктуации на процессоре по смыслу находит, где кончилось предложение, и переводчик получает его целиком, поэтому перевод приходит чуть позже. Если предложение тянется дольше восьми секунд, «Качественный» переводчик и внешний сервер сначала показывают черновой перевод уже сказанного, а когда предложение кончится, его заменяет перевод всего предложения; в расшифровку попадает только он. Для этого нужна модель Horizon Punctuation Small, 289 МБ. Пока её нет, в строке написано «Модели для этого ещё нет.» и есть кнопка, которая скачивает модель и после загрузки сама включает настройку; во время загрузки видны проценты и крестик, который её отменяет. Удаляют модель на вкладке «Модели». Без модели или если она перестала отвечать речь режется по паузам, как раньше.</td></tr>" +
			"<tr><td>Качественный</td><td>Модель перевода на видеокарте: переводит лучше всех, фраза за фразой, через мгновение после речи. Тему разговора и его термины переводчик определяет сам — по тому, что уже прозвучало, — и держит термины одинаковыми весь разговор. Под этим в карточке — скачанные модели перевода, такими же карточками, как модели на вкладке «Языки»: название, шкалы точности и скорости, сколько памяти видеокарты нужно и сколько модель занимает на диске. Переводит та, у которой включён переключатель; чтобы сменить модель, включите другую. Рекомендуем Gemma 4 E4B: она точнее с терминами. Модель, которая не помещается в видеокарту или ещё скачивается, выбрать нельзя: в её карточке сказано почему или видны проценты и крестик, который отменяет загрузку. Свой файл .gguf из папки models тоже есть в списке, но он не проверен, и перевод с ним может не получиться. Другие модели скачивают и удаляют на вкладке «Модели», туда ведёт плашка под списком. Если моделей ещё нет, карточка предлагает скачать рекомендуемую, а если она не поместится в вашу видеокарту — пишет почему и скачать не предлагает. Модель загружается на видеокарту, когда начинаются субтитры, и уходит с неё, когда они заканчиваются; если сменить модель посреди субтитров, загрузится новая, а фразы подождут её.</td></tr>" +
			"<tr><td>Быстрый</td><td>Лёгкий движок перевода на процессоре: фраза занимает сотые доли секунды, а перевод дословнее, чем у модели. Ему нужны языковые пакеты, примерно по 35 МБ. Строка «языковые пакеты» показывает добавленные пары, например English → Русский; «Добавить пакет» открывает список пар на текущий язык перевода с размером того, что ещё нужно скачать, и щелчок по паре начинает загрузку. Пакеты есть только с английским, поэтому остальные пары переводятся в два шага, через английский, и им нужны оба пакета; общий пакет скачивается один раз. Крестик у пары отменяет загрузку или, вторым щелчком, удаляет пару вместе с пакетами, которые не нужны другим парам. Когда язык речи определяется автоматически, его узнают по первым словам, и переводится речь, для которой есть пакет.</td></tr>" +
			"<tr><td>Внешний сервер</td><td>Тот же сервер, что на вкладке «Постобработка»: OpenAI, Groq, свой vLLM — любой с совместимым API. Он настраивается и проверяется в этой карточке так же, как там, и изменение в одном месте видно в другом; настройка здесь не включает сервер для постобработки. Каждая законченная фраза субтитров отправляется на этот сервер, звук не уходит никогда. Кнопки «Тест соединения», «Очистить» и «Настроить» работают так же, как на вкладке «Постобработка».</td></tr>" +
			"<tr><td>Окно субтитров</td><td>Где оно стоит, какого оно размера и насколько крупные буквы. «Расположение» ставит две части окна с переводом одну над другой — «в две строки» — или рядом, «в две колонки»: слева услышанное, справа перевод; границу между колонками тоже можно тянуть мышью, а каждая колонка занимает всю высоту окна, поэтому строк в ней вдвое больше. Без перевода карточки ни на что не влияют. Третья карточка, «только перевод», убирает услышанное: окно не делится, в нём один перевод, а расшифровка пишется как раньше. «Размер текста» выбирается одной из трёх плиток с буквами; рядом написано, какой размер выбран. Место выбирается на картинке экрана так же, как для плашки диктовки: щелчок по одному из девяти мест ставит окно туда, а со «Своим местом» его можно поставить куда угодно, перетащив отметку на картинке или само окно; при нескольких мониторах можно выбрать экран. Размер меняется мышью за края и углы окна; высота встаёт на целое число строк, а ширина и число строк запоминаются для каждого разрешения экрана. «Строк текста» действует там, где размер ещё не задан, а «Вернуть размер» забывает заданные. Колесо мыши над окном листает текст назад по три строки; пока вы читаете старое, новый текст его не сдвигает, а отметка «к последнему ↓» в заголовке возвращает к текущей речи. На вкладке это строки: «Размер окна» — размер и его сброс, «Своё место» — место где угодно, «Где показывать окно» — место на картинке экрана, «Экран» — монитор.</td></tr>" +
			"<tr><td>Сохранять расшифровку</td><td>Каждый запуск пишет текстовый файл в папку transcripts рядом с программой: первая строка с датой, языком и моделью, затем каждая готовая строка со временем, когда она началась. Пока первая строка не готова, ничего не пишется. Когда перевод включён, в имени файла расшифровки стоят original и код языка речи, а рядом появляется второй файл, с translation и кодом языка перевода, например 2026-11-12_10-18-29_original_EN.txt и 2026-11-12_10-18-29_translation_RU.txt. Строка «Папка расшифровок» показывает, где они лежат, а кнопка «Открыть папку» открывает эту папку.</td></tr>" +
			"</table>" +
			"<div class=\"hwarn\">Собеседники должны знать, что их речь записывается текстом.</div>" +
			"<p class=\"wh\" id=\"s-meet\">Вкладка «Встречи»</p>" +
			"<p>Встреча — это разговор, который субтитры сохранили в файл: звонок, лекция или видео длиннее минуты. Вкладка показывает их все, от новых к старым, и поиск у заголовка списка ищет не только в сводках, но и в самих разговорах. Нажмите на карточку, и встреча откроется; стрелка слева от названия, Esc или нажатие на «Встречи» в меню возвращают к списку.</p>" +
			"<p>Для любой встречи можно получить сводку: что обсудили, что решили и что нужно сделать. Настройки сводки стоят под списком, в блоке «Сводка».</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Сделать сводку</td><td>Кнопка на карточке встречи и внутри неё. Если модели ещё нет, программа спросит, скачать ли её, и напишет сводку, когда модель будет готова. Несколько встреч встают в очередь, крестик рядом с ходом работы останавливает её.</td></tr>" +
			"<tr><td>Делать сводку сразу после встречи</td><td>Когда вы останавливаете субтитры, сводка пишется сама, если разговор шёл дольше пяти минут. Выключено, пока вы не включите.</td></tr>" +
			"<tr><td>Язык сводки</td><td>На каком языке писать, на каком бы ни говорили. Уже готовые сводки от этого не меняются.</td></tr>" +
			"<tr><td>Коротко · Решили · Сделать · Вопросы без ответа · О чём говорили</td><td>Разделы сводки; пустых разделов нет. Слева от пункта — время, когда об этом говорили: нажмите на пункт, и в разговоре откроется это место.</td></tr>" +
			"<tr><td>Разговор</td><td>Весь текст встречи со временем. Если субтитры переводились, переключатель показывает перевод или оригинал. Стрелка рядом — «Открыть файл расшифровки».</td></tr>" +
			"<tr><td>Скопировать</td><td>Кладёт сводку текстом в буфер обмена, чтобы вставить её в письмо или чат.</td></tr>" +
			"<tr><td>Сделать заново</td><td>Пишет сводку ещё раз и заменяет прежнюю.</td></tr>" +
			"<tr><td>Удалить встречу</td><td>Убирает расшифровку, перевод и сводку в корзину Windows. На флешке и на сетевом диске корзины нет, там файлы удаляются насовсем, и вопрос об этом предупреждает.</td></tr>" +
			"</table>" +
			"<p>Сводка может ошибаться: модель путает, кто что предложил и что решили в конце. Поэтому у пунктов стоит время — важное проверяйте по разговору. Кто говорит, программа не знает: исполнитель у задачи стоит, только когда имя прозвучало вслух.</p>" +
			"<p>Сводку пишет модель Gemma 4 E4B на вашей видеокарте, нужны 4 ГБ её памяти. Без такой карты встречи всё равно открываются, ищутся и удаляются, только сводок нет. Если субтитры переводит ваш сервер, сводку пишет он: видеокарта не нужна, но текст разговора уходит на него. Субтитры важнее: пока им нужна видеокарта, сводка ждёт, а начатая уступает место и потом пишется с начала.</p>" +
			"<p>Готовая сводка — текстовый файл в папке transcripts рядом с расшифровкой, со словом summary в имени.</p>" +
			"<p class=\"wh\" id=\"s-stats\">Вкладка «Статистика»</p>" +
			"<p>Сколько вы надиктовали и сколько времени это сэкономило. Программа хранит только числа по дням: диктовки, слова, секунды речи, языки, программы, модели и время субтитров; текста диктовок здесь нет. Статистика ведётся всегда, даже когда история выключена. Слова, надиктованные в программы из списка «Не записывать из программ» на вкладке «История», считаются, но попадают в «Другие», а не под именем программы.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Итоги</td><td>Период выбирается кнопками «Неделя», «Месяц», «Квартал», «Полгода» и «Год» — последние 7, 30, 90, 180 и 365 дней по сегодня, — «Всё время» и «Свой период»; рядом написаны его даты. Для своего периода появляются поля «с» и «по»: щелчок открывает календарь, выбрать можно любой день от первого дня статистики до сегодня, а если начало окажется позже конца, программа поменяет их местами. Выбор общий с карточкой на «Состоянии» и запоминается. Три числа: сколько было диктовок, сколько в них слов и сколько минут вы говорили. «Сэкономлено» — сколько заняло бы набрать эти слова минус сколько вы говорили, в целых минутах; строка рядом показывает обе части.</td></tr>" +
			"<tr><td>Если печатать</td><td>Ваша скорость набора, от 10 до 150 слов в минуту, по умолчанию 40. От неё зависит только «Сэкономлено» на этой вкладке и на «Состоянии». Если набор выходит не дольше речи, сэкономлено 0, и строка так и скажет.</td></tr>" +
			"<tr><td>По дням</td><td>Столбики слов за период: до 31 дня — по дням, до полугода — по неделям с понедельника по воскресенье, дольше и за всё время — по месяцам; название блока говорит, что сейчас на столбиках. Текущий день, неделя или месяц выделены. Наведите на столбик, чтобы увидеть даты и число.</td></tr>" +
			"<tr><td>Языки</td><td>На каких языках вы диктовали: доля слов и сколько их. Когда язык определяется автоматически, программа узнаёт его по словам самой диктовки, а если не узнала, пишет «Автоопределение».</td></tr>" +
			"<tr><td>Программы</td><td>Куда вставлялся текст: пять программ с наибольшей долей слов, под названиями, которые дают себе сами программы, например Google Chrome, а остальное — строкой «Другие».</td></tr>" +
			"<tr><td>Скорость</td><td>Сколько в среднем проходит от того, как вы отпустили клавиши, до вставки текста, отдельно для каждой модели распознавания, и сколько диктовок она распознала.</td></tr>" +
			"<tr><td>Субтитры</td><td>Сколько времени субтитры слушали звук и сколько из него переводили, а ниже — перевод по парам языков. Блок появляется, если за период субтитры были.</td></tr>" +
			"<tr><td>Сбросить статистику</td><td>Стирает все числа за все дни. Перед этим программа спрашивает подтверждение.</td></tr>" +
			"</table>" +
			"<p class=\"hdim\">До первой диктовки вкладка показывает, что здесь появится, и сочетание клавиш, которым диктовать.</p>" +
			"<p class=\"wh\" id=\"s-about\">«О программе» и «Контакты»</p>" +
			"<p>На вкладке «О программе» — короткий рассказ, что это и как устроено, и список всех чужих библиотек, из которых собрано приложение, с их лицензиями. Названия кликабельны и ведут на страницы этих проектов. Там же ссылка на репозиторий, где лежат исходный код и все версии.</p>" +
			"<p>«Контакты» — три карточки: почта, репозиторий и страница для ошибок и идей. В каждой сказано, для чего она, и написан адрес — его можно выделить и скопировать. Внизу одна кнопка: «Написать» откроет вашу почтовую программу с уже заполненным получателем, «Открыть» — репозиторий в браузере, «Сообщить» — страницу ошибок и идей. Значок рядом с адресом почты копирует адрес.</p>" +
			"<p class=\"wh\" id=\"s-files\">Что лежит в папке приложения</p>" +
			"<p>Приложение портативное: всё его хозяйство лежит в одной папке и никуда больше не расползается.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>config.json</td><td>Все ваши настройки одним текстовым файлом. Его можно скопировать на другой компьютер, чтобы не настраивать заново.</td></tr>" +
			"<tr><td>holdtotype.log</td><td>Журнал работы. Первое, куда стоит заглянуть, если приложение ведёт себя странно.</td></tr>" +
			"<tr><td>holdtotype-history.json</td><td>История диктовок, если вы её включили. Обычный текст: при желании файл можно просто удалить.</td></tr>" +
			"<tr><td>holdtotype-stats.json</td><td>Статистика: числа по дням, без текста; удалите файл, чтобы начать заново.</td></tr>" +
			"<tr><td>models</td><td>Папка со скачанными моделями — самая тяжёлая часть, несколько гигабайт: модели распознавания, модели-редакторы, модель перевода субтитров, а в папке models/fast — языковые пакеты «Быстрого» переводчика. Её тоже можно перенести на другой компьютер, чтобы не качать заново.</td></tr>" +
			"<tr><td>transcripts</td><td>Расшифровки субтитров, по текстовому файлу на запуск, переводы к ним, когда перевод включён, и сводки встреч, со словом summary в имени. Это ваши документы: программа удаления стирает их, только если вы попросите удалить и настройки с данными.</td></tr>" +
			"<tr><td>whisper-server, sherpa-server, llama-server, fast-translator</td><td>Маленькие программы, которые запускают модели: whisper-server и sherpa-server с sherpa-online-server — распознавание, llama-server — модель-редактор, llama-server-gpu — модель перевода на видеокарте, fast-translator — «Быстрый» переводчик. Без них модель — просто файл, читать его нечем.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-privacy\">Что уходит в интернет, а что нет</p>" +
			"<ul>" +
			"<li><b>Голос</b> не сохраняется и не отправляется — если вы сами не включили распознавание на другом компьютере.</li>" +
			"<li><b>Субтитры</b> распознаются здесь же, как диктовка, а расшифровка остаётся в папке transcripts; при распознавании на другом компьютере фразы уходят на тот сервер; при переводе внешним сервером на него уходит каждая законченная фраза.</li>" +
			"<li><b>Текст</b> не покидает машину — если вы сами не включили внешний сервер постобработки.</li>" +
			"<li><b>История</b> лежит файлом рядом с приложением и чистится по вашему сроку.</li>" +
			"<li><b>Сеть</b> нужна, чтобы скачать модель, модель перевода или языковой пакет, искать модели на Hugging Face и проверить обновление. Проверку можно выключить.</li>" +
			"<li><b>Ключ</b> от внешнего сервиса хранится зашифрованным средствами Windows и никогда не попадает в журнал.</li>" +
			"</ul>" +
			"<p class=\"wh\" id=\"s-trouble\">Если что-то пошло не так</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Текст не появляется в поле</td><td>Программа не принимает вставку из буфера. Включите «Вставлять посимвольно» на вкладке «Управление и поведение» или добавьте небольшую задержку перед вставкой.</td></tr>" +
			"<tr><td>Диктовка не запускается</td><td>Сочетание клавиш занято другой программой. Задайте другое — лучше с клавишей Windows, их занимают реже.</td></tr>" +
			"<tr><td>Записалась тишина</td><td>Микрофон не тот или приглушён. Откройте вкладку «Микрофон», посмотрите на полоску уровня и нажмите «Проверить микрофон».</td></tr>" +
			"<tr><td>Первая диктовка пришла позже обычного</td><td>Модель загружается в память при первом обращении после запуска, а также после выгрузки — кнопкой «Выгрузить», значком в строке модели или настройкой «Выгружать модели при простое». Запись при этом начинается сразу, и текст появится, как только модель загрузится. Если задержка мешает, поставьте «Выгружать модели при простое» на вкладке «Модели» на «не выгружать».</td></tr>" +
			"<tr><td>Модель не установлена</td><td>«Состояние» и строка внизу окна говорят, для какого языка нет модели. Скачайте её на вкладке «Модели» или выберите для этого языка другую установленную модель на вкладке «Языки».</td></tr>" +
			"<tr><td>Перевод субтитров не идёт</td><td>Под заголовком «Перевод» на вкладке «Субтитры и перевод» одна строка говорит почему: модель перевода или языковой пакет не скачаны или ещё скачиваются, внешний сервер не настроен или язык перевода совпадает с языком речи. Скачайте недостающее, настройте сервер или выберите другого переводчика; сама программа переводчика не меняет. Помните, что «Внешний сервер» отправляет каждую распознанную фразу на свой адрес.</td></tr>" +
			"<tr><td>Написано «Распознавание недоступно»</td><td>Выбрано распознавание на другом компьютере, а адрес не задан. Впишите адрес или вернитесь к варианту «на этом компьютере».</td></tr>" +
			"<tr><td>Постобработка ничего не меняет</td><td>Не отмечен ни один промпт, не выбрана модель или внешний сервер не отвечает. Причина написана на самой вкладке, рядом с выключателем.</td></tr>" +
			"<tr><td>Текст странный, слова заменены</td><td>Загляните в «Правила»: скорее всего сработала замена или голосовая команда.</td></tr>" +
			"<tr><td>Ничего из перечисленного</td><td>«Система» → «Открыть лог». Приложение пишет о себе всё, и причина обычно видна словами.</td></tr>" +
			"</table>" +
			"<p class=\"hdim\" style=\"margin-top:16px\">Не нашли ответа — напишите на почту со вкладки «Контакты» или запишите ошибку в репозитории. И то и другое читает автор.</p>",
		"S_WIZ_HELLO":      "Две минуты на настройку",
		"S_WIZ_HELLO_TEXT": "{app} превращает голос в текст прямо в позиции курсора: зажали сочетание клавиш, сказали фразу, отпустили — текст на месте. Всё считается на вашем компьютере, звук никуда не уходит.",
		"S_WIZ_LATER":      "Всё, что мы сейчас выберем, потом меняется в настройках.",
		"S_WIZ_MODEL_TEXT": "Модель под ваш язык подбирается сама и скачивается в фоне.",
		"S_WIZ_PICKED":     "Подобрана для языка: %s",
		"S_WIZ_DL_BG":      "Скачивается в фоне, можно идти дальше",
		"S_WIZ_DL_FAIL":    "Скачивание прервалось: %s",
		"S_WIZ_RETRY":      "Попробовать снова",
		"S_WIZ_TRY_DL":     "Модель ещё скачивается (%d%%). Поле оживёт, как только она будет готова.",
		"S_WIZ_TRY_LOAD":   "Загружаю модель…",
		"S_WIZ_TRY_LIVE":   "С моделью %s слова появляются на плашке, пока вы ещё говорите.",
		"S_WIZ_DONE_DL":    "Модель ещё скачивается. Диктовка заработает сама, как только модель будет на месте.",
		"S_WIZ_INPUT_TEXT": "Это сочетание вы будете держать во время речи. Скажите что-нибудь и проверьте, что полоска уровня шевелится.",
		"S_WIZ_T_TRY":      "Проба",
		"S_WIZ_TRY_PH":     "текст появится здесь",
		"S_WIZ_T_DONE":     "Готово",
		"S_WIZ_DONE_TEXT":  "{app} живёт в трее: левый клик по значку — настройки, правый — меню. Диктовать можно в любом окне, где есть курсор ввода.",
		"S_AUTORUN":        "Запускать вместе с Windows",
		"S_AUTORUN_SUB":    "Ярлык в автозагрузке текущего пользователя",
		"S_WIZ_SKIP":       "Пропустить",
		"S_WIZ_BACK":       "Назад",
		"S_WIZ_NEXT":       "Дальше",
		"S_WIZ_FINISH":     "Завершить",
		"S_WIZ_WAIT":       "Жду первую фразу…",
		"S_WIZ_HEARD":      "Услышал:",
		"S_WIZ_HAVE":       "Всё нужное уже скачано",
		"S_WIZ_TRY_TEXT":   "Поставьте курсор в поле ниже, зажмите %s, скажите фразу и отпустите.",
		"S_MODEL_READY":    "Модель загружена — выберите её, чтобы переключиться",
	},
	"en": {
		"S_SUBS_ON": "Subtitles are on",
		"S_SUBS_HERO_HINT": "start them — a call or a video becomes text on the screen",
		"S_SUBS_HERO_START": "Start manually",
		"S_SUBS_HERO_STOP": "Stop",
		"S_UPDATED_TO": "Updated to version %s",
		"S_SUBS_HERO_LIVE": "%s · words as they are spoken",
		"S_SUBS_HERO_PHRASES": "%s · text after each phrase",
		"S_NAV_SUBS": "Subtitles & translation",
		"S_SUBS_HINT": "The app writes down what the computer plays — a call, a video — and shows the words in a window on top of the others.",
		"S_SUBS_NOTICE": "The people you talk to should know they are being transcribed.",
		"S_SUBS_START": "Start subtitles",
		"S_SUBS_STOP": "Stop subtitles",
		"S_SUBS_OFF": "Subtitles are off",
		"S_SUBS_LOADING": "Loading %s…",
		"S_SUBS_LISTEN_LIVE": "Listening to the computer's sound · %s, words as they are spoken",
		"S_SUBS_LISTEN_PHRASES": "Listening to the computer's sound · %s, text after each phrase",
		"S_SUBS_RESTARTING": "Recognition is restarting…",
		"S_SUBS_LANG": "Speech language",
		"S_SUBS_LANG_SUB": "The language of what you listen to, separate from the dictation language",
		"S_SUBS_M_LIVE": "%s will write it: the words appear as they are spoken.",
		"S_SUBS_M_PHRASES": "%s will write it: the text appears after each phrase ends.",
		"S_SUBS_M_ABSENT": "%s is chosen for this language but is not installed.",
		"S_SUBS_M_WHISPER": "%s is a Whisper model: on a processor it needs many seconds per phrase, so the text will lag well behind the speech. A streaming model or a fast one suits subtitles better.",
		"S_SUBS_GO_MODELS": "Open “Languages”",
		"S_SUBS_REMOTE": "Recognition runs on another computer: each phrase is sent to that server.",
		"S_SUBS_TR": "Translation",
		"S_SUBS_TR_ONLY_SUB": "what is heard is hidden, the window is not split",
		"S_SUBS_FPK_ABSENT": "Not downloaded",
		"S_SUBS_TR_LANG": "Translation language",
		"S_SUBS_SENT": "Translate whole sentences",
		"S_SUBS_SENT_SUB": "a model finds where a sentence ends by its meaning, and the sentence is translated whole; the translation comes a little later",
		"S_SUBS_SENT_NONE": "There is no model for this yet.",
		"S_PUNCT_FOR": "for subtitles: finds where a sentence ends",
		"S_PUNCT_USED": "used for subtitles: finds where a sentence ends",
		"S_PUNCT_TIP": "a punctuation model on the processor: finds by meaning where a sentence ends, in 89 languages",
		"S_PUNCT_DEL_USED": "The “%s” model is %s. Delete it? Subtitles will be translated by pauses in speech again.",
		"S_SUBS_TR_MISS_MODEL_GET": "Quality is chosen, but the translation model is still downloading, so for now the text is shown as heard.",
		"S_SUBS_TR_MISS_PACK_GET": "“Fast” is chosen, but the language pack %s is still downloading, so for now the text is shown as heard.",
		"S_SUBS_TR_MISS_PACKS": "“Fast” is chosen, but there is no language pack for this translation language, so the text is shown as heard.",
		"S_SUBS_TR_MISS_PACKS_GET": "“Fast” is chosen, but the language pack is still downloading, so for now the text is shown as heard.",
		"S_SUBS_Q_HINT": "a model on the graphics card: the translation comes phrase by phrase, a moment after the speech",
		"S_SUBS_F_HINT": "a light engine that works without a graphics card: it translates a phrase in a few hundredths of a second, more literally than the model",
		"S_SUBS_F_USED": "used",
		"S_SUBS_F_NONE": "none",
		"S_SUBS_F_GETTING": "downloading… %s%",
		"S_SUBS_F_AUTO": "The speech language is recognized from the first words; speech that has a pack is translated.",
		"S_SUBS_F_TWO": "%s is translated in two steps: first into English, then into %s.",
		"S_SUBS_F_TO_DE": "German",
		"S_SUBS_F_TO_ES": "Spanish",
		"S_SUBS_F_TO_FR": "French",
		"S_SUBS_F_TO_IT": "Italian",
		"S_SUBS_F_TO_PL": "Polish",
		"S_SUBS_F_TO_UK": "Ukrainian",
		"S_SUBS_F_TO_RU": "Russian",
		"S_SUBS_F_ADD": "Add a pack",
		"S_SUBS_ADD_TITLE": "Add a language pack",
		"S_SUBS_ADD_HAVE": "already downloaded",
		"S_SUBS_ADD_HINT": "The light engine has packs only to and from English. Other pairs are translated in two steps — first into English, then out of it — and need both packs.",
		"S_SUBS_PACK_DLG": "Downloading a language pack",
		"S_SUBS_PACK_ASK": "The \"%s\" language pack is not downloaded (%s). Start downloading?",
		"S_SUBS_API_HINT": "An external server translates the subtitles: OpenAI, Groq, your own vLLM — anything with a compatible API. It is the same server as for post-processing: change it here and it changes there too.",
		"S_SUBS_API_NONE": "not set up",
		"S_SUBS_API_WARN": "⚠ The recognized text of the subtitles will go to this address. Audio never leaves. The key is stored encrypted.",
		"S_SUBS_API_CLEAR_MORE": "The subtitles stay without translation until you choose another translator.",
		"S_SUBS_ROWS_SUB": "with translation on — in each part of the window",
		"S_SUBS_ROWS_SUB_COLS": "with translation in two columns — twice as many: the lines there are half as long",
		"S_SUBS_LAYOUT": "Layout",
		"S_SUBS_LAYOUT_ROWS": "in two rows",
		"S_SUBS_LAYOUT_COLS": "in two columns",
		"S_SUBS_LAYOUT_ONLY": "translation only",
		"S_SUBS_ROWS_SUB_ONLY": "the window is not split: this many rows in the whole window",
		"S_SUBS_LAYOUT_TIP": "the border between the parts can be dragged with the mouse",
		"S_SUBS_TR_SAME": "The translation language is the same as the speech language: there is nothing to translate.",
		"S_SUBS_WHO_QUALITY": "Quality",
		"S_SUBS_WHO_TITLE": "Translator",
		"S_LISTEN_TITLE": "What to listen to",
		"S_LISTEN_LEAD": "Subtitles listen to all of the computer's sound or only to the programs you choose — for example, just the call, without music and notifications.",
		"S_LISTEN_ALL": "All computer sound",
		"S_LISTEN_ALL_HINT": "everything the computer plays: calls, videos, music, notifications",
		"S_LISTEN_APPS": "Chosen programs",
		"S_LISTEN_APPS_HINT": "only what the programs you switch on below play",
		"S_LISTEN_HEAD": "Programs with sound",
		"S_LISTEN_REFRESH": "Refresh",
		"S_LISTEN_PLAY": "playing sound",
		"S_LISTEN_QUIET": "silent",
		"S_LISTEN_GONE": "not running",
		"S_LISTEN_WHOLE": "The whole program is chosen: browser tabs cannot be told apart.",
		"S_LISTEN_EMPTY": "No program is playing sound right now. Start the sound in the program you need and press “Refresh”.",
		"S_LISTEN_WAIT": "Subtitles will start listening as soon as one of the chosen programs plays sound.",
		"S_LISTEN_NONE": "Switch on at least one program, or subtitles have nothing to listen to.",
		"S_LISTEN_CANT": "Windows on this computer does not give out the sound of a single program. Subtitles listen to all the sound.",
		"S_LISTEN_MIC": "Hear my microphone too",
		"S_LISTEN_MIC_SUB": "your voice goes into the subtitles and the translation too; use headphones, or the microphone hears the other people a second time",
		"S_LISTEN_ON": "listening to %s",
		"S_LISTEN_ON_ALL": "listening to all of the computer's sound and the microphone",
		"S_LISTEN_OFF": "start them — speech from %s becomes text on the screen",
		"S_LISTEN_OFF_ALL": "start them — the computer's sound and the microphone become text on the screen",
		"S_LISTEN_OFF_NONE": "switch programs on in the “%s” tab — subtitles will listen only to them",
		"S_LISTEN_WAIT1": "waiting for %s: the program is not playing sound yet",
		"S_LISTEN_WAITN": "waiting for %s: none of them is playing sound yet",
		"S_LISTEN_WAIT0": "waiting: switch on at least one program in the “%s” tab",
		"S_LISTEN_STATE1": "Subtitles are waiting for %s: the program is not playing sound yet",
		"S_LISTEN_STATEN": "Subtitles are waiting for %s: none of them is playing sound yet",
		"S_LISTEN_STATE0": "Subtitles are waiting: switch on at least one program below",
		"S_LISTEN_AND": " and ",
		"S_LISTEN_SEP": ", ",
		"S_LISTEN_MORE_ON": "one:%d more program|other:%d more programs",
		"S_LISTEN_MORE_OFF": "one:%d more program|other:%d more programs",
		"S_LISTEN_MORE_WAIT": "one:%d more program|other:%d more programs",
		"S_LISTEN_MIC_ON": "the microphone",
		"S_LISTEN_MIC_OFF": "the microphone",
		"S_LISTEN_MICQ1": "listening to the microphone; %s is not playing sound yet",
		"S_LISTEN_MICQN": "listening to the microphone; the chosen programs are not playing sound yet",
		"S_LISTEN_MICQ0": "listening to the microphone; no programs are chosen",
		"S_SUBS_WHO_SERVER": "External server",
		"S_SUBS_TRM_CHECKING": "Checking the file…",
		"S_SUBS_TRM_READY": "Ready",
		"S_SUBS_TRM_RUNNING": "Ready, loaded on the graphics card",
		"S_SUBS_TRM_BAD": "The file in the models folder is damaged or incomplete",
		"S_SUBS_TRM_ERR": "Not downloaded: %s",
		"S_SUBS_TRM_SMALL": "This computer cannot run it: it needs a graphics card with %s GB of its own memory or more, yours has %s GB.",
		"S_SUBS_TRM_INTEGRATED": "This computer cannot run it: it has only integrated graphics, which share the computer's memory.",
		"S_SUBS_TRM_NOCARD": "This computer cannot run it: Windows reports no graphics card.",
		"S_SUBS_TRM_UNKNOWN": "This computer cannot run it: this version of Windows does not describe its graphics card.",
		"S_SUBS_TRM_DOWN": "Did not start: %s",
		"S_SUBS_TRM_DEL_SURE": "Delete?",
		"S_SUBS_TRM_W_VULKAN": "the graphics driver offers no Vulkan",
		"S_SUBS_TRM_W_DEVICE": "the engine does not see this graphics card",
		"S_SUBS_TRM_W_MEMORY": "not enough free memory on the graphics card",
		"S_SUBS_TRM_W_CRASH": "the engine stopped while loading",
		"S_SUBS_TRM_W_TIMEOUT": "the engine did not answer in time",
		"S_SUBS_TRM_W_PORT": "its port is taken by another program",
		"S_SUBS_TRM_W_EXE": "llama-server-gpu.exe is missing next to the program",
		"S_NAV_MEET": "Meetings",
		"S_MEET_HINT": "conversations longer than a minute that subtitles saved to a file",
		"S_MEET_FIND": "Find in meetings…",
		"S_MEET_EMPTY": "Conversations that subtitles save to a file will appear here.",
		"S_MEET_SUM": "Summary",
		"S_MEET_AUTO": "Write the summary right after a meeting",
		"S_MEET_AUTO_SUB": "when you stop subtitles, if the conversation lasted longer than five minutes",
		"S_MEET_LANG": "Summary language",
		"S_MEET_WHO": "The summary is written by %s, the model that translates subtitles. The conversation stays on this computer.",
		"S_MEET_WHO_ONLY": "The summary is written by %s. The conversation stays on this computer.",
		"S_MEET_WHO_SERVER": "The summary is written by your server, the one that translates subtitles. The text of the conversation goes to it.",
		"S_MEET_NEED": "A summary needs the model %s, %s.",
		"S_MEET_GETTING": "Downloading %s · %s",
		"S_MEET_NOCARD": "A summary needs a graphics card with 4 GB of memory, and this computer has none.",
		"S_MEET_NOSAVE": "The transcript is not saved, no new meetings will appear here.",
		"S_MEET_SAVE_ON": "Turn saving on",
		"S_MEET_MAKE": "Write a summary",
		"S_MEET_RETRY": "Try again",
		"S_MEET_REDO": "Write it again",
		"S_MEET_DEL": "Delete the meeting",
		"S_MEET_BACK": "All meetings",
		"S_MEET_STOP": "Stop",
		"S_MEET_FILE": "Open the transcript file",
		"S_MEET_PLACE": "Show this place in the conversation",
		"S_MEET_ST_QUEUE": "waiting for its turn…",
		"S_MEET_ST_SUBS": "waiting for subtitles to end…",
		"S_MEET_ST_MODEL": "waiting for the model…",
		"S_MEET_ST_LOAD": "loading the model…",
		"S_MEET_ST_READ": "reading the conversation…",
		"S_MEET_ST_WRITE": "writing the summary…",
		"S_MEET_ST_READ_N": "reading the conversation, part %s of %s…",
		"S_MEET_ST_WRITE_N": "writing the summary, part %s of %s…",
		"S_MEET_BRIEF": "In short",
		"S_MEET_DECIDED": "Decided",
		"S_MEET_TODO": "To do",
		"S_MEET_OPEN": "Open questions",
		"S_MEET_TOPICS": "What was talked about",
		"S_MEET_N_DECIDED": "decided %s",
		"S_MEET_N_TODO": "to do %s",
		"S_MEET_N_OPEN": "questions %s",
		"S_MEET_TALK": "Conversation",
		"S_MEET_TR": "translation",
		"S_MEET_ORIG": "original",
		"S_MEET_NONE": "No summary yet",
		"S_MEET_DEL_ASK": "Delete the meeting “%s”? The transcript and everything that belongs to it go to the Windows Recycle Bin.",
		"S_MEET_DEL_GONE": "Delete the meeting “%s”? The transcript and everything that belongs to it will be deleted for good: this drive has no Recycle Bin.",
		"S_MEET_DEL_TITLE": "Deleting a meeting",
		"S_MEET_BUSY": "This meeting cannot be deleted now: its summary is still being written.",
		"S_MEET_ERR": "The summary did not work out: %s.",
		"S_MEET_W_EMPTY": "the model returned an empty answer",
		"S_MEET_W_FILE": "the file was not written",
		"S_MEET_W_WINDOW": "the context of the model on your server is too small for this conversation",
		"S_MEET_W_NOSERVER": "the server did not answer",
		"S_MEET_W_SERVER": "the server answered with an error (%s)",
		"S_SUBS_TRM_DL": "Download",
		"S_SUBS_TRM_CANCEL": "Cancel",
		"S_SUBS_TRM_DEL": "Delete",
		"S_SUBS_TRM_TERMS": "Terms of use of the model",
		"S_SUBS_Q_AUTO": "The translator works out the topic of the conversation and its terms by itself, from what has already been said.",
		"S_TRM_F_G4": "more precise with terms",
		"S_TRM_F_G3": "the earlier model",
		"S_TRM_F_TG": "the smoothest text; ignores the topic of the conversation",
		"S_TRM_F_EU": "European languages; needs a graphics card with 8 GB or more",
		"S_TRM_OWN_TIP": "the file %s from the models folder",
		"S_TRM_OWN_WARN": "not checked: the translation may not work",
		"S_TRM_NOFIT": "does not fit: it needs a graphics card with %s GB or more, yours has %s GB",
		"S_TRM_VRAM": "graphics card memory: %s GB",
		"S_TRM_NOTOPIC": "ignores the topic of the conversation",
		"S_TRM_DISK": "%s on disk",
		"S_TRM_NONE": "There is no translation model yet.",
		"S_TRM_GET": "Download %s · %s",
		"S_TRM_LIB_TIP": "a translation model on the graphics card: %s",
		"S_TRM_LIB_FOR": "for translating subtitles: %s",
		"S_TRM_REC": "recommended",
		"S_TRM_FITS": "fits your graphics card",
		"S_SUBS_TR_MISS_CARD": "Quality is chosen, but this computer's graphics card does not fit, so the text is shown as heard.",
		"S_SUBS_TR_MISS_MODEL": "Quality is chosen, but the translation model is not downloaded, so the text is shown as heard.",
		"S_SUBS_TR_MISS_START": "Quality is chosen, but the translation model did not start on the graphics card, so the text is shown as heard until subtitles start again.",
		"S_SUBS_TR_MISS_SERVER": "“External server” is chosen, but it is not set up, so the text is shown as heard.",
		"S_SUBS_WHO_FAST": "Fast",
		"S_SUBS_FPK": "language packs",
		"S_SUBS_FPK_CHECKING": "Checking the files…",
		"S_SUBS_FPK_BAD": "A file of the pack is damaged or incomplete",
		"S_SUBS_FPK_ERR": "Not downloaded: %s",
		"S_SUBS_FPK_EXE": "fast-translator.exe is missing next to the program",
		"S_SUBS_TR_MISS_PACK": "“Fast” is chosen, but the language pack %s is not downloaded, so the text is shown as heard.",
		"S_SUBS_TR_MISS_LANG": "“Fast” is chosen, but the speech language could not be recognized from the words, so the text is shown as heard until subtitles start again.",
		"S_SUBS_TR_MISS_FAST": "“Fast” is chosen, but the light translation engine did not start, so the text is shown as heard until subtitles start again.",
		"S_SUBS_KEY": "Shortcut",
		"S_SUBS_KEY_SUB": "Starts and stops subtitles from any window",
		"S_SUBS_SAVE": "Save the transcript",
		"S_SUBS_SAVE_SUB": "One text file per run in the transcripts folder next to the program, and a second one with the translation when translation is on",
		"S_SUBS_FOLDER": "Transcripts folder",
		"S_SUBS_WINDOW": "Subtitles window",
		"S_SUBS_ROWS": "Rows of text",
		"S_SUBS_SIZE": "Text size",
		"S_SUBS_SIZE_S": "Small",
		"S_SUBS_SIZE_M": "Medium",
		"S_SUBS_SIZE_L": "Large",
		"S_SUBS_BOX": "Window size",
		"S_SUBS_BOX_SUB": "drag the window's edges and corners with the mouse; the size is remembered for each screen resolution, and “Rows of text” applies until there is one",
		"S_SUBS_BOX_BTN": "Reset the size",
		"S_SUBS_BOX_DONE": "The window goes back to its default size",
		"S_SUBS_FREE": "Your own spot",
		"S_SUBS_FREE_SUB": "the window can be dragged anywhere, the spot is remembered for each screen resolution",
		"S_SUBS_POS": "Where to show the window",
		"S_SUBS_POS_SCHEME_SUB": "click the screen — the window goes there",
		"S_SUBS_POS_DRAG_SUB": "drag the mark or the window itself — it lands anywhere",
		"S_SUBS_MON": "Screen",
		"S_SUBS_MON_SUB": "which monitor shows the subtitles window",
		"S_TITLE":          "{app} — Settings",
		"S_TR_DEFAULT":     "Change the text output language",
		"S_TR_TARGET":      "Default text output language",
		"S_SRCLANG_SUB": "you speak it; it decides the recognition model",
		"S_TR_LANGS_SUB": "these languages become buttons on the plate at insertion",
		"S_TR_UNAVAIL": "%s cannot translate — the text will stay in the source language",
		"S_TR_GET_WHISPER": "Download %s for translation (%d MB)",
		"S_TR_STANDIN": "%s cannot translate — the plate will offer %s instead",
		"S_TR_LOCK": "%s cannot be removed from the list — it is the default text output language. Pick another default language, and then %s can be excluded.",
		"S_TR_LOCK_OK": "Got it",
		"S_TR_ONE": "Several languages are checked, but without asking the translation will always go into one — %s (the default text output language). The others stay checked but get disabled.",
		"S_TR_NOMODEL": "%s cannot translate. If you continue, translation will be turned off and unavailable while this model works.",
		"S_TR_CONFIRM": "Confirm",
		"S_TR_ASK":         "Ask for the text output language",
		"S_TR_ASK_NEVER":   "Don’t ask — translate right away",
		"S_TR_ASK_ALWAYS":  "Ask every time",
		"S_TR_ASK_TIMEOUT": "Ask, with a timeout",
		"S_TR_SECONDS":     "Timeout, sec",
		"S_TR_LANGS":       "Languages in the dialog",
		"S_DICT_HINT":      "Comma-separated terms, names and abbreviations — a hint for the ear, not commands. It works for Whisper; Russian speech through GigaAM ignores it. The default set follows the recognition language until you write your own.",
		"S_LLM_HINT":       "Checked profiles apply one after another, top to bottom, on regular dictation. Nothing checked — text is inserted as is.",
		"S_UPDATED":        "Model last updated",
		"S_FIT_OK":         "fits",
		"S_FIT_WARN":       "tight",
		"S_FIT_BAD":        "not enough RAM",
		"S_RAM":            "Computer RAM:",
		"S_HF_PH":          "Model name — e.g. qwen2.5 instruct",
		"S_NO_LLM":         "No models installed yet — find and download one in the search field below.",
		"S_NO_LLM_PROF":    "Prompts become available once a model is installed — the Model block above on this tab.",
		"S_PROF_EDIT":      "Edit",
		"S_PROF_CLOSE":     "Collapse",
		"S_CONFIRM_DEL":    "Delete the \"%s\" model? It can be downloaded again.",
		"S_FREE":           "free",
		"S_SUB_PROMPTS":    "Prompts",
		"S_SUB_DICT":       "Dictionary",
		"S_PROF_ADD":       "Add",
		"S_PROF_NAME":      "Name",
		"S_PROF_PROMPT":    "Prompt",
		"S_PROF_TEST":      "Test",
		"S_HOTKEY":         "Keyboard shortcut",
		"S_CHANGE":         "Change…",
		"S_UILANG":         "UI language",
		"S_AUTO":           "System default",
		"S_BEEP":           "Recording sound cues",
		"S_SEC_SOUND":      "Sound",
		"S_SOUND":          "Cue sound",
		"S_SND_SPEECH":     "Windows voice",
		"S_SND_CHIME":      "Chime",
		"S_SND_SOFT":       "Soft",
		"S_SND_MARIMBA":    "Marimba",
		"S_SND_BLIP":       "Blip",
		"S_SND_POP":        "Pop",
		"S_AUTOENTER":      "Press Enter after paste (auto-submit)",
		"S_RESTORE":        "Restore clipboard after paste",
		"S_OVERLAY":        "Show the plate", "S_OVERLAY_SUB": "during dictation the screen shows that recording is on",
		"S_NAV_HISTORY":    "History", "S_HIST_ON": "Keep a history of dictations", "S_HIST_ON_SUB": "text only, on this computer; audio is never kept",
		"S_HIST_DAYS": "How many days to keep", "S_HIST_MAX": "How many entries to keep",
		"S_HIST_SKIP": "Never record from these programs", "S_HIST_SKIP_SUB": "comma-separated: keepass.exe, 1password.exe", "S_SKIP_ADD_DLG": "Adding a program", "S_SKIP_EDIT_DLG": "Editing the program", "S_SKIP_NAME": "Program name", "S_SKIP_NAME_SUB": "The file name without a path: keepass.exe. A star at the end catches every version: 1password*", "S_SKIP_OPEN": "Programs open right now", "S_SKIP_REFRESH": "Refresh the list", "S_SKIP_PICKED": "%d of %d picked", "S_SKIP_NONE": "Nothing picked", "S_SKIP_EMPTY": "The list is empty — history is kept from every program", "S_SKIP_ADD_BTN": "Add a program", "S_SKIP_HINT": "What you dictate into these programs never reaches the history. The pasting itself works as usual.",
		"S_HIST_LIST": "Entries", "S_HIST_CLEAR": "Clear", "S_HIST_TILL": "till %s", "S_HIST_TILL1": "till tomorrow", "S_HIST_TILL_FULL": "Will be deleted on %s — kept for %s", "S_HIST_LIST_HINT": "What was dictated: copy it, paste it into any window, or delete it.", "S_HIST_COPY": "Copy",
		"S_HIST_KEEP":       "How long to keep",
		"S_UNIT_MIN":        "minutes",
		"S_UNIT_HOUR":       "hours",
		"S_UNIT_DAY":        "days",
		"S_HIST_FIND": "Search the history…", "S_HIST_EMPTY": "No history yet", "S_HIST_ASK": "Delete the whole dictation history?",
		"S_SEC_CMD": "Voice commands", "S_CMD_HINT": "What you say turns into a line break, a symbol, a cancel, erasing the last insertion or a shape for the phrase instead of landing in the text. Matched as whole words, applied top to bottom, after the replacements; shaping commands work at the end of the dictation.",
		"S_CMD_ADD": "Add a command", "S_CMD_PRESET": "Add the usual ones", "S_CMD_PH": "the phrase you will say",
		"S_CMD_NEWLINE": "line break", "S_CMD_PARAGRAPH": "new paragraph", "S_CMD_TEXT": "insert text", "S_CMD_CANCEL": "cancel the dictation",
		"S_CMD_TEXT_PH": "what to insert", "S_CMD_EMPTY": "No commands yet", "S_CMD_DEL": "Delete the command",
		"S_CMD_P_NEWLINE": "new line", "S_CMD_P_PARAGRAPH": "new paragraph", "S_CMD_P_CANCEL": "cancel",
		"S_CMD_UNDO": "erase the last insertion", "S_CMD_HEADING": "make a heading", "S_CMD_LIST": "make a list",
		"S_CMD_CAPITAL": "capital first letter", "S_CMD_QUOTES": "wrap in quotes", "S_CMD_NOSTOP": "drop the full stop",
		"S_CMD_HEADING_PH": "mark before the heading, e.g. #", "S_CMD_LIST_PH": "words that join the last item, e.g. and", "S_CMD_QUOTES_PH": "opening and closing marks, e.g. “”",
		"S_CMD_END_NOTE": "Say it at the end of the dictation; said on its own, it shapes the next one.",
		"S_CMD_UNDO_NOTE": "Say it on its own. Erases what was inserted last if you have not typed or clicked since and the window is the same; text that was already there is never touched.",
		"S_CMD_P_UNDO": "delete that", "S_CMD_P_HEADING": "as a heading", "S_CMD_P_LIST": "as a list", "S_CMD_P_CAPITAL": "with a capital",
		"S_CMD_P_QUOTES": "in quotes", "S_CMD_P_NOSTOP": "no full stop", "S_CMD_P_AND": "and", "S_CMD_P_MARKS": "“”",
		"S_SEC_REPLACE": "Replacements after recognition", "S_REPLACE_HINT": "What was misheard becomes what you meant — right after recognition, before the prompts. Applied from top to bottom.",
		"S_REPL_WHOLE_FULL": "Whole words only", "S_REPL_CASE_FULL": "Match letter case", "S_CMD_ACTION": "Action",
		"S_FM_ADD": "Add",
		"S_TIP_REPL_LANG": "The rule fires only when you dictate in the chosen language. “all languages” — it always fires.",
		"S_TIP_REPL_CASE": "Capital and small letters matter: “git” and “Git” are different words. Off — case is ignored.",
		"S_TIP_REPL_WHOLE": "The replacement fires only when the text stands as a separate word. Off — it also matches inside other words: “cat” would match “catalog”.",
		"S_TIP_CMD_ACTION": "What happens when you say the phrase: a line break, a new paragraph, your own text, cancelling the dictation, erasing the last insertion, or shaping the phrase as a heading, a list, with a capital, in quotes or without the full stop.",
		"S_LIST_FILTER_PH": "find…",
		"S_REPL_DEL": "Delete the replacement",
		"S_LIST_NOTHING": "Nothing found: “%s”",
		"S_FM_T_REPL_ADD": "Adding a replacement", "S_FM_T_REPL_EDIT": "Editing the replacement",
		"S_FM_T_CMD_ADD": "Adding a command", "S_FM_T_CMD_EDIT": "Editing the command",
		"S_MT_DEL": "Deleting a model", "S_MT_DEL_PROMPT": "Deleting a prompt", "S_MT_DL": "Downloading a model",
		"S_MT_TR_OFF": "Turning translation off", "S_MT_TR_ONE": "Translating without asking", "S_MT_TR_LOCK": "Default output language",
		"S_MT_REMOTE": "Remote server", "S_MT_POST": "External server", "S_MT_HIST": "Clearing the history",
		"S_MT_RESET": "Resetting the settings", "S_MT_EXE": "Server path",
		"S_DICT_ADD": "Add a word", "S_FM_T_DICT_ADD": "Adding a word", "S_DICT_EMPTY": "No words yet",
		"S_DICT_ADD_PH": "a word, or several separated by commas",
		"S_DICT_NOMODEL": "The current model %s does not support the dictionary — only Whisper models read it.",
		"S_OV_FREE": "Your own spot", "S_OV_FREE_SUB": "the plate can be dragged anywhere",
		"S_OVPOS_DRAG_SUB": "drag the plate with the mouse — it lands anywhere",
		"S_OVMON_N": "Screen %d",
		"S_POST_ENABLE": "Turn on post-processing",
		"S_API_SUM_URL": "address", "S_API_SUM_MODEL": "model", "S_API_SUM_KEY": "key", "S_API_SUM_TIMEOUT": "timeout",
		"S_API_SUM_STATE": "state", "S_API_NO_MODEL": "not set",
		"S_API_NONE": "not set up — post-processing runs locally",
		"S_POSTAPI_SETUP": "Set up", "S_API_EDIT": "Change", "S_API_KEY_DEL": "Delete the key", "S_API_DLG": "External server",
		"S_LLM_BLOCK": "Installed models", "S_LLM_IN_MEM": "in memory", "S_LLM_EJECT": "Unload from memory", "S_LLM_FOUND": "found %d", "S_LLM_NOSEARCH": "no search yet", "S_LLM_SEARCH_HINT": "Type a model name and press “Search”", "S_LLM_INSTALLED": "installed",
		"S_LLM_SUM_MODEL": "model", "S_LLM_SUM_SIZE": "size", "S_LLM_SUM_COUNT": "installed", "S_LLM_SUM_RAM": "memory",
		"S_LLM_NOPICK": "not picked", "S_NO_PROMPTS": "No prompts yet", "S_PROF_DRAG": "drag to reorder",
		"S_PROF_NAME_PH": "what to call the prompt", "S_PROF_TEST_PH": "type a phrase to try it",
		"S_PF_NEW": "New prompt", "S_PF_EDIT": "Editing the prompt",
		"S_POST_NO_MODEL": "on, but no model is picked", "S_POST_NO_API": "on, but the server is not set up", "S_POST_BAD": "the server did not answer: %s", "S_POST_NO_PROMPT": "on, but no prompt is checked", "S_API_TEST": "Test connection", "S_API_TEST_RUN": "Checking…", "S_API_TEST_OK": "The server answered", "S_API_CLEAR": "Clear", "S_API_CLEAR_ASK": "Delete the address, the model and the key of the external server? Post-processing goes back to the local model.", "S_RAM_AVAIL": "Memory available: %s GB of %s GB", "S_RAM_OF": "%s GB of %s GB",
		"S_REPL_ADD": "Add a replacement", "S_REPL_FROM_PH": "git hub", "S_REPL_TO_PH": "GitHub",
		"S_REPL_WHOLE": "whole words", "S_REPL_CASE": "case", "S_REPL_EMPTY": "No replacements yet",
		"S_PASTE_DELAY": "Delay before inserting", "S_PASTE_DELAY_SUB": "when the program is not ready for the text yet",
		"S_OVPOS": "Where to show the plate", "S_OVPOS_SUB": "at the cursor — next to where you type; if the app hides it, next to the mouse pointer",
		"S_OVPOS_CARET": "At the cursor",
		"S_OVTEXT": "Show the recognised text", "S_OVTEXT_SUB": "on the plate after insertion, instead of the character count",
		"S_TYPEMODE":       "Insert character-by-character instead of the clipboard",
		"S_RECLANG":        "Source speech language",
		"S_RECAUTO":        "Auto-detect",
		"S_LANG_KEY":       "Own shortcut",
		"S_LANG_KEY_SET":   "Assign…",
		"S_LANG_KEY_CLEAR": "Remove the shortcut",
		"S_LANG_KEY_HINT":  "Hold it to dictate in this language with its model. The main shortcut keeps the source speech language chosen above.",
		"S_DL":             "Download",
		"S_DEL":            "Delete",
		"S_M_BASE":         "fast, for weak PCs",
		"S_M_SMALL":        "balanced speed and accuracy",
		"S_M_MED":          "Whisper for any language; the one that translates",
		"S_M_TURBO":        "best accuracy on CPU",
		"S_M_GIGAAM":       "more accurate in Russian, punctuates by itself",
		"S_M_PARAKEET":     "25 European languages, punctuates by itself",
		"S_PUNCT":          "Punctuation and capitals",
		"S_PUNCT_MODEL":    "from the model",
		"S_PUNCT_LLM":      "by the editor model",
		"S_PUNCT_OFF":      "strip",
		"S_SEARCH":         "Find a setting…",
		"S_HOTMODE":        "Mode",
		"S_HOTMODE_HOLD":   "hold",
		"S_HOTMODE_TOGGLE": "toggle",
		"S_SUB_HOTMODE":    "hold the keys, or press once to start and once to stop",
		"S_SILENCE":        "Stop on silence",
		"S_SUB_SILENCE":    "toggle mode: once you have spoken, a pause ends the recording as if you pressed the keys again",
		"S_SILENCE_MS":     "Pause before stopping, ms",
		"S_SUB_SILENCE_MS": "how long you may stay silent; it never stops before your first words",
		"S_GRP_GENERAL":    "General",
		"S_GRP_SPEECH":     "Speech processing",
		"S_GRP_INFO":       "Info",
		"S_NAV_POST":       "Post-processing",
		"S_NAV_HELP":       "Help",
		"S_HELP_TOC":      "On this page",
		"S_HELP_TOC_SHOW": "Show the contents — the window gets wider",
		"S_HELP_TOC_HIDE": "Hide the contents and restore the window width",
		"S_NAV_CONTACTS":   "Contacts",
		"S_STATE_ACTIVE": "Recognizing",
		"S_STATE_USED": "Models in use",
		"S_STATE_INST": "Installed locally",
		"S_STATE_INST_SUB": "models on disk, ready to be assigned",
		"S_PRESETS": "Which model serves which language",
		"S_PRESETS_HINT": "The Auto-detect model serves every language that has none of its own — those are the grey rows. Click a language to give it a model of its own. The same model works out which language is being spoken when no source language is set.",
		"S_MFOLDER": "Your own model",
		"S_DICT_SAVE": "Save",
		"S_OWNM_SUB": "Add a local speech recognition model",
		"S_OWNM_ONEFILE": "One file",
		"S_OWNM_FOLDERF": "A folder with the model files",
		"S_OWNM_S1": "Open the models folder",
		"S_OWNM_S1S": "Destination folder:",
		"S_OWNM_S2": "Copy the model",
		"S_OWNM_S2S": "Pick one of the supported layouts",
		"S_OWNM_S3": "Restart the app",
		"S_OWNM_S3S": "The model appears for the languages it supports",
		"S_AS_AUTO": "as Auto-detect",
		"S_REC_CHIP": "recommended",
		"S_BACK_AUTO": "Back to Auto-detect",
		"S_LANGS_COUNT": "languages: %d",
		"S_LANGS_UNKNOWN": "languages: unknown",
		"S_TR_EN": "translates into %d languages",
		"S_TR_LIST": "translates: %s",
		"S_DL_GOING": "downloading:",
		"S_OPEN_FOLDER": "Open the folder",
		"S_UNLOAD_GO": "Unload",
		"S_UNLOADED": "Unloaded",
		"S_NOT_FOR_LANG": "%s does not recognize this language",
		"S_MANUAL_NOTE": "Cannot be downloaded from the app — the licence forbids redistribution. Download the archive yourself and unpack it into models/moonshine-uk.",
		"S_MANUAL_LINK": "Download yourself",
		"S_HF_FIT": "only those that fit this computer",
		"S_HF_HIDDEN": "hidden: %s",
		"S_WIZ_SKIP_DL": "Download later",
		"S_WIZ_SKIP_NOTE": "Dictation will not work without a model. You can download one on the Models tab.",
		"S_M_GIGAAM2": "the previous generation of the Russian model: same speed, but no punctuation",
		"S_M_MOONUK": "Ukrainian Moonshine model: fast and light, no punctuation",
		"S_M_LOCAL": "found in the models folder; its properties are unknown, so there are no bars",
		"S_ALL_LANGS": "all languages",
		"S_NAV_LIBRARY": "Models",
		"S_LIB_COUNT": "one:%d model|other:%d models",
		"S_LIB_NONE": "Nothing is installed yet.",
		"S_LIB_GET": "Models to download",
		"S_LIB_GET_ASR": "For dictation and subtitles — models that turn speech into text.",
		"S_LIB_GET_TRM": "For translating subtitles — translation models, we recommend %s.",
		"S_LIB_GET_MOVE": "A downloaded model moves to “Installed models”.",
		"S_LIB_GET_ALL": "Everything on the program’s list is already installed.",
		"S_LIB_HF": "Search on Hugging Face",
		"S_LIB_HF_HINT": "For post-processing — models that edit text. Find a model and download it: it appears in “Installed models”, and it is turned on on the Post-processing tab.",
		"S_LIB_USE_DICT": "used for dictation: %s",
		"S_LIB_USE_DICT_SUBS": "used for dictation: %s, and for subtitles",
		"S_LIB_USE_SUBS": "used for subtitles",
		"S_LIB_USE_POST": "used for post-processing",
		"S_LIB_USE_TR": "used for translating subtitles",
		"S_LIB_UNUSED": "not in use",
		"S_LIB_TURN_ON": "turn on:",
		"S_LIB_DEL_USED": "The “%s” model is %s. Delete it? Another model will have to be chosen there.",
		"S_LIB_DEL_LANGS": "The “%s” model is %s. Delete it? The Auto-detect model will work in its place.",
		"S_LIB_DEL_NOAUTO": "The “%s” model is %s. Delete it? The Auto-detect model is not installed — dictation in these languages will not work until you download it.",
		"S_LIB_DEL_AUTO": "The “%s” model is %s. Delete it? Auto-detect will move to %s.",
		"S_LIB_DEL_LAST": "The “%s” model is %s. Delete it? There is no other recognition model on this computer — dictation will not work until you download one.",
		"S_JUMP_BLOCK": "The “%s” tab, the “%s” block",
		"S_JUMP_CARD": "The “%s” tab, the “%s” card",
		"S_TERMS_PLATE": "Terms of use ↗",
		"S_HF_CLEAR": "Clear",
		"S_HF_HAVE": "installed",
		"S_LANG_GET_OTHER": "Download another model:",
		"S_LANG_NONE": "There are no suitable models on this computer.",
		"S_NOT_INST_SIZE": "not installed · %s",
		"S_POST_FIND": "Find and download another model:",
		"S_POST_DROP": "Delete one you do not need:",
		"S_POST_NONE": "There is no editor model on this computer.",
		"S_POST_FIND_ONE": "Find and download a model:",
		"S_RAM_ABOUT": "≈%s RAM",
		"S_OVPOS_SCHEME_SUB": "click the screen — the plate lands there",
		"S_OVDRAG": "Drag it where you want",
		"S_OVMON": "Screen",
		"S_OVMON_SUB": "which monitor shows the plate",
		"S_OVMON_CURSOR": "The screen with the cursor",
		"S_M_NEMOTRON": "types as you speak: the text shows on the plate while you talk; 40 languages, punctuates by itself",
		"S_M_TINY": "the smallest and fastest, for very weak machines; noticeably less accurate",
		"S_STATE_LOADED": "In memory right now",
		"S_STATE_WEEK": "This week",
		"S_ST_SUMMARY": "Summary", "S_ST_OVERLAY": "Plate on screen", "S_ST_BEEP": "Sound cue", "S_ST_AUTORUN": "Start with Windows", "S_ST_POST": "Post-processing", "S_ST_LOCAL": "local", "S_ST_CHECKED": "checked %s", "S_ST_GB": "%s GB", "S_ST_MB": "%s MB", "S_ST_ON_M": "on", "S_ST_OFF_M": "off", "S_ST_MIC_OK": "signal is fine", "S_ST_MIC_BAD": "the microphone is silent", "S_ST_CHECK": "Check", "S_ST_RECOG": "recognized by %s", "S_ST_VER": "Version %s", "S_ST_LATEST": "latest", "S_ST_OUTDATED": "outdated", "S_ST_UPD_OK": "you have the latest version", "S_ST_UPD_DL": "Downloading the update…",
		"S_ST_QUICK": "Quick settings",
		"S_ST_MODELS": "Models",
		"S_ST_READY": "Ready to dictate",
		"S_ST_OFF": "Switched off in the tray",
		"S_ST_OFF_SUB": "the shortcut does nothing until you switch it back on",
		"S_ST_ENABLE": "Switch on",
		"S_ST_GOTO": "Open this setting on its own tab",
		"S_NAV_STATS": "Statistics",
		"S_STATS_TODAY": "Today",
		"S_STATS_CARD_EMPTY": "No dictations yet. This is where you will see how much you have dictated and how much time it saved.",
		"S_STATS_AT_WPM": "one:at %d word a minute|other:at %d words a minute",
		"S_STATS_SUMMARY": "Totals",
		"S_STATS_PERIOD": "Period",
		"S_STATS_PALL": "All time",
		"S_STATS_PW": "Week",
		"S_STATS_PM": "Month",
		"S_STATS_PQ": "Quarter",
		"S_STATS_PH": "6 months",
		"S_STATS_PY": "Year",
		"S_STATS_PCUSTOM": "Custom range",
		"S_STATS_IN_W": "Past week",
		"S_STATS_IN_M": "Past month",
		"S_STATS_IN_Q": "Past quarter",
		"S_STATS_IN_H": "Past 6 months",
		"S_STATS_IN_Y": "Past year",
		"S_STATS_IN_ALL": "All time",
		"S_STATS_FROM": "from",
		"S_STATS_TO": "to",
		"S_STATS_FROM_A": "Start of the period",
		"S_STATS_TO_A": "End of the period",
		"S_STATS_BYWEEK": "By week",
		"S_STATS_BYMONTH": "By month",
		"S_STATS_BYWEEK_HINT": "Words per week; this week is highlighted",
		"S_STATS_CAL": "Pick a date",
		"S_STATS_CAL_PREV": "Previous month",
		"S_STATS_CAL_NEXT": "Next month",
		"S_STATS_CAL_TODAY": "Today",
		"S_STATS_WEEK_TIP": "Week of %s: %s",
		"S_STATS_F_COUNT": "Dictations",
		"S_STATS_F_WORDS": "Words",
		"S_STATS_F_SPEECH": "Minutes of speech",
		"S_STATS_F_SAVED": "Saved",
		"S_STATS_PER": "one:≈ %d word each|other:≈ %d words each",
		"S_STATS_TODAY_N": "%s today",
		"S_STATS_WPM": "one:%d word a minute|other:%d words a minute",
		"S_STATS_WPM_LBL": "If you type",
		"S_STATS_WPM_SUB": "typing time minus speaking time",
		"S_STATS_WHY": "typing %s − speech %s",
		"S_STATS_WHY_NONE": "typing %s is no longer than speech %s",
		"S_STATS_BYDAY": "By day",
		"S_STATS_BYDAY_HINT": "Words per day; today is highlighted",
		"S_STATS_BYMONTH_HINT": "Words per month; this month is highlighted",
		"S_STATS_LANGS": "Languages",
		"S_STATS_LANGS_HINT": "Share of words in each language",
		"S_STATS_APPS": "Programs",
		"S_STATS_APPS_HINT": "Where you dictated: share of words",
		"S_STATS_OTHER": "Other",
		"S_STATS_SPEED": "Speed",
		"S_STATS_SPEED_HINT": "How long the text takes on average after you release the keys",
		"S_STATS_SUBS": "Subtitles",
		"S_STATS_LISTENED": "Listened",
		"S_STATS_TRANSLATED": "Translated",
		"S_STATS_TR_SHARE": "%s of the time",
		"S_STATS_PAIRS_HINT": "Translation by language pair",
		"S_STATS_PRIVACY": "Statistics stay on this computer only: numbers per day, never the text of your dictations.",
		"S_STATS_RESET": "Reset statistics",
		"S_STATS_RESET_ASK": "Reset all statistics? The numbers for every day will be deleted and cannot be brought back.",
		"S_MT_STATS": "Resetting statistics",
		"S_STATS_EMPTY_TITLE": "No dictations yet",
		"S_STATS_EMPTY_SUB": "Hold the shortcut and speak. After the first dictation this tab shows words per day, languages, programs and recognition speed.",
		"S_STATS_WORDS": "one:%d word|other:%d words",
		"S_STATS_DICTS": "one:%d dictation|other:%d dictations",
		"S_STATS_SEC": "%s s",
		"S_STATS_H": "%s h",
		"S_STATS_M": "%s min",
		"S_STATS_HM": "%s h %s min",
		"S_ST_HOTKEY_GO": "Change the shortcut",
		"S_ST_UPD_LAST": "Version %s — the latest",
		"S_ST_UPD_HAVE": "Version %s is available",
		"S_ST_MEM": "%s GB free of %s",
		"S_ST_MEM_SUB": "in memory: %s · on disk: %s, %s GB",
		"S_ST_MEM_NONE": "nothing",
		"S_ST_LANG": "Speech language",
		"S_ST_ASR": "Recognition",
		"S_ST_ON": "on",
		"S_ST_OFF_W": "off",
		"S_ST_ON_F": "on",
		"S_ST_OFF_F": "off",
		"S_ST_ACTIVE": "active",
		"S_ST_IDLE": "not started",
		"S_ST_DISK": "on disk, %s",
		"S_ST_AUTORUN_SUB": "the app will not start by itself",
		"S_ST_OVERLAY_SUB": "shown while recording",
		"S_REPL_LANG": "Rule language",
		"S_REPL_LANG_ALL": "all languages",
		"S_M_CANARY": "English, German, Spanish, French — and translates between them by itself",
		"S_M_QWEN3": "about 30 languages, punctuates by itself; the heaviest and most accurate in the catalog",
		"S_POSTAPI": "External server",
		"S_POST_HINT": "Edits the recognized text by your prompts: removes filler words, fixes punctuation, changes style. Off — the text is inserted as recognized.",
		"S_POST_MODEL": "Model",
		"S_SRC_LOCAL": "Local",
		"S_SRC_USED": "in use",
		"S_HF_GO": "Search",
		"S_POSTAPI_HINT": "Empty by default — all post-processing runs locally. Enter an address and the prompts run on an external server: OpenAI, Groq, your own vLLM — anything with a compatible API.",
		"S_POSTAPI_URL": "Address",
		"S_POSTAPI_URL_SUB": "empty = the local model; example: https://api.openai.com/v1",
		"S_POSTAPI_MODEL": "Model",
		"S_POSTAPI_KEY": "API key",
		"S_POSTAPI_KEY_SET": "key saved (encrypted with Windows DPAPI)",
		"S_POSTAPI_KEY_NONE": "no key",
		"S_POSTAPI_SAVE": "Save key",
		"S_POSTAPI_TIMEOUT": "Response timeout", "S_SEC_SHORT": "s",
		"S_POSTAPI_WARN": "⚠ The recognized text of your dictations will go to this address. Audio never leaves. The key is stored encrypted.",
		"S_POSTAPI_ASK": "Send recognized text to %s? Audio stays on this computer, but the text will leave it.",
		"S_POSTAPI_BADGE": "external server",
		"S_HIST_ADD":       "Add",
		"S_CONTACT_MAIL":   "Email",
		"S_CONTACT_TITLE":   "Get in touch",
		"S_ABOUT_DEPS":      "External dependencies",
		"S_ABOUT_DEPS_HINT": "The libraries and programs this app is built from, and their licences. The address under each one opens the project page.",
		"S_DEP_WHISPER":     "Runs Whisper models. It is a separate program, whisper-server.exe, sitting next to the app: the app hands it the recorded audio and gets text back. Needed whenever a Whisper model serves your language, and for translating speech into English.",
		"S_DEP_LLAMA":       "Runs the editor model — the one that rewrites recognised text according to your prompts. A separate program, llama-server.exe; it starts only when a local editor model is needed. Its second build, llama-server-gpu.exe, runs the translation model on the graphics card, only while subtitles are translated with “Quality”.",
		"S_DEP_VULKAN": "the headers and the import library the graphics card engine is built with; the Vulkan runtime itself comes with the graphics driver",
		"S_DEP_BERGAMOT": "the light translation engine on the processor (fast-translator.exe) and its language packs",
		"S_DEP_SHERPA":      "The second recognition engine: GigaAM, Parakeet, Canary, Qwen and Moonshine run on it. It is what handles Russian speech by default. Lives in sherpa-server.exe and sherpa-online-server.exe.",
		"S_DEP_GGML":        "The maths library whisper.cpp and llama.cpp are built on. It never runs on its own — it does the number crunching inside both engines, using your processor's AVX instructions.",
		"S_DEP_ONNX":        "Runs ONNX models inside sherpa-onnx — without it GigaAM, Parakeet and the rest of that family would not work — and, as onnxruntime.dll next to the program, the sentence end model in punct-engine.exe.",
		"S_DEP_WEBVIEW":     "The bridge between Go and WebView2: it opens this very settings window and lets the page call into the app.",
		"S_DEP_WV2RT":       "The Windows component that actually draws the settings window. It usually comes with Edge; the app only asks it to show its page.",
		"S_DEP_MALGO":       "Microphone capture from Go: opens the chosen device, streams audio while you speak and feeds the level meter on the overlay.",
		"S_DEP_MINIAUDIO":   "The audio library inside malgo. It also plays the start and stop cues.",
		"S_DEP_WS":          "The websocket link to sherpa-server: the app sends audio there and receives the recognised text.",
		"S_DEP_XSYS":        "Windows system calls from Go: global shortcuts, the clipboard, windows, the registry, the tray icon.",
		"S_DEP_WINLOADER":   "Loads the WebView2 libraries into the process. A helper part of go-webview2, never used on its own.",
		"S_DEP_PLEX":        "The interface font. It is embedded in the app, so the window looks the same on any machine even when the font is not installed.",
		"S_DEP_HF":          "The catalogue models are downloaded from. It is contacted only when you press Download yourself.",
		"S_CONTACT_HINT":    "A personal question goes to email. A bug or an idea is better written down in the repository: everyone can see it there, and see what was done about it.",
		"S_CONTACT_REPO":    "Repository",
		"S_CONTACT_ISSUES":  "Bugs and ideas",
		"S_CONTACT_WRITE":   "Write",
		"S_CONTACT_OPEN":    "Open",
		"S_CONTACT_REPORT": "Report",
		"S_CONTACT_COPY": "Copy",
		"S_CONTACT_MAIL_WHY": "A question that is not for everyone: a setting, your work, something personal.",
		"S_CONTACT_REPO_WHY": "The code of the program, every version, and how to build it yourself.",
		"S_CONTACT_ISSUES_WHY": "A bug or an idea in plain sight, with the answer and what was done.",
		"S_DICT_MODEL":     "Recognition model",
		"S_LIB_ACC":        "accuracy",
		"S_LIB_SPD":        "speed",
		"S_NAV_STATE":      "Status",
		"S_NAV_DICT":       "Controls & behaviour",
		"S_NAV_MIC":        "Microphone",
		"S_NAV_MODELS":     "Languages",
		"S_NAV_TEXT":       "Rules",
		"S_NAV_TR":         "Translation",
		"S_NAV_SYSTEM":     "System",
		"S_NAV_ABOUT":      "About",
		"S_STATE_HINT":     "hold it and speak — the text lands where the cursor is",
		"S_STATE_PROC":     "Post-processing",
		"S_STATE_MEM":      "Memory",
		"S_STATE_MEM_SUB":  "models stay loaded, the first phrase has no delay",
		"S_SUB_MINMS":      "ignores accidental key presses",
		"S_SUB_ENTER":      "sends the message right away",
		"S_SUB_CLIP":       "images and files come back as they were",
		"S_SUB_TYPE":       "helps where a field refuses a clipboard paste",
		"S_SUB_THREADS":    "more threads is not always faster — measure on your machine",
		"S_SUB_PUNCT":      "where punctuation and capitals come from",
		"S_SUB_TRTARGET":   "the text is translated into it; the plate dialog offers it first",
		"S_SUB_AUTOSTART":  "turn off if you start the server yourself",
		"S_SUB_PORT":       "the recognizer restarts itself",
		"S_SUB_UPD":        "the only network request besides model downloads",
		"S_STATE_LAST":     "Last dictation",
		"S_STATE_COPY":     "Copy",
		"S_SEC_OVERLAY":    "On-screen overlay",
		"S_SEC_SERVICE":    "Service",
		"S_SEC_LLM":        "Editor model",
		"S_NOT_INSTALLED":  "not installed",
		"S_CHANGE_MODEL":   "Change",
		"S_RETRY":          "Try again", "S_BERR_OPEN": "Open the server settings",
		"S_PICK_MODEL":  "Pick",
		"S_MIC":         "Microphone",
		"S_MIC_DEFAULT": "System default",
		"S_MIC_CHECK":   "Check the microphone", "S_MIC_CHECK_SUB": "three seconds of recording, then a verdict: level, clipping, whether there is speech", "S_MIC_CHECKING": "Checking…",
		"S_MCHECK": "Check installed models", "S_MCHECK_SUB": "compares the files with reference checksums; a damaged model has to be deleted and downloaded again", "S_MCHECK_GO": "Check", "S_MCHECK_RUN": "Checking…",
		"S_IDLE_UNLOAD": "Unload models when idle",
		"S_IDLE_UNLOAD_SUB": "if there was neither dictation nor subtitles for the chosen time, the models free the memory; the next dictation loads the model again, and the text appears a few seconds later",
		"S_IDLE_NEVER": "never",
		"S_IDLE_5": "after 5 minutes",
		"S_IDLE_10": "after 10 minutes",
		"S_IDLE_30": "after 30 minutes",
		"S_IDLE_60": "after an hour",
		"S_HIST_INSERT": "Paste",
		"S_MIC_REFRESH":     "Refresh list",
		"S_MIC_LEVEL":       "Input level",
		"S_MIC_QUIET":       "quiet",
		"S_THREADS":         "CPU threads",
		"S_MINMS":           "Min recording, ms",
		"S_MAXSEC":          "Max recording, s",
		"S_AUTOSTART":       "Start whisper-server automatically",
		"S_PORT":            "Port",
		"S_SERVEREXE":       "whisper-server path",
		"S_THEME_PINK":      "Pink",
		"S_THEME_BLUE":      "Blue",
		"S_THEME_AMBER":     "Amber",
		"S_THEME_GREEN":     "Green",
		"S_THEME_SUB":       "the colour of the window, the plate and the tray icon",
		"S_SKIN_TERMINAL": "Terminal",
		"S_SKIN_SOFT": "Soft",
		"S_SKIN_PAPER": "Document",
		"S_SKIN_FLUENT": "Fluent",
		"S_SKIN_STUDIO": "Studio",
		"S_SKIN_SUB": "font, shape, effects and motion",
		"S_SKIN": "Design",
		"S_WND_CLOSE":       "Close the window",
		"S_WND_MIN":         "Hide to the tray",
		"S_WND_RESTORE":     "Back to the previous size",
		"S_WND_MAX":         "Fill the screen",
		"S_THEME_NEON":      "Neon",
		"S_THEME_EDITOR":    "Editor",
		"S_THEME":           "Colour",
		"S_UPD_FOUND":       "Version %s is out",
		"S_RELOAD_CFG_BTN":  "Re-read",
		"S_RELOAD_CFG_SUB":  "if you edited the file by hand",
		"S_RELOAD_CFG":      "Re-read config.json",
		"S_RESET_ALL_ASK":   "Put every setting back to factory? Models, history and prompts stay where they are.",
		"S_RESET_ALL_BTN":   "Reset",
		"S_RESET_ALL_SUB":   "everything back to factory, except models and history",
		"S_RESET_ALL":       "Reset the settings",
		"S_EXE_WARN":        "The app finds whisper-server next to itself. With a hand-written path, moving the folder stops recognition from starting. Change it?",
		"S_EXE_RESET":       "Reset",
		"S_SERVEREXE_SUB":   "filled in for you; change it only if the server lives somewhere else",
		"S_SERVERURL":       "Remote recognition server (URL)",
		"S_URLHINT":         "If set, the local server is not started",
		"S_REMOTE_WARN":     "Audio will be sent to this server. Local mode is off.",
		"S_REMOTE_ASK":      "Audio will stop being processed on this computer and will be sent to %s. Turn remote mode on?",
		"S_STT_SRV":         "Recognition server",
		"S_STT_SRV_HINT":    "Whisper models are run by a separate program. It can work on this computer or on another one — pick which one to use.",
		"S_SRV_LOCAL":       "On this computer",
		"S_SRV_REMOTE":      "On another computer",
		"S_SRV_REMOTE_HINT": "The same whisper-server, running somewhere else: a home server, a machine with a graphics card, the computer next door.",
		"S_SRV_K_AUTO":      "autostart",
		"S_SRV_K_FILE":      "file",
		"S_SRV_K_ADDR":      "address",
		"S_SRV_K_CHECK":     "last check",
		"S_SRV_NEAR":        "whisper-server.exe next to the app",
		"S_SRV_NOADDR":      "not set",
		"S_SRV_NOCHECK":     "never checked",
		"S_SRV_LOCAL_DLG":   "Local recognition server",
		"S_SRV_ADDR":        "Server address",
		"S_SRV_ADDR_SUB":    "the address of whisper-server on the other machine, port included",
		"S_SRV_ON":          "on",
		"S_SRV_OFF":         "off",
		"S_SRV_K_THREADS":   "CPU threads",
		"S_SRV_K_PORT":      "port",
		"S_SRV_DOWN":       "Recognition is unavailable",
		"S_SRV_DOWN_WHY":   "the remote recognition server is not set up — set its address in the settings",
		"S_SRV_DOWN_GO":    "Open the server settings",
		"S_SRV_WARN_NOW":    "Dictation does not work right now: the remote server is chosen, but its address is not set.",
		"S_SRV_WARN_LATER":  "As soon as a Whisper model is picked, recognition will not work: the remote server address is not set.",
		"S_REMOTE_BADGE":    "REMOTE",
		"S_REMOTE_ABOUT":    "A remote server is set: audio is sent to it, and the promise above does not hold while it is on.",
		"S_SAVED":           "Saved",
		"S_STATE_GET":       "Download",
		"S_OK":              "Yes",
		"S_CANCEL":          "Cancel",
		"S_DL_ASK":          "The \"%s\" model is not downloaded (%s). Start downloading?",
		"S_DL_START":        "Download",
		"S_DL_CANCEL":       "Cancel the download",
		"S_NOT_FOUND":       "none",
		"S_UPD":             "Updates",
		"S_UPD_CHECK":       "Check for updates",
		"S_UPD_AUTO":        "Check on startup",
		"S_UPD_NONE":        "You are on the latest version",
		"S_BADGE_MODELS":    "Installed models",
		"S_BADGE_MISS":      "A model is not downloaded",
		"S_BADGE_SYSTEM":    "Warnings need attention",
		"S_BADGE_HIST":      "Entries in history",
		"S_LOG_OPEN":        "Open the log",
		"S_LOG":             "Log",
		"S_LOG_SUB":         "everything the app writes about itself",
		"S_UPD_AVAIL":       "Version %s is available.",
		"S_UPD_GO":          "Update",
		"S_UPD_ERR":         "Update check failed",
		"S_UPD_DL":          "Downloading the update…",
		"S_AUTHOR_HTML": "<p style=\"font-size:15px;letter-spacing:2px\"><b>Vitalii Yemets</b></p>" +
			"<p>Author and developer of {app} — a local dictation tool for Windows: voice becomes text right at the cursor, no clouds, no subscriptions.</p>" +
			"<p>The project is open: source code, build pipeline and fresh releases live on GitHub.</p>" +
			"<ul>" +
			"<li>Repository: <span class=\"lnk\" onclick=\"appRepoLink()\">github.com/Vitalii-Yemets/holdtotype</span></li>" +
			"<li>Author profile: <span class=\"lnk\" onclick=\"appAuthorLink()\">github.com/Vitalii-Yemets</span></li>" +
			"</ul>" +
			"<p>Found a bug or have an idea — open an issue in the repository.</p>",
		"S_ABOUT_HTML": "<p><b>Voice → text at the cursor position.</b></p>" +
			"<p>Place the cursor in any input field, hold the shortcut, say a phrase, release — the text is inserted automatically.</p>" +
			"<p>Everything runs fully local and offline: audio and text never leave your computer.</p>" +
			"<p class=\"wh\">Tech stack</p>" +
			"<ul>" +
			"<li><b>Go + WinAPI</b> — the client: tray, global hotkeys, overlay, text insertion;</li>" +
			"<li><b>WebView2</b> — the settings window;</li>" +
			"<li><b>whisper.cpp</b> — speech recognition (Whisper models, GGML format);</li>" +
			"<li><b>llama.cpp</b> — post-processing and translation (LLM models, GGUF format);</li>" +
			"<li><b>miniaudio</b> — microphone capture;</li>" +
			"<li><b>Hugging Face</b> — the catalog models are downloaded from.</li>" +
			"</ul>" +
			"<p>Logs never exceed ~2 MB on disk.</p>",
		"S_HELP_HTML": "<p class=\"wh\" id=\"s-what\">What this is</p>" +
			"<p>You speak, and the words appear where the cursor is blinking. As if you had typed them, only faster.</p>" +
			"<p class=\"hdim\">Here is how it looks. You click in a field where you would normally type: an email, a chat, a search box, a document. You hold down two keys and say a phrase in your normal voice. You let go. A second later the phrase is in the field. There is nothing to switch to and nothing to copy: the app works on top of any program and waits for its keys in the background.</p>" +
			"<p class=\"hdim\">All the work is done by your computer. Your voice is not saved: it lives in memory for a few seconds, turns into text and is gone. The app goes online only when you download a model, the translation model or a language pack, search Hugging Face for a model, and when it checks whether a new version is out; the check can be turned off. Anything else goes over the network only if you yourself chose an external server for recognition, post-processing or subtitle translation.</p>" +
			"<p class=\"hdim\">You will see the word “model” a lot below. It is simply a file that knows how to make sense of speech. It is downloaded once and kept in a folder next to the app; the bigger it is, the better it hears and the slower it works. Models are downloaded, unloaded from memory and deleted on the “Models” tab; on the “Languages”, “Post-processing” and “Subtitles & translation” tabs they are only picked from the installed ones.</p>" +
			"<p class=\"wh\" id=\"s-flow\">What happens when you let go of the keys</p>" +
			"<div class=\"hflow\">" +
			"<span>recording</span><em>→</em><span>recognition</span><em>→</em><span>replacements</span><em>→</em><span>commands</span><em>→</em><span>translation</span><em>→</em><span>editing</span><em>→</em><span>insertion</span>" +
			"</div>" +
			"<p>It usually takes a second or two, and there is no need to know the steps. But if the text ever comes out differently from what you expected, this chain makes it easy to see which step changed it.</p>" +
			"<ul>" +
			"<li><b>Recording.</b> While the keys are held, the app listens to the microphone. It ignores a press that is too short, so a key you brush by accident does not start a dictation.</li>" +
			"<li><b>Recognition.</b> Your voice becomes letters. A model does this. Russian is usually handled by GigaAM, Polish by Parakeet, most other languages by Nemotron, and Whisper takes the remaining languages and the translation; these are just names, and you do not have to pick them by hand.</li>" +
			"<li><b>Replacements.</b> Your personal list of “heard → meant”. If the model keeps writing “git hub” instead of “GitHub”, you fix it once, and from then on it is corrected by itself.</li>" +
			"<li><b>Commands.</b> A few phrases work like buttons. Say “new line” and the text moves to a new line, while the words themselves never reach the field.</li>" +
			"<li><b>Translation.</b> If you turned it on, you speak one language and the text lands in another.</li>" +
			"<li><b>Editing.</b> An optional step. A second model tidies up the text: it removes the “um”s and “you know”s, puts in the commas, makes the wording businesslike.</li>" +
			"<li><b>Insertion.</b> The text lands in the field. Whatever was on your clipboard before the dictation is put back.</li>" +
			"</ul>" +
			"<p class=\"hdim\">While all this is going on, a narrow plate at the bottom of the screen shows the name of the current step. It tells you at a glance that the app is busy, not frozen.</p>" +
			"<p class=\"hdim\">If the models were unloaded from memory, by a button or after idle time, the recording still starts at once on the press, and recognition runs as soon as the model has loaded: meanwhile the plate shows the loading, and the text comes a few seconds later than usual.</p>" +
			"<p class=\"wh\" id=\"s-first\">First run</p>" +
			"<p>The first time it starts, the app takes you through three steps. It takes a minute, and then you can dictate.</p>" +
			"<ul>" +
			"<li><b>Which language you will dictate in.</b> The most important question: from your answer the app picks a suitable model and downloads it in the background by itself, with the progress shown. If this language differs from the one the window speaks, a row for the UI language appears right there as well.</li>" +
			"<li><b>Try it.</b> The keyboard shortcut (by default Ctrl and the Windows key; to change it, press whatever is comfortable to hold with one hand), the microphone with a live level bar, and a field to dictate a test phrase into. If the bar does not move when you speak, the wrong microphone is selected. The field comes alive as soon as the model is in place.</li>" +
			"<li><b>All set.</b> The “Start with Windows” switch, and the wizard is done.</li>" +
			"</ul>" +
			"<p class=\"hdim\">You can skip any step and come back to it later: all of it is in the settings. The model keeps downloading in the background even if you move on or finish the wizard before it is done. If you want to go through the wizard again, start the app with <code>-wizard</code> added. It does not show up again after an update.</p>" +
			"<p class=\"wh\" id=\"s-overlay\">The plate at the bottom of the screen</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hpill\"><span class=\"hdot\"></span><span>Speak…</span><span class=\"hbars\"><i style=\"height:6px\"></i><i style=\"height:13px\"></i><i style=\"height:9px\"></i><i style=\"height:16px\"></i><i style=\"height:7px\"></i><i style=\"height:12px\"></i></span><span>✕</span></div>" +
			"<div class=\"hcap\">this is how the app shows that it hears you</div>" +
			"</div>" +
			"<p>While you dictate, this is the only thing on the screen. The plate is small, does not grab the mouse and does not get in the way of your work: it simply tells you what is happening to your phrase right now.</p>" +
			"<ul>" +
			"<li><b>“Speak…”</b> Recording is on. The bars next to it jump in time with your voice. If they lie still, you cannot be heard, and there is no point in going on.</li>" +
			"<li><b>“Transcribing…”</b> You let go of the keys, and the model is at work. Usually a second or two. The very first dictation after startup takes longer: that is when the model is being loaded into memory.</li>" +
			"<li><b>“Translating…”</b> Translation is in progress.</li>" +
			"<li><b>“Editing: Cleanup (1/2)”</b> The second model is editing the text. You can see which instruction is being carried out and how many there are in total.</li>" +
			"<li><b>“Inserted: 128 chars”</b> Done, the text is already in the field. The plate fades out by itself after a couple of seconds.</li>" +
			"<li><b>The cross.</b> Changed your mind? Click it at any step. The recording is thrown away, and nothing reaches the field.</li>" +
			"</ul>" +
			"<p class=\"hdim\">The plate can be turned off, put in any corner, tied to the cursor, or simply dragged with the mouse to where it is out of the way. That is on the “Controls & behaviour” tab.</p>" +
			"<p class=\"wh\" id=\"s-state\">The “Status” screen</p>" +
			"<p>This screen answers one question: can you dictate right now? If not, it tells you why and gives you a button that takes you to where it gets fixed. The first block is “Summary”: readiness to dictate, subtitles, the version, memory and statistics. Every jump in the settings window, whether a button, an arrow or a plate, opens the right tab and highlights the place it led to for a couple of seconds, the way the settings search highlights what it found.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hcard\"><span class=\"hled\"></span><div class=\"ht\"><b>Ready to dictate</b><span>hold it and speak — the text lands where the cursor is</span></div><span class=\"hkey\">ctrl</span><span style=\"color:var(--dim)\">+</span><span class=\"hkey\">win</span></div>" +
			"<div class=\"hcap\">the green square means the app is listening for its keys</div>" +
			"</div>" +
			"<p>The top card comes in three kinds. <b>Green</b>: all is well, with a reminder of the keys next to it. <b>Yellow</b>: you switched the app off from the tray icon next to the clock, and the keys do nothing until you press “Switch on” right there on the card. <b>Red</b>: the settings contradict each other. Recognition on another computer is chosen, but no address is given. On the red card the “Open the server settings” button leads to the server choice on the “System” tab.</p>" +
			"<p>Below it is what you will usually just glance at:</p>" +
			"<ul>" +
			"<li><b>Subtitles.</b> The card right under the top one: whether subtitles are off, loading their model, running or restarting, with the model and how the text arrives, their shortcut when one is set, a button that starts or stops them, and an arrow to the “Subtitles & translation” tab. Under it are the “Translation” and “Save the transcript” switches and three small layout cards, the same as on the “Subtitles & translation” tab: in two rows, in two columns or translation only. While the “Save the transcript” switch is on, what is heard and its translation are written to text files. It takes effect at once, even while subtitles are running. The “Start manually” button starts subtitles right here; when they have no shortcut of their own, an “Assign…” button stands in its place and sets one. When subtitles listen to chosen programs or to the microphone as well, the line under the title names them — “listening to Zoom Meetings and the microphone” — and when none of the chosen programs plays sound, it says whom subtitles are waiting for.</li>" +
			"<li><b>Version.</b> The build number and the “Check” button, which asks whether a newer version is out. If one is, the app says so right here.</li>" +
			"<li><b>Memory.</b> How much of it is free, which model is sitting in it now, and how much all the models take up on disk. The “Unload” button frees the memory at once, for example before a heavy game. The next dictation after an unload is not lost: the recording starts at once, the model loads meanwhile, and the text appears a few seconds later.</li>" +
			"<li><b>Statistics.</b> The card under the version and memory: how many words and dictations today and in the chosen period, how much time the period saved at your typing speed, and under the numbers a bar chart of words over that period. The period is picked with the buttons in the card's header: “Week”, “Month”, “Quarter”, “6 months”, “Year”, “All time” and “Custom range”; it is the same choice as on the “Statistics” tab, and the program remembers it. “Custom range” opens the tab, where the dates are set. Before the first dictation the card holds one line saying what will appear there. The arrow opens the “Statistics” tab.</li>" +
			"<li><b>Quick settings.</b> Five cards with the things you use most: microphone, language, plate, sound, start with Windows. They show how things are set right now, and the arrow takes you to the tab where that is changed. There are deliberately no switches here, so nothing gets flipped in passing.</li>" +
			"<li><b>Models.</b> What is installed, what is working right now, which languages each one is responsible for, and what is just sitting on disk.</li>" +
			"</ul>" +
			"<p class=\"wh\" id=\"s-system\">The “System” tab</p>" +
			"<p>How the app looks, how it gets along with Windows, and a few service buttons. In everyday life you come here about once a year.</p>" +
			"<p class=\"hsub\">How the app looks</p>" +
			"<p>Three rows: interface language, design and colour. They have no effect on how the app works.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>UI language</td><td>The language of the settings window and of the captions on the plate. It has nothing to do with the dictation language: the window can be in English while you speak German.</td></tr>" +
			"<tr><td>Design</td><td>The overall look. There are seven: “Editor” (the default: dark grey with blue), “Fluent” (like Windows 11 Settings), “Studio” (graphite with orange, almost no rounded corners), “Soft” (light lilac, rounded), “Document” (paper with blue), “Neon” (purple with a pink-to-turquoise gradient) and “Terminal” (green letters on black, brackets around the buttons). All seven use one font, IBM Plex Mono. You pick one with a card: each shows a small window in that design with its name, and the settings window changes at once.</td></tr>" +
			"<tr><td>Colour</td><td>A tint for “Terminal” only: green, amber, blue, pink. The plate and the tray icon take the same colour. The other designs have colours of their own, and the row is hidden.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Startup and updates</p>" +
			"<p>This is where you decide whether the app starts with the system and whether it keeps an eye out for new versions.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Start with Windows</td><td>The app starts when you sign in and waits for your keys. It is an ordinary entry in the startup list, the same kind you could add there yourself.</td></tr>" +
			"<tr><td>Check on startup</td><td>Once, at startup, the app asks whether a newer version is out. Apart from downloading models, it never goes online. Turn this off, and you will find out about new versions on your own.</td></tr>" +
			"<tr><td>Updates</td><td>The “Check for updates” button checks right now. If there is a newer version, the app downloads it and installs it on top: the settings, models and history stay where they are.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Service</p>" +
			"<p>Three buttons for when something has gone wrong.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Log</td><td>The “Open the log” button opens the file where the app writes down what it did: which model started, how long recognition took, when models were unloaded, where an error happened. The reason is usually spelled out in words, not codes. The file does not grow forever: old lines give way to new ones.</td></tr>" +
			"<tr><td>Re-read config.json</td><td>All the settings live in one text file next to the app. If you edited it by hand or brought it from another computer, this button picks up the changes without a restart.</td></tr>" +
			"<tr><td>Reset the settings</td><td>Puts everything back the way it was after installation. Downloaded models and history stay where they are: only the settings are wiped.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Recognition server</p>" +
			"<p>Speech is handled by a separate small program. Normally it sits next to the app and starts by itself, and you do not need to think about it. But it can also live on another computer: for example, a home machine with a powerful graphics card, while you dictate from a light laptop. You choose with the mark on a card.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"srccard on\"><h3 class=\"srchead\"><span class=\"hpick on\"></span>On this computer</h3><div class=\"sum\"><div class=\"sumrow\"><span class=\"sumk\">CPU threads</span><span class=\"sumv\">4</span></div><div class=\"sumrow\"><span class=\"sumk\">autostart</span><span class=\"sumv\">on</span></div><div class=\"sumrow\"><span class=\"sumk\">port</span><span class=\"sumv\">8910</span></div><div class=\"sumrow\"><span class=\"sumk\">file</span><span class=\"sumv off\">whisper-server.exe next to the app</span></div></div><div class=\"acts\"><button type=\"button\" class=\"mini\" tabindex=\"-1\">Edit</button></div></div>" +
			"<div class=\"hcap\">the chosen card is highlighted</div>" +
			"</div>" +
			"<p>The “Edit” button opens a window with four settings. They all come with default values, and you can almost always leave them alone.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>CPU threads</td><td>How many processor cores to give to recognition. More cores means faster, but only up to a point: beyond it there is no gain, and other programs start to lag.</td></tr>" +
			"<tr><td>Start whisper-server automatically</td><td>The app starts the recognizer by itself. There is only one reason to turn this off: you start it by hand and do not want the app to interfere.</td></tr>" +
			"<tr><td>Port</td><td>The number the app uses to talk to the recognizer inside your own computer. It is not visible from outside. Change it only if another program has taken this number.</td></tr>" +
			"<tr><td>whisper-server path</td><td>Where the recognizer lives. It is filled in for you. Type your own only if you deliberately put it somewhere else: otherwise, once you move the folder, dictation will no longer start.</td></tr>" +
			"</table>" +
			"<p>The second card has a single setting: the address of the computer on the network, for example <code>http://192.168.1.50:8080</code>. Keep in mind that in this setup your recorded voice goes to that machine, and over a plain address it travels unencrypted. That is fine on a home network, but better not to work like this over the internet. The “Test connection” button on this card checks that the other computer answers.</p>" +
			"<div class=\"hbad\">If “On another computer” is chosen but no address is filled in, and Whisper serves your language, dictation will not work. The app tells you so with a red card on “Status”, a red mark next to “System” and a line at the bottom of the window.</div>" +
			"<p class=\"wh\" id=\"s-library\">The “Models” tab</p>" +
			"<p>All the app’s models are gathered here: the ones already on the computer and the ones that can be downloaded. The other tabs only pick a model from the installed ones.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Installed models</td><td>Each model is one row: the name, what it is used for right now, accuracy and speed, the size. A model sitting in memory wears an “in memory” plate and an unload icon: on a recognition model it unloads recognition, on an editor model only that model. The cross deletes a model, but the app asks first, and the question says what happens next. A model nothing uses is simply deleted. The languages a model served go over to the Auto-detect model; if that one is not on the computer, the question warns that dictation in those languages will not work until you download it. When the Auto-detect model itself is deleted, Auto-detect moves to another installed model, and if there is none, dictation will not work until you download a new one. An unused model shows a plate that leads to where it is turned on.</td></tr>" +
			"<tr><td>Models to download</td><td>Recognition models for dictation and subtitles, translation models for subtitles, and the Horizon Punctuation Small model, which finds where a sentence ends for “Translate whole sentences”. A translation model shows how much graphics card memory it takes and whether it fits yours; one that does not fit cannot be downloaded. The “Terms of use” plate opens the terms of that very model. The arrow downloads a model, the cross cancels the download; a downloaded model moves to “Installed models”.</td></tr>" +
			"<tr><td>Search on Hugging Face</td><td>Editor models for post-processing. Type a name and press Enter or the magnifier; the cross clears the search. A downloaded model appears among the installed ones, and it is turned on on the “Post-processing” tab.</td></tr>" +
			"<tr><td>Your own model</td><td>If you have a recognition model of your own, put it into the models folder and restart the app: it shows up in the lists for the languages it understands. The “Open the folder” button opens the models folder; the block also shows which files Whisper and sherpa-onnx need.</td></tr>" +
			"<tr><td>Unload models when idle</td><td>If there was neither dictation nor subtitles for the chosen time — 5, 10 or 30 minutes or an hour — the program unloads every model in memory: recognition and the editor model. It is the same as the “Unload” button on “Status”: the next dictation is recorded at once, the model loads meanwhile, and the text appears a few seconds later. By default the models stay loaded.</td></tr>" +
			"<tr><td>Check installed models</td><td>Compares the downloaded files with reference checksums. Useful if the connection dropped during a download; a damaged model has to be deleted and downloaded again.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-mic\">The “Microphone” tab</p>" +
			"<p>More than half of all failed dictations come down not to the model or the settings but to the microphone: the wrong one is being listened to, or you can barely be heard. This tab has everything you need to check that in half a minute.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Microphone</td><td>Which device to listen to. The “System default” option means “whatever is selected in Windows”, which is handy if you switch between a headset and no headset: the app follows the system by itself.</td></tr>" +
			"<tr><td>Refresh list</td><td>Needed if you plugged in a headset after the app had started: the list is read again.</td></tr>" +
			"<tr><td>Input level</td><td>A live bar. Say something, and the bars should move noticeably. If they do not, the microphone is muted in Windows or the wrong one is selected.</td></tr>" +
			"<tr><td>Check the microphone</td><td>Three seconds of recording and a verdict in plain words: is it loud enough, is there clipping (when the sound crackles because the microphone is too close), and can speech be heard at all. It runs from the “Test” button.</td></tr>" +
			"<tr><td>Recording sound cues</td><td>A short sound at the start and at the end of recording. Especially useful if you turned the plate off: then at least you can hear that recording has started.</td></tr>" +
			"<tr><td>Cue sound</td><td>Which sound exactly: Windows voice, chime, marimba and a few more. The button next to it plays the selected one, so you do not have to guess from the name.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-hist\">The “History” tab</p>" +
			"<p>The history is a list of what you have dictated. Text only: your voice is never saved, anywhere. It is off by default, and that is deliberate: dictations often contain personal things.</p>" +
			"<p>It is worth turning on if you have ever been in one of these situations: you pasted text into the wrong window and it was lost; you need to repeat a long phrase; you want to find what you dictated yesterday and send it again.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hrow\"><label>How long to keep</label><span class=\"hnum\"><span class=\"hfld\">7</span><span class=\"hspin\"><i>▲</i><i>▼</i></span></span><span class=\"hfld\">days</span></div>" +
			"<div class=\"hrow\"><label>How many entries to keep</label><span class=\"hnum\"><span class=\"hfld\">200</span><span class=\"hspin\"><i>▲</i><i>▼</i></span></span></div>" +
			"<div class=\"hcap\">the period can be set in minutes, hours or days, with any number</div>" +
			"</div>" +
			"<table class=\"hopt\">" +
			"<tr><td>Keep a history of dictations</td><td>The main switch. Turn it off, and new entries stop appearing while the old ones are erased.</td></tr>" +
			"<tr><td>How long to keep</td><td>How long before an entry disappears by itself. You can set five minutes if you only need the history for when something lands in the wrong place, or thirty days.</td></tr>" +
			"<tr><td>How many entries to keep</td><td>A second limit, by count. It works together with the first: whichever is reached first applies. With “7 days and no more than 50”, the fifty-first entry pushes out the oldest one, even if the week is not over yet.</td></tr>" +
			"<tr><td>Never record from these programs</td><td>A list of exceptions. Whatever you dictate into these windows (a bank, a password manager, a work chat) stays out of the history, while dictation itself works as usual. You can pick a program from the list of open windows instead of hunting for its file name. The “Add a program” button opens a window: write the program’s name, keepass.exe for example, or pick it among the ones open right now.</td></tr>" +
			"</table>" +
			"<p>You can do four things with each entry. <b>Copy</b>: the text goes to the clipboard. <b>Paste</b>: the app asks you to show it where. Click the field you want in any program, and the text lands there. <b>Delete</b>: removes that one entry. <b>Search</b>: looks both in the text and in the program name. The “Clear” button wipes everything at once, so it asks for confirmation.</p>" +
			"<p class=\"hdim\">On the right of each entry it says when the entry will disappear, such as “till Sep 7”, and on the last day this label turns yellow.</p>" +
			"<p class=\"wh\" id=\"s-dict\">The “Controls & behaviour” tab</p>" +
			"<p>How dictation starts and how the text gets into the field. You come here when something does not work the way you want: the keys are awkward, the text does not appear, Enter gets pressed by itself.</p>" +
			"<p class=\"hsub\">Keys</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Keyboard shortcut</td><td>Press “Change…” and hold whatever is comfortable for you. The app captures this combination across the whole system, so do not pick one that is already taken, such as Ctrl+C. Combinations with the Windows key are the least likely to be taken. A language can have a shortcut of its own, set on the “Languages” tab.</td></tr>" +
			"<tr><td>Mode</td><td>With “hold”, it records while the keys are held down: let go, and the phrase goes off to be processed. With “toggle”, the first press starts recording and the second stops it. The second mode suits long monologues, when your hand gets tired of holding the keys.</td></tr>" +
			"<tr><td>Stop on silence</td><td>Only in “toggle” mode. Once you have said something, a pause as long as the one set in “Pause before stopping, ms” ends the recording by itself, as if you had pressed the shortcut again, and the plate says “Stopped on silence”. It never stops before your first words, so you can gather your thoughts after pressing; if you say nothing at all, the “Max recording, s” limit still ends it. With “Press Enter after paste (auto-submit)” on, a pause sends the message, so pick a longer pause.</td></tr>" +
			"<tr><td>Min recording, ms</td><td>How short a press counts as accidental. Brush the keys for a split second, and the app stays quiet instead of inserting a scrap of a word.</td></tr>" +
			"<tr><td>Max recording, s</td><td>A safeguard against a forgotten key: the recording stops by itself instead of recording into the void for half an hour.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">How the text is inserted</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Press Enter after paste (auto-submit)</td><td>The text is not just inserted but sent right away: the message goes out, the search runs. In a messenger this saves you a keystroke; in an email or a document it will almost certainly get in the way.</td></tr>" +
			"<tr><td>Restore clipboard after paste</td><td>Insertion goes through the clipboard, and the app puts back whatever was there: a picture, a file, a copied piece of text. Leave it on if you often copy things and do not want to lose them.</td></tr>" +
			"<tr><td>Insert character-by-character instead of the clipboard</td><td>Instead of pasting the text in one piece, the app types it out as if you were typing. It is slower, but it helps where pasting from the clipboard is blocked: some banking forms, terminals, old programs.</td></tr>" +
			"<tr><td>Delay before inserting</td><td>A short pause before the text is handed to the window. Rarely needed: sometimes a program is not ready to take the text in time, and the start of the phrase gets lost.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">On-screen overlay</p>" +
			"<p>This is where you decide whether to show the plate at all, and where exactly.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Show the plate</td><td>Turn it off if it gets in the way or the sound cues are enough for you.</td></tr>" +
			"<tr><td>Where to show the plate</td><td>A diagram of the screen with nine spots: click the corner where the plate will not be in the way.</td></tr>" +
			"<tr><td>At the cursor</td><td>The plate appears next to where you are dictating. If the program does not report where the cursor is, it appears next to the mouse pointer.</td></tr>" +
			"<tr><td>Your own spot</td><td>You can simply drag the plate with the mouse, and it remembers the spot.</td></tr>" +
			"<tr><td>Screen</td><td>Which monitor to show it on, if you have more than one.</td></tr>" +
			"<tr><td>Show the recognised text</td><td>After insertion the plate shows the phrase itself rather than the number of characters. Handy for checking, but anyone looking at your screen will see the phrase too.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-models\">The “Languages” tab</p>" +
			"<p>Here you say which language you will dictate in, and the app decides what to recognize it with. There are several models: some are fast, some are accurate, some know rare languages.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Source speech language</td><td>The language you speak. If you speak several, choose “Auto-detect”: the model works it out by itself, though a little more slowly and a little less accurately than when the language is named outright.</td></tr>" +
			"<tr><td>Which model serves which language</td><td>Click a language, and a list of the installed models that know it unfolds, with ratings for speed and accuracy and their memory. If the recommended model is not downloaded yet, it stands last: turn it on, and the app offers to download it. Other models are downloaded on the “Models” tab. This way one language can keep a fast model while another gets an accurate one. The separate “Auto-detect” row is shared: its model serves every language that has no model of its own, and those languages are greyed out in the list. It is also the one that works out which language is being spoken when no source speech language is set.</td></tr>" +
			"<tr><td>Own shortcut</td><td>Inside an unfolded language there is room for a combination of its own. Hold it, and the dictation is in this language with its model, replacements and rules, whatever the source speech language says; the main shortcut keeps the language chosen above. This is how you dictate in English with one combination and in your own language with another, without opening the settings. The plate shows the language code while it records. A combination cannot repeat the main one or another language’s.</td></tr>" +
			"</table>" +
			"<div class=\"hshot\">" +
			"<div class=\"hrow\"><label>Russian<span class=\"hs\">GigaAM v3 · accuracy 5 of 5 · speed 5 of 5 · 232 MB</span></label><span class=\"hchip\"><i></i>active</span></div>" +
			"<div class=\"hrow\"><label>English<span class=\"hs\">as Auto-detect · Nemotron 3.5</span></label><button class=\"hbtn\">Pick</button></div>" +
			"<div class=\"hcap\">you can see which model handles a language and what it costs in speed and disk space</div>" +
			"</div>" +
			"<p class=\"hsub\">Translation</p>" +
			"<p>Some models can do more than write down what you said: they can translate it straight away. You speak one language, and the text lands in the field in another. Whisper does the translating: into English with its own built-in translation task, into other languages by being told that the output language is the language of the speech; for distant language pairs the quality is uneven. If the chosen model cannot translate, an orange line appears next to the switch: if Whisper is installed, the plate offers to translate with it; otherwise the text stays in the source speech language.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Change the text output language</td><td>Turns translation on.</td></tr>" +
			"<tr><td>Default text output language</td><td>Which language to translate into if you did not pick another one during the dictation itself.</td></tr>" +
			"<tr><td>Ask for the text output language</td><td>You can skip the question and always translate into the default language. You can be asked every time: after a dictation, buttons with languages appear on the plate. Or you can be asked with a timeout: the same buttons, but if you do not press one in time, the default language is used. The “Timeout, sec” row is how many seconds the plate waits for a choice before it takes the default language.</td></tr>" +
			"<tr><td>Languages in the dialog</td><td>Which languages to offer as these buttons. Keep the two or three you really use, or choosing will take longer than speaking.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-rules\">The “Rules” tab</p>" +
			"<p>Three lists that fix the text automatically, before it even reaches the window. All three are optional: the app works perfectly well without them.</p>" +
			"<p class=\"hsub\">Punctuation and capitals</p>" +
			"<p>Where the full stops, commas and capital letters in the text come from. There are three options: <b>from the model</b> (the model puts them in as it heard them; fast and usually enough), <b>by the editor model</b> (a second model adds the marks; neater, but every dictation takes a few seconds longer) and <b>strip</b> (the text comes out as one run with no marks; rarely needed, for a search box, say).</p>" +
			"<p class=\"hsub\">Dictionary</p>" +
			"<p>A list of words the model usually does not know: surnames, company names, professional terms. It is not an order to write them this way but a hint: when it hears something similar, the model is more likely to choose your version.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hchips\"><span class=\"hchip\">GitHub</span><span class=\"hchip\">Docker</span><span class=\"hchip\">Kubernetes</span><span class=\"hchip\">HoldToType</span></div>" +
			"<div class=\"hcap\">words are added one at a time and live as separate cards</div>" +
			"</div>" +
			"<p class=\"hdim\">Only Whisper models read the dictionary. Nemotron, Parakeet, GigaAM and the other models do not take hints at all: for them, the tool is the replacements list below. The default set of words follows the language until you write your own.</p>" +
			"<p class=\"hsub\">Replacements after recognition</p>" +
			"<p>Also a list of words, but it works differently: this is no longer a hint but a guarantee. Whatever appears on the left becomes what is on the right. Each replacement has three settings: <b>Whole words only</b> (then “cat” will not touch “catalog”, which is usually what you want), <b>Match letter case</b> (then “Go” and “go” count as different words) and <b>Rule language</b> (the replacement fires only when you dictate in that language).</p>" +
			"<p class=\"hsub\">Voice commands</p>" +
			"<p>Phrases that do not go into the text but perform an action. A line break, a new paragraph and your own text are found as whole words anywhere in the phrase. Cancelling and the shaping commands work only at the end of the dictation, erasing only when said on its own. A shaping command said on its own applies to the next dictation, and the plate shows “Next phrase: …”.</p>" +
			"<ul>" +
			"<li><b>“new line”</b>: start a new line;</li>" +
			"<li><b>“new paragraph”</b>: leave an empty line between paragraphs;</li>" +
			"<li><b>“cancel”</b>: throw the phrase away and insert nothing;</li>" +
			"<li><b>“delete that”</b>: erase what the program inserted last;</li>" +
			"<li><b>“as a heading”</b>: put a mark before the phrase, # by default, and an empty line after it;</li>" +
			"<li><b>“as a list”</b>: split the phrase at commas, semicolons and the word “and” into lines that start with a dash;</li>" +
			"<li><b>“with a capital”</b>: start the phrase with a capital letter;</li>" +
			"<li><b>“in quotes”</b>: wrap the phrase in quotation marks;</li>" +
			"<li><b>“no full stop”</b>: drop the full stop at the end;</li>" +
			"<li><b>your own command</b>: insert a ready-made piece of text, such as a signature, an address or a standard reply.</li>" +
			"</ul>" +
			"<p>Erasing removes only what the program itself inserted last, and only if nothing has been typed or clicked since, the window is the same, the text had no line breaks and was not sent with Enter, and no more than five minutes have passed. Text that was already in the window is never touched.</p>" +
			"<p class=\"hdim\">The “Add a word” button opens a field where several words can be written at once, separated by commas; words already in the dictionary are skipped. “Add a replacement” opens a window where you write what is heard and what it should become, and pick the three switches. “Add a command” opens a window with the phrase, an action from a list and, for your own command, the text it inserts.</p>" +
			"<p class=\"wh\" id=\"s-post\">The “Post-processing” tab</p>" +
			"<p>Post-processing is a second model that rewrites the recognized text according to your instruction. For example: “remove filler words and repetitions”, “turn this into a business email”, “make it a list”. The instruction is written in ordinary words and is called a prompt.</p>" +
			"<p>It is off by default, and here is why: it is the only step that noticeably slows dictation down. Instead of a second or two, insertion takes several seconds, and on a weak machine as many as ten.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Turn on post-processing</td><td>The main switch. While it is off, nothing else on the tab works, and the text is inserted as it was recognized.</td></tr>" +
			"<tr><td>Model · Local</td><td>An editor that runs on your computer. Nothing leaves it, but it needs memory: such models weigh a gigabyte or more. The model is picked from a list of the installed ones; finding and downloading another one, or deleting one you do not need, is done on the “Models” tab.</td></tr>" +
			"<tr><td>Model · External server</td><td>Instead of your own model, the text is sent to an outside service: OpenAI, Groq or a server of your own. Faster and smarter, but the text leaves your computer. The access key is stored encrypted, and the “Test connection” button checks that the address and the key work. The “Set up” button opens a window with the address, the model and the key, and “Clear” erases them.</td></tr>" +
			"<tr><td>Prompts</td><td>Your instructions to the editor. The checked ones are applied in turn, from top to bottom: first, say, the cleanup, then the business style. If nothing is checked, post-processing does nothing, and the app warns you about it with a yellow line. The “Add” button opens a window where you write the name of a new prompt and its text.</td></tr>" +
			"</table>" +
			"<div class=\"hwarn\">Your voice never goes to an external server, only the recognized text. But that text does leave, so turn this on knowingly.</div>" +
			"<p>Each prompt has a <b>name</b> (that is how it shows on the plate while it works), the <b>instruction text</b> in ordinary words, an optional <b>shortcut of its own</b> (dictating with it runs the phrase through this prompt alone, skipping the others) and a <b>test</b>: a field where you can type a phrase and see what comes out, without dictating anything.</p>" +
			"<p class=\"wh\" id=\"s-subs\">The “Subtitles & translation” tab</p>" +
			"<p>Subtitles write down what the computer plays — a call, a video, a lecture — and show the words in a small window that stays on top of the other windows. It is the same recognition as for dictation, only the sound comes from the speakers instead of the microphone, and dictation keeps working while subtitles run. The app’s own cues are not written down.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"lays\"><div class=\"srccard lay on\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"188.50\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"30.35\" width=\"91.83\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"40.83\" width=\"217.49\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"51.30\" width=\"145.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"2.92\" y=\"38.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"116.50\" y=\"36.50\" width=\"18\" height=\"4\" rx=\"2\" style=\"fill:var(--bg);stroke:var(--dim);stroke-width:1\"/></svg><span class=\"srchead\"><span class=\"hpick on\"></span>in two rows</span></div><div class=\"srccard lay\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"107.33\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"30.35\" width=\"77.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"40.83\" width=\"97.99\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"51.30\" width=\"58.33\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"130.67\" y=\"19.87\" width=\"92.53\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"30.35\" width=\"108.72\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"40.83\" width=\"69.40\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"51.30\" width=\"83.28\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"126.00\" y=\"15.00\" width=\"1.00\" height=\"42.08\" style=\"fill:var(--line)\"/><rect x=\"124.50\" y=\"28.59\" width=\"4\" height=\"18\" rx=\"2\" style=\"fill:var(--bg);stroke:var(--dim);stroke-width:1\"/></svg><span class=\"srchead\"><span class=\"hpick\"></span>in two columns</span></div><div class=\"srccard lay\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"217.49\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"30.35\" width=\"174.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"40.83\" width=\"203.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"51.30\" width=\"145.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/></svg><span class=\"srchead\"><span class=\"hpick\"></span>translation only</span></div></div>" +
			"<div class=\"hcap\">the subtitles window with translation: in two rows, in two columns and translation only</div>" +
			"</div>" +
			"<table class=\"hopt\">" +
			"<tr><td>Start subtitles</td><td>Starts and stops them. The line beside it says what is going on: off, loading the model, listening, or recognition restarting. The tray menu, a shortcut of their own and the cross on the window do the same.</td></tr>" +
			"<tr><td>Shortcut</td><td>Starts and stops subtitles from any window. It never starts a dictation and cannot repeat another shortcut.</td></tr>" +
			"<tr><td>What to listen to</td><td>“All computer sound” — subtitles hear everything the computer plays, as before. “Chosen programs” — only the programs you switch on in the “Programs with sound” list, for example a call without music and notifications. The list shows the programs that have sound now and the ones chosen earlier, even when they are not running; each has its icon, its state — “playing sound”, “silent” or “not running” — and a level bar: bright for the ones switched on, dim for the ones that sound but are not heard by subtitles. Several programs can be on at once, and “Refresh” reads the list again. A program is chosen whole, with all its processes, so one browser tab cannot be picked on its own. A program started from a chosen one may be heard together with it: Windows gives out the sound of a program together with the sound of the programs it started. If none of the programs switched on plays sound and the microphone is off, subtitles wait and say so instead of falling back to all the sound; programs that start or stop playing are picked up without a restart. If Windows cannot give out the sound of a single program, this card is not available and subtitles listen to all the sound.</td></tr>" +
			"<tr><td>Hear my microphone too</td><td>Adds the microphone chosen for dictation to the chosen sound; dictation itself keeps working as usual. Your speech goes where the rest of the subtitles go: into the subtitles window, into the translation — including an outside translation server if that is the one chosen — and into the transcript when it is saved. Use headphones, or the microphone hears the other people a second time. If the microphone cannot be opened, subtitles go on without it and the log says why. While the microphone is heard, subtitles do not wait for silent programs: the line under their title says they are listening to the microphone and the chosen programs are quiet for now.</td></tr>" +
			"<tr><td>Speech language</td><td>The language of what you listen to, separate from the language you dictate in. The model is the one the “Languages” tab gives that language. A streaming model writes the words as they are spoken; the others write each phrase after it ends. A Whisper model needs many seconds per phrase on a processor, so its text lags well behind the speech; phrases that pile up go to it together and come out as one line. If the model of this language is not installed or would lag far behind, an “Open “Languages”” button appears beside it.</td></tr>" +
			"<tr><td>Translation</td><td>The switch in the heading turns translation on, and “Translation language” picks the language. With translation the window has two parts: what was said above in a dimmer colour, the translation below; the border between them can be dragged with the mouse, and “Rows of text” then counts for each part. The window title says “Translation” and the languages, for example EN → RU. The speech is cut into phrases as it goes, and every phrase goes to translation at once; the translator gets the previous phrases with it, so a sentence cut into pieces is translated as one. A phrase that could not be translated is shown as heard. When translation is on but nothing can translate, a line under the “Translation” heading says why — it is the only place on the tab that says the window shows the text without translation. The translation is saved as a separate file next to the transcript. The translator is chosen in the “Translator” block below, with one of its three cards; the program never changes it by itself.</td></tr>" +
			"<tr><td>Translate whole sentences</td><td>Cuts speech for translation at the ends of sentences instead of at pauses: a small punctuation model on the processor finds by meaning where a sentence ends, and the translator gets the whole sentence, so the translation comes a little later. If a sentence runs longer than eight seconds, the “Quality” translator and the external server first show a draft translation of what has been said, and when the sentence ends the translation of the whole sentence replaces it; only that one goes into the transcript. This needs the Horizon Punctuation Small model, 289 MB. Until it is there, the row says “There is no model for this yet.” and has a button that downloads the model and turns the setting on once it is in; during the download you see the percentage and a cross that cancels it. The model is deleted on the “Models” tab. Without the model, or if it stops answering, speech is cut at pauses as before.</td></tr>" +
			"<tr><td>Quality</td><td>A translation model on the graphics card: it translates best, phrase by phrase, a moment after the speech. The translator works out the topic of the conversation and its terms by itself, from what has already been said, and keeps the terms the same for the whole conversation. Below that the card lists the downloaded translation models as the same cards as the models on the “Languages” tab: the name, accuracy and speed bars, how much graphics card memory it needs and how much disk it takes. The one whose switch is on translates; to change the model, switch on another one. We recommend Gemma 4 E4B: it is more precise with terms. A model that does not fit the graphics card or is still downloading cannot be chosen: its card says why or shows the percent and a cross that cancels the download. Your own .gguf file from the models folder is in the list too, but it is not checked, and translation with it may not work. Other models are downloaded and deleted on the “Models” tab; the plate under the list leads there. When there is no model yet, the card offers to download the recommended one, and if it would not fit your graphics card, it says why instead of offering it. The model is loaded onto the graphics card when subtitles start and leaves it when they end; if you change the model during subtitles, the new one is loaded and the phrases wait for it.</td></tr>" +
			"<tr><td>Fast</td><td>A light translation engine on the processor: a phrase takes a few hundredths of a second, and the translation is more literal than the model’s. It needs language packs of about 35 MB each. The “language packs” row shows the pairs you added, for example English → Русский; “Add a pack” opens the list of pairs into the current translation language with the size still to download, and a click on a pair starts the download. Packs exist only to and from English, so other pairs are translated in two steps, through English, and need both packs; a shared pack is downloaded once. The cross next to a pair cancels the download or, on a second click, removes the pair together with the packs no other pair needs. When the speech language is detected automatically, it is recognized from the first words, and speech that has a pack is translated.</td></tr>" +
			"<tr><td>External server</td><td>The same server as on the “Post-processing” tab: OpenAI, Groq, your own vLLM — anything with a compatible API. It is set up and tested on this card the same way as there, and a change in one place shows in the other; setting it up here does not turn the server on for post-processing. Every finished phrase of the subtitles is sent to this server; audio never leaves. The “Test connection”, “Clear” and “Set up” buttons work as they do on the “Post-processing” tab.</td></tr>" +
			"<tr><td>Subtitles window</td><td>Where it stands, how large it is and how large the letters are. “Layout” puts the two parts of a window with translation one above the other — “in two rows” — or side by side, “in two columns”: what is heard on the left, the translation on the right; the border between the columns can be dragged with the mouse too, and each column takes the whole height of the window, so it holds twice as many rows. Without translation the cards do nothing. The third card, “translation only”, hides what is heard: the window is not split and shows the translation alone, and the transcript is written as before. “Text size” is picked with one of three tiles of letters; the chosen size is named beside them. The place is chosen on the picture of a screen, the same way as for the dictation plate: a click on one of the nine places puts the window there, and with “Your own spot” it can stand anywhere, by dragging the mark on the picture or the window itself; with more than one monitor you can pick the screen. The size changes by dragging the window's edges and corners; the height snaps to whole rows, and the width and the rows are remembered for each screen resolution. “Rows of text” applies where no size has been set yet, and “Reset the size” forgets the ones that were. The mouse wheel over the window scrolls the text back three rows a notch; while you read older text new text does not move it, and the “to the latest ↓” mark in the title returns to the current speech. On the tab these are the rows: “Window size” for the size and its reset, “Your own spot” for a place anywhere, “Where to show the window” for the place on the picture of a screen, “Screen” for the monitor.</td></tr>" +
			"<tr><td>Save the transcript</td><td>Every run writes a text file into the transcripts folder next to the program: a first line with the date, the language and the model, then each finished line with the time it began. Nothing is written until the first line is finished. When translation is on, the transcript's name carries original and the code of the speech language, and a second file appears beside it with translation and the code of the target language, for example 2026-11-12_10-18-29_original_EN.txt and 2026-11-12_10-18-29_translation_RU.txt. The “Transcripts folder” row shows where they are, and the “Open the folder” button opens that folder.</td></tr>" +
			"</table>" +
			"<div class=\"hwarn\">The people you talk to should know they are being transcribed.</div>" +
			"<p class=\"wh\" id=\"s-meet\">The “Meetings” tab</p>" +
			"<p>A meeting is a conversation that subtitles saved to a file: a call, a lecture or a video longer than a minute. The tab shows them all, the newest first, and the search at the head of the list looks not only in the summaries but in the conversations themselves. Press a card and the meeting opens; the arrow to the left of its name, Esc or a press on “Meetings” in the menu takes you back to the list.</p>" +
			"<p>Any meeting can get a summary: what was discussed, what was decided and what has to be done. Its settings stand under the list, in the “Summary” block.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Write a summary</td><td>The button on the card of a meeting and inside it. If the model is not there yet, the app asks whether to download it and writes the summary when the model is ready. Several meetings stand in a queue, and the cross beside the progress stops the work.</td></tr>" +
			"<tr><td>Write the summary right after a meeting</td><td>When you stop subtitles, the summary is written by itself if the conversation lasted longer than five minutes. Off until you turn it on.</td></tr>" +
			"<tr><td>Summary language</td><td>The language to write in, whatever language was spoken. Summaries that are already there do not change.</td></tr>" +
			"<tr><td>In short · Decided · To do · Open questions · What was talked about</td><td>The sections of a summary; empty ones are left out. To the left of an item is the time it was talked about: press the item and the conversation opens at that place.</td></tr>" +
			"<tr><td>Conversation</td><td>The whole text of the meeting with the times. If the subtitles were translated, a switch shows the translation or the original. The arrow beside it is “Open the transcript file”.</td></tr>" +
			"<tr><td>Copy</td><td>Puts the summary on the clipboard as text, to paste into a letter or a chat.</td></tr>" +
			"<tr><td>Write it again</td><td>Writes the summary once more and replaces the old one.</td></tr>" +
			"<tr><td>Delete the meeting</td><td>Moves the transcript, the translation and the summary to the Windows Recycle Bin. A USB stick or a network drive has no Recycle Bin: files there are deleted for good, and the question says so.</td></tr>" +
			"</table>" +
			"<p>A summary can be wrong: the model mixes up who suggested what and what was decided in the end. That is why items carry a time — check what matters against the conversation. The app does not know who is speaking: a task has an owner only when a name was said aloud.</p>" +
			"<p>The summary is written by the Gemma 4 E4B model on your graphics card and needs 4 GB of its memory. Without such a card meetings still open, can be searched and deleted, only without summaries. If your server translates the subtitles, it writes the summary too: no graphics card is needed, but the text of the conversation goes to it. Subtitles come first: while they need the graphics card the summary waits, and one that has started gives way and is later written from the beginning.</p>" +
			"<p>A finished summary is a text file in the transcripts folder next to the transcript, with the word summary in its name.</p>" +
			"<p class=\"wh\" id=\"s-stats\">The “Statistics” tab</p>" +
			"<p>How much you have dictated and how much time it saved. The program keeps only numbers per day: dictations, words, seconds of speech, languages, programs, models and subtitle time; the text of your dictations is not here. Statistics are always kept, even with the history switched off. Words dictated into programs on the “Never record from these programs” list of the “History” tab are counted, but they go to “Other” rather than under the program's name.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Totals</td><td>The period is picked with the “Week”, “Month”, “Quarter”, “6 months” and “Year” buttons — the last 7, 30, 90, 180 and 365 days up to today — and with “All time” and “Custom range”; its dates are written beside them. A custom range adds the “from” and “to” fields: a click opens a calendar, any day from the first day of the statistics up to today can be picked, and if the start comes after the end, the program swaps them. The choice is shared with the card on “Status” and remembered. Three numbers: how many dictations, how many words they held and how many minutes you spoke. “Saved” is how long typing these words would take minus how long you spoke, in whole minutes; the line beside it shows both parts.</td></tr>" +
			"<tr><td>If you type</td><td>Your typing speed, from 10 to 150 words a minute, 40 by default. It changes nothing but “Saved” on this tab and on “Status”. When typing would take no longer than speaking, the saving is 0 and the line says so.</td></tr>" +
			"<tr><td>By day</td><td>Bars of words over the period: up to 31 days, by day; up to half a year, by week from Monday to Sunday; longer and for all time, by month. The block's title says which. The current day, week or month is highlighted. Point at a bar to see its dates and number.</td></tr>" +
			"<tr><td>Languages</td><td>Which languages you dictated in: the share of words and how many. When the language is detected automatically, the program tells it from the words of the dictation itself, and when it cannot, it writes “Auto-detect”.</td></tr>" +
			"<tr><td>Programs</td><td>Where the text went: the five programs with the largest share of words, under the names the programs give themselves, such as Google Chrome, and the rest as one “Other” line.</td></tr>" +
			"<tr><td>Speed</td><td>How long it takes on average from releasing the keys to the text being inserted, for each recognition model separately, and how many dictations it recognized.</td></tr>" +
			"<tr><td>Subtitles</td><td>How long subtitles listened to the sound and how much of it was translated, and below, translation by language pair. The block appears when subtitles ran in the period.</td></tr>" +
			"<tr><td>Reset statistics</td><td>Erases every number for every day. The program asks for confirmation first.</td></tr>" +
			"</table>" +
			"<p class=\"hdim\">Before the first dictation the tab shows what will appear there and the shortcut to dictate with.</p>" +
			"<p class=\"wh\" id=\"s-about\">“About” and “Contacts”</p>" +
			"<p>The “About” tab has a short account of what this is and how it is built, and a list of all the third-party libraries the app is made from, with their licences. The names are clickable and lead to the pages of those projects. There is also a link to the repository, where the source code and all the versions live.</p>" +
			"<p>“Contacts” has three cards: email, the repository, and a page for bugs and ideas. Each says what it is for and spells out the address, which you can select and copy. At the bottom is one button: “Write” opens your mail program with the recipient already filled in, “Open” opens the repository in the browser, and “Report” opens the page for bugs and ideas. The icon next to the email address copies it.</p>" +
			"<p class=\"wh\" id=\"s-files\">What is in the app folder</p>" +
			"<p>The app is portable: everything it owns lives in one folder and never spreads anywhere else.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>config.json</td><td>All your settings in one text file. You can copy it to another computer so you do not have to set things up again.</td></tr>" +
			"<tr><td>holdtotype.log</td><td>The log. The first place to look if the app behaves strangely.</td></tr>" +
			"<tr><td>holdtotype-history.json</td><td>The dictation history, if you turned it on. Plain text: you can simply delete the file if you want.</td></tr>" +
			"<tr><td>holdtotype-stats.json</td><td>Statistics: numbers per day, no text; delete the file to start over.</td></tr>" +
			"<tr><td>models</td><td>The folder with the downloaded models, the heaviest part at several gigabytes: recognition models, editor models, the subtitle translation model, and in models/fast the language packs of the “Fast” translator. It too can be moved to another computer so you do not have to download everything again.</td></tr>" +
			"<tr><td>transcripts</td><td>The subtitle transcripts, one text file per run, their translations when translation is on, and the summaries of meetings, with the word summary in the name. They are your documents: the uninstaller removes them only when you also ask it to delete settings and data.</td></tr>" +
			"<tr><td>whisper-server, sherpa-server, llama-server, fast-translator</td><td>The small programs that run the models: whisper-server and sherpa-server with sherpa-online-server for recognition, llama-server for the editor model, llama-server-gpu for the translation model on the graphics card, fast-translator for the “Fast” translator. Without them a model is just a file with nothing to read it.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-privacy\">What goes online and what does not</p>" +
			"<ul>" +
			"<li><b>Your voice</b> is neither saved nor sent anywhere, unless you yourself turned on recognition on another computer.</li>" +
			"<li><b>Subtitles</b> are recognized here, the same way as dictation, and the transcript stays in the transcripts folder; with recognition on another computer, the phrases go to that server; with translation by the external server, every finished phrase goes to it.</li>" +
			"<li><b>The text</b> does not leave the machine, unless you yourself turned on an external post-processing server.</li>" +
			"<li><b>The history</b> is a file next to the app and is cleaned up on the schedule you set.</li>" +
			"<li><b>The network</b> is needed to download a model, the translation model or a language pack, to search Hugging Face for models and to check for an update. The check can be turned off.</li>" +
			"<li><b>The key</b> for an external service is stored encrypted by Windows and never gets into the log.</li>" +
			"</ul>" +
			"<p class=\"wh\" id=\"s-trouble\">If something goes wrong</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>The text does not appear in the field</td><td>The program does not accept pasting from the clipboard. Turn on “Insert character-by-character instead of the clipboard” on the “Controls & behaviour” tab, or add a short delay before inserting.</td></tr>" +
			"<tr><td>Dictation does not start</td><td>The keyboard shortcut is taken by another program. Set a different one, preferably with the Windows key: those are taken less often.</td></tr>" +
			"<tr><td>Only silence was recorded</td><td>The wrong microphone, or it is muted. Open the “Microphone” tab, look at the level bar and press “Check the microphone”.</td></tr>" +
			"<tr><td>The first dictation came later than usual</td><td>The model is loaded into memory the first time it is used after a start, and again after an unload: by the “Unload” button, by the icon in the model’s row or by the “Unload models when idle” setting. The recording still starts at once, and the text appears as soon as the model has loaded. If the delay bothers you, set “Unload models when idle” on the “Models” tab to “never”.</td></tr>" +
			"<tr><td>The model is not installed</td><td>“Status” and the line at the bottom of the window say which language has no model. Download it on the “Models” tab, or pick another installed model for that language on the “Languages” tab.</td></tr>" +
			"<tr><td>Subtitles are not translated</td><td>Under the “Translation” heading on the “Subtitles & translation” tab one line says why: the translation model or a language pack is not downloaded or still downloading, the external server is not set up, or the translation language is the speech language itself. Download what is missing, set up the server or pick another translator; the program never swaps the translator by itself. Keep in mind that “External server” sends every recognized phrase to its address.</td></tr>" +
			"<tr><td>It says “Recognition is unavailable”</td><td>Recognition on another computer is chosen, but no address is set. Enter the address or go back to “On this computer”.</td></tr>" +
			"<tr><td>Post-processing changes nothing</td><td>No prompt is checked, no model is chosen, or the external server is not answering. The reason is written on the tab itself, next to the switch.</td></tr>" +
			"<tr><td>The text is odd, words are replaced</td><td>Look in “Rules”: most likely a replacement or a voice command fired.</td></tr>" +
			"<tr><td>None of the above</td><td>“System” → “Open the log”. The app writes everything about itself there, and the reason is usually spelled out in words.</td></tr>" +
			"</table>" +
			"<p class=\"hdim\" style=\"margin-top:16px\">Did not find an answer? Write an email from the “Contacts” tab or open an issue in the repository. The author reads both.</p>",
		"S_WIZ_HELLO":      "Two minutes to set up",
		"S_WIZ_HELLO_TEXT": "{app} turns your voice into text right at the caret: hold the shortcut, say a phrase, let go — the text is there. Everything runs on your machine; the audio never leaves it.",
		"S_WIZ_LATER":      "Everything we pick now can be changed later in the settings.",
		"S_WIZ_MODEL_TEXT": "The model for your language is chosen for you and downloads in the background.",
		"S_WIZ_PICKED":     "Chosen for %s",
		"S_WIZ_DL_BG":      "Downloading in the background, you can go on",
		"S_WIZ_DL_FAIL":    "The download stopped: %s",
		"S_WIZ_RETRY":      "Try again",
		"S_WIZ_TRY_DL":     "The model is still downloading (%d%%). The field comes alive as soon as it is ready.",
		"S_WIZ_TRY_LOAD":   "Loading the model…",
		"S_WIZ_TRY_LIVE":   "With %s the words appear on the plate while you are still speaking.",
		"S_WIZ_DONE_DL":    "The model is still downloading. Dictation starts working by itself once it is in place.",
		"S_WIZ_INPUT_TEXT": "This is the combination you will hold while speaking. Say something and check that the level bar moves.",
		"S_WIZ_T_TRY":      "Try it",
		"S_WIZ_TRY_PH":     "the text will appear here",
		"S_WIZ_T_DONE":     "All set",
		"S_WIZ_DONE_TEXT":  "{app} lives in the tray: left-click the icon for the settings, right-click for the menu. You can dictate into any window that has a text caret.",
		"S_AUTORUN":        "Start with Windows",
		"S_AUTORUN_SUB":    "An entry in the current user's startup list",
		"S_WIZ_SKIP":       "Skip",
		"S_WIZ_BACK":       "Back",
		"S_WIZ_NEXT":       "Next",
		"S_WIZ_FINISH":     "Finish",
		"S_WIZ_WAIT":       "Waiting for the first phrase…",
		"S_WIZ_HEARD":      "Heard:",
		"S_WIZ_HAVE":       "Everything you need is already downloaded",
		"S_WIZ_TRY_TEXT":   "Put the caret in the field below, hold %s, say a phrase and let go.",
		"S_MODEL_READY":    "Model downloaded — pick it to switch",
	},
}
