package main

import (
	"context"
	"encoding/json"
	"fmt"
	"holdtotype/internal/audiolevel"
	"holdtotype/internal/commands"
	"holdtotype/internal/idleunload"
	"holdtotype/internal/listen"
	"holdtotype/internal/ovplace"
	"holdtotype/internal/preset"
	"holdtotype/internal/replace"
	"holdtotype/internal/stats"
	"holdtotype/internal/subwin"
	"holdtotype/internal/trmodel"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	webview "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"

	"holdtotype/internal/hotkeys"

	"holdtotype/internal/appid"
	"holdtotype/internal/plexfont"
	"holdtotype/internal/settingspage"
	"holdtotype/internal/subtitles"
	"holdtotype/internal/theme"
)

var (
	settingsOpen atomic.Bool
	settingsHwnd atomic.Uintptr
	settingsJump atomic.Value
)

func settingsJumpSpec(tab string) string {
	if i := strings.Index(tab, ":"); i > 0 && i < len(tab)-1 {
		return tab
	}
	return ""
}

func tryCreateWebView(width, height int) (w webview.WebView) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("createWebView: panic: %v", r)
			w = nil
		}
		if w != nil {
			hwnd := uintptr(w.Window())
			setDarkClientBackground(hwnd)
			applyDarkCaption(hwnd)
		}
	}()
	_ = os.Setenv("WEBVIEW2_DEFAULT_BACKGROUND_COLOR", webviewBgHex())
	data := filepath.Join(os.TempDir(), appid.TempDirName("webview", os.Getpid()))
	if pageChecking != nil {
		data = pageChecking.data
	}
	return webview.NewWithOptions(webview.WebViewOptions{
		DataPath:  data,
		AutoFocus: pageChecking == nil,
		WindowOptions: webview.WindowOptions{
			Title:  strS("S_TITLE"),
			Width:  uint(width),
			Height: uint(height),
			IconId: 1,
			Center: true,
		},
	})
}

func createWebView(width, height int) webview.WebView {
	for attempt := 1; attempt <= 3; attempt++ {
		if w := tryCreateWebView(width, height); w != nil {
			return w
		}
		log.Printf("createWebView: attempt %d failed", attempt)
		time.Sleep(800 * time.Millisecond)
	}
	return nil
}

func cleanupWebViewProfiles() {
	own := appid.TempDirName("webview", os.Getpid())
	stale := []string{
		appid.TempDirPrefix("webview"),
		appid.PrevTempPrefix("webview"),
		appid.PrevTempPrefix("setup"),
	}
	entries, err := os.ReadDir(os.TempDir())
	if err != nil {
		return
	}
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || name == own {
			continue
		}
		for _, prefix := range stale {
			if strings.HasPrefix(name, prefix) {
				_ = os.RemoveAll(filepath.Join(os.TempDir(), name))
				break
			}
		}
	}
}

type settingsForm struct {
	Hotkey           string `json:"hotkey"`
	UILanguage       string `json:"ui_language"`
	Beep             bool   `json:"beep"`
	SoundTheme       string `json:"sound_theme"`
	AutoEnter        bool   `json:"auto_enter"`
	RestoreClipboard bool   `json:"restore_clipboard"`
	Overlay          bool   `json:"overlay"`
	OverlayPos       string `json:"overlay_position"`
	OverlayMonitor   string `json:"overlay_monitor"`
	OverlayXY        map[string]ovplace.Frac `json:"overlay_custom"`
	OverlayText      bool   `json:"overlay_text"`
	TypeMode         bool              `json:"type_mode"`
	Language         string            `json:"language"`
	LangModels       map[string]string `json:"lang_models"`
	LangHotkeys      map[string]string `json:"lang_hotkeys"`
	Threads          int               `json:"threads"`
	MinRecordMs      int    `json:"min_record_ms"`
	PasteDelayMs     int    `json:"paste_delay_ms"`
	HistoryOn        bool   `json:"history"`
	HistoryKeepMin   int    `json:"history_keep_min"`
	HistoryMax       int    `json:"history_max"`
	HistorySkip      string `json:"history_skip"`
	PostEnabled      *bool  `json:"post_enabled"`
	PostSource       string `json:"post_source"`
	PostAPIURL       string `json:"post_api_url"`
	PostAPIModel     string `json:"post_api_model"`
	PostAPITimeout   int    `json:"post_api_timeout_s"`
	MaxRecordSeconds int    `json:"max_record_seconds"`
	ServerAutostart  bool   `json:"server_autostart"`
	CheckUpdates     bool   `json:"check_updates"`
	MicDevice        string `json:"mic_device"`
	MicDeviceName    string `json:"mic_device_name"`
	Punctuation      string `json:"punctuation"`
	HotkeyMode       string `json:"hotkey_mode"`
	SilenceStop      bool   `json:"silence_stop"`
	SilenceStopMs    int    `json:"silence_stop_ms"`
	UILevel          string `json:"ui_level"`
	Skin             string `json:"skin"`
	Theme            string `json:"theme"`
	ServerPort       int    `json:"server_port"`
	ServerExe        string `json:"server_exe"`
	ServerURL        string `json:"server_url"`
	SttSource        string `json:"stt_source"`

	WhisperPrompt       string             `json:"whisper_prompt"`
	TranslateHotkey     string             `json:"translate_hotkey"`
	TranslateTarget     string             `json:"translate_target"`
	TranslateAsk        string             `json:"translate_ask"`
	TranslateAskSeconds int                `json:"translate_ask_seconds"`
	TranslateAskLangs   []string           `json:"translate_ask_langs"`
	TranslateDefault    bool               `json:"translate_default"`
	ActiveProfiles      []string           `json:"active_profiles"`
	Replacements        []replace.Rule     `json:"replacements"`
	Commands            []commands.Command `json:"commands"`
	LLMModelFile        string             `json:"llm_model_file"`
	Profiles            []Profile          `json:"profiles"`

	SubtitlesLanguage *string                  `json:"subtitles_language"`
	SubtitlesHotkey   *string                  `json:"subtitles_hotkey"`
	SubtitlesSave     *bool                    `json:"subtitles_save"`
	MeetingAuto       *bool                    `json:"meeting_auto"`
	MeetingLanguage   *string                  `json:"meeting_language"`
	SubtitlesLines    *int                     `json:"subtitles_lines"`
	SubtitlesSize     *string                  `json:"subtitles_size"`
	SubtitlesXY       *map[string]ovplace.Frac `json:"subtitles_custom"`
	SubtitlesPos      *string                  `json:"subtitles_position"`
	SubtitlesMonitor  *string                  `json:"subtitles_monitor"`
	SubtitlesBox      *map[string]subwin.Box   `json:"subtitles_box"`
	SubtitlesLayout   *string                  `json:"subtitles_layout"`
	ModelsIdleMin     *int                     `json:"models_idle_minutes"`
	StatsTypingWPM    *int                     `json:"stats_typing_wpm"`
	StatsPeriod       *string                  `json:"stats_period"`
	StatsFrom         *string                  `json:"stats_from"`
	StatsTo           *string                  `json:"stats_to"`

	SubtitlesTranslateOn     *bool   `json:"subtitles_translate_on"`
	SubtitlesTranslate       *string `json:"subtitles_translate"`
	SubtitlesTranslator      *string `json:"subtitles_translator"`
	SubtitlesModel           *string `json:"subtitles_model"`
	SubtitlesTranslationOnly *bool   `json:"subtitles_translation_only"`
	SubtitlesSentences       *bool   `json:"subtitles_sentences"`

	SubtitlesSource *string   `json:"subtitles_source"`
	SubtitlesApps   *[]string `json:"subtitles_apps"`
	SubtitlesMic    *bool     `json:"subtitles_mic"`
}

func (a *App) openSettings(tab string) {
	log.Printf("openSettings: tab=%s", tab)
	if fg, _, _ := procGetForegroundWindow.Call(); fg != 0 && fg != settingsHwnd.Load() && !ownWindow(fg) {
		a.mu.Lock()
		a.settingsPrev = fg
		a.mu.Unlock()
		log.Printf("openSettings: the text can be returned to the window of %s", processNameOf(fg))
	}
	if !settingsOpen.CompareAndSwap(false, true) {
		if hwnd := settingsHwnd.Load(); hwnd != 0 {
			log.Printf("openSettings: already open, bringing it to the front")
			procShowWindow.Call(hwnd, 9)
			procSetForegroundWnd.Call(hwnd)
			if spec := settingsJumpSpec(tab); spec != "" {
				if jump, ok := settingsJump.Load().(func(string)); ok && jump != nil {
					log.Printf("openSettings: going to %s", spec)
					jump(spec)
				}
			}
		}
		return
	}
	go a.settingsThread(tab, 1)
}

func (a *App) settingsThread(tab string, attempt int) {
	runtime.LockOSThread()
	disableIMEHere()
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err != nil {
		log.Printf("openSettings: CoInitializeEx (attempt %d): %v", attempt, err)
		if attempt < 5 {
			go a.settingsThread(tab, attempt+1)
			return
		}
		settingsOpen.Store(false)
		msgBox(tr("err.title"), tr("err.webview"))
		return
	}
	func() {
		defer settingsOpen.Store(false)
		defer func() {
			if r := recover(); r != nil {
				log.Printf("openSettings: panic: %v\n%s", r, debug.Stack())
			}
		}()
		log.Printf("openSettings: creating WebView2")
		winW, winH := settingsDefaultW, settingsDefaultH
		if c := a.snapshot(); c.SettingsW >= settingsMinW && c.SettingsH >= settingsMinH && c.SettingsW <= settingsMaxW && c.SettingsH <= settingsMaxH {
			winW, winH = c.SettingsW, c.SettingsH
		}
		lastWndW, lastWndH = 0, 0
		var undress func()
		if pageChecking != nil {
			undress = pageChecking.hide()
		} else {
			undress = dressNewWebViewWindow()
		}
		w := createWebView(winW, winH)
		undress()
		if w == nil {
			log.Printf("WebView2 is unavailable")
			if pageChecking != nil {
				pageChecking.unhook()
				return
			}
			if tab == "about" {
				showAbout(a.snapshot())
				return
			}
			msgBox(tr("err.title"), tr("err.webview"))
			shellOpenURL("https://developer.microsoft.com/en-us/microsoft-edge/webview2/")
			return
		}
		defer w.Destroy()

		hwnd := uintptr(w.Window())
		procShowWindow.Call(hwnd, 0)
		fonts := plexfont.Script()
		if pageChecking != nil {
			fonts = pageChecking.fontScript(fonts)
		}
		w.Init(fonts)
		_ = w.Bind("appMin", func() {
			procShowWindow.Call(hwnd, 6)
		})
		_ = w.Bind("appMaxRestore", func() bool {
			return toggleMaximize(hwnd)
		})
		_ = w.Bind("appMaximized", func() bool {
			return windowMaximized(hwnd)
		})
		_ = w.Bind("appResizeEdge", func(edge int) {
			if e := uintptr(edge); validResizeEdge(e) {
				beginWindowResize(hwnd, e)
			}
		})
		_ = w.Bind("appClose", func() {
			procPostMessageW.Call(hwnd, wmClose, 0, 0)
		})
		_ = w.Bind("appDrag", func() {
			beginWindowDrag(hwnd)
		})
		_ = w.Bind("appWindowWidth", func(want float64) string {
			prev, got := setWindowWidth(hwnd, int(want))
			log.Printf("settings window width: %d -> %d", prev, got)
			return jsonResult(widthResult{Prev: prev, Width: got})
		})
		_ = w.Bind("appSave", func(formJSON string) string {
			var f settingsForm
			if err := json.Unmarshal([]byte(formJSON), &f); err != nil {
				return jsonResult(saveResult{Severity: "error", Message: humanError(err)})
			}
			return jsonResult(a.applySettings(&f))
		})
		_ = w.Bind("appCapture", func() {
			go func() {
				a.changeHotkey()
				combo := a.snapshot().Hotkey
				warn := hotkeyWarning(combo)
				w.Dispatch(func() {
					w.Eval(fmt.Sprintf("setHotkey(%q, %q)", combo, warn))
				})
			}()
		})
		_ = w.Bind("appModels", func() string {
			return a.modelRows()
		})
		_ = w.Bind("appCopyLast", func() string {
			ok, msg := a.copyLastResult()
			return listsAnswer(listsReply{OK: ok, Text: msg})
		})
		_ = w.Bind("appState", func() string {
			return a.stateSnapshot()
		})
		_ = w.Bind("appToggleEnabled", func() {
			a.toggleEnabled()
		})
		_ = w.Bind("appUnloadEngines", func() {
			a.parkEngines()
		})
		_ = w.Bind("appUnloadRecognition", func() {
			a.parkRecognition()
		})
		_ = w.Bind("appSetPostKey", func(key string) string {
			enc, err := protectKey(strings.TrimSpace(key))
			if err != nil {
				log.Printf("encrypting the API key: %v", err)
				return jsonResult(saveResult{Severity: "error", Message: humanError(err)})
			}
			a.mu.Lock()
			c := *a.cfg
			c.PostAPIKey = enc
			a.cfg = &c
			a.mu.Unlock()
			if err := saveConfig("config.json", &c); err != nil {
				return jsonResult(saveResult{Severity: "error", Message: humanError(err)})
			}
			if enc == "" {
				log.Printf("post-processing API key deleted")
			} else {
				log.Printf("post-processing API key saved (encrypted with DPAPI)")
			}
			return jsonResult(saveResult{OK: true, Severity: "ok", Message: strS("S_SAVED")})
		})
		_ = w.Bind("appPostTest", func(rawURL, model, key, timeout string) string {
			c := *a.snapshot()
			c.PostAPIURL = strings.TrimSpace(rawURL)
			c.PostAPIModel = strings.TrimSpace(model)
			if n, err := strconv.Atoi(strings.TrimSpace(timeout)); err == nil && n > 0 {
				c.PostAPITimeout = n
			}
			if k := strings.TrimSpace(key); k != "" {
				enc, err := protectKey(k)
				if err != nil {
					return jsonResult(saveResult{Severity: "error", Message: humanError(err)})
				}
				c.PostAPIKey = enc
			}
			if c.PostAPIURL == "" {
				return jsonResult(saveResult{Severity: "error", Message: strS("S_API_NONE")})
			}
			if _, err := externalChat(context.Background(), &c, postTestPrompt, "ping"); err != nil {
				msg := errText(err)
				log.Printf("post-processing server test: %v", err)
				a.setPostErr("", msg)
				return jsonResult(saveResult{Severity: "error", Message: msg})
			}
			log.Printf("post-processing server test: the server answered")
			a.setPostErr("", "")
			return jsonResult(saveResult{OK: true, Severity: "ok", Message: strS("S_API_TEST_OK")})
		})
		_ = w.Bind("appSttTest", func(rawURL string) string {
			target := strings.TrimSpace(rawURL)
			if target == "" {
				return jsonResult(saveResult{Severity: "error", Message: strS("S_SRV_NOADDR")})
			}
			client := &http.Client{Timeout: 8 * time.Second}
			resp, err := client.Get(strings.TrimRight(target, "/") + "/")
			if err != nil {
				msg := errText(err)
				log.Printf("recognition server test: %v", err)
				return jsonResult(saveResult{Severity: "error", Message: msg})
			}
			defer resp.Body.Close()
			io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			if resp.StatusCode >= 500 {
				log.Printf("recognition server test: HTTP %d", resp.StatusCode)
				return jsonResult(saveResult{Severity: "error", Message: fmt.Sprintf("HTTP %d", resp.StatusCode)})
			}
			log.Printf("recognition server test: the server answered (HTTP %d)", resp.StatusCode)
			return jsonResult(saveResult{OK: true, Severity: "ok", Message: strS("S_API_TEST_OK")})
		})
		_ = w.Bind("appPostKeySet", func() bool {
			return strings.TrimSpace(a.snapshot().PostAPIKey) != ""
		})
		_ = w.Bind("appOpenModelsFolder", func() {
			if err := os.MkdirAll("models", 0o755); err != nil {
				log.Printf("models folder: %v", err)
			}
			if abs, err := filepath.Abs("models"); err == nil {
				shellOpenURL(abs)
			}
		})
		_ = w.Bind("appSubtitles", func(action string) {
			if _, ok := subCommands[action]; ok {
				log.Printf("settings: subtitles %s", action)
				go a.subtitlesCommand(action)
			}
		})
		_ = w.Bind("appSubtitlesModel", func(lang string) string {
			return a.subtitlesModelInfo(lang)
		})
		_ = w.Bind("appOpenTranscripts", func() {
			openTranscriptsFolder()
		})
		_ = w.Bind("appMeetings", func(query string) string {
			return a.meetListJSON(query)
		})
		_ = w.Bind("appMeeting", func(id string) string {
			return a.meetJSON(id)
		})
		_ = w.Bind("appMeetingMake", func(id string, again bool) string {
			return a.meetAdd(id, again)
		})
		_ = w.Bind("appMeetingStop", func(id string) {
			a.meetStop(id)
		})
		_ = w.Bind("appMeetingDelete", func(id string) string {
			return a.meetDelete(id)
		})
		_ = w.Bind("appMeetingOpen", func(id, kind string) bool {
			return a.meetOpen(id, kind)
		})
		_ = w.Bind("appMeetingCopy", func(text string) string {
			if err := setClipboardText(text); err != nil {
				log.Printf("copying a summary: %v", err)
				return listsAnswer(listsReply{Text: trf("copy.fail", humanError(err))})
			}
			return listsAnswer(listsReply{OK: true, Text: tr("copy.ok")})
		})
		_ = w.Bind("appModelLink", func(id string) {
			if m := findModel(id); m != nil && m.LinkURL != "" {
				shellOpenURL(m.LinkURL)
			}
		})
		_ = w.Bind("appModelCancel", func(id string) bool {
			return cancelDownload(id)
		})
		_ = w.Bind("appModelDl", func(id string) {
			a.downloadModel(id)
		})
		_ = w.Bind("appFastPack", func(action, pair string) string {
			return a.fastPackAction(action, pair)
		})
		_ = w.Bind("appTrModel", func(action string) string {
			act, id, _ := strings.Cut(action, ":")
			switch act {
			case "download":
				a.trModelDownload(id)
			case "cancel":
				a.trModelCancel(id)
			case "delete":
				return a.trModelDelete(id)
			case "terms":
				shellOpenURL(trModelTerms(a.snapshot(), id))
			}
			return ""
		})
		_ = w.Bind("appPunctModel", func(action string) string {
			return a.punctAction(action)
		})
		_ = w.Bind("appPreviewSound", func(theme string) {
			previewTheme(theme)
		})
		_ = w.Bind("appLLM", func() string {
			return a.llmStatus()
		})
		_ = w.Bind("appListen", func(fresh bool) string {
			return listenPageJSON(a.snapshot(), fresh)
		})
		_ = w.Bind("appListenLevels", func() string {
			return listenLevelsJSON()
		})
		_ = w.Bind("appOpenApps", func() string {
			out, _ := json.Marshal(listOpenApps())
			return string(out)
		})
		_ = w.Bind("appLLMUnload", func() {
			a.llmShutdown()
			log.Printf("editor model unloaded from memory by hand")
		})
		_ = w.Bind("appLLMDlFile", func(repo, file string, sizeMB float64) {
			a.llmDownloadFile(repo, file, int(sizeMB))
		})
		_ = w.Bind("appLLMDel", func(file string) string {
			return a.llmDelete(file)
		})
		_ = w.Bind("appLLMSearch", func(q string) string {
			return a.llmSearch(q)
		})
		_ = w.Bind("appLLMFiles", func(repo string) string {
			return a.llmRepoFiles(repo)
		})
		_ = w.Bind("appHFPage", func(repo string) {
			if repoOK(repo) {
				shellOpenURL("https://huggingface.co/" + repo)
			}
		})
		_ = w.Bind("appHFHome", func() {
			shellOpenURL("https://huggingface.co/models?library=gguf&sort=downloads")
		})
		_ = w.Bind("appUpdateStatus", func() string {
			a.mu.Lock()
			v, u := a.updVer, a.updURL
			a.mu.Unlock()
			out, _ := json.Marshal(map[string]any{"current": appVersion, "latest": v, "url": u})
			return string(out)
		})
		_ = w.Bind("appCheckUpdate", func() string {
			tag, uurl, dig, err := fetchLatestRelease()
			if err != nil {
				out, _ := json.Marshal(map[string]any{"error": humanError(err)})
				return string(out)
			}
			newer := verNewer(tag, appVersion) && uurl != ""
			if newer {
				a.mu.Lock()
				a.updVer, a.updURL, a.updDigest = tag, uurl, dig
				a.mu.Unlock()
			}
			out, _ := json.Marshal(map[string]any{"current": appVersion, "latest": tag, "newer": newer})
			return string(out)
		})
		_ = w.Bind("appDoUpdate", func(tab string) {
			a.mu.Lock()
			uurl, udig := a.updURL, a.updDigest
			a.mu.Unlock()
			if uurl == "" {
				return
			}
			go func() {
				path, err := downloadSetup(uurl, udig, func(pct int) {
					w.Dispatch(func() { w.Eval(fmt.Sprintf("updProgress(%d)", pct)) })
				})
				if err == nil {
					err = launchUpdater(path, tab)
				}
				if err != nil {
					enc, _ := json.Marshal(humanError(err))
					w.Dispatch(func() { w.Eval("updError(" + string(enc) + ")") })
					return
				}
				a.quitForUpdate()
			}()
		})
		_ = w.Bind("appRepoLink", func() {
			shellOpenURL(appid.RepoURL)
		})
		_ = w.Bind("appAuthorLink", func() {
			shellOpenURL(appid.AuthorURL)
		})
		_ = w.Bind("appIssuesLink", func() {
			shellOpenURL(appid.IssuesURL)
		})
		_ = w.Bind("appDepLink", func(raw string) {
			for _, ok := range []string{"https://github.com/", "https://huggingface.co/", "https://developer.microsoft.com/"} {
				if strings.HasPrefix(raw, ok) {
					shellOpenURL(raw)
					return
				}
			}
			log.Printf("dependency link refused: %s", raw)
		})
		_ = w.Bind("appMailLink", func() {
			shellOpenURL("mailto:" + appid.Email + "?subject=" + url.QueryEscape(appid.Name+" "+appVersion))
		})
		_ = w.Bind("appMailCopy", func() string {
			if err := setClipboardText(appid.Email); err != nil {
				log.Printf("copying the address: %v", err)
				return jsonResult(saveResult{Severity: "error", Message: trf("copy.fail", humanError(err))})
			}
			return jsonResult(saveResult{OK: true, Severity: "ok", Message: tr("copy.ok")})
		})
		_ = w.Bind("appCaptureCombo", func() {
			go func() {
				a.mu.Lock()
				hook := a.hook
				busy := a.capturing || hook == nil
				if !busy {
					a.capturing = true
				}
				a.mu.Unlock()
				if busy {
					return
				}
				defer func() {
					a.mu.Lock()
					a.capturing = false
					a.mu.Unlock()
				}()
				combo, ok := captureHotkeyDialog(hook, "—")
				if !ok {
					combo = ""
				}
				warn := hotkeyWarning(combo)
				if warn != "" {
					log.Printf("warning: %s", warn)
				}
				w.Dispatch(func() {
					w.Eval(fmt.Sprintf("comboCaptured(%q, %q)", combo, warn))
				})
			}()
		})
		_ = w.Bind("appLLMTest", func(prompt, sample string) {
			go func() {
				out, err := a.llmProcess(context.Background(), prompt, sample)
				if err != nil {
					out = "⚠ " + humanError(err)
				}
				enc, _ := json.Marshal(out)
				w.Dispatch(func() {
					w.Eval("llmTestResult(" + string(enc) + ")")
				})
			}()
		})
		_ = w.Bind("appMics", func() string {
			a.mu.Lock()
			rec := a.rec
			a.mu.Unlock()
			if rec == nil {
				return "[]"
			}
			out, _ := json.Marshal(rec.devices())
			return string(out)
		})
		_ = w.Bind("appMicLevel", func() float64 {
			a.mu.Lock()
			rec := a.rec
			a.mu.Unlock()
			if rec == nil {
				return 0
			}
			rec.MonitorPing()
			return rec.Level()
		})
		_ = w.Bind("appMicSelect", func(id string) string {
			a.mu.Lock()
			rec := a.rec
			a.mu.Unlock()
			if rec == nil {
				return jsonResult(saveResult{Severity: "error", Message: tr("ov.err.mic")})
			}
			if err := rec.SetDevice(id); err != nil {
				log.Printf("microphone choice: %v", err)
				return jsonResult(saveResult{Severity: "error", Message: humanError(err)})
			}
			return jsonResult(saveResult{OK: true, Severity: "ok"})
		})
		_ = w.Bind("appJSError", func(msg string) {
			log.Printf("settings page error: %s", msg)
			if pageChecking != nil {
				pageChecking.jsError(msg)
			}
		})
		_ = w.Bind("appReload", func(tabName string) {
			w.Dispatch(func() {
				w.SetHtml(settingsHTML(a.snapshot(), tabName))
			})
		})
		_ = w.Bind("appModelDel", func(id string, force bool) string {
			return a.deleteModel(id, force)
		})
		_ = w.Bind("appRetryBackend", func() {
			log.Printf("settings: a recognizer restart was requested")
			a.requestServerRestart()
		})
		_ = w.Bind("appOpenLog", func() {
			log.Printf("settings: opening the log")
			shellOpen(appid.LogFile)
		})
		_ = w.Bind("appReloadConfig", func() {
			log.Printf("settings: reloading config.json on the button")
			a.reloadConfig()
		})
		_ = w.Bind("appResetSettings", func() {
			a.resetSettings()
		})
		_ = w.Bind("appCheckModels", func() string {
			return a.verifyModels()
		})
		_ = w.Bind("appMicCheck", func() string {
			return a.micCheck()
		})
		_ = w.Bind("appHistory", func(query string) string {
			cfg := a.snapshot()
			a.enforceHistory(cfg)
			out, _ := json.Marshal(histStore.Search(query, cfg.HistoryMax))
			return string(out)
		})
		_ = w.Bind("appHistoryClear", func() {
			if err := histStore.Clear(); err != nil {
				log.Printf("history: clearing: %v", err)
			}
		})
		_ = w.Bind("appStats", func(period, from, to string) string {
			out, _ := json.Marshal(statsStore.Report(time.Now(), stats.NormalizeChoice(period, from, to), statsModelName))
			return string(out)
		})
		_ = w.Bind("appStatsReset", func() {
			if err := statsStore.Reset(); err != nil {
				log.Printf("statistics: resetting: %v", err)
				return
			}
			log.Printf("statistics: reset from the settings window")
		})
		_ = w.Bind("appHistoryCopy", func(at float64) string {
			for _, it := range histStore.Items() {
				if it.At == int64(at) {
					if err := setClipboardText(it.Text); err != nil {
						log.Printf("copying from the history: %v", err)
						return listsAnswer(listsReply{Text: trf("copy.fail", humanError(err))})
					}
					log.Printf("copied from the history: %d characters", len([]rune(it.Text)))
					return listsAnswer(listsReply{OK: true, Text: tr("copy.ok")})
				}
			}
			return listsAnswer(listsReply{Text: tr("hist.insert.gone")})
		})
		_ = w.Bind("appHistoryAim", func(at float64) string {
			for _, it := range histStore.Items() {
				if it.At == int64(at) {
					return a.aimPaste(it.Text)
				}
			}
			out, _ := json.Marshal(map[string]any{"ok": false, "text": tr("hist.insert.gone")})
			return string(out)
		})
		_ = w.Bind("appHistoryDelete", func(at float64) {
			if err := histStore.Delete(int64(at)); err != nil {
				log.Printf("history: deleting an entry: %v", err)
			}
		})
		_ = w.Bind("appHistoryInsert", func(at float64) string {
			for _, it := range histStore.Items() {
				if it.At == int64(at) {
					return a.insertFromHistory(it.Text)
				}
			}
			out, _ := json.Marshal(map[string]any{"ok": false, "text": tr("hist.insert.gone")})
			return string(out)
		})
		_ = w.Bind("appListsExport", func(payload string) string {
			return exportLists(payload)
		})
		_ = w.Bind("appListsImport", func(payload string) string {
			return importLists(payload)
		})
		_ = w.Bind("appAutorun", func() bool {
			return autorunEnabled()
		})
		_ = w.Bind("appSetAutorun", func(on bool) bool {
			if err := setAutorun(on); err != nil {
				log.Printf("start with Windows: %v", err)
			}
			return autorunEnabled()
		})
		_ = w.Bind("appWizardDone", func() {
			a.mu.Lock()
			c := *a.cfg
			c.WizardDone = true
			a.cfg = &c
			a.mu.Unlock()
			if err := saveConfig("config.json", &c); err != nil {
				log.Printf("saving the config: %v", err)
			}
			log.Printf("the first-run wizard is done")
		})

		log.Printf("openSettings: WebView2 created, opening the page")
		settingsHwnd.Store(hwnd)
		defer settingsHwnd.Store(0)
		settingsJump.Store(func(spec string) {
			enc, _ := json.Marshal(spec)
			w.Dispatch(func() { w.Eval("jumpTo(" + string(enc) + ")") })
		})
		defer settingsJump.Store(func(string) {})
		setDarkClientBackground(hwnd)
		applyDarkCaption(hwnd)
		makeBorderless(hwnd)
		applyWindowLimits(hwnd, settingsMinW, settingsMinH, settingsMaxW, settingsMaxH)
		procSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, 0x0002|0x0001|0x0004|0x0020)
		var shown atomic.Bool
		reveal := func() {
			if !shown.CompareAndSwap(false, true) {
				return
			}
			w.Dispatch(func() { revealWindowCentered(hwnd, winW, winH) })
		}
		html := settingsHTML(a.snapshot(), tab)
		if pageChecking != nil {
			html = pageChecking.watch(w, hwnd, html)
		} else {
			_ = w.Bind("appReady", reveal)
			go func() {
				time.Sleep(2 * time.Second)
				reveal()
			}()
		}
		w.SetHtml(html)
		w.Run()
		log.Printf("openSettings: the window is closed")
		if pageChecking != nil {
			pageChecking.unhook()
			return
		}
		savedDPI := dpiFor(settingsHwnd.Load())
		if savedDPI < 72 {
			savedDPI = 96
		}
		dipW, dipH := lastWndW*96/savedDPI, lastWndH*96/savedDPI
		if dipW >= settingsMinW && dipH >= settingsMinH && dipW <= settingsMaxW && dipH <= settingsMaxH {
			nw, nh := int(dipW), int(dipH)
			a.mu.Lock()
			changed := a.cfg.SettingsW != nw || a.cfg.SettingsH != nh
			if changed {
				c := *a.cfg
				c.SettingsW, c.SettingsH = nw, nh
				a.cfg = &c
			}
			cur := a.cfg
			a.mu.Unlock()
			if changed {
				if err := saveConfig("config.json", cur); err != nil {
					log.Printf("saving the config: %v", err)
				}
			}
		}
	}()
}

type saveResult struct {
	OK       bool   `json:"ok"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

func (a *App) applySettings(f *settingsForm) saveResult {
	if _, err := parseHotkey(f.Hotkey); err != nil {
		return saveResult{Severity: "error", Message: err.Error()}
	}
	langKeys := a.snapshot().LangHotkeys
	if f.LangHotkeys != nil {
		cleaned, dropped := hotkeys.CleanPerLang(f.LangHotkeys, validPresetLang, hotkeyParses)
		if len(dropped) > 0 {
			log.Printf("language shortcuts: dropped %s", strings.Join(dropped, ", "))
		}
		langKeys = cleaned
	}
	if langKeys == nil {
		langKeys = map[string]string{}
	}
	subKey := a.snapshot().SubtitlesHotkey
	if f.SubtitlesHotkey != nil {
		subKey = strings.TrimSpace(*f.SubtitlesHotkey)
		if subKey != "" && !hotkeyParses(subKey) {
			return saveResult{Severity: "error", Message: trf("err.hotkey.cfg", subKey)}
		}
	}
	combos := hotkeys.WithPerLang([]string{f.Hotkey, f.TranslateHotkey, subKey}, langKeys)
	if dup := hotkeys.FindDuplicate(combos); dup != "" {
		return saveResult{Severity: "error", Message: trf("err.hotkey.dup", dup)}
	}

	a.mu.Lock()
	old := a.cfg
	c := *old
	c.Hotkey = f.Hotkey
	c.UILanguage = f.UILanguage
	c.Beep = f.Beep
	if validSoundTheme(f.SoundTheme) {
		c.SoundTheme = f.SoundTheme
	}
	c.AutoEnter = f.AutoEnter
	c.RestoreClipboard = f.RestoreClipboard
	c.Overlay = f.Overlay
	if validOverlayPos(f.OverlayPos) {
		c.OverlayPos = f.OverlayPos
	}
	c.OverlayText = f.OverlayText
	if validOverlayMonitor(f.OverlayMonitor) {
		c.OverlayMonitor = f.OverlayMonitor
	}
	if f.OverlayXY != nil {
		c.OverlayXY = ovplace.CleanCustom(f.OverlayXY)
	}
	setOverlayPlacement(&c)
	if f.TypeMode {
		c.PasteMode = "type"
	} else {
		c.PasteMode = "clipboard"
	}
	before := primaryEngine(old)
	c.Language = f.Language
	if f.LangModels != nil {
		cleaned, dropped := preset.Clean(f.LangModels, func(id string) *preset.Model {
			return presetView(findModel(id))
		})
		if len(dropped) > 0 {
			log.Printf("presets: dropped assignments %s", strings.Join(dropped, ", "))
		}
		c.LangModels = cleaned
	}
	if c.LangModels == nil {
		c.LangModels = map[string]string{}
	}
	c.LangHotkeys = langKeys
	modelChanged := false
	if applyPreset(&c) {
		modelChanged = true
	}
	if primaryEngine(&c) != before {
		modelChanged = true
	}
	if c.Language != old.Language {
		if am := activeModel(&c); am != nil && am.TrLangs != "" {
			modelChanged = true
		}
	}
	if f.Threads > 0 {
		c.Threads = f.Threads
	}
	if f.MinRecordMs >= 0 {
		c.MinRecordMs = f.MinRecordMs
	}
	if f.PasteDelayMs >= 0 && f.PasteDelayMs <= 5000 {
		c.PasteDelayMs = f.PasteDelayMs
	}
	c.HistoryOn = f.HistoryOn
	if f.HistoryKeepMin > 0 {
		c.HistoryKeepMin = f.HistoryKeepMin
	}
	if f.HistoryMax > 0 {
		c.HistoryMax = f.HistoryMax
	}
	c.HistorySkip = strings.TrimSpace(f.HistorySkip)
	if f.PostEnabled != nil {
		c.PostEnabled = *f.PostEnabled
	}
	if f.PostSource == "local" || f.PostSource == "api" {
		c.PostSource = f.PostSource
	}
	if validPostAPIURL(f.PostAPIURL) {
		c.PostAPIURL = strings.TrimSpace(f.PostAPIURL)
	}
	c.PostAPIModel = strings.TrimSpace(f.PostAPIModel)
	if f.PostAPITimeout >= 5 && f.PostAPITimeout <= 900 {
		c.PostAPITimeout = f.PostAPITimeout
	}
	if f.MaxRecordSeconds > 0 {
		c.MaxRecordSeconds = f.MaxRecordSeconds
	}
	c.ServerAutostart = f.ServerAutostart
	c.CheckUpdates = f.CheckUpdates
	if validPunctuation(f.Punctuation) {
		c.Punctuation = f.Punctuation
	}
	if validHotkeyMode(f.HotkeyMode) {
		c.HotkeyMode = f.HotkeyMode
	}
	c.SilenceStop = f.SilenceStop
	if audiolevel.ValidPauseMs(f.SilenceStopMs) {
		c.SilenceStopMs = f.SilenceStopMs
	}
	if validUILevel(f.UILevel) {
		c.UILevel = f.UILevel
	}
	themeChanged := false
	if theme.ValidSkin(f.Skin) && f.Skin != c.Skin {
		c.Skin = f.Skin
		themeChanged = true
	}
	if theme.ValidColour(f.Theme) && f.Theme != c.Theme {
		c.Theme = f.Theme
		themeChanged = true
	}
	c.MicDevice = f.MicDevice
	c.MicDeviceName = f.MicDeviceName
	if f.ServerPort < 1024 || f.ServerPort > 65535 {
		return saveResult{Severity: "error", Message: trf("err.port", f.ServerPort)}
	}
	c.ServerPort = f.ServerPort
	c.ServerExe = f.ServerExe
	c.ServerURL = strings.TrimSpace(f.ServerURL)
	if f.SttSource == "local" || f.SttSource == "remote" {
		c.SttSource = f.SttSource
	}
	c.WhisperPrompt = strings.TrimSpace(f.WhisperPrompt)
	if c.Language != old.Language {
		syncDictionary(&c)
	}
	if f.Profiles != nil {
		var cleaned []Profile
		for _, p := range f.Profiles {
			p.Name = strings.TrimSpace(p.Name)
			p.Prompt = strings.TrimSpace(p.Prompt)
			if p.ID == "" || p.Name == "" {
				continue
			}
			cleaned = append(cleaned, p)
		}
		c.Profiles = cleaned
	}
	c.TranslateHotkey = f.TranslateHotkey
	if c.TranslateHotkey != "" {
		if _, err := parseHotkey(c.TranslateHotkey); err != nil {
			c.TranslateHotkey = ""
		}
	}
	if validTranslateLang(f.TranslateTarget) {
		c.TranslateTarget = f.TranslateTarget
	}
	switch f.TranslateAsk {
	case "always", "timeout", "never":
		c.TranslateAsk = f.TranslateAsk
	}
	if f.TranslateAskSeconds >= 1 && f.TranslateAskSeconds <= 10 {
		c.TranslateAskSeconds = f.TranslateAskSeconds
	}
	if f.TranslateAskLangs != nil {
		var langs []string
		for _, l := range f.TranslateAskLangs {
			if validTranslateLang(l) {
				langs = append(langs, l)
			}
		}
		if len(langs) == 0 {
			return saveResult{Severity: "error", Message: tr("err.nolangs")}
		}
		c.TranslateAskLangs = langs
	}
	c.TranslateDefault = f.TranslateDefault
	c.DefaultProfile = ""
	if f.ActiveProfiles != nil {
		var aps []string
		for _, id := range f.ActiveProfiles {
			if profileByID(&c, id) != nil {
				aps = append(aps, id)
			}
		}
		c.ActiveProfiles = aps
	}
	if f.Replacements != nil {
		c.Replacements = replace.Clean(f.Replacements)
	}
	if f.Commands != nil {
		c.Commands = commands.Clean(f.Commands)
	}
	c.SubtitlesHotkey = subKey
	if f.SubtitlesLanguage != nil && validPresetLang(*f.SubtitlesLanguage) {
		c.SubtitlesLanguage = *f.SubtitlesLanguage
	}
	if f.SubtitlesSave != nil {
		c.SubtitlesSave = *f.SubtitlesSave
	}
	if f.MeetingAuto != nil {
		c.MeetingAuto = *f.MeetingAuto
	}
	if f.MeetingLanguage != nil && validMeetingLang(*f.MeetingLanguage) {
		c.MeetingLanguage = *f.MeetingLanguage
	}
	if f.SubtitlesLines != nil && *f.SubtitlesLines >= minSubtitlesLines && *f.SubtitlesLines <= maxSubtitlesLines {
		c.SubtitlesLines = *f.SubtitlesLines
	}
	if f.SubtitlesSize != nil && validSubtitlesSize(*f.SubtitlesSize) {
		c.SubtitlesSize = *f.SubtitlesSize
	}
	if f.SubtitlesXY != nil {
		c.SubtitlesXY = ovplace.CleanCustom(*f.SubtitlesXY)
	}
	if f.SubtitlesPos != nil && subwin.ValidPosition(*f.SubtitlesPos) {
		c.SubtitlesPos = *f.SubtitlesPos
	}
	if f.SubtitlesMonitor != nil && validOverlayMonitor(*f.SubtitlesMonitor) {
		c.SubtitlesMonitor = *f.SubtitlesMonitor
	}
	if f.SubtitlesBox != nil {
		c.SubtitlesBox = subwin.CleanBoxes(*f.SubtitlesBox)
	}
	if f.SubtitlesLayout != nil {
		c.SubtitlesLayout = subwin.Layout(*f.SubtitlesLayout)
	}
	if f.ModelsIdleMin != nil {
		c.ModelsIdleMin = idleunload.Minutes(*f.ModelsIdleMin)
	}
	if f.StatsTypingWPM != nil {
		c.StatsTypingWPM = stats.TypingWPM(*f.StatsTypingWPM)
	}
	if f.StatsPeriod != nil {
		ch := stats.NormalizeChoice(*f.StatsPeriod, strOr(f.StatsFrom, c.StatsFrom), strOr(f.StatsTo, c.StatsTo))
		c.StatsPeriod, c.StatsFrom, c.StatsTo = ch.Period, ch.From, ch.To
	}
	if f.SubtitlesTranslateOn != nil {
		c.SubtitlesTranslateOn = *f.SubtitlesTranslateOn
	}
	if f.SubtitlesTranslationOnly != nil {
		c.SubtitlesTranslationOnly = *f.SubtitlesTranslationOnly
	}
	if f.SubtitlesSentences != nil {
		c.SubtitlesSentences = *f.SubtitlesSentences
	}
	if f.SubtitlesSource != nil {
		c.SubtitlesSource = listen.CleanSource(*f.SubtitlesSource)
	}
	if f.SubtitlesApps != nil {
		c.SubtitlesApps = listen.CleanApps(*f.SubtitlesApps)
		c.SubtitlesAppPaths = listen.KeepPaths(c.SubtitlesApps, c.SubtitlesAppPaths, listenSeenPaths())
	}
	if f.SubtitlesMic != nil {
		c.SubtitlesMic = listen.Flag(*f.SubtitlesMic)
	}
	if f.SubtitlesTranslate != nil && validTranslateLang(*f.SubtitlesTranslate) {
		c.SubtitlesTranslate = *f.SubtitlesTranslate
	}
	if f.SubtitlesTranslator != nil && subtitles.ValidTranslatorChoice(*f.SubtitlesTranslator) {
		c.SubtitlesTranslator = *f.SubtitlesTranslator
	}
	if f.SubtitlesModel != nil && trmodel.ValidChoice(*f.SubtitlesModel) {
		c.SubtitlesModel = *f.SubtitlesModel
	}
	llmChanged := false
	if f.LLMModelFile != "" && !strings.ContainsAny(f.LLMModelFile, "/\\") && strings.HasSuffix(f.LLMModelFile, ".gguf") {
		if _, err := os.Stat(filepath.Join("models", f.LLMModelFile)); err == nil {
			np := "models/" + f.LLMModelFile
			if np != c.LLMModel {
				c.LLMModel = np
				llmChanged = true
			}
		}
	}
	hook := a.hook
	a.mu.Unlock()

	if err := saveConfig("config.json", &c); err != nil {
		log.Printf("saving the config: %v — the settings were left unchanged", err)
		return saveResult{Severity: "error", Message: trf("err.save", humanError(err))}
	}

	a.mu.Lock()
	a.cfg = &c
	a.mu.Unlock()

	if themeChanged {
		applyTheme(c.Skin, c.Theme)
		refreshWindowChrome()
		subWindowRestyle()
		trayReloadIcons(trayIdle)
		a.refreshIdleUI()
		overlayRefresh()
	}

	if llmChanged {
		a.llmShutdown()
		log.Printf("editor model switched: %s", c.LLMModel)
	}

	if hook != nil {
		hook.SetCombos(buildCombos(&c))
	}
	if len(c.ActiveProfiles) > 0 && !postAPIOn(&c) && llmInstalled(&c) {
		go func() {
			if _, err := a.ensureLLM(); err != nil {
				log.Printf("LLM warm-up: %v", err)
			}
		}()
	}
	initLang(c.UILanguage)
	if c.HistoryKeepMin != old.HistoryKeepMin || c.HistoryMax != old.HistoryMax {
		a.enforceHistory(&c)
	}
	a.refreshIdleUI()
	if modelChanged {
		a.requestServerRestart()
	}

	serverChanged := c.ServerPort != old.ServerPort ||
		c.Threads != old.Threads ||
		c.ServerURL != old.ServerURL ||
		c.SttSource != old.SttSource ||
		c.ServerExe != old.ServerExe ||
		c.ServerAutostart != old.ServerAutostart

	log.Printf("settings saved: hotkey=%s ui=%s model=%s server=%v", c.Hotkey, c.UILanguage, c.Model, serverChanged)
	if serverChanged && !modelChanged {
		a.requestServerRestart()
	}
	a.subtitlesConfigChanged()
	if modelChanged {
		return saveResult{OK: true, Severity: "ok", Message: tr("model.switching")}
	}
	if serverChanged {
		return saveResult{OK: true, Severity: "ok", Message: tr("srv.restarting")}
	}
	return saveResult{OK: true, Severity: "ok", Message: strS("S_SAVED")}
}

func settingsHTML(cfg *Config, tab string) string {
	cfgMap := map[string]any{
		"hotkey":                  cfg.Hotkey,
		"ui_language":             cfg.UILanguage,
		"beep":                    cfg.Beep,
		"sound_theme":             cfg.SoundTheme,
		"auto_enter":              cfg.AutoEnter,
		"restore_clipboard":       cfg.RestoreClipboard,
		"overlay":                 cfg.Overlay,
		"overlay_position":        cfg.OverlayPos,
		"overlay_monitor":         cfg.OverlayMonitor,
		"overlay_custom":          cfg.OverlayXY,
		"_monitors":               listMonitors(),
		"overlay_text":            cfg.OverlayText,
		"type_mode":               cfg.PasteMode == "type",
		"language":                cfg.Language,
		"model":                   cfg.Model,
		"lang_models":             cfg.LangModels,
		"threads":                 cfg.Threads,
		"min_record_ms":           cfg.MinRecordMs,
		"paste_delay_ms":          cfg.PasteDelayMs,
		"history":                 cfg.HistoryOn,
		"history_keep_min":        cfg.HistoryKeepMin,
		"history_max":             cfg.HistoryMax,
		"history_skip":            cfg.HistorySkip,
		"post_enabled":            cfg.PostEnabled,
		"post_source":              cfg.PostSource,
		"post_api_url":            cfg.PostAPIURL,
		"post_api_model":          cfg.PostAPIModel,
		"post_api_timeout_s":      cfg.PostAPITimeout,
		"max_record_seconds":      cfg.MaxRecordSeconds,
		"server_autostart":        cfg.ServerAutostart,
		"check_updates":           cfg.CheckUpdates,
		"mic_device":              cfg.MicDevice,
		"punctuation":             cfg.Punctuation,
		"hotkey_mode":             cfg.HotkeyMode,
		"silence_stop":            cfg.SilenceStop,
		"silence_stop_ms":         cfg.SilenceStopMs,
		"ui_level":                cfg.UILevel,
		"skin":                    cfg.Skin,
		"theme":                   cfg.Theme,
		"server_port":             cfg.ServerPort,
		"server_exe":              cfg.ServerExe,
		"server_exe_path":         resolveServerExe(cfg.ServerExe),
		"server_exe_default":      defaultServerExe,
		"server_exe_path_default": resolveServerExe(defaultServerExe),
		"server_url":              cfg.ServerURL,
		"_mail":                   appid.Email,
		"_repo":                   appid.RepoURL,
		"stt_source":              cfg.SttSource,
		"whisper_prompt":          cfg.WhisperPrompt,
		"translate_default":       cfg.TranslateDefault,
		"active_profiles":         cfg.ActiveProfiles,
		"replacements":            cfg.Replacements,
		"commands":                cfg.Commands,
		"translate_hotkey":        cfg.TranslateHotkey,
		"lang_hotkeys":            cfg.LangHotkeys,
		"subtitles_language":      cfg.SubtitlesLanguage,
		"subtitles_hotkey":        cfg.SubtitlesHotkey,
		"subtitles_save":          cfg.SubtitlesSave,
		"meeting_auto":            cfg.MeetingAuto,
		"meeting_language":        cfg.MeetingLanguage,
		"subtitles_lines":         cfg.SubtitlesLines,
		"subtitles_size":          cfg.SubtitlesSize,
		"subtitles_position":      cfg.SubtitlesPos,
		"subtitles_monitor":       cfg.SubtitlesMonitor,
		"subtitles_custom":        cfg.SubtitlesXY,
		"subtitles_translate_on":  cfg.SubtitlesTranslateOn,
		"subtitles_translate":     cfg.SubtitlesTranslate,
		"subtitles_translator":    cfg.SubtitlesTranslator,
		"subtitles_model":         cfg.SubtitlesModel,
		"subtitles_sentences":     cfg.SubtitlesSentences,
		"translate_target":        cfg.TranslateTarget,
		"translate_ask":           cfg.TranslateAsk,
		"translate_ask_seconds":   cfg.TranslateAskSeconds,
		"translate_ask_langs":     cfg.TranslateAskLangs,
		"llm_model":               filepath.Base(cfg.LLMModel),
		"profiles":                cfg.Profiles,
		"_version":                appVersion,
		"_tab":                    tab,
		"_updated":                updatedNotice.Take(),
		"_cpus":                   runtime.NumCPU(),
		"_wizard":                 !cfg.WizardDone,
		"_rec_models":             recommendedModels(),
		"_punct":                  punctStateNow(cfg),
		"_default_model":          defaultPresetModel,
		"_legacy_model":           legacyDefaultModel,
		"_ui_lang":                lang(),

		"subtitles_translation_only": cfg.SubtitlesTranslationOnly,
		"subtitles_layout":           subwin.Layout(cfg.SubtitlesLayout),
		"subtitles_source":           listen.CleanSource(string(cfg.SubtitlesSource)),
		"subtitles_apps":             listen.CleanApps(cfg.SubtitlesApps),
		"subtitles_mic":              bool(cfg.SubtitlesMic),
		"models_idle_minutes":        idleunload.Minutes(cfg.ModelsIdleMin),
		"stats_typing_wpm":           stats.TypingWPM(cfg.StatsTypingWPM),
		"stats_period":               cfg.StatsPeriod,
		"stats_from":                 cfg.StatsFrom,
		"stats_to":                   cfg.StatsTo,
	}
	cfgJSON, _ := json.Marshal(cfgMap)

	lMap := map[string]string{"nohot": "—"}
	for jsKey, sKey := range map[string]string{
		"dl": "S_DL", "del": "S_DEL", "mdlready": "S_MODEL_READY", "add": "S_PROF_ADD",
		"pname": "S_PROF_NAME", "pprompt": "S_PROF_PROMPT", "ptest": "S_PROF_TEST",
		"noprompts": "S_NO_PROMPTS", "pdrag": "S_PROF_DRAG", "pnameph": "S_PROF_NAME_PH",
		"ptestph": "S_PROF_TEST_PH", "pfnew": "S_PF_NEW", "pfedit": "S_PF_EDIT",
		"fitok": "S_FIT_OK", "fitwarn": "S_FIT_WARN", "fitbad": "S_FIT_BAD",
		"ram": "S_RAM", "ramavail": "S_RAM_AVAIL", "ramof": "S_RAM_OF", "hfph": "S_HF_PH",
		"upd": "S_UPDATED", "pedit": "S_PROF_EDIT", "pclose": "S_PROF_CLOSE",
		"confirmdel": "S_CONFIRM_DEL",
		"free": "S_FREE", "updnone": "S_UPD_NONE",
		"skinterminal": "S_SKIN_TERMINAL", "skinname": "S_SKIN",
		"wndmax": "S_WND_MAX", "wndrestore": "S_WND_RESTORE", "wndmin": "S_WND_MIN", "wndclose": "S_WND_CLOSE",
		"themeeditor": "S_THEME_EDITOR", "themeneon": "S_THEME_NEON",
		"badgemodels": "S_BADGE_MODELS", "badgemiss": "S_BADGE_MISS", "badgesystem": "S_BADGE_SYSTEM", "badgehist": "S_BADGE_HIST",
		"exewarn": "S_EXE_WARN", "exeedit": "S_PROF_EDIT", "resetask": "S_RESET_ALL_ASK", "resetbtn": "S_RESET_ALL_BTN",
		"updfound":   "S_UPD_FOUND",
		"micdefault": "S_MIC_DEFAULT", "micquiet": "S_MIC_QUIET", "get": "S_STATE_GET", "change": "S_CHANGE_MODEL",
		"acc": "S_LIB_ACC", "spd": "S_LIB_SPD",
		"recauto": "S_RECAUTO",
		"langkey": "S_LANG_KEY", "langkeyset": "S_LANG_KEY_SET", "langkeyclear": "S_LANG_KEY_CLEAR", "langkeyhint": "S_LANG_KEY_HINT",
		"asauto": "S_AS_AUTO", "recchip": "S_REC_CHIP",
		"backauto": "S_BACK_AUTO", "langsc": "S_LANGS_COUNT", "langsq": "S_LANGS_UNKNOWN",
		"tren": "S_TR_EN", "translist": "S_TR_LIST", "dlgoing": "S_DL_GOING",
		"trunavail": "S_TR_UNAVAIL", "trgetw": "S_TR_GET_WHISPER", "trstandin": "S_TR_STANDIN", "trlockmsg": "S_TR_LOCK", "trlockok": "S_TR_LOCK_OK", "tronedlg": "S_TR_ONE", "trmodeldlg": "S_TR_NOMODEL", "trconfirm": "S_TR_CONFIRM", "fmsave": "S_DICT_SAVE",
		"srcused": "S_SRC_USED", "hfgo": "S_HF_GO",
		"notforlang": "S_NOT_FOR_LANG", "notinstalled": "S_NOT_INSTALLED",
		"manualnote": "S_MANUAL_NOTE", "manuallink": "S_MANUAL_LINK",
		"unload": "S_UNLOAD_GO", "unloaded": "S_UNLOADED",
		"hffit": "S_HF_FIT", "hfhidden": "S_HF_HIDDEN",
		"ovmoncursor": "S_OVMON_CURSOR", "ovmonn": "S_OVMON_N",
		"postwarn": "S_POSTAPI_WARN", "postask": "S_POSTAPI_ASK",
		"postkeyset": "S_POSTAPI_KEY_SET", "postkeynone": "S_POSTAPI_KEY_NONE",
		"apisumurl": "S_API_SUM_URL", "apisummodel": "S_API_SUM_MODEL", "apisumkey": "S_API_SUM_KEY",
		"apisumtimeout": "S_API_SUM_TIMEOUT", "apisumstate": "S_API_SUM_STATE", "apinomodel": "S_API_NO_MODEL",
		"apinone": "S_API_NONE", "apisetup": "S_POSTAPI_SETUP", "apiedit": "S_API_EDIT",
		"apitest": "S_API_TEST", "apitestrun": "S_API_TEST_RUN", "apiclear": "S_API_CLEAR", "apiclearask": "S_API_CLEAR_ASK",
		"postnomodel": "S_POST_NO_MODEL", "postnoapi": "S_POST_NO_API", "postbad": "S_POST_BAD", "postnoprompt": "S_POST_NO_PROMPT",
		"llminstalled": "S_LLM_INSTALLED", "llmsummodel": "S_LLM_SUM_MODEL",
		"llmblock": "S_LLM_BLOCK", "llminmem": "S_LLM_IN_MEM",
		"llmeject": "S_LLM_EJECT", "llmfound": "S_LLM_FOUND", "llmnosearch": "S_LLM_NOSEARCH", "llmsearchhint": "S_LLM_SEARCH_HINT",
		"llmsumsize": "S_LLM_SUM_SIZE", "llmsumcount": "S_LLM_SUM_COUNT", "llmsumram": "S_LLM_SUM_RAM",
		"llmnopick": "S_LLM_NOPICK",
		"apikeydel": "S_API_KEY_DEL", "apidlg": "S_API_DLG",
		"postapiurl": "S_POSTAPI_URL", "postapimodel": "S_POSTAPI_MODEL",
		"postapikey": "S_POSTAPI_KEY", "postapitimeout": "S_POSTAPI_TIMEOUT", "secshort": "S_SEC_SHORT",
		"remotewarn": "S_REMOTE_WARN", "remoteask": "S_REMOTE_ASK",
		"srvkauto": "S_SRV_K_AUTO", "srvkfile": "S_SRV_K_FILE", "srvkaddr": "S_SRV_K_ADDR", "srvkcheck": "S_SRV_K_CHECK",
		"srvnear": "S_SRV_NEAR", "srvnoaddr": "S_SRV_NOADDR", "srvnocheck": "S_SRV_NOCHECK", "srvon": "S_SRV_ON", "srvoff": "S_SRV_OFF",
		"srvlocaldlg": "S_SRV_LOCAL_DLG", "srvaddr": "S_SRV_ADDR", "srvaddrsub": "S_SRV_ADDR_SUB",
		"threads": "S_THREADS", "threadssub": "S_SUB_THREADS", "srvport": "S_PORT", "srvportsub": "S_SUB_PORT",
		"srvkthreads": "S_SRV_K_THREADS", "srvkport": "S_SRV_K_PORT",
		"helptocshow": "S_HELP_TOC_SHOW", "helptochide": "S_HELP_TOC_HIDE",
		"srvdown": "S_SRV_DOWN", "srvdownwhy": "S_SRV_DOWN_WHY", "srvdowngo": "S_SRV_DOWN_GO",
		"srvwarnnow": "S_SRV_WARN_NOW", "srvwarnlater": "S_SRV_WARN_LATER",
		"srvautostart": "S_AUTOSTART", "srvautostartsub": "S_SUB_AUTOSTART", "serverexe": "S_SERVEREXE", "serverexesub": "S_SERVEREXE_SUB",
		"profedit": "S_PROF_EDIT",
		"ok": "S_OK", "cancel": "S_CANCEL", "dlask": "S_DL_ASK", "dlstart": "S_DL_START", "dlcancel": "S_DL_CANCEL", "nofound": "S_NOT_FOUND",
		"replempty": "S_REPL_EMPTY", "repldel": "S_REPL_DEL", "replwhole": "S_REPL_WHOLE",
		"cmdempty": "S_CMD_EMPTY", "cmddel": "S_CMD_DEL", "cmdph": "S_CMD_PH",
		"cmdnewline": "S_CMD_NEWLINE", "cmdparagraph": "S_CMD_PARAGRAPH", "cmdtext": "S_CMD_TEXT", "cmdcancel": "S_CMD_CANCEL",
		"cmdtextph":   "S_CMD_TEXT_PH",
		"cmdpnewline": "S_CMD_P_NEWLINE", "cmdpparagraph": "S_CMD_P_PARAGRAPH", "cmdpcancel": "S_CMD_P_CANCEL", "cmdpreset": "S_CMD_PRESET",
		"cmdundo": "S_CMD_UNDO", "cmdheading": "S_CMD_HEADING", "cmdlist": "S_CMD_LIST", "cmdcapital": "S_CMD_CAPITAL", "cmdquotes": "S_CMD_QUOTES", "cmdnostop": "S_CMD_NOSTOP",
		"cmdheadingph": "S_CMD_HEADING_PH", "cmdlistph": "S_CMD_LIST_PH", "cmdquotesph": "S_CMD_QUOTES_PH", "cmdendnote": "S_CMD_END_NOTE", "cmdundonote": "S_CMD_UNDO_NOTE",
		"cmdpundo": "S_CMD_P_UNDO", "cmdpheading": "S_CMD_P_HEADING", "cmdplist": "S_CMD_P_LIST", "cmdpcapital": "S_CMD_P_CAPITAL", "cmdpquotes": "S_CMD_P_QUOTES", "cmdpnostop": "S_CMD_P_NOSTOP",
		"cmdpand": "S_CMD_P_AND", "cmdpmarks": "S_CMD_P_MARKS",
		"unitmin": "S_UNIT_MIN", "unithour": "S_UNIT_HOUR", "unitday": "S_UNIT_DAY",
		"depwhisper": "S_DEP_WHISPER", "depllama": "S_DEP_LLAMA", "depvulkan": "S_DEP_VULKAN", "depsherpa": "S_DEP_SHERPA", "depggml": "S_DEP_GGML",
		"deponnx": "S_DEP_ONNX", "depwebview": "S_DEP_WEBVIEW", "depwv2rt": "S_DEP_WV2RT", "depmalgo": "S_DEP_MALGO",
		"depminiaudio": "S_DEP_MINIAUDIO", "depws": "S_DEP_WS", "depxsys": "S_DEP_XSYS", "depwinloader": "S_DEP_WINLOADER",
		"depplex": "S_DEP_PLEX", "dephf": "S_DEP_HF",
		"histempty": "S_HIST_EMPTY", "histcopy": "S_HIST_COPY", "histask": "S_HIST_ASK", "histclear": "S_HIST_CLEAR",
		"stsummary": "S_ST_SUMMARY", "stquick": "S_ST_QUICK", "stmodels": "S_ST_MODELS",
		"stready": "S_ST_READY", "stoff": "S_ST_OFF", "stoffsub": "S_ST_OFF_SUB", "stenable": "S_ST_ENABLE",
		"stgoto": "S_ST_GOTO", "sthotkeygo": "S_ST_HOTKEY_GO", "stupdlast": "S_ST_UPD_LAST", "stupdhave": "S_ST_UPD_HAVE",
		"stmem": "S_ST_MEM", "stmemsub": "S_ST_MEM_SUB", "ramabout": "S_RAM_ABOUT",
		"libcount": "S_LIB_COUNT", "libget": "S_LIB_GET", "libgetasr": "S_LIB_GET_ASR", "libgettrm": "S_LIB_GET_TRM", "libgetmove": "S_LIB_GET_MOVE",
		"libhf": "S_LIB_HF", "libusedict": "S_LIB_USE_DICT", "libusedictsubs": "S_LIB_USE_DICT_SUBS", "libusesubs": "S_LIB_USE_SUBS",
		"libusepost": "S_LIB_USE_POST", "libusetr": "S_LIB_USE_TR", "libunused": "S_LIB_UNUSED", "libturnon": "S_LIB_TURN_ON",
		"libdelused": "S_LIB_DEL_USED", "libdellangs": "S_LIB_DEL_LANGS", "libdelnoauto": "S_LIB_DEL_NOAUTO", "libdelauto": "S_LIB_DEL_AUTO", "libdellast": "S_LIB_DEL_LAST",
		"jumpblock": "S_JUMP_BLOCK", "jumpcard": "S_JUMP_CARD", "termsplate": "S_TERMS_PLATE", "hfclear": "S_HF_CLEAR", "hfhave": "S_HF_HAVE",
		"trmfg4": "S_TRM_F_G4", "trmfg3": "S_TRM_F_G3", "trmftg": "S_TRM_F_TG", "trmfeu": "S_TRM_F_EU",
		"trmowntip": "S_TRM_OWN_TIP", "trmownwarn": "S_TRM_OWN_WARN", "trmnofit": "S_TRM_NOFIT",
		"trmvram": "S_TRM_VRAM", "trmnotopic": "S_TRM_NOTOPIC", "trmdisk": "S_TRM_DISK", "trmnone": "S_TRM_NONE", "trmget": "S_TRM_GET",
		"subssentnone": "S_SUBS_SENT_NONE", "punctfor": "S_PUNCT_FOR", "punctused": "S_PUNCT_USED", "puncttip": "S_PUNCT_TIP", "punctdelused": "S_PUNCT_DEL_USED",
		"trmlibtip": "S_TRM_LIB_TIP", "trmlibfor": "S_TRM_LIB_FOR", "trmrec": "S_TRM_REC", "trmfits": "S_TRM_FITS",
		"langgetother": "S_LANG_GET_OTHER", "langnone": "S_LANG_NONE", "notinstsize": "S_NOT_INST_SIZE",
		"postfind": "S_POST_FIND", "postdrop": "S_POST_DROP", "postnone": "S_POST_NONE", "postfindone": "S_POST_FIND_ONE",
		"navlib": "S_NAV_LIBRARY", "navlangs": "S_NAV_MODELS", "navpost": "S_NAV_POST", "navsubs": "S_NAV_SUBS", "presets": "S_PRESETS",
		"listentitle": "S_LISTEN_TITLE", "listenhead": "S_LISTEN_HEAD", "listenrefresh": "S_LISTEN_REFRESH", "listenplay": "S_LISTEN_PLAY", "listenquiet": "S_LISTEN_QUIET", "listengone": "S_LISTEN_GONE", "listenwhole": "S_LISTEN_WHOLE", "listenempty": "S_LISTEN_EMPTY", "listenwait": "S_LISTEN_WAIT", "listennone": "S_LISTEN_NONE", "listenon": "S_LISTEN_ON", "listenonall": "S_LISTEN_ON_ALL", "listenoff": "S_LISTEN_OFF", "listenoffall": "S_LISTEN_OFF_ALL", "listenoffnone": "S_LISTEN_OFF_NONE", "listenwait1": "S_LISTEN_WAIT1", "listenwaitn": "S_LISTEN_WAITN", "listenwait0": "S_LISTEN_WAIT0", "listenstate1": "S_LISTEN_STATE1", "listenstaten": "S_LISTEN_STATEN", "listenstate0": "S_LISTEN_STATE0", "listenand": "S_LISTEN_AND", "listensep": "S_LISTEN_SEP", "listenmoreon": "S_LISTEN_MORE_ON", "listenmoreoff": "S_LISTEN_MORE_OFF", "listenmorewait": "S_LISTEN_MORE_WAIT", "listenmicon": "S_LISTEN_MIC_ON", "listenmicoff": "S_LISTEN_MIC_OFF", "listenmicq1": "S_LISTEN_MICQ1", "listenmicqn": "S_LISTEN_MICQN", "listenmicq0": "S_LISTEN_MICQ0",
		"srclocal": "S_SRC_LOCAL", "whoq": "S_SUBS_WHO_QUALITY", "trmterms": "S_SUBS_TRM_TERMS",
		"alllangs": "S_ALL_LANGS", "stmemnone": "S_ST_MEM_NONE", "stlang": "S_ST_LANG", "stasr": "S_ST_ASR",
		"ston": "S_ST_ON", "stoffw": "S_ST_OFF_W", "stonf": "S_ST_ON_F", "stofff": "S_ST_OFF_F", "stactive": "S_ST_ACTIVE",
		"stidle": "S_ST_IDLE", "stdisk": "S_ST_DISK",
		"stautorunsub": "S_ST_AUTORUN_SUB", "stoverlaysub": "S_ST_OVERLAY_SUB", "sthint": "S_STATE_HINT",
		"stoverlay": "S_ST_OVERLAY", "stbeep": "S_ST_BEEP", "stautorun": "S_ST_AUTORUN", "stpost": "S_ST_POST",
		"stonm": "S_ST_ON_M", "stoffm": "S_ST_OFF_M", "stmicok": "S_ST_MIC_OK", "stmicbad": "S_ST_MIC_BAD",
		"stlocal": "S_ST_LOCAL", "stchecked": "S_ST_CHECKED", "stgb": "S_ST_GB", "stmb": "S_ST_MB", "stcheck": "S_ST_CHECK", "strecog": "S_ST_RECOG", "stver": "S_ST_VER", "stlatest": "S_ST_LATEST", "stoutdated": "S_ST_OUTDATED", "stupdok": "S_ST_UPD_OK", "stupddl": "S_ST_UPD_DL",
		"navmic": "S_NAV_MIC", "overlay": "S_OVERLAY", "beep": "S_BEEP", "autorun": "S_AUTORUN", "postenable": "S_POST_ENABLE",
		"berropen": "S_BERR_OPEN", "retry": "S_RETRY", "updcheck": "S_UPD_CHECK", "postapi": "S_POSTAPI", "histtill": "S_HIST_TILL", "histtill1": "S_HIST_TILL1", "histtillfull": "S_HIST_TILL_FULL",
		"skipadddlg": "S_SKIP_ADD_DLG", "skipeditdlg": "S_SKIP_EDIT_DLG", "skipname": "S_SKIP_NAME", "skipnamesub": "S_SKIP_NAME_SUB",
		"skipopen": "S_SKIP_OPEN", "skiprefresh": "S_SKIP_REFRESH", "skippicked": "S_SKIP_PICKED", "skipnone": "S_SKIP_NONE", "skipempty": "S_SKIP_EMPTY",
		"micchecking": "S_MIC_CHECKING", "mchecking": "S_MCHECK_RUN", "histinsert": "S_HIST_INSERT",
		"replcase": "S_REPL_CASE", "replfromph": "S_REPL_FROM_PH", "repltoph": "S_REPL_TO_PH",
		"repllang": "S_REPL_LANG", "repllangall": "S_REPL_LANG_ALL", "listnothing": "S_LIST_NOTHING", "replwholefull": "S_REPL_WHOLE_FULL",
		"replcasefull": "S_REPL_CASE_FULL", "cmdaction": "S_CMD_ACTION", "fmadd": "S_FM_ADD",
		"fmtrepladd": "S_FM_T_REPL_ADD", "fmtrepledit": "S_FM_T_REPL_EDIT", "fmtcmdadd": "S_FM_T_CMD_ADD",
		"fmtcmdedit": "S_FM_T_CMD_EDIT", "mtdel": "S_MT_DEL", "mtdelprompt": "S_MT_DEL_PROMPT",
		"mtdl": "S_MT_DL", "mttroff": "S_MT_TR_OFF", "mttrone": "S_MT_TR_ONE", "mttrlock": "S_MT_TR_LOCK",
		"mtremote": "S_MT_REMOTE", "mtpost": "S_MT_POST", "mthist": "S_MT_HIST", "mtreset": "S_MT_RESET",
		"mtexe": "S_MT_EXE", "fmtdictadd": "S_FM_T_DICT_ADD", "dictempty": "S_DICT_EMPTY",
		"dictnomodel": "S_DICT_NOMODEL", "dictaddph": "S_DICT_ADD_PH",
		"ovposscheme": "S_OVPOS_SCHEME_SUB", "ovposdrag": "S_OVPOS_DRAG_SUB",
		"tiprepllang": "S_TIP_REPL_LANG", "tipreplcase": "S_TIP_REPL_CASE", "tipreplwhole": "S_TIP_REPL_WHOLE",
		"tipcmdaction": "S_TIP_CMD_ACTION",
		"wiznext": "S_WIZ_NEXT", "wizfinish": "S_WIZ_FINISH", "wizwait": "S_WIZ_WAIT",
		"wizheard": "S_WIZ_HEARD", "wizhave": "S_WIZ_HAVE", "wiztry": "S_WIZ_TRY_TEXT",
		"wizpicked": "S_WIZ_PICKED", "wizdlbg": "S_WIZ_DL_BG", "wizdlfail": "S_WIZ_DL_FAIL", "wizretry": "S_WIZ_RETRY",
		"wiztrydl": "S_WIZ_TRY_DL", "wiztryload": "S_WIZ_TRY_LOAD", "wiztrylive": "S_WIZ_TRY_LIVE",
		"updavail": "S_UPD_AVAIL", "updgo": "S_UPD_GO", "upderr": "S_UPD_ERR", "upddl": "S_UPD_DL",
		"subsoff": "S_SUBS_OFF", "subsloading": "S_SUBS_LOADING", "subslive": "S_SUBS_LISTEN_LIVE", "subsphrases": "S_SUBS_LISTEN_PHRASES",
		"subsrestart": "S_SUBS_RESTARTING", "subsstart": "S_SUBS_START", "subsstop": "S_SUBS_STOP",
		"subsmlive": "S_SUBS_M_LIVE", "subsmphrases": "S_SUBS_M_PHRASES", "subsmabsent": "S_SUBS_M_ABSENT", "subsmwhisper": "S_SUBS_M_WHISPER",
		"subsposscheme": "S_SUBS_POS_SCHEME_SUB", "subsposdrag": "S_SUBS_POS_DRAG_SUB", "subsboxdone": "S_SUBS_BOX_DONE", "subsrowssub": "S_SUBS_ROWS_SUB", "subsrowscols": "S_SUBS_ROWS_SUB_COLS", "subsrowsonly": "S_SUBS_ROWS_SUB_ONLY",
		"subson": "S_SUBS_ON", "subsherohint": "S_SUBS_HERO_HINT", "subsherolive": "S_SUBS_HERO_LIVE", "subsherophrases": "S_SUBS_HERO_PHRASES",
		"subsherostart": "S_SUBS_HERO_START", "subsherostop": "S_SUBS_HERO_STOP",
		"substrsame": "S_SUBS_TR_SAME", "subsmissmodelget": "S_SUBS_TR_MISS_MODEL_GET",
		"subsmisscard": "S_SUBS_TR_MISS_CARD", "subsmissmodel": "S_SUBS_TR_MISS_MODEL", "subsmissstart": "S_SUBS_TR_MISS_START", "subsmissserver": "S_SUBS_TR_MISS_SERVER",
		"trmcheck": "S_SUBS_TRM_CHECKING", "trmcancel": "S_SUBS_TRM_CANCEL", "trmdel": "S_SUBS_TRM_DEL",
		"trmready": "S_SUBS_TRM_READY", "trmrunning": "S_SUBS_TRM_RUNNING", "trmbad": "S_SUBS_TRM_BAD", "trmerr": "S_SUBS_TRM_ERR",
		"trmsmall": "S_SUBS_TRM_SMALL", "trmint": "S_SUBS_TRM_INTEGRATED", "trmnocard": "S_SUBS_TRM_NOCARD", "trmunknown": "S_SUBS_TRM_UNKNOWN",
		"trmdown": "S_SUBS_TRM_DOWN", "trmdelsure": "S_SUBS_TRM_DEL_SURE",
		"trmwvulkan": "S_SUBS_TRM_W_VULKAN", "trmwdevice": "S_SUBS_TRM_W_DEVICE", "trmwmemory": "S_SUBS_TRM_W_MEMORY", "trmwcrash": "S_SUBS_TRM_W_CRASH",
		"trmwtimeout": "S_SUBS_TRM_W_TIMEOUT", "trmwport": "S_SUBS_TRM_W_PORT", "trmwexe": "S_SUBS_TRM_W_EXE",
		"fpkcheck": "S_SUBS_FPK_CHECKING", "fpkbad": "S_SUBS_FPK_BAD", "fpkerr": "S_SUBS_FPK_ERR", "fpkabsent": "S_SUBS_FPK_ABSENT", "trmdl": "S_SUBS_TRM_DL",
		"fnone": "S_SUBS_F_NONE", "fget": "S_SUBS_F_GETTING", "fauto": "S_SUBS_F_AUTO", "ftwo": "S_SUBS_F_TWO",
		"ftode": "S_SUBS_F_TO_DE", "ftoes": "S_SUBS_F_TO_ES", "ftofr": "S_SUBS_F_TO_FR", "ftoit": "S_SUBS_F_TO_IT",
		"ftopl": "S_SUBS_F_TO_PL", "ftouk": "S_SUBS_F_TO_UK", "ftoru": "S_SUBS_F_TO_RU",
		"addtitle": "S_SUBS_ADD_TITLE", "addhint": "S_SUBS_ADD_HINT", "addhave": "S_SUBS_ADD_HAVE",
		"packdlg": "S_SUBS_PACK_DLG", "packask": "S_SUBS_PACK_ASK",
		"subsapinone": "S_SUBS_API_NONE", "subsapiwarn": "S_SUBS_API_WARN", "subsapiclear": "S_SUBS_API_CLEAR_MORE",
		"subsmisspack": "S_SUBS_TR_MISS_PACK", "subsmisspackget": "S_SUBS_TR_MISS_PACK_GET",
		"subsmisspacks": "S_SUBS_TR_MISS_PACKS", "subsmisspacksget": "S_SUBS_TR_MISS_PACKS_GET",
		"subsmisslang": "S_SUBS_TR_MISS_LANG", "subsmissfast": "S_SUBS_TR_MISS_FAST", "depbergamot": "S_DEP_BERGAMOT",
		"meetsum": "S_MEET_SUM", "meetempty": "S_MEET_EMPTY", "meetwho": "S_MEET_WHO", "meetwhoonly": "S_MEET_WHO_ONLY", "meetwhoserver": "S_MEET_WHO_SERVER",
		"meetneed": "S_MEET_NEED", "meetgetting": "S_MEET_GETTING", "meetnocard": "S_MEET_NOCARD", "meetnosave": "S_MEET_NOSAVE", "meetsaveon": "S_MEET_SAVE_ON",
		"meetmake": "S_MEET_MAKE", "meetretry": "S_MEET_RETRY", "meetredo": "S_MEET_REDO", "meetcopy": "S_CONTACT_COPY", "meetdel": "S_MEET_DEL",
		"meetback": "S_MEET_BACK", "meetstop": "S_MEET_STOP", "meetfile": "S_MEET_FILE", "meetplace": "S_MEET_PLACE",
		"meetstqueue": "S_MEET_ST_QUEUE", "meetstsubs": "S_MEET_ST_SUBS", "meetstmodel": "S_MEET_ST_MODEL", "meetstload": "S_MEET_ST_LOAD",
		"meetstread": "S_MEET_ST_READ", "meetstwrite": "S_MEET_ST_WRITE", "meetstreadn": "S_MEET_ST_READ_N", "meetstwriten": "S_MEET_ST_WRITE_N",
		"meetbrief": "S_MEET_BRIEF", "meetdecided": "S_MEET_DECIDED", "meettodo": "S_MEET_TODO", "meetopen": "S_MEET_OPEN", "meettopics": "S_MEET_TOPICS",
		"meetndecided": "S_MEET_N_DECIDED", "meetntodo": "S_MEET_N_TODO", "meetnopen": "S_MEET_N_OPEN",
		"meettalk": "S_MEET_TALK", "meettr": "S_MEET_TR", "meetorig": "S_MEET_ORIG", "meetnone": "S_MEET_NONE",
		"meetdelask": "S_MEET_DEL_ASK", "meetdelgone": "S_MEET_DEL_GONE", "meetdeltitle": "S_MEET_DEL_TITLE", "meetbusy": "S_MEET_BUSY",
		"meeterr": "S_MEET_ERR", "meetwempty": "S_MEET_W_EMPTY", "meetwfile": "S_MEET_W_FILE", "meetwwindow": "S_MEET_W_WINDOW",
		"meetwnoserver": "S_MEET_W_NOSERVER", "meetwserver": "S_MEET_W_SERVER",
		"updatedto": "S_UPDATED_TO",
		"statstoday": "S_STATS_TODAY", "statsatwpm": "S_STATS_AT_WPM", "statsper": "S_STATS_PER",
		"statstodayn": "S_STATS_TODAY_N", "statswpm": "S_STATS_WPM", "statswhy": "S_STATS_WHY", "statswhynone": "S_STATS_WHY_NONE",
		"statsdayhint": "S_STATS_BYDAY_HINT", "statsmonthhint": "S_STATS_BYMONTH_HINT", "statsother": "S_STATS_OTHER",
		"statstrshare": "S_STATS_TR_SHARE", "statsreset": "S_STATS_RESET", "statsresetask": "S_STATS_RESET_ASK", "mtstats": "S_MT_STATS",
		"statswords": "S_STATS_WORDS", "statsdicts": "S_STATS_DICTS", "statssec": "S_STATS_SEC", "statsh": "S_STATS_H", "statsm": "S_STATS_M", "statshm": "S_STATS_HM",
		"statsinw": "S_STATS_IN_W", "statsinm": "S_STATS_IN_M", "statsinq": "S_STATS_IN_Q", "statsinh": "S_STATS_IN_H", "statsiny": "S_STATS_IN_Y", "statsinall": "S_STATS_IN_ALL",
		"statspcustom": "S_STATS_PCUSTOM", "statsbyday": "S_STATS_BYDAY", "statsbyweek": "S_STATS_BYWEEK", "statsbymonth": "S_STATS_BYMONTH", "statsweekhint": "S_STATS_BYWEEK_HINT",
		"statsfroma": "S_STATS_FROM_A", "statstoa": "S_STATS_TO_A", "statscal": "S_STATS_CAL", "statscalprev": "S_STATS_CAL_PREV", "statscalnext": "S_STATS_CAL_NEXT", "statscaltoday": "S_STATS_CAL_TODAY", "statsweektip": "S_STATS_WEEK_TIP",
	} {
		lMap[jsKey] = sKey
	}
	lJSON, _ := json.Marshal(lMap)

	return settingspage.HTML(settingspage.Input{
		Page: settingsPage, Lang: lang(), Strings: settingsStrings, L: lJSON, Cfg: cfgJSON,
		Skin: cfg.Skin, ThemeVars: theme.Current(cfg.Skin, cfg.Theme).CSSVars(), ThemeList: theme.ListJSON(),
		Remote: sttRemoteURL(cfg) != "",
	})
}

const settingsPage = `<!DOCTYPE html>
<html data-skin="{{SKIN}}"><head><meta charset="utf-8"><title>{{S_TITLE}}</title><style>{{FONT_FACE}}
:root{{{THEME_VARS}}}
*{box-sizing:border-box;margin:0;padding:0}
html,body{height:100%}
body{font:var(--fs)/1.45 var(--font);background:var(--bg);color:var(--green);user-select:none;display:flex;flex-direction:column;overflow:hidden;border:var(--wborder)}
body::after{content:"";position:fixed;inset:0;pointer-events:none;opacity:var(--scan);background:repeating-linear-gradient(transparent 0 2px,rgba(0,0,0,.10) 2px 3px)}
.content{flex:1;overflow-y:auto;overflow-x:hidden;min-height:0;scrollbar-gutter:stable both-edges}
::-webkit-scrollbar{width:10px}
::-webkit-scrollbar-track{background:var(--bg)}
::-webkit-scrollbar-thumb{background:var(--line);border:2px solid var(--bg)}
::-webkit-scrollbar-thumb:hover{background:var(--dim)}
::-webkit-scrollbar-corner{background:var(--bg)}
textarea::-webkit-resizer{background-color:var(--field);background-image:linear-gradient(135deg,transparent 0 42%,var(--dim) 42% 52%,transparent 52% 66%,var(--dim) 66% 76%,transparent 76%)}
.header{display:flex;align-items:center;gap:14px;padding:12px 12px 12px 20px;overflow:hidden;border-bottom:1px solid var(--line);background:var(--titlebg);box-shadow:0 1px 12px rgba(var(--rgb),.12);cursor:default}
.capbtns{display:flex;gap:6px;margin-left:10px;flex:none}
.rsz{position:fixed;z-index:60}
.rsz.t{top:0;left:9px;right:9px;height:5px;cursor:n-resize}
.rsz.b{bottom:0;left:9px;right:9px;height:5px;cursor:s-resize}
.rsz.l{left:0;top:9px;bottom:9px;width:5px;cursor:w-resize}
.rsz.r{right:0;top:9px;bottom:9px;width:5px;cursor:e-resize}
.rsz.tl{left:0;top:0;width:9px;height:9px;cursor:nw-resize}
.rsz.tr{right:0;top:0;width:9px;height:9px;cursor:ne-resize}
.rsz.bl{left:0;bottom:0;width:9px;height:9px;cursor:sw-resize}
.rsz.br{right:0;bottom:0;width:9px;height:9px;cursor:se-resize}
button.cap{width:36px;height:30px;background:none;border:1px solid var(--line);color:var(--dim);font:14px var(--font);cursor:pointer;padding:0;border-radius:calc(var(--r) * .5)}
button.cap:hover{background:var(--on);color:var(--green);box-shadow:var(--glow)}
button.cap.max{font-size:12px}
button.cap.close:hover{background:var(--badbg);color:var(--bad);border-color:var(--badline);box-shadow:var(--badglow)}
.logo{width:40px;height:40px;flex:none}
.logo svg{width:100%;height:100%;filter:var(--iconglow)}
.mk.mic{display:var(--markmic,block)}
.mk.face{display:var(--markface,none)}
.header h1{flex:0 1 auto;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;font-size:15px;font-weight:var(--wb);letter-spacing:var(--brandls);text-shadow:var(--glow);animation:var(--flicker);background:var(--brandbg);-webkit-background-clip:var(--brandclip);background-clip:var(--brandclip);-webkit-text-fill-color:var(--brandfill)}
.statusbar .ver{margin-left:auto;flex:none;color:var(--dim)}
@keyframes flicker{0%,93%,97%,100%{opacity:1}95%{opacity:.6}}
@keyframes pulse{0%,100%{opacity:.35;transform:scale(.94)}50%{opacity:1;transform:scale(1)}}
.wave{animation:pulse 1.6s infinite}
@media (prefers-reduced-motion:reduce){
 .header h1{animation:none}
 .wave{animation:none;opacity:.75}
 *{transition-duration:.01ms !important}
}
.tabs{display:flex;flex-wrap:wrap;gap:2px;padding:10px 16px 0;border-bottom:1px solid var(--line)}
.shell{display:flex;flex:1;min-height:0}
.snav{width:clamp(178px,24%,210px);flex:none;border-right:1px solid var(--line);background:var(--sidebg);padding:6px 0;display:flex;flex-direction:column;gap:1px;overflow-y:auto;overflow-x:hidden}
.snav .ngrp{font-size:9px;letter-spacing:.16em;color:var(--dim);padding:12px 12px 3px;text-transform:uppercase}
.nav{appearance:none;border:0;background:none;text-align:left;font:inherit;font-size:12.5px;color:var(--dim);padding:8px 12px;cursor:pointer;border-left:2px solid transparent}
.nav:hover{color:var(--green)}
.nav.active{color:var(--green);border-left-color:var(--hi);background:var(--navon);text-shadow:var(--glow)}
.nav{display:flex;align-items:center;gap:6px;min-width:0}
.nav .nlabel{flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.nbadge{flex:none;max-width:64px;font-size:9px;padding:1px 6px;border:1px solid var(--tagline);border-radius:var(--badger);color:var(--tagfg);background:var(--tagbg);text-shadow:var(--lblglow,none);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.nbadge:empty{display:none}
.nbadge.warn{color:var(--amber);border-color:var(--amber)}
.nbadge.miss{color:var(--amber);border-color:var(--amber);box-shadow:var(--amberglow)}
.nbadge.bad{color:var(--bad);border-color:var(--bad);box-shadow:var(--badglow)}
.scard .led{width:6px;height:6px;border-radius:50%;background:var(--faint);display:inline-block;margin-right:6px;flex:none}
.scard .led.on{background:var(--ok);box-shadow:var(--higlow)}
.scard .led.warn{background:var(--amber)}
.scard .mini{align-self:flex-start;margin-top:auto}
.scard .v{white-space:nowrap;overflow:hidden;text-overflow:ellipsis;display:block}
.scard .v .led{vertical-align:middle;margin-right:6px}
.scard .miclevel{margin-top:auto}
.tip{position:fixed;z-index:200;max-width:320px;padding:5px 9px;border:var(--bw) solid var(--line);background:var(--panel);color:var(--green);font:11.5px var(--font);line-height:1.45;box-shadow:var(--shadow);pointer-events:none;white-space:pre-wrap;opacity:0;transition:opacity .12s;border-radius:var(--cardr)}
.tip.on{opacity:1}
.scard .miclevel{flex:none}
.row .sub{display:block;font-size:10.5px;color:var(--dim);margin-top:2px;letter-spacing:0}
.row .lbl{flex:1;min-width:0}
.statusbar{border-top:1px solid var(--line);padding:6px 14px;display:flex;gap:12px;align-items:center;font-size:11px;color:var(--dim);flex-wrap:nowrap;white-space:nowrap}
.statusbar #st_main{min-width:0;overflow:hidden;text-overflow:ellipsis}
.statusbar .stsaved{flex:none}
.statusbar .led{width:6px;height:6px;border-radius:50%;background:var(--faint);flex:none}
.statusbar .led.on{background:var(--ok);box-shadow:var(--higlow)}
.statusbar .led.bad{background:var(--bad);box-shadow:var(--badglow)}
.statusbar #st_main.bad{color:var(--bad);text-shadow:var(--badglow)}
.statusbar .stsaved{color:var(--dim)}
.statusbar .stsaved.warn{color:var(--amber)}
.statusbar .stsaved.bad{color:var(--bad)}
.note.warn{font-size:11px;color:var(--amber);line-height:1.5;padding:2px 0 6px}
.note.warn:empty{display:none}
.note.bad{font-size:11px;color:var(--bad);line-height:1.5;padding:2px 0 6px;overflow-wrap:anywhere}
.note.bad:empty{display:none}
.note.ok{font-size:11px;color:var(--green);line-height:1.5;padding:2px 0 6px}
.note.ok:empty{display:none}
.note.dim{font-size:11px;color:var(--dim);line-height:1.5;padding:2px 0 6px}
.note.dim:empty{display:none}
.omni{margin-left:auto;display:flex;align-items:center;gap:8px;flex:0 1 auto;min-width:0;width:min(320px,38%);border:1px solid var(--line);border-radius:calc(var(--r) * .7);background:var(--panel);padding:4px 9px}
.omni:focus-within{border-color:var(--dim);box-shadow:var(--glow)}
.omni input[type=text]{flex:1;min-width:0;width:auto;background:none;border:0;box-shadow:none;outline:none;color:var(--green);font:inherit;font-size:11.5px;padding:0;user-select:text;-webkit-user-select:text}
.omni input[type=text]:focus{border:0;box-shadow:none}
.omni input::placeholder{color:var(--dim)}
.omni svg{flex:none;color:var(--faint)}
.omni:focus-within svg{color:var(--dim)}
.omni .okey{flex:none;font-size:9px;letter-spacing:.06em;color:var(--dim);border:1px solid var(--line);border-radius:3px;padding:1px 5px}
.omni .ocount{flex:none;font-size:10px;color:var(--dim);white-space:nowrap}
.omni .ocount.none{color:var(--amber)}
.wiz{position:fixed;inset:0;z-index:30;background:var(--bg);display:none;flex-direction:column}
.wiz.on{display:flex}
.wizhead{display:flex;align-items:center;gap:14px;padding:12px 12px 12px 20px;border-bottom:1px solid var(--line);box-shadow:0 1px 12px rgba(var(--rgb),.12)}
.wizhead h2{font-size:14px;font-weight:var(--wb);letter-spacing:2px;text-shadow:var(--glow);flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.wizbody{flex:1;min-height:0;overflow-y:auto;padding:22px 26px}
.wizstep{display:none;flex-direction:column;gap:14px}
.wizstep.on{display:flex}
.wizh{font-size:15px;font-weight:var(--wb);letter-spacing:2px;text-shadow:var(--glow)}
.wiztext{color:var(--dim);font-size:13px;line-height:1.6;max-width:62ch}
.wizfoot{display:flex;align-items:center;gap:10px;padding:11px 20px;border-top:1px solid var(--line)}
.wizdots{display:flex;gap:6px;align-items:center}
.wizgap{flex:1}
.wizdots i{width:7px;height:7px;border:1px solid var(--line);display:block}
.wizdots i.on{background:var(--hi);border-color:var(--hi);box-shadow:var(--higlow)}
.wizrow{display:flex;align-items:center;gap:10px;flex-wrap:wrap}
.wizrow select{min-width:170px}
.wizrow select:focus{border-color:var(--dim);box-shadow:var(--glow);outline:none}
.wizkey{appearance:none;font:inherit;color:var(--keyfg);border:1px solid var(--keyline);background:var(--keybg);border-radius:var(--keyr);padding:4px 11px;letter-spacing:1px;text-shadow:var(--glow);white-space:nowrap;cursor:pointer}
.wizkey:hover{border-color:var(--dim);box-shadow:var(--glow)}
.wizplan{display:flex;flex-direction:column;gap:4px;border:1px solid var(--line);border-radius:var(--r);background:var(--panel);padding:10px 12px;min-height:38px}
.wizmname{font-size:13.5px;font-weight:var(--wb);letter-spacing:1px;color:var(--green)}
.wizbar{height:14px;border:1px solid var(--line);border-radius:var(--cardr);background:var(--panel);position:relative;overflow:hidden;flex:1;min-width:150px;max-width:430px}
.wizbar i{position:absolute;left:0;top:0;bottom:0;width:0;background:linear-gradient(90deg,var(--faint),var(--hi));box-shadow:var(--higlow);transition:width .15s linear}
.wizlvl{display:flex;align-items:flex-end;gap:2px;height:10px}
.wizlvl i{display:block;width:var(--lvlw,4px);height:10px;background:var(--soft);border:1px solid var(--line);box-sizing:border-box;border-radius:var(--lvlr,0);transition:background .12s linear}
.wizlvl i.on{background:var(--hi);border-color:var(--hi);box-shadow:var(--higlow)}
.wiztry{width:100%;min-height:76px;resize:none;background:var(--field);border:1px solid var(--line);border-radius:var(--fieldr);color:var(--green);font:inherit;font-size:var(--ctlfs);padding:var(--fieldpad);outline:none;user-select:text}
.wiztry:focus{border-color:var(--dim);box-shadow:var(--glow)}
.wizout{font-size:12.5px;color:var(--dim);min-height:18px}
.wizout.ok{color:var(--green);text-shadow:var(--glow)}
.wizbig{font-size:30px;text-shadow:var(--glow);line-height:1}
button.btn.ghost{border-color:var(--line);background:none;color:var(--dim);filter:none}
button.btn.ghost:hover{color:var(--green);border-color:var(--dim);background:none}
.row.hidden{display:none}
.row.hit{background:var(--navon);box-shadow:inset 2px 0 0 var(--hi)}
.blklbl.hit,.card>.hint.hit,.srccard>.hint.hit,.srccard.hit,.sect.hit,.mrow.hit,.mslot.hit,.wizh.hit,.lrow.hit,.stcard.hit{background:var(--navon);box-shadow:inset 2px 0 0 var(--hi)}
.jumphit{animation:jumpfade 2.2s ease-in forwards}
.jumphit:focus{outline:none}
@keyframes jumpfade{0%,65%{box-shadow:inset 2px 0 0 var(--hi),inset 0 0 0 9999px var(--navon)}100%{box-shadow:inset 2px 0 0 transparent,inset 0 0 0 9999px transparent}}
@media (prefers-reduced-motion:reduce){.jumphit{animation:none;box-shadow:inset 2px 0 0 var(--hi),inset 0 0 0 9999px var(--navon)}}
.modal-bg{position:fixed;inset:0;background:var(--scrim);display:flex;align-items:center;justify-content:center;z-index:20}
.modal{background:var(--panel);border:1px solid var(--line);border-radius:var(--panelr);box-shadow:0 0 24px rgba(var(--rgb),.18),var(--shadow);padding:20px 22px;max-width:380px;display:flex;flex-direction:column;gap:16px}
.modal p{font-size:13px;line-height:1.55;color:var(--green)}
.modal-btns{display:flex;gap:10px;justify-content:flex-end}
.modal .btn{padding:7px 18px;border:1px solid var(--btnline);border-radius:var(--btnr);background:var(--btnbg);color:var(--btnfg);font:inherit;font-size:12px;letter-spacing:var(--ls);text-transform:var(--caps);cursor:pointer;white-space:nowrap;flex:none}
.modal .btn:hover{background:var(--btnbgh);filter:brightness(1.06);box-shadow:var(--glow)}
.modal .btn.ghost{border-color:var(--line);background:none;color:var(--dim);filter:none}
.modal .btn.ghost:hover{color:var(--green);border-color:var(--dim)}
.modal .btn:focus-visible{outline:1px solid var(--green);outline-offset:2px}
.hero{display:flex;align-items:center;gap:12px;border:1px solid var(--line);border-radius:var(--r);background:var(--panel);padding:12px 14px;margin-bottom:10px;flex-wrap:wrap}
.herokey{border:1px solid var(--keyline);background:var(--keybg);border-radius:var(--keyr);color:var(--keyfg);padding:5px 12px;font-size:14px;font-weight:var(--wb);letter-spacing:1px;text-shadow:var(--glow)}
.herotext{font-size:12px;color:var(--dim)}
.sthero .led,.stplate .led,.stcard .led,.strow .led,.stalert .led{width:8px;height:8px;border-radius:var(--dotr);background:var(--dim);display:inline-block;flex:none}
.sthero .led.on,.stplate .led.on,.stcard .led.on,.strow .led.on{background:var(--ok);box-shadow:var(--higlow)}
.sthero .led.warn,.stplate .led.warn,.stalert .led.warn{background:var(--amber);box-shadow:var(--amberglow)}
.sthero .led.bad{background:var(--bad);box-shadow:var(--badglow)}
.stalert .led.bad{background:var(--bad);box-shadow:var(--badglow)}
#p-state .stlbl{margin:24px 0 10px}
#p-state .stlbl:first-child{margin-top:0}
.sthero{display:flex;align-items:flex-start;gap:14px;border:1px solid var(--line);border-radius:var(--cardr);background:var(--card);padding:14px 16px}
.sthero>.led{margin-top:6px}
.sthero>.stkeys{align-self:center}
.sthero>.mini{align-self:center}
.sthero.warn{border-color:var(--amber)}
.sthero.bad{border-color:var(--bad)}
.sthero+.sthero{margin-top:12px}
.sthero.bad .sthbig{color:var(--bad);text-shadow:var(--badglow)}
.sthero.bad .sthsub{color:var(--bad)}
.sthtxt{flex:1;min-width:0}
.sthbig{font-size:14px;font-weight:var(--wb);text-shadow:var(--glow)}
.sthero.warn .sthbig{color:var(--amber);text-shadow:var(--amberglow)}
.sthero.bad .sthbig{color:var(--bad);text-shadow:var(--badglow)}
.sthero.bad .sthsub{color:var(--bad)}
.sthsub{color:var(--dim);font-size:11.5px;line-height:1.5;margin-top:2px}
.stkeys{display:flex;align-items:center;gap:6px;flex:none}
.stcombo{display:flex;align-items:center;gap:6px}
.stplus{color:var(--faint)}
.iconbtn.stgo{font-size:13px;padding:2px 4px}
#subs_hero_keys{flex-direction:column;align-items:flex-end;gap:10px}
#subs_hero_keys>.stkrow{display:flex;align-items:center;gap:6px}
#subs_hero_assign{font-size:14px;padding:5px 12px;min-width:0}
.stalerts{display:flex;flex-direction:column;gap:6px}
.stalerts:not(:empty){margin-top:12px}
.stalert{display:flex;align-items:center;gap:10px;border:1px solid var(--amber);border-radius:var(--cardr);background:var(--field);padding:8px 12px;font-size:12px;color:var(--amber)}
.stalert.bad{border-color:var(--bad);color:var(--bad)}
.stalert .statext{flex:1;min-width:0;white-space:normal;overflow-wrap:anywhere}
.stalert .mini{flex:none;color:inherit;border-color:currentColor}
.stalert .mini::before,.stalert .mini::after{color:inherit}
.stpair{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1fr);gap:12px;margin-top:12px}
.stplate{display:flex;flex-direction:column;gap:10px;border:1px solid var(--line);border-radius:var(--cardr);background:var(--card);padding:11px 13px}
.stptop{display:flex;align-items:flex-start;gap:12px}
.stptop>.led{margin-top:5px}
.stptxt{flex:1;min-width:0}
.stpttl{display:flex;align-items:center;gap:8px;font-size:12.5px;line-height:1.4}
.stpttl .stbdg{margin-left:0}
.stpsub{color:var(--faint);font-size:10.5px;line-height:1.5;margin-top:2px}
.stpsub.ok{color:var(--green)}
.stpsub.bad{color:var(--bad)}
.stplate>.mini{align-self:flex-end;margin-top:auto}
.stplate>.mini,#subs_hero_go{height:22px;font-size:10.5px;padding:0 9px}
.stgrid{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:12px}
.stcard{display:flex;flex-direction:column;gap:6px;border:1px solid var(--line);border-radius:var(--cardr);background:var(--card);padding:10px 12px;min-width:0}
.sthead{display:flex;align-items:center;gap:8px}
.stspace{flex:1}
.stcap{flex:1;min-width:0;color:var(--dim);font-size:11.5px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.stval{display:flex;align-items:center;gap:8px;font-size:12.5px;min-width:0}
.stval span{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.stunder{color:var(--faint);font-size:10.5px;line-height:1.5}
.stcard .miclevel{margin:1px 0}
.stwide{display:flex;flex-direction:column;gap:12px}
.stwide .stcard{gap:7px}
.strow{display:flex;align-items:center;gap:12px;font-size:12.5px;line-height:1.5;min-width:0}
.strow .stnm{flex:0 0 auto;max-width:60%;display:flex;align-items:center;gap:8px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.strow .stwu{flex:1;min-width:0;color:var(--faint);font-size:11px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.stbdg{flex:none;border:1px solid var(--tagline);border-radius:var(--badger);color:var(--tagfg);background:var(--tagbg);text-shadow:var(--lblglow,none);font-size:10px;letter-spacing:.06em;padding:1px 7px;white-space:nowrap;margin-left:2px}
.stbdg.on{border-color:var(--dim)}
.stbdg.warn{border-color:var(--amber)}
.stplate.ststats{margin-top:12px}
.ststats .sthsub{margin:0}
.statfigs{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:12px}
.statfig{display:flex;flex-direction:column;gap:1px;min-width:0}
.statk{color:var(--dim);font-size:11.5px;line-height:1.45;white-space:nowrap}
.statnum{display:block;font-size:16px;line-height:1.35;font-weight:var(--wb);color:var(--green);text-shadow:var(--glow);white-space:nowrap;font-variant-numeric:tabular-nums}
.statnum.faint{color:var(--faint);text-shadow:none}
.statu{white-space:nowrap}
.statu:empty{display:none}
#p-stats .card+.card{margin-top:18px;border-top:1px solid var(--soft);padding-top:18px}
.stattop>.blklbl{margin-bottom:8px}
.statper{display:flex;align-items:center;gap:8px 14px;flex-wrap:wrap;margin:0 0 12px}
.statchips{display:flex;gap:6px;flex-wrap:wrap}
.cmdchip.appchip.statchip{padding-left:9px;font:inherit;font-size:12px}
.sthchips{flex:none;flex-wrap:nowrap;gap:5px}
.sthchips .cmdchip.appchip.statchip{font-size:11.5px;padding:2px 6px;line-height:1.35}
.ststats .sthead.wrap{flex-wrap:wrap;row-gap:8px}
.ststats .sthead.wrap .sthchips{order:3;flex:1 1 100%;flex-wrap:wrap}
.ststats .sthead.wrap .stgo{order:2}
.row.statdaterow{flex:1 1 100%;gap:8px 10px;padding:6px 8px;margin:0;border-radius:var(--r)}
.row.statdaterow>label{flex:none;min-width:0;margin:0;color:var(--dim);font-size:12px;white-space:nowrap}
button.statdate{display:inline-flex;align-items:center;gap:10px;height:var(--ctlh,30px);padding:var(--fieldpad);border:1px solid var(--line);border-radius:var(--fieldr);background:var(--field);color:var(--green);font:inherit;font-size:var(--ctlfs);line-height:1.2;cursor:pointer;font-variant-numeric:tabular-nums;white-space:nowrap}
button.statdate svg{flex:none;color:var(--dim)}
button.statdate:hover,button.statdate[aria-expanded="true"]{border-color:var(--dim)}
button.statdate:focus{outline:none}
button.statdate:focus-visible{border-color:var(--focus);box-shadow:var(--glow)}
.statcal{position:fixed;z-index:9000;box-sizing:border-box;width:max-content;padding:8px;background:var(--bg);border:1px solid var(--line);border-radius:var(--fieldr);box-shadow:var(--shadow);color:var(--green);font-family:var(--font);font-size:12px;line-height:1.2}
.statcalhead{display:flex;align-items:center;gap:4px;margin:0 0 6px}
.statcaltitle{flex:1;text-align:center;font-size:12.5px;font-weight:var(--wb);white-space:nowrap}
.statcal button.iconbtn{display:inline-flex;align-items:center;justify-content:center;min-width:26px;min-height:26px;padding:0;border-radius:calc(var(--r) * .4)}
.statcal button.iconbtn:disabled{opacity:.3;cursor:default;filter:none}
.statcal button.iconbtn:focus-visible{outline:1px solid var(--green);outline-offset:1px}
.statcalgrid{display:grid;grid-template-columns:repeat(7,34px);row-gap:2px}
.statcalwd span{text-align:center;color:var(--dim);font-size:10.5px;line-height:20px;white-space:nowrap;overflow:hidden}
.statday{height:28px;margin:0;padding:0;border:0;border-radius:calc(var(--r) * .4);background:none;color:var(--green);font:inherit;font-size:12px;font-variant-numeric:tabular-nums;cursor:pointer}
.statday.inrange{background:color-mix(in srgb,var(--on) 45%,transparent);border-radius:0}
.statday:hover{background:color-mix(in srgb,var(--on) 75%,transparent)}
.statday.out{color:var(--dim)}
.statday.sel{background:var(--on);color:var(--green);font-weight:var(--wb);text-shadow:var(--glow);border-radius:calc(var(--r) * .4)}
.statday.today{box-shadow:inset 0 0 0 1px var(--hi)}
.statday.off,.statday.off:hover{color:var(--faint);background:none;cursor:default;text-shadow:none}
.statday:focus{outline:none}
.statday:focus-visible{outline:1px solid var(--green);outline-offset:-1px}
.statcalfoot{display:flex;justify-content:flex-end;margin-top:8px}
.statrange{color:var(--faint);font-size:11px;white-space:nowrap}
.stgrid.statthree{grid-template-columns:repeat(3,minmax(0,1fr))}
.stgrid.stattwo{grid-template-columns:repeat(2,minmax(0,1fr));margin-top:8px}
.statfcard{gap:3px}
.statsaved{margin-top:12px}
.statsavedv{display:flex;align-items:baseline;gap:6px 14px;flex-wrap:wrap}
.row.statwpm{padding:6px 0 0;flex-wrap:nowrap}
.row.statwpm>label{min-width:0}
.row.statwpm>.val{flex:none;white-space:nowrap}
.row.statwpm>input[type=range]{flex:none}
.statchart{margin-top:10px;--axis:44px}
.statchart.statmini{grid-column:1/-1;margin-top:2px;--axis:0px}
.statmini .statplot{height:44px}
.statplot{position:relative;height:112px;border-bottom:1px solid var(--line);margin-left:var(--axis)}
.statguide{position:absolute;left:0;right:0;border-top:1px dashed var(--line);z-index:0}
.statguide span{position:absolute;right:100%;margin-right:6px;top:-7px;font-size:10px;line-height:14px;color:var(--faint);white-space:nowrap;font-variant-numeric:tabular-nums}
.statcols{position:absolute;inset:0;display:flex;align-items:flex-end;z-index:1}
.statcol{flex:1;min-width:0;height:100%;display:flex;align-items:flex-end;justify-content:center}
.statcol i{display:block;flex:none;width:var(--bw,100%);min-height:1px;background:color-mix(in srgb,var(--hi) 38%,var(--soft));border-radius:var(--barr,0) var(--barr,0) 0 0}
.statcol.cur i{background:var(--hi);box-shadow:var(--higlow)}
.statcol:hover i{background:color-mix(in srgb,var(--hi) 62%,var(--soft))}
.statcol.cur:hover i{background:var(--hi)}
.statdates{position:relative;height:16px;margin:5px 0 0 var(--axis)}
.statdates span{position:absolute;top:0;font-size:10.5px;line-height:16px;color:var(--faint);white-space:nowrap}
.statdates span.cur{color:var(--hi)}
.statrows{display:grid;grid-template-columns:max-content minmax(40px,1fr) max-content max-content;align-items:center;gap:7px 12px;margin-top:8px}
.statrows.pairs{grid-template-columns:max-content minmax(40px,1fr) max-content}
.statnm{font-size:12.5px;line-height:1.45;color:var(--green);white-space:nowrap;overflow:hidden;text-overflow:ellipsis;max-width:230px}
.statrows .mtrack{height:6px}
.statrows .mtrack.other i{background:var(--faint)}
.statpct{font-size:12.5px;font-weight:var(--wb);text-align:right;white-space:nowrap;font-variant-numeric:tabular-nums;color:var(--green)}
.statcnt{font-size:11px;color:var(--faint);text-align:right;white-space:nowrap;font-variant-numeric:tabular-nums}
#p-stats .card>.hint.statpairs{margin:12px 0 0}
.statfoot .blkhead .hint{margin:0}
.stathero{margin-bottom:12px}

.berr{display:flex;align-items:center;gap:10px;flex-wrap:wrap;border:1px solid var(--bad);border-radius:var(--r);background:var(--panel);padding:10px 12px;margin-bottom:10px}
.berr.upd{border-color:var(--amber)}
.berr.upd .berrtext{color:var(--amber)}
.berr .berrtext{flex:1 1 220px;color:var(--bad);min-width:0}
.cards{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:8px;margin-bottom:12px}
#p-contacts .card>.hint{margin-bottom:9px}
#contact_cards{grid-template-columns:repeat(3,minmax(0,1fr));align-items:stretch;margin:0}
.scard.ccard{gap:6px;padding:11px 12px 12px;min-width:0}
.scard.ccard .cwhy{font-size:11.5px;line-height:1.45;color:var(--dim)}
.scard.ccard .caddr{display:flex;align-items:flex-start;gap:4px;margin-bottom:6px}
.scard.ccard .cval{flex:1;min-width:0;font-size:11.5px;line-height:1.45;white-space:normal;overflow:visible;text-overflow:clip;overflow-wrap:normal;word-break:normal;user-select:text;cursor:text}
.scard.ccard .ccopy{flex:none;margin-top:-1px;padding:0 4px}
.scard.ccard .cmain{align-self:stretch;margin:auto 0 0;text-align:center;min-width:0;white-space:nowrap}
.scard{border:1px solid var(--line);border-radius:var(--r);background:var(--panel);padding:9px 11px;display:flex;flex-direction:column;gap:5px}
.scard .k{font-size:9.5px;letter-spacing:.12em;color:var(--dim);text-transform:uppercase}
.scard .v{font-size:12.5px;color:var(--green)}
.lastres{display:block;max-width:100%;color:var(--dim);font-size:12px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
#state_last_meta{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.tab{padding:9px 14px;border:1px solid transparent;border-bottom:none;border-radius:calc(var(--r) * .5) calc(var(--r) * .5) 0 0;background:none;font:inherit;color:var(--dim);cursor:pointer;letter-spacing:var(--ls);text-transform:var(--caps);font-size:12px}
.tab:hover{color:var(--green)}
.tab.active{color:var(--green);border-color:var(--line);background:var(--panel);text-shadow:var(--glow)}
.page{display:none;padding:14px 16px;max-width:900px}
.page.active{display:block}
.card{background:none;border:0;padding:0;margin:0 0 18px}
.row{display:flex;align-items:center;gap:10px;padding:9px 0;flex-wrap:wrap;border-bottom:1px solid var(--soft)}
.card .row:last-child,.row.noline,#ovcard .row{border-bottom:0}
#ovcard,#behcard{border-top:1px solid var(--soft);padding-top:18px;margin-top:18px}
.row label{flex:1;min-width:100px;color:var(--green)}
.row label .sub{display:block;font-size:10.5px;color:var(--dim);margin-top:2px;letter-spacing:0}
.row label .sub.warn{color:var(--amber)}
.trgetw{flex-basis:100%;display:flex;align-items:center;gap:10px;flex-wrap:wrap}
.trgetw .note{padding:0}
.row select{flex:0 1 auto;min-width:0;max-width:100%}
.row input[type=text]{flex:0 1 auto;min-width:0}
.row .hint{font-size:11px;color:var(--dim)}
select{color-scheme:var(--scheme,dark)}
option{background:var(--bg);color:var(--green)}
option:checked{background:linear-gradient(var(--on),var(--on));color:var(--green)}
select,::picker(select){appearance:base-select}
::picker(select){background:var(--bg);border:1px solid var(--line);border-radius:var(--fieldr);padding:2px;margin-top:2px;color:var(--green);box-shadow:var(--shadow)}
::picker(select) option{padding:6px 10px;background:none;color:var(--dim);border:0;border-radius:calc(var(--r) * .4);font:inherit;min-height:0}
::picker(select) option:hover,::picker(select) option:focus{background:var(--on);color:var(--green);outline:none}
::picker(select) option:checked{color:var(--green);text-shadow:var(--glow)}
option::checkmark{display:none}
select::picker-icon{color:var(--faint)}
select:open::picker-icon{transform:rotate(180deg)}
select:open{border-color:var(--dim)}
input[type=text],input[type=number],input[type=password],select{padding:var(--fieldpad);border:1px solid var(--line);border-radius:var(--fieldr);background:var(--field);color:var(--green);font:inherit;font-size:var(--ctlfs);line-height:1.2;outline:none}
input:focus,select:focus,textarea:focus{border-color:var(--focus);box-shadow:var(--glow)}
input::placeholder{color:var(--dim)}
input:disabled,select:disabled{opacity:.35;cursor:default}
#trlangs label:has(input:disabled){opacity:.45}
input[type=text],input[type=password]{width:220px;max-width:100%}select{width:210px;max-width:100%}
input[type=number]{width:110px;max-width:100%;-moz-appearance:textfield}
input[type=number]::-webkit-outer-spin-button,input[type=number]::-webkit-inner-spin-button{-webkit-appearance:none;margin:0}
.unitwrap{display:inline-flex;align-items:center;gap:8px}
.numwrap{display:inline-flex;align-items:stretch;border:1px solid var(--line);border-radius:var(--fieldr);background:var(--field);overflow:hidden;height:var(--ctlh,30px)}
.numwrap input[type=number]{border:0;background:none;border-radius:0;height:100%}
.numwrap input[type=number]:focus{box-shadow:none}
.numwrap:focus-within{box-shadow:var(--glow);border-color:var(--focus)}
.numspin{display:flex;flex-direction:column;width:20px;border:0;background:none}
.numbtn{flex:1;display:flex;align-items:center;justify-content:center;border:0;background:none;color:var(--dim);font-size:7px;line-height:1;padding:0;cursor:pointer}
.numbtn:hover{color:var(--green);text-shadow:var(--glow)}
.numbtn+.numbtn{border-top:1px solid var(--soft)}
.unitwrap .unit{color:var(--dim);font-size:12px}
input[type=range]{-webkit-appearance:none;appearance:none;width:150px;height:16px;margin:0;padding:0;background:transparent;--knob:14px}
input[type=range]::-webkit-slider-runnable-track{height:4px;border:0;border-radius:var(--barr,0);background:linear-gradient(to right,var(--hi) 0 calc(var(--knob) / 2 + (100% - var(--knob)) * var(--p,0)),var(--line) 0)}
input[type=range]::-webkit-slider-thumb{-webkit-appearance:none;appearance:none;box-sizing:border-box;width:var(--knob);height:var(--knob);margin-top:calc((4px - var(--knob)) / 2);border:2px solid var(--swonbg);border-radius:var(--dotr,calc(var(--r) * .6));background:var(--swknob);box-shadow:var(--higlow)}
input[type=range]:hover::-webkit-slider-thumb{box-shadow:var(--higlow),0 0 0 3px color-mix(in srgb,var(--hi) 25%,transparent)}
input[type=range]:focus{outline:none}
input[type=range]:focus-visible{outline:1px solid var(--green);outline-offset:2px}
input[type=range]:disabled{opacity:.35;cursor:default}
input[type=checkbox]{appearance:none;-webkit-appearance:none;width:32px;height:17px;border:1px solid var(--dim);border-radius:var(--switchr);position:relative;cursor:pointer;background:var(--swbg);flex:none;padding:0;margin:0}
input[type=checkbox]::before,input[type=radio]::before{content:"";position:absolute;top:-11px;bottom:-11px;left:-9px;right:-9px}
input[type=checkbox]::after{content:"";position:absolute;top:2px;left:2px;width:11px;height:11px;border-radius:var(--dotr,calc(var(--r) * .6));background:var(--dim);transition:.15s}
input[type=checkbox]:checked{border-color:var(--swonline);background:var(--swonbg)}
input[type=checkbox]:checked::after{left:17px;background:var(--swknob);box-shadow:var(--higlow)}
input[type=checkbox]:focus-visible{outline:1px solid var(--green);outline-offset:2px}
.row select,.row input[type=text]{border:1px solid var(--line);background:var(--field);color:var(--green)}
.row select{flex:0 0 auto;width:auto;min-width:118px;max-width:min(320px,100%)}
.row input[type=text]{flex:0 0 auto;width:min(230px,50%)}
.row .val{color:var(--dim);font-size:11.5px;min-width:44px;text-align:right;flex:0 1 auto;overflow-wrap:anywhere}
.row .lbl{flex:1 1 45%}
button,select,input[type=checkbox],input[type=radio],input[type=range]{cursor:pointer}
button:disabled{cursor:default;opacity:.35}
.val{min-width:52px;text-align:right;color:var(--green);text-shadow:var(--glow);font-weight:var(--wb)}
.hotkey-val{appearance:none;font:inherit;font-weight:var(--wb);font-size:15px;color:var(--keyfg);background:var(--keybg);border:1px solid var(--keyline);border-radius:var(--keyr);padding:8px 14px;min-width:150px;text-align:center;text-shadow:var(--glow);letter-spacing:1px;cursor:pointer}
.hotkey-val:hover{border-color:var(--dim);box-shadow:var(--glow)}
button.btn{padding:8px 18px;border:1px solid var(--btnline);border-radius:var(--btnr);background:var(--btnbg);color:var(--btnfg);font:inherit;cursor:pointer;letter-spacing:var(--ls);text-transform:var(--caps);font-size:12px}
button.btn:hover{background:var(--btnbgh);filter:brightness(1.06);box-shadow:var(--glow)}
button.ghost{border-color:var(--line);background:none;color:var(--dim);filter:none}
button.ghost:hover{color:var(--green)}
.footer{flex:none;display:flex;gap:12px;align-items:center;padding:10px 16px;background:var(--panel);border-top:1px solid var(--line)}
.toast{color:var(--amber);font-size:13px;opacity:0;transition:opacity .3s;text-shadow:var(--amberglow)}
.toast.show{opacity:1}
.rulerow{display:flex;align-items:center;gap:8px;flex-wrap:wrap;padding:8px 0;border-bottom:1px solid var(--soft)}
.rulerow:last-child{border-bottom:none}
.rulerow input[type=text]{flex:1 1 190px;min-width:150px;width:auto}
.rulerow select{flex:0 0 auto;width:auto;min-width:118px}
.rdel{flex:none;border:1px solid var(--line);border-radius:calc(var(--r) * .5);background:none;color:var(--dim);font:inherit;font-size:12px;cursor:pointer;padding:4px 9px}
.rdel:hover{color:var(--bad);border-color:var(--badline)}
.histrow{display:flex;align-items:center;gap:10px;padding:9px 2px;border-bottom:1px solid var(--soft)}
.histrow:last-child{border-bottom:none}
.histmeta{flex:none;width:150px;font-size:10.5px;color:var(--dim);line-height:1.5}
.histmeta b{display:block;color:var(--dim);font-weight:400}
.histtext{flex:1;min-width:0;font-size:12.5px;line-height:1.5;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;cursor:default}
.histlife{flex:none;color:var(--faint);font-size:10.5px;white-space:nowrap;cursor:default}
.histlife.warn{color:var(--amber)}
.histacts{display:flex;align-items:center;gap:2px;flex:none;opacity:.55;transition:opacity .12s}
.histrow:hover .histacts{opacity:1}
.histtext{flex:1;min-width:0;font-size:12.5px;line-height:1.5;color:var(--green);user-select:text;overflow-wrap:anywhere}
.histrow .mini{flex:none}
.histfind{margin:8px 0 4px;max-width:320px}
.histempty{color:var(--dim);font-size:12px;padding:8px 0}
.micverdict{font-size:12.5px;line-height:1.5;color:var(--dim);padding:4px 0;min-height:18px}
.micverdict:empty{display:none}
.micverdict.ok{color:var(--green);text-shadow:var(--glow)}
.micverdict.bad{color:var(--amber)}
.sect .mini{margin-left:auto}
.replrow{display:flex;align-items:center;gap:8px;flex-wrap:wrap;padding:7px 0;border-bottom:1px solid var(--soft)}
.replrow .rlang{flex:none;width:auto;min-width:72px}
.replrow:last-child{border-bottom:none}
.replrow input[type=text]{flex:1 1 160px;min-width:120px;width:auto}
.replrow .rarrow{flex:none;color:var(--dim)}
.replrow label{flex:none;display:flex;align-items:center;gap:6px;font-size:11px;color:var(--dim);white-space:nowrap}
.replrow label input[type=checkbox]{width:28px;height:15px}
.rulefoot{display:flex;align-items:center;gap:10px;margin-top:10px;flex-wrap:wrap}
.rulefoot.right{justify-content:flex-end}
.rulefoot.nowrap{flex-wrap:nowrap}
.srchbox .clearx{position:static;transform:none;flex:none}
.rulefoot .ghost{border-color:var(--line);color:var(--dim)}
.rulefoot .ghost:empty{display:none}
.ruleempty{color:var(--dim);font-size:12px;padding:6px 0}
.card>.hint,.srccard>.hint,.blkhead .hint{font-size:11.5px;color:var(--dim);margin-bottom:6px;line-height:1.5}
.mslot{font-size:9.5px;letter-spacing:.12em;text-transform:uppercase;color:var(--dim);padding:11px 2px 3px;border-bottom:1px solid var(--line);margin-bottom:2px}
.mslot.hidden{display:none}
.mrow{display:flex;align-items:center;gap:9px;padding:7px 2px;border-bottom:1px solid var(--soft);flex-wrap:nowrap}
.mrow .mdesc{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
@media (max-width:820px){.mrow .mram{display:none}}
.mrow:last-child{border-bottom:none}
input[type=radio]{appearance:none;-webkit-appearance:none;width:15px;height:15px;flex:none;margin:0;padding:0;border:1px solid var(--dim);border-radius:50%;background:var(--field);position:relative;cursor:pointer}
input[type=radio]:checked{border-color:var(--hi)}
input[type=radio]:checked::after{content:"";position:absolute;top:3px;left:3px;width:7px;height:7px;border-radius:50%;background:var(--hi);box-shadow:var(--higlow)}
input[type=radio]:disabled{opacity:.4;cursor:default}
input[type=radio]:focus-visible{outline:1px solid var(--green);outline-offset:2px}
button:focus-visible{outline:1px solid var(--green);outline-offset:2px}
.mrow .mname{width:132px;font-weight:var(--wb);white-space:nowrap}
.mrow .mdesc{flex:1;color:var(--dim);font-size:12px}
.mtag{font-size:9px;border:1px solid var(--line);border-radius:calc(var(--r) * .35);color:var(--dim);padding:0 4px;margin-left:6px;vertical-align:middle;letter-spacing:.06em}
.mrow.hidden{display:none}
.mram{color:var(--dim);font-size:10.5px;width:74px;text-align:right}
.mram.warn{color:var(--amber)}
.mram.bad{color:var(--bad)}
.mrow .msize{color:var(--dim);font-size:12px;width:70px;text-align:right}
.badge{font-size:11px;letter-spacing:1px;padding:4px 10px;border:1px solid var(--tagline);border-radius:var(--badger);color:var(--tagfg);background:var(--tagbg);text-shadow:var(--lblglow,var(--glow));text-transform:var(--caps)}
button.mini{flex:none;padding:5px 12px;border:1px solid var(--btn2line);border-radius:var(--btnr);background:var(--btn2bg);color:var(--btn2fg);font:inherit;font-size:11.5px;cursor:pointer;letter-spacing:var(--ls);text-transform:var(--caps)}
button.mini::before{content:var(--btnbo);color:var(--faint)}
button.mini::after{content:var(--btnbc);color:var(--faint)}
button.btn::before{content:var(--btnbo);color:var(--faint)}
button.btn::after{content:var(--btnbc);color:var(--faint)}
button.mini:hover{color:var(--green);border-color:var(--dim);box-shadow:var(--glow)}
button.mini.danger{color:var(--dangerfg);border-color:var(--badline);background:var(--dangerbg)}
button.mini.danger::before,button.mini.danger::after{color:var(--bad)}
button.mini.danger:hover{color:var(--dangerfg);border-color:var(--badline);background:var(--dangerbgh);box-shadow:var(--badglow)}
.mpct{color:var(--amber);font-size:12px;min-width:44px;text-align:right;text-shadow:var(--amberglow)}
.sect{color:var(--dim);font-weight:400;font-size:11px;letter-spacing:.14em;text-transform:uppercase;margin:0 0 4px;display:flex;align-items:center;gap:8px}
.hfhome{margin-left:auto;cursor:pointer;color:var(--dim);font-size:11px;letter-spacing:1px;border:1px solid var(--line);border-radius:calc(var(--r) * .5);padding:3px 9px;text-transform:none}
.hfhome:hover{color:var(--green);border-color:var(--dim);box-shadow:var(--glow)}
.ramline{display:flex;align-items:center;flex-wrap:wrap;gap:6px;color:var(--dim);font-size:12px;margin:4px 0 10px}
.ramline b{color:var(--green);font-size:14px;font-weight:var(--wb);text-shadow:var(--glow);margin-right:4px}
.ramline .dot{margin-left:12px;font-size:10px}
.subhead{color:var(--dim);font-size:11px;letter-spacing:1px;text-transform:uppercase;margin:14px 0 2px;padding-top:10px;border-top:1px solid var(--soft)}
.mbar{display:flex;align-items:center;gap:7px;font-size:9.5px;letter-spacing:.06em;color:var(--dim)}
.mbar .mbl{width:64px;text-align:right;text-transform:uppercase}
.mtrack{flex:1;height:4px;background:var(--soft);border-radius:var(--barr,0);overflow:hidden}
.mtrack i{display:block;height:100%;background:var(--hi);border-radius:var(--barr,0)}
.skiplist{display:flex;gap:6px;flex-wrap:wrap;padding:4px 0 8px}
.skipchip{display:inline-flex;align-items:center;gap:6px;border:1px solid var(--line);border-radius:calc(var(--r) * .5);padding:3px 8px;font-size:12px;color:var(--lbl,var(--green));text-shadow:var(--lblglow,none);background:var(--field)}
.blklbl{display:block;color:var(--green);font-weight:var(--wb);font-size:13px;margin:0 0 4px}
.blkhead{display:flex;align-items:center;gap:16px}
.blkhead>div{flex:1;min-width:0}
.blkhead .hint{margin-bottom:0}
.plist{position:relative}
.prow{display:flex;align-items:center;gap:12px;border-bottom:1px solid var(--soft);padding:9px 0;font-size:13px;background:var(--bg)}
.prow:last-child{border-bottom:0}
.prow .pnm{flex:1;font-weight:var(--wb);color:var(--green)}
.prow .grip{flex:none;width:18px;color:var(--faint);cursor:grab;font-size:13px;line-height:1;user-select:none;text-align:center;letter-spacing:-2px}
.prow:hover .grip{color:var(--dim)}
.prow .grip:active{cursor:grabbing}
.prow.dragging{opacity:.55}
.prow.ghost{position:fixed;left:0;top:0;z-index:20;pointer-events:none;border:1px solid var(--dim);background:var(--panel);box-shadow:0 0 16px rgba(0,0,0,.55);padding:9px 12px;opacity:.95}
.dropline{position:absolute;left:0;right:0;height:2px;background:var(--hi);box-shadow:var(--higlow);pointer-events:none}
.dropline::before,.dropline::after{content:"";position:absolute;top:-3px;width:2px;height:8px;background:var(--hi)}
.dropline::before{left:0}
.dropline::after{right:0}
.plabel{display:block;font-size:12px;color:var(--green);margin-bottom:6px}
.formmodal textarea.pfprompt{width:100%;min-height:190px;border:1px solid var(--line);background:var(--field);color:var(--green);font:inherit;font-size:12.5px;line-height:1.55;padding:9px 11px;outline:none;resize:vertical}
.tryrow{display:flex;gap:10px;align-items:center}
.tryrow .clearwrap{flex:1}
.pfout{border:1px solid var(--soft);background:var(--field);padding:9px 11px;font-size:12px;color:var(--dim);min-height:38px;margin-top:8px;user-select:text;-webkit-user-select:text;white-space:pre-wrap}
.row>label.blklbl{flex:1;margin:0}
#cmdbody,#replbody,#dictbody,#hist_skip_list{display:flex;flex-wrap:wrap;gap:8px;align-items:center;margin-top:12px}
#hist_skip_list .ruleempty{flex:1 0 100%}
.formmodal .fmfield{margin:0 0 14px}
.formmodal .fmfield>label{display:block;color:var(--green);font-size:12.5px;font-weight:var(--wb);margin:0 0 2px}
.formmodal .fmfield .sub{display:block;color:var(--dim);font-size:11px;line-height:1.5;margin:0 0 7px;letter-spacing:0}
.formmodal .fmfield input[type=text]{width:100%}
.fmsep{height:1px;background:var(--soft);margin:0 0 12px}
.pickhead{display:flex;align-items:center;justify-content:space-between;gap:10px;margin:0 0 8px}
.pickhead span{color:var(--dim);font-size:11.5px}
.appchips{display:flex;gap:8px;flex-wrap:wrap;align-items:center;max-width:430px;max-height:128px;overflow-y:auto;scrollbar-gutter:stable}
.cmdchip.appchip{padding-left:6px;color:var(--dim);cursor:pointer;letter-spacing:0;text-transform:none}
.cmdchip.appchip:hover{border-color:var(--dim);color:var(--green)}
.cmdchip.appchip i{width:22px;height:12px;border:1px solid var(--btnline);border-radius:calc(var(--r) * .4);background:var(--field);position:relative;flex:none}
.cmdchip.appchip i::after{content:"";position:absolute;top:1px;left:1px;width:8px;height:8px;border-radius:calc(var(--r) * .3);background:var(--dim);transition:transform .12s}
.cmdchip.appchip.on{color:var(--green);border-color:var(--dim)}
.cmdchip.appchip.on i{background:var(--on)}
.cmdchip.appchip.on i::after{background:var(--hi);box-shadow:var(--higlow);transform:translateX(10px)}
html:not([data-skin="terminal"]) .cmdchip.appchip i{border-color:var(--dim);border-radius:var(--switchr);background:var(--swbg)}
html:not([data-skin="terminal"]) .cmdchip.appchip i::after{border-radius:var(--dotr,calc(var(--r) * .6))}
html:not([data-skin="terminal"]) .cmdchip.appchip.on i{border-color:var(--swonline);background:var(--swonbg)}
html:not([data-skin="terminal"]) .cmdchip.appchip.on i::after{background:var(--swknob)}
.pickcount{color:var(--dim);font-size:11.5px;padding:8px 0 0}
.spin{animation:spin .6s linear}
@keyframes spin{from{transform:rotate(0)}to{transform:rotate(360deg)}}
#cmdbody .ruleempty,#replbody .ruleempty,#dictbody .ruleempty{flex:1 0 100%;text-align:center}
.cmdchip{display:inline-flex;align-items:center;gap:7px;border:1px solid var(--line);border-radius:calc(var(--r) * .5);padding:3px 9px;font-size:12px;background:var(--field);color:var(--green)}
.cmdchip .cpmeta{color:var(--dim);font-size:12px;text-shadow:none;line-height:1.4}
.cmdchip .cbtn{appearance:none;background:none;border:0;color:var(--dim);cursor:pointer;font:inherit;font-size:12px;line-height:1;padding:0;display:inline-flex;align-items:center}
.cmdchip .cbtn:hover{color:var(--green)}
.cmdchip .cbtn.rdel:hover{color:var(--bad)}
.skipchip .chipx{appearance:none;background:none;border:0;color:var(--dim);cursor:pointer;font:inherit;font-size:11px;padding:0}
.arow{display:flex;align-items:center;gap:10px;padding:7px 4px;border-bottom:1px solid var(--soft);cursor:pointer}
.arow:last-child{border-bottom:0}
.arow .aname{flex:none;min-width:150px}
.arow.on .aname{color:var(--green)}
.arow .alangs{flex:1;color:var(--dim);font-size:12px}
.arow .amiss{color:var(--bad);font-size:12px}
.lrow{display:flex;align-items:center;gap:12px;padding:8px 12px;margin:7px 0;border:1px solid var(--line);border-radius:var(--r);background:var(--field);cursor:pointer}
.lrow:hover{border-color:var(--dim)}
.lrow .plang{flex:none;width:170px;font-weight:var(--wb)}
.lrow .lmodel{flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.lrow .larr{flex:none;color:var(--faint);font-size:10px}
.lrow .lkey{flex:none;font-size:11px;color:var(--keyfg);background:var(--keybg);border:1px solid var(--keyline);border-radius:var(--keyr);padding:2px 8px;letter-spacing:.6px;white-space:nowrap}
.lkeyrow{display:flex;align-items:center;gap:10px;flex-wrap:wrap;padding:3px 2px 7px;margin-bottom:9px;border-bottom:1px solid var(--soft)}
.lkeyrow .lkeylbl{font-weight:var(--wb)}
.lkeyrow .hotkey-val{font-size:12px;padding:5px 12px;min-width:0}
.lkeyrow .hint{flex-basis:100%;margin:0}
.lrow.dim .plang,.lrow.dim .lmodel{color:var(--dim);font-weight:400}
.lrow.open{border-color:var(--dim);border-bottom:none;border-bottom-left-radius:0;border-bottom-right-radius:0;margin-bottom:0;background:var(--navon)}
.lpick{border:1px solid var(--dim);border-top:none;border-radius:0 0 var(--r) var(--r);background:var(--navon);padding:9px 11px;margin:0 0 7px}
.lpick>.hint{margin-bottom:5px}
.pcard{display:flex;flex-direction:column;gap:7px;border:1px solid var(--line);border-radius:var(--r);background:var(--field);padding:10px 13px;margin:7px 0}
.pcard.cur{border-color:var(--hi);box-shadow:var(--higlow)}
.pcard.pickable{cursor:pointer}
.pcard.pickable:hover{border-color:var(--dim)}
.pcard .ptop{display:flex;gap:12px;align-items:flex-start;flex-wrap:wrap}
.pcard .ptop input.psw{flex:none;margin-top:2px}
#p-models .card+.card,#p-text .card+.card{margin-top:18px;border-top:1px solid var(--soft);padding-top:18px}
.pcard .pname{flex:1 1 200px;min-width:0;font-weight:var(--wb);font-size:13.5px;display:flex;align-items:center;flex-wrap:wrap;gap:4px 8px}
.pinfo{flex:none;width:15px;height:15px;border:1px solid var(--line);border-radius:calc(var(--r) * .4);display:inline-flex;align-items:center;justify-content:center;font-size:10px;font-weight:400;font-style:normal;color:var(--green);cursor:help}
.pcard .mbars{flex:none;width:190px;display:flex;flex-direction:column;gap:5px;padding-top:2px}
.pcard .pdesc{color:var(--dim);font-size:12px}
.pcard .pdesc.perr{color:var(--bad)}
.pcard .pmeta{display:flex;align-items:center;gap:10px;flex-wrap:wrap;border-top:1px solid var(--soft);padding-top:8px;color:var(--dim);font-size:11px}
.pcard .pmt{border:1px solid var(--line);border-radius:calc(var(--r) * .4);padding:1px 8px;font-size:10px;letter-spacing:.06em;white-space:nowrap;color:var(--lbl,var(--dim));text-shadow:var(--lblglow,none)}
.pcard .pram{white-space:nowrap}
.pcard .pact{margin-left:auto;display:flex;align-items:center;gap:8px;white-space:nowrap}
.pcard .psize{color:var(--dim);font-size:12px}
.pcard .pcur{color:var(--hi);text-shadow:var(--higlow);font-size:14px;padding:0 5px}
.ownm{padding:7px 0 16px;border-bottom:1px solid var(--soft);margin-bottom:6px}
.ownm>label{display:block}
.ownm>label .sub{display:block;margin-top:2px}
.ownm .tl{margin-top:13px}
.tls{position:relative;display:grid;grid-template-columns:28px minmax(0,1fr) auto;gap:0 14px;padding-bottom:20px}
.tls:last-child{padding-bottom:0}
.tls:not(:last-child)::before{content:"";position:absolute;top:28px;bottom:0;left:13px;width:1px;background:var(--soft)}
.tls>i{position:relative;z-index:1;width:28px;height:28px;border:1px solid var(--line);border-radius:50%;display:inline-flex;align-items:center;justify-content:center;font-style:normal;color:var(--dim);font-size:12px;background:var(--panel)}
html[data-skin="terminal"] .tls>i{border-radius:calc(var(--r) * .4)}
.tls .tlc{min-width:0;padding-top:4px}
.tls .tlc>b{display:block;font-weight:var(--wb);font-size:13px}
.tls .tlsub{display:block;color:var(--dim);font-size:11.5px;margin-top:2px}
.tls .tlsub.tlok{color:var(--green)}
.tls .tla{padding-top:3px}
@media (max-width:640px){.tls{grid-template-columns:28px minmax(0,1fr)}.tls .tla{grid-column:2;padding-top:7px}}
.ownm .fmts{display:flex;gap:10px;flex-wrap:wrap;margin-top:9px}
.ownm .fmtc{flex:1 1 250px;min-width:230px;border:1px solid var(--line);border-radius:var(--r);background:var(--field);padding:9px 12px}
.ownm .fmtc .fr{display:flex;align-items:baseline;gap:12px;flex-wrap:wrap;margin-bottom:7px}
.ownm .fmtc b{font-weight:var(--wb);font-size:13px}
.ownm .fmtc .cnt{margin-left:auto;color:var(--dim);font-size:11px;white-space:nowrap}
.ownm .chips{display:flex;gap:7px;flex-wrap:wrap}
.code{background:var(--field);border:1px solid var(--line);border-radius:calc(var(--r) * .35);padding:0 6px;font-size:10.5px;color:var(--lbl,var(--green));text-shadow:var(--lblglow,none);white-space:nowrap}
.pchip{flex:none;font-size:9px;letter-spacing:.1em;text-transform:uppercase;border:1px solid var(--line);border-radius:calc(var(--r) * .4);padding:1px 6px;color:var(--lbl,var(--dim));text-shadow:var(--lblglow,none);vertical-align:middle;font-weight:400}
.pchip.on{color:var(--amber);border-color:var(--amber);text-shadow:none}
.dlline{color:var(--amber);font-size:11.5px;margin:2px 0 8px;text-shadow:var(--amberglow)}
input[type=text],input[type=number],input[type=password],select,button.mini{height:var(--ctlh,30px)}
button.mini{display:inline-flex;align-items:center;justify-content:center}
html[data-skin="terminal"] .row>button.mini,html[data-skin="terminal"] .tls .tla button.mini,
html[data-skin="editor"] .row>button.mini,html[data-skin="editor"] .tls .tla button.mini{min-width:142px}
html[data-skin="terminal"] .row>button.mini.narrow,html[data-skin="editor"] .row>button.mini.narrow{min-width:0}
html[data-skin="terminal"] .row>button.mini.eq,html[data-skin="editor"] .row>button.mini.eq{min-width:186px}
html[data-skin="terminal"] #repl_add,html[data-skin="terminal"] #cmd_add,html[data-skin="terminal"] #dict_add,
html[data-skin="editor"] #repl_add,html[data-skin="editor"] #cmd_add,html[data-skin="editor"] #dict_add{min-width:176px}
html[data-skin="editor"] button.mini.danger{border-color:transparent}
html[data-skin="editor"] button.mini:hover{color:var(--btn2fg);border-color:transparent;background:var(--btn2bgh)}
html .stalert button.mini:hover{color:inherit;border-color:currentColor;box-shadow:none}
html[data-skin="editor"] button.mini.pri,html[data-skin="neon"] button.mini.pri,html[data-skin="paper"] button.mini.pri,html[data-skin="soft"] button.mini.pri,html[data-skin="fluent"] button.mini.pri,html[data-skin="studio"] button.mini.pri{background:var(--btnbg);color:var(--btnfg);border-color:var(--btnline)}
html[data-skin="editor"] button.mini.pri:hover,html[data-skin="neon"] button.mini.pri:hover,html[data-skin="paper"] button.mini.pri:hover,html[data-skin="soft"] button.mini.pri:hover,html[data-skin="fluent"] button.mini.pri:hover,html[data-skin="studio"] button.mini.pri:hover{background:var(--btnbgh);color:var(--btnfg);border-color:var(--btnbgh)}
html[data-skin="neon"] button.mini.pri,html[data-skin="neon"] button.btn,html[data-skin="neon"] .modal .btn{background-origin:border-box}
html[data-skin="neon"] .sthero{border-image:var(--brandbg) 1;border-radius:0}
html[data-skin="neon"] .stbdg.on{border-color:var(--tagline)}
html[data-skin="paper"] .sthero,html[data-skin="paper"] .stcard,html[data-skin="paper"] .stplate,html[data-skin="paper"] .scard{border-top-width:2px}
html[data-skin="editor"] .stcombo,html[data-skin="editor"] .hotkey-val{letter-spacing:.02em}
.pairrow{display:flex;align-items:center;gap:10px;padding:7px 2px;border-bottom:1px solid var(--soft);font-size:12.5px}
.pairrow:last-child{border-bottom:0}
.pairrow .psum{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;color:var(--green)}
.pairrow .pmeta2{margin-left:auto;color:var(--dim);font-size:11px;white-space:nowrap;flex:none}
.modal .mtitle{color:var(--green);font-weight:var(--wb);font-size:13px}
.formmodal{min-width:min(430px,92vw)}
.formmodal.wide{min-width:min(560px,92vw);max-width:92vw}
.formmodal .fmrow{display:flex;align-items:center;gap:14px;margin:10px 0;min-height:30px}
.formmodal .fmrow label .sub{display:block;font-size:10.5px;color:var(--dim);margin-top:2px;letter-spacing:0;line-height:1.5}
.clearwrap{position:relative;flex:1;min-width:0;display:flex}
.clearwrap input[type=text],.clearwrap input[type=password]{flex:1;width:100%;min-width:0;padding-right:28px}
.clearx{position:absolute;right:8px;top:50%;transform:translateY(-50%);appearance:none;background:none;border:0;color:var(--dim);cursor:pointer;font:inherit;font-size:11px;padding:0}
.clearx:hover{color:var(--bad)}
.formmodal .fmrow>label{flex:1;font-size:12px}
.formmodal .fmrow input[type=text]{flex:1;width:auto;min-width:0}
.formmodal .fmrow select{flex:0 0 auto;width:auto;min-width:176px}
.formmodal .fmrow input[type=checkbox]{margin-left:auto}
.row.dimmed>label{color:var(--dim)}
.row.dimmed>label .sub{color:var(--faint)}
.row.dimmed>label .sub.warn{color:var(--amber)}
.srccard{border:1px solid var(--line);border-radius:var(--r);background:var(--card);padding:11px 14px;margin:9px 0}
#src_api,#src_local{min-height:172px;display:flex;flex-direction:column}
#src_api .sum,#src_local .sum{flex:1;display:flex;flex-direction:column;gap:6px;margin:8px 0 10px}
.srccard .sumrow{display:flex;gap:10px;font-size:12.5px}
.srccard .sumk{color:var(--dim);flex:0 0 118px}
.srccard .sumv{color:var(--green);word-break:break-all}
.srccard .sumacts{display:inline-flex;align-items:center;gap:2px;margin-left:6px}
.srccard .sumacts .iconbtn{padding:0 4px}
.srccard .sumv.off{color:var(--faint)}
.srccard .acts{display:flex;justify-content:flex-end;gap:8px}
.llmdl{display:flex;align-items:center;gap:10px;font-size:11.5px;color:var(--dim);margin-bottom:8px}
.llmdl .nm{flex:0 1 auto;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.llmdl .mtrack{flex:1;min-width:60px}
#p-library .card+.card{margin-top:18px;border-top:1px solid var(--soft);padding-top:18px}
#p-library .libtotal{color:var(--faint);font-size:12px;white-space:nowrap;font-variant-numeric:tabular-nums}
#p-library #proc-search{display:flex;flex-direction:column;gap:12px}
#p-library #hf_results .mrow{padding:0 4px 0 10px;gap:10px;min-height:38px;flex:none;border-bottom:1px solid var(--soft)}
#p-library #hf_results .mrow:last-child{border-bottom:0}
#p-library #hf_results .hfact{display:inline-flex;align-items:center;justify-content:flex-end;gap:6px;min-width:84px;flex:none}
#p-library .srchbox .iconbtn{min-width:24px;min-height:24px;display:inline-flex;align-items:center;justify-content:center}
#p-library .ownm{border-bottom:0;padding-bottom:0;padding-top:0}
#p-library .ownm .tl{margin-top:6px}
.librow{cursor:default;align-items:center}
.librow:hover{border-color:var(--line)}
.libmain{flex:1;min-width:0;display:flex;flex-direction:column;gap:5px}
.libl1{display:flex;align-items:baseline;gap:12px}
.librow .pname{flex:0 0 238px;width:238px;min-width:0;font-weight:var(--wb);font-size:13px;display:flex;align-items:center;flex-wrap:wrap;gap:4px 8px;overflow-wrap:anywhere}
.librow .lmodel{flex:1;min-width:0;white-space:normal;overflow:visible;text-overflow:clip;color:var(--dim);font-size:12px;line-height:1.45}
.librow .libidle{display:block}
.librow .libturn{display:flex;align-items:center;flex-wrap:wrap;gap:6px}
.librow .lmodel .hfhome{margin-left:0;padding:0 7px;line-height:15.4px}
.libl2{display:flex;align-items:center;flex-wrap:wrap;gap:6px 10px;color:var(--dim);font-size:11px}
.libl2 .hfhome{margin-left:0}
.librow .pmt{border:1px solid var(--line);border-radius:calc(var(--r) * .4);padding:1px 8px;font-size:10px;letter-spacing:.06em;white-space:nowrap;color:var(--lbl,var(--dim));text-shadow:var(--lblglow,none)}
.librow .pram{white-space:nowrap}
.librow .pdesc{color:var(--dim);font-size:12px}
.librow .pdesc.perr{color:var(--bad)}
.librow .pdesc.libwarn{color:var(--amber)}
.libnote{display:flex;align-items:center;gap:12px}
.libnote .pdesc{flex:1;min-width:0}
.libnote .mini{flex:none}
.libbars{flex:none;width:160px}
.libbars .mbars{width:160px;display:flex;flex-direction:column;gap:5px}
.librow .pact{display:flex;align-items:center;gap:8px;white-space:nowrap;flex:none;min-width:140px;justify-content:flex-end}
.librow .pact .psize,.librow .pact .mpct{min-width:64px;text-align:right;font-variant-numeric:tabular-nums}
.librow .pact .psize{color:var(--dim);font-size:12px}
.librow .pact .iconbtn{min-width:24px;min-height:24px;display:inline-flex;align-items:center;justify-content:center}
.libslot{display:inline-flex;align-items:center;justify-content:center;width:24px;flex:none}
#lib_have_list,#lib_get_list{container:libs/inline-size}
@container libs (max-width:819px){
.librow{display:grid;grid-template-columns:minmax(0,1fr) auto;column-gap:12px;row-gap:6px;align-items:center}
.librow .libmain,.librow .libl1{display:contents}
.librow .pname{grid-column:1;grid-row:1;flex:none;width:auto}
.librow .pact{grid-column:2;grid-row:1}
.librow .lmodel{grid-column:1/-1;grid-row:2}
.librow .lmodel:empty{display:none}
.librow .libl2{grid-column:1;grid-row:3;min-width:0}
.librow .libbars{grid-column:2;grid-row:3}
.librow .libbars:empty{display:none}
.librow .libl2:only-child,.librow:has(.libbars:empty) .libl2{grid-column:1/-1}
.librow .libmain>:not(.libl1):not(.libl2){grid-column:1/-1}
}
.hfhome.jump:focus-visible,#lib_hf_home:focus-visible{outline:1px solid var(--green);outline-offset:2px}
.jumpline{display:flex;align-items:center;flex-wrap:wrap;gap:6px 10px}
.jumpgrid{display:grid;grid-template-columns:minmax(0,max-content) minmax(0,max-content);align-items:center;justify-items:start;gap:6px 10px;font-size:11.5px;color:var(--dim);margin:2px 0 6px}
.jumpgrid .hfhome{margin-left:0;max-width:100%}
.postnone .nonote{color:var(--dim);font-size:11.5px;margin-bottom:8px}
#llm_sum .sumpick{align-items:center}
#llm_pick{flex:0 0 auto;width:auto;min-width:118px;max-width:min(320px,100%)}
#src_local:has(.postnone){min-height:0}
.jumpline .hfhome{margin-left:0}
.jumpline>span:first-child,.lpick .nonote{color:var(--dim);font-size:11.5px}
.lpick .jump{border-color:var(--btn2line);background:var(--field)}
.mrow .mstate{color:var(--faint);font-size:11px;white-space:nowrap}
.mrow.cur .mstate{color:var(--dim)}
.mrow.cur .mdesc{text-shadow:var(--glow)}
input.llmpick:disabled{border-color:var(--soft);cursor:default}
input.llmpick:disabled::after{background:var(--soft)}
.filtrow{display:flex;align-items:center;justify-content:space-between;gap:16px;flex-wrap:wrap}
.fcount{color:var(--dim);font-size:11.5px}
.searchempty{color:var(--faint);font-size:12px;text-align:center;padding:26px 10px}
.catsect{color:var(--dim);font-size:11px;letter-spacing:.12em;text-transform:uppercase;margin-top:4px}
input.llmpick{appearance:none;-webkit-appearance:none;width:32px;height:17px;border:1px solid var(--dim);border-radius:var(--switchr);position:relative;cursor:pointer;background:var(--swbg);flex:none;padding:0;margin:0}
input.llmpick::after{content:"";position:absolute;top:2px;left:2px;width:11px;height:11px;border-radius:var(--dotr,calc(var(--r) * .6));background:var(--dim);transition:.15s}
input.llmpick:checked{border-color:var(--swonline);background:var(--swonbg)}
input.llmpick:checked::after{left:17px;background:var(--swknob);box-shadow:var(--higlow)}
.srccard .srchead{display:flex;align-items:center;gap:10px;font-size:12.5px;font-weight:var(--wb);color:var(--green);margin:0 0 7px}
.srccard.on{border-color:var(--hi);box-shadow:var(--higlow)}
.srccard.idle{cursor:pointer}
.srccard.idle>*{opacity:.38;pointer-events:none}
.srccard.idle>.acts{pointer-events:auto;opacity:.62}
.srccard.idle>.srchead{opacity:.62}
.srccard.idle>.srchead .srcpick,.srccard.idle>.srchead .srvpick{pointer-events:auto}
input.srcpick,input.srvpick{appearance:none;-webkit-appearance:none;width:15px;height:15px;border:1px solid var(--dim);border-radius:var(--dotr);position:relative;cursor:pointer;background:none;flex:none;padding:0;margin:0}
input.srcpick::after,input.srvpick::after{content:"";position:absolute;top:3px;left:3px;width:7px;height:7px;border-radius:var(--dotr);background:none;transition:.15s}
input.srcpick:checked,input.srvpick:checked{border-color:var(--hi)}
input.srcpick:checked::after,input.srvpick:checked::after{border-radius:var(--dotr);background:var(--hi);box-shadow:var(--higlow)}
input.srcpick:disabled,input.srvpick:disabled{opacity:.4;cursor:default}
#stt_srv_card .srccard.idle>*,#stt_srv_card .srccard.idle>.acts,#stt_srv_card .srccard.idle>.srchead,
#post_model_card .srccard.idle>*,#post_model_card .srccard.idle>.acts,#post_model_card .srccard.idle>.srchead{opacity:1}
#p-post .card+.card{margin-top:18px;border-top:1px solid var(--soft);padding-top:18px}
#p-meetings{max-width:900px;--mgap:12px}
#p-meetings.open{max-width:1180px}
body:has(#p-meetings.open.active) .header{position:relative;z-index:4}
body:has(#p-meetings.open.active) .snav{position:relative;z-index:5}
#p-meetings .stbdg{font-size:10.5px;margin:0}
#p-meetings .card{margin:0}
#meet_notice:not(:empty){margin:0 0 14px}
#meet_notice .mpct{min-width:0}
#meet_notice .iconbtn,.mtwork .iconbtn,.mthead .iconbtn,.mttalk .iconbtn{min-width:24px;min-height:24px;display:inline-flex;align-items:center;justify-content:center;flex:none}
.mttop{display:flex;align-items:center;gap:8px 16px;margin:0 0 12px;flex-wrap:wrap}
.mttop>div:first-child{flex:1 1 304px;min-width:0}
.mttop .hint{font-size:11.5px;color:var(--dim);line-height:1.5}
.mttop .blklbl{margin:0 0 2px}
#meet_findbox{margin:0;max-width:260px;flex:1 1 200px}
#meet_findbox input{flex:1;min-width:0;width:auto}
#p-meetings #meet_set{margin-top:24px;border-top:1px solid var(--soft);padding-top:18px}
#meet_who{margin:9px 0 0;font-size:11.5px;color:var(--dim);line-height:1.5}
.mtcards{display:grid;grid-template-columns:minmax(0,1fr);gap:var(--mgap)}
.mtcards.two{grid-template-columns:repeat(2,minmax(0,1fr))}
.mtcards>.histempty{grid-column:1/-1}
.stcard.mtcard{gap:0;padding:13px 15px;cursor:pointer}
.stcard.mtcard:hover{border-color:var(--dim)}
.mtcard:focus,.mtrow:focus{outline:none}
.mtcard:focus-visible,.mtrow:focus-visible{outline:1px solid var(--green);outline-offset:-1px}
.mtname{font-size:13px;line-height:1.45;font-weight:var(--wb);color:var(--green);overflow-wrap:break-word}
.mtmeta{font-size:11.5px;line-height:1.5;color:var(--dim);margin-top:2px}
.mtbrief{font-size:12.5px;line-height:1.5;color:var(--green);margin:9px 0 0}
.mtfirst{font-size:12px;line-height:1.5;color:var(--dim);margin:9px 0 0;display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical;overflow:hidden}
.mtfoot{display:flex;align-items:center;gap:8px;flex-wrap:wrap;margin-top:auto;padding-top:12px}
.mterr{color:var(--bad);font-size:11.5px;line-height:1.5}
.mtcard .mterr{margin-top:9px}
.mtwork{display:inline-flex;align-items:center;gap:6px;flex:none;white-space:nowrap}
.mtwork .mpct{min-width:0}
.mthead{position:sticky;top:0;z-index:3;display:flex;align-items:center;gap:8px 12px;flex-wrap:wrap;background:var(--bg);margin:-14px 0 0;padding:14px 0 12px}
.mthead .mtt{flex:1 1 0;min-width:0}
.mthead .sthbig{line-height:1.4}
.mthead .sthsub{margin-top:1px}
.mthead>.iconbtn{align-self:center;margin-left:-5px}
.mtback{width:28px;height:28px}
.mtbar{flex:1 1 100%;display:flex;align-items:center;gap:6px;flex-wrap:wrap}
.mtbar i{flex:1}
#p-meetings .mtchip{justify-content:center}
#p-meetings button.mtchip:focus{outline:none}
#p-meetings button.mtchip:focus-visible{outline:1px solid var(--green);outline-offset:1px}
.mtrow{display:grid;grid-template-columns:37px minmax(0,1fr);gap:0 10px;padding:5px 12px 5px 14px;cursor:pointer}
.mtrow.still{cursor:default}
.mtrow:not(.still):not(.on):hover{background:color-mix(in srgb,var(--green) 6%,transparent)}
.mtrow:not(.still):hover .mttime{color:var(--green)}
.mtrow.on{background:color-mix(in srgb,var(--hi) 13%,transparent);box-shadow:inset 2px 0 0 var(--hi)}
.mtrow.on .mttime{color:var(--green)}
.mttime{font-size:11.5px;line-height:18.75px;color:var(--dim);font-variant-numeric:tabular-nums}
.mttext{font-size:12.5px;line-height:1.5;color:var(--green);overflow-wrap:break-word;user-select:text;min-width:0}
.mttext b{display:block;font-weight:var(--wb)}
.mtwho{color:var(--dim)}
.mtsplit{display:grid;grid-template-columns:minmax(0,1fr) minmax(300px,38%);gap:var(--mgap);align-items:start}
.mtsplit.bare{grid-template-columns:260px minmax(0,1fr)}
.mtsecs{display:flex;flex-direction:column;gap:var(--mgap);min-width:0}
.stcard.mtsec{padding:11px 0 8px;gap:0}
.mtsec>.blklbl{margin:0 0 4px;padding:0 14px}
.mtsec>.mtbrief{margin:0;padding:2px 14px 3px;user-select:text}
.stcard.mtnone{padding:14px;gap:8px;align-items:flex-start}
.mtnone .blklbl{margin:0}
.mtend{display:flex;align-items:center;justify-content:space-between;flex-wrap:wrap;gap:8px}
.stcard.mttalk{position:sticky;top:var(--hh,60px);height:calc(var(--ch,500px) - var(--hh,60px) - var(--nh,0px) - 14px);padding:0;gap:0;overflow:hidden}
.mttalk>.sthead{flex:none;padding:9px 9px 9px 14px;border-bottom:1px solid var(--soft);gap:5px}
.mttalk>.sthead .blklbl{flex:1;margin:0;min-width:0}
.mtscroll{flex:1;min-height:0;overflow-y:auto;overflow-x:hidden;overscroll-behavior:contain;padding:6px 0 10px}
.mttalk .mtrow,.mtflow .mtrow{padding-top:3px;padding-bottom:3px}
.mttopic{font-size:11.5px;line-height:1.5;font-weight:var(--wb);color:var(--green);padding:12px 12px 4px 61px}
.mttopic:first-child{padding-top:4px}
.stcard.mtflow{padding:6px 0 10px;gap:0}
.mtbar .blklbl{margin:0}
.mtend .mterr{flex:1 1 100%}
#p-subs .card+.card{margin-top:18px;border-top:1px solid var(--soft);padding-top:18px}
#subs_who_card .srccard.idle>*,#subs_who_card .srccard.idle>.acts,#subs_who_card .srccard.idle>.srchead{opacity:1}
#subs_who_card .trcard{min-height:172px;display:flex;flex-direction:column}
#subs_who_card .trcard .sum{flex:1;display:flex;flex-direction:column;gap:6px;margin:8px 0 10px}
#subs_who_card .trcard .acts{align-items:center}
#subs_who_card .trcard .psize{color:var(--dim);font-size:12px}
#subs_who_card .trcard .plates{display:flex;gap:8px;flex-wrap:wrap}
#subs_who_card .trcard .pmt{border:1px solid var(--line);border-radius:calc(var(--r) * .4);padding:1px 8px;font-size:10px;letter-spacing:.06em;white-space:nowrap;color:var(--lbl,var(--dim));text-shadow:var(--lblglow,none)}
#subs_who_card #subs_src_quality.trcard{min-height:0}
#subs_listen_card .srccard.idle>*,#subs_listen_card .srccard.idle>.srchead{opacity:1}
#subs_listen_card .srccard.nofit{cursor:default}
#subs_listen_card .srccard.nofit:hover{border-color:var(--line)}
#subs_listen_card .srccard.nofit.idle>*{opacity:.38}
#subs_listen_card .srccard.nofit.idle>#subs_listen_cant{opacity:1}
#subs_listen_card .srccard>.hint:last-child{margin-bottom:0}
#subs_listen_body{margin-top:10px}
#subs_listen_body:empty{display:none}
#subs_listen_body .pickhead{margin:0 0 2px}
#subs_listen_body .pickhead .iconbtn{min-width:24px;min-height:24px;display:inline-flex;align-items:center;justify-content:center}
#subs_listen_body>.hint{font-size:11.5px;color:var(--dim);line-height:1.5;margin:6px 0 0}
#subs_listen_body .postnone+.hint{margin-top:8px}
#subs_listen_body>.note.warn{padding:4px 0 0}
#subs_listen_body .postnone{margin:2px 0 0}
#subs_listen_body .postnone .acts{display:flex;margin:0}
#subs_listen_apps .pcard .ptop{align-items:center}
#subs_listen_apps .pcard .pname{row-gap:3px}
#subs_listen_apps .pcard .pname .pnm{display:inline-flex;align-items:center;gap:6px;min-width:0}
#subs_listen_apps .pcard .pname .pdesc{flex:1 1 100%;display:inline-flex;align-items:center;gap:10px;padding-left:4px;font-weight:400;font-size:12px}
#subs_listen_apps img.appico{flex:none;display:block;width:16px;height:16px}
#subs_listen_apps .appico.letter{flex:none;width:16px;height:16px;display:inline-flex;align-items:center;justify-content:center;box-sizing:border-box;border:1px solid var(--line);border-radius:calc(var(--btnr) * .5);background:var(--soft);color:var(--green);font-size:10px;line-height:1}
#subs_listen_apps .led{width:8px;height:8px;border-radius:var(--dotr);background:var(--dim);display:inline-block;flex:none}
#subs_listen_apps .led.on{background:var(--ok);box-shadow:var(--higlow)}
#subs_listen_apps .led.warn{background:var(--amber);box-shadow:var(--amberglow)}
#subs_listen_apps .miclevel.appmeter{flex:0 1 auto;align-self:center;min-width:0;overflow:hidden;margin-left:auto}
#subs_listen_apps .miclevel.appmeter.gone{visibility:hidden}
#subs_listen_apps .appmeter.idle i.on{background:var(--dim);border-color:var(--dim);box-shadow:none}
#subs_listen_mic_row{margin-top:4px}
html:not([data-skin="terminal"]) #subs_tr_lang_row{border-bottom:0}
html:not([data-skin="terminal"]) #p-subs #subs_who_card{border-top:0}
#subs_main{display:grid;grid-template-columns:minmax(0,1fr) auto;column-gap:16px}
#subs_main>*{grid-column:1/-1}
#subs_main>.row:first-child,#subs_main>.hint,#subs_main>#subs_notice{grid-column:1}
#subs_main>#subs_go{grid-column:2;grid-row:1/4;align-self:end;margin-bottom:6px}
#p-subs .pickrow{display:block}
#p-subs .pickrow>label{display:block;margin:0 0 9px}
#p-subs .lays{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:12px;margin:0}
#p-subs .lay{display:flex;flex-direction:column;gap:9px;margin:0;padding:12px 14px 10px;cursor:pointer}
#p-subs .lay svg{display:block;width:100%;height:auto}
#p-subs .lay .srchead{margin:0}
#p-subs .lay input.srcpick:focus-visible{outline:1px solid var(--green);outline-offset:2px}
#p-subs .lays.off{opacity:.38;pointer-events:none}
#subs_size_row .sizectl{display:flex;align-items:center;gap:12px}
#subs_size_row #subs_size_name{margin:0}
#subs_size_row .sizetiles{display:flex;gap:8px;align-items:center}
#subs_size_row .sizetile{flex:none;min-width:0;position:relative;display:block;cursor:pointer}
#subs_size_row .sizetile input{position:absolute;top:0;left:0;width:1px;height:1px;margin:0;opacity:0;pointer-events:none}
#subs_size_row .sizebox{position:relative;display:block;width:46px;height:36px;border:1px solid var(--line);border-radius:var(--r);background:var(--bg)}
#subs_size_row .sizetile.on .sizebox{border-color:var(--hi);box-shadow:var(--higlow)}
#subs_size_row .sizetile input:focus-visible+.sizebox{outline:1px solid var(--green);outline-offset:2px}
#subs_size_row .sizeaa{position:absolute;left:50%;transform:translateX(-50%);line-height:1;font-family:var(--font);font-weight:400;color:var(--green);white-space:nowrap}
#subtitles_size[hidden]{display:none}
#subs_hero{flex-wrap:wrap}
#subs_hero>.stsubsw{flex:0 0 calc(100% - 22px);margin-left:22px;display:flex;flex-wrap:wrap;align-items:center;gap:8px 24px}
#subs_hero .stsw{display:inline-flex;align-items:center;gap:12px;cursor:pointer}
#subs_hero .stsw span{font-size:13px;font-weight:var(--wb);color:var(--green)}
#subs_hero .stsw.dimmed{cursor:default}
#subs_hero .stsw.dimmed span{color:var(--dim)}
#subs_hero .stlays{display:inline-flex;align-items:center;gap:8px}
#subs_hero .stlays.off{opacity:.38;pointer-events:none}
#subs_hero .stlay,#skin_cards .stlay{position:relative;display:block;padding:4px;border:1px solid var(--line);border-radius:var(--r);background:var(--card);cursor:pointer;line-height:0}
#subs_hero .stlay svg{display:block;width:64px;height:auto}
#subs_hero .stlay input,#skin_cards .stlay input{position:absolute;top:0;left:0;width:1px;height:1px;margin:0;opacity:0;pointer-events:none}
#subs_hero .stlay.on,#skin_cards .stlay.on{border-color:var(--hi);box-shadow:var(--higlow)}
#subs_hero .stlay:has(input:focus-visible),#skin_cards .stlay:has(input:focus-visible){outline:1px solid var(--green);outline-offset:2px}
#subs_hero .stswcol{display:flex;flex-direction:column;align-items:flex-start;gap:8px;flex:none}
html:not([data-skin="terminal"]) #subs_hero>.stsubsw{flex-wrap:nowrap}
html:not([data-skin="terminal"]) #subs_hero .stsubsw>.stlays{flex:0 1 auto;min-width:0;margin-left:auto;justify-content:flex-end}
html:not([data-skin="terminal"]) #subs_hero .stlay{flex:0 1 var(--cardw,74px);min-width:0}
html:not([data-skin="terminal"]) #subs_hero .stlay svg{width:100%}
html[data-skin="terminal"] #subs_hero .stswcol{display:contents}
html[data-skin="terminal"] #subs_hero .stsubsw>.stlays{order:1}
html[data-skin="terminal"] #subs_hero .stswcol>.stsw+.stsw{order:2}
.dsrow{row-gap:9px}
.dsrow>label{flex:1 1 100%}
#skin_cards{flex:1 1 100%;min-width:0;max-width:calc(var(--dcount) * 84px + (var(--dcount) - 1) * 6px);display:grid;grid-template-columns:repeat(auto-fit,minmax(var(--dmin,68px),1fr));gap:6px;font-size:11px}
html:not([data-skin="terminal"]) #skin_cards{margin-left:auto}
#skin_cards .stlay{display:flex;flex-direction:column;gap:5px;padding:4px 4px 5px;line-height:1.3;min-width:0}
#skin_cards .dname{display:block;text-align:center;color:var(--dim);white-space:nowrap}
#skin_cards .stlay.on .dname{color:var(--green)}
.dthumb{position:relative;display:flex;width:100%;aspect-ratio:4/3;background:var(--bg);border:1px solid var(--line);border-radius:max(0px,calc(var(--r) - 4px));overflow:hidden;font-family:var(--font);color:var(--green);line-height:1;text-align:left;box-sizing:border-box}
.dt-side{flex:0 0 21%;background:var(--sidebg);border-right:1px solid var(--line);padding:7px 3px 0;display:flex;flex-direction:column;gap:4px;box-sizing:border-box}
.dt-side i{display:block;height:2px;border-radius:var(--barr);background:var(--faint)}
.dt-side i.on{background:var(--hi);box-shadow:var(--higlow)}
.dt-main{flex:1;min-width:0;display:flex;flex-direction:column;gap:4px;padding:5px 4px;box-sizing:border-box}
.dt-title{display:block;flex:none;height:2px;width:46%;border-radius:var(--barr);background:var(--brandbg),linear-gradient(var(--dim),var(--dim))}
.dt-card{flex:1;min-height:0;min-width:0;display:grid;grid-template-columns:auto auto;justify-content:space-between;align-content:center;align-items:center;gap:4px 2px;padding:3px;background:var(--card);border:var(--bw) solid var(--line);border-radius:calc(var(--cardr) * .45);box-sizing:border-box}
.dt-aa{display:block;font-size:calc(var(--fs) * .7);letter-spacing:-.04em;font-weight:var(--wb);color:var(--green);text-shadow:var(--glow);white-space:nowrap}
.dt-sw{position:relative;width:10px;height:6px;border:1px solid var(--swonline);background:var(--swonbg);border-radius:var(--switchr);box-sizing:border-box}
.dt-sw::after{content:"";position:absolute;top:1px;right:1px;width:2px;height:2px;border-radius:var(--dotr,calc(var(--r) * .6));background:var(--swknob);box-shadow:var(--higlow)}
.dt-btn{grid-column:1 / -1;height:6px;display:flex;align-items:center;justify-content:center;background:var(--btnbg);border:1px solid var(--btnline);border-radius:calc(var(--btnr) * .5);box-sizing:border-box}
.dt-btn::before{content:"";display:block;width:45%;height:1px;background:var(--btnfg)}
.dt-scan{position:absolute;inset:0;pointer-events:none;opacity:var(--scan);background:repeating-linear-gradient(transparent 0 2px,rgba(0,0,0,.10) 2px 3px)}
.dthumb[data-skin="paper"] .dt-card{border-top-width:2px}
#subs_src_quality .plates{align-items:center}
#subs_src_quality .plates .hfhome{margin-left:0}
#subs_src_quality .plates .acts{margin-left:auto}
#subs_src_quality.idle .plates .acts{pointer-events:auto}
.postnone .acts{justify-content:flex-start;margin:0 0 9px}
#subs_who_card .srccard.nofit{cursor:default}
#subs_who_card .srccard.nofit:hover{border-color:var(--line)}
#subs_who_card .srccard.idle .flang .iconbtn{pointer-events:auto}
#subs_who_card button.iconbtn.armed{color:var(--bad);font-size:11px}
#subs_who_card .flangs{display:flex;flex-wrap:wrap;gap:4px 16px}
#subs_who_card .flang{display:inline-flex;align-items:center;gap:4px;white-space:nowrap}
#subs_who_card .flang .fbusy{color:var(--amber)}
#subs_who_card .flang .iconbtn{padding:0 3px;font-size:11px}
#subs_add_list{display:flex;flex-direction:column;max-height:50vh;overflow-y:auto}
#subs_add_list button.arow{appearance:none;border:0;border-bottom:1px solid var(--soft);background:none;color:var(--green);font:inherit;font-size:12.5px;text-align:left;width:100%}
#subs_add_list button.arow:last-child{border-bottom:0}
#subs_add_list button.arow:hover{background:var(--navon)}
#subs_add_list .arow .asize{flex:none;margin-left:auto;color:var(--dim);font-size:12px}
#subs_add_dlg>.hint{font-size:11.5px;color:var(--dim);line-height:1.5}
#p-history .card+.card{margin-top:18px;border-top:1px solid var(--soft);padding-top:18px}
#p-history #hist_skip_list{margin-bottom:0}
#p-history #hist_skip_list:empty{margin-top:0}
#p-history #hist_skip_list .ruleempty{padding:0}
#p-system .grp+.grp{border-top:1px solid var(--soft);margin-top:18px;padding-top:18px}
#p-system .grp .row{border-bottom:0}
#p-system .card+.card{border-top:1px solid var(--soft);padding-top:18px}
.page .card:has(+.card)>.row:last-child,.page .card:has(+.card)>div:last-child>.row:last-child,#p-system .grp:has(+.grp)>.row:last-child,#p-system .grp:has(+.grp)>div:last-child>.row:last-child{padding-bottom:0}
.page .card+.card>.row:first-child,#p-system .grp+.grp>.row:first-child,#ovcard>.row:first-child,#behcard>.row:first-child{padding-top:0}
.page .card:has(+.card)>.hint:last-child,.page .card:has(+.card)>.note:last-child{margin-bottom:0}
.page .card:has(+.card)>.row:has(+:empty:last-child),#p-system .grp:has(+.grp)>.row:has(+:empty:last-child),#p-system .grp:has(+.grp)>.row:has(+.row[style*="none"]:last-child){padding-bottom:0}
#lib_get:has(+.card) #lib_get_list>.lrow:last-child{margin-bottom:0}
#lib_hf:has(+.card) #hf_results:has(.mrow){margin-bottom:-9px}
.about .wh+.hshot,.about .wh+.hflow{margin-top:9px}
.about .wh+ul,.about .wh+.hint{margin-top:8px}
.about .wh+.hopt tr:first-child td{padding-top:2px}
.row>label{margin-bottom:-1px}
.histrow>.histmeta{margin-bottom:-2px}
#trlangs{margin-bottom:-2px}
.page .card:has(+.card)>.hint:not(:has(~ :not([style*="none"]))){margin-bottom:-1.5px}
#srv_local,#srv_remote,.hshot .srccard{min-height:150px;display:flex;flex-direction:column}
#srv_local .sum,#srv_remote .sum,.hshot .srccard .sum{flex:1;display:flex;flex-direction:column;gap:6px;margin:8px 0 10px}
button.mini.eq{min-width:186px}
.sumrow.hit{background:var(--navon);box-shadow:inset 2px 0 0 var(--hi)}
.librow.hit{background:var(--navon);border-color:var(--dim);box-shadow:inset 2px 0 0 var(--hi)}
.srccard.idle:hover{border-color:var(--dim)}
.card.offdim>:not(h2):not(.blklbl){opacity:.38;pointer-events:none}
#subs_who_card.offdim>.whohead{opacity:1}
.srchrow{display:flex;align-items:center;gap:8px}
.srchrow>button.mini{flex:none;height:var(--ctlh,30px)}
.fitleg{margin-top:0}
.srchbox{display:flex;align-items:center;gap:8px;flex:1;min-width:0;border:1px solid var(--line);border-radius:var(--fieldr);background:var(--field);height:var(--ctlh,30px);padding:0 5px 0 10px}
.srchbox:focus-within{border-color:var(--dim)}
.srchbox svg{color:var(--faint);flex:none}
.srchbox input[type=text]{flex:1;min-width:0;width:auto;height:auto;border:0;background:none;box-shadow:none;outline:none;padding:0}
.srchbox input[type=text]:focus{border:0;box-shadow:none;outline:none}
.srchbox .iconbtn{flex:none}
.srchbox button.mini{height:22px;font-size:10.5px;padding:0 8px;flex:none}
input::placeholder{color:var(--faint)}
.ovscheme{position:relative;flex:none;width:176px;touch-action:none}
.ovscheme.off{opacity:.35;pointer-events:none}
.ovcase{position:relative;padding:9px 10px 14px;background:linear-gradient(180deg,var(--soft) 0%,var(--panel) 100%);border:1px solid var(--line);border-radius:11px}
.ovcrt{position:relative;height:80px;background:var(--field);border-radius:16px/13px;overflow:hidden;box-shadow:inset 0 0 16px rgba(var(--rgb),.12),inset 0 0 4px rgba(var(--rgb),.30)}
.ovcrt::after{content:"";position:absolute;inset:0;pointer-events:none;background:radial-gradient(120% 90% at 28% 12%,rgba(var(--rgb),.10) 0%,rgba(0,0,0,0) 55%)}
.ovscan{position:absolute;inset:0;pointer-events:none;opacity:.55;z-index:1;background:repeating-linear-gradient(transparent 0 2px,rgba(0,0,0,.40) 2px 3px)}
.ovgrid{position:absolute;inset:0;z-index:1;pointer-events:none;opacity:0;transition:.15s;background:
  linear-gradient(90deg,transparent 33.2%,rgba(var(--rgb),.16) 33.2% 33.5%,transparent 33.5%),
  linear-gradient(90deg,transparent 66.4%,rgba(var(--rgb),.16) 66.4% 66.7%,transparent 66.7%),
  linear-gradient(180deg,transparent 33.2%,rgba(var(--rgb),.16) 33.2% 33.8%,transparent 33.8%),
  linear-gradient(180deg,transparent 66.4%,rgba(var(--rgb),.16) 66.4% 67%,transparent 67%)}
.ovcrt:not(.free):hover .ovgrid{opacity:1}
.ovzone{position:absolute;appearance:none;border:0;background:none;padding:0;cursor:pointer;z-index:2;width:33.333%;height:33.333%}
.ovzone:hover{background:rgba(var(--rgb),.10)}
.ovzone:focus-visible{outline:1px solid var(--green);outline-offset:-2px}
.ovcrt.free .ovzone{display:none}
.ovcrt.free{cursor:crosshair}
.ovled{position:absolute;right:11px;bottom:5px;width:3px;height:3px;border-radius:50%;background:var(--green);box-shadow:var(--higlow)}
.ovknob{position:absolute;right:21px;bottom:4px;width:5px;height:5px;border-radius:50%;border:1px solid var(--line)}
.ovvents{position:absolute;left:11px;bottom:5px;width:30px;height:3px;background:repeating-linear-gradient(90deg,var(--line) 0 1px,transparent 1px 3px)}
.ovneck{width:36px;height:10px;margin:0 auto;background:linear-gradient(180deg,var(--soft),var(--panel));border-left:1px solid var(--line);border-right:1px solid var(--line)}
.ovbase{width:76px;height:5px;margin:0 auto;background:var(--soft);border:1px solid var(--line);border-radius:0 0 3px 3px}
.ovmini{position:absolute;width:26px;height:7px;margin:-3.5px 0 0 -13px;border-radius:99px;background:var(--hi);box-shadow:var(--higlow);z-index:3;display:flex;align-items:center}
.ovcrt.free .ovmini{cursor:grab}
.ovcrt.free .ovmini:active{cursor:grabbing}
.ovmini::before{content:"";width:2px;height:2px;border-radius:50%;background:var(--bg);margin-left:3px}
.skipchip .chipx:hover{color:var(--bad)}
#hf_results{max-height:44vh;overflow-y:auto;overscroll-behavior:contain}
.miclevel{flex:none;display:flex;align-items:flex-end;gap:2px;height:10px;width:auto}
.miclevel i{display:block;width:var(--lvlw,4px);height:10px;background:var(--soft);border:1px solid var(--line);box-sizing:border-box;border-radius:var(--lvlr,0);transition:background .1s linear}
.miclevel i.on{background:var(--hi);border-color:var(--hi);box-shadow:var(--higlow)}
.miclevel.grow{width:100%;overflow:hidden}
.lvlrow .miclevel.grow{flex:0 0 auto;width:min(320px,100%);min-width:0}
.hfrepo{appearance:none;background:none;border:0;font:inherit;color:inherit;display:flex;align-items:center;gap:9px;flex:1;min-width:0;text-align:left;cursor:pointer;padding:2px 0}
.hfrepo .mdesc{flex:1;color:var(--dim);min-width:0;overflow:hidden;text-overflow:ellipsis}
.hfupd{color:var(--dim);font-size:12px;flex:none}
.hflink{appearance:none;background:none;border:0;font:inherit;color:var(--dim);cursor:pointer;padding:0 4px}
.hflink:hover{color:var(--green)}
button.iconbtn{border:none;background:none;padding:2px 5px;color:var(--dim);cursor:pointer;line-height:1;font:inherit;font-size:13px}
button.iconbtn:hover{color:var(--green);filter:drop-shadow(0 0 4px rgba(var(--rgb),.6))}
button.iconbtn.danger:hover{color:var(--bad);filter:var(--badfilter)}
.about p{margin:8px 0;line-height:1.55;user-select:text;color:var(--green);max-width:80ch}
.about li{max-width:78ch}
#p-help{max-width:1180px;position:relative}
.helpwide{position:absolute;top:10px;right:6px;z-index:2;padding:3px 6px;line-height:0}
.helpwrap{display:flex;align-items:flex-start;gap:24px}
.helpbody{flex:1;min-width:0;max-width:780px}
.helptoc{position:sticky;top:0;flex:0 0 208px;align-self:flex-start;padding:2px 0 10px;border-left:1px solid var(--soft);max-height:100vh;overflow-y:auto}
.helptoc .toch{color:var(--faint);font-size:10px;letter-spacing:.14em;text-transform:uppercase;padding:0 30px 6px 12px}
.helptoc a{display:block;padding:3px 10px 3px 12px;color:var(--dim);font-size:11.5px;text-decoration:none;border-left:2px solid transparent;margin-left:-1px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.helptoc a:hover{color:var(--green)}
.helptoc a.on{color:var(--green);border-left-color:var(--hi);text-shadow:var(--glow)}
@media (max-width:920px){.helptoc{display:none}}
#p-help.tochidden .helptoc{display:none}
.helpbody .hdim{color:var(--dim)}
.helpbody .hsub{color:var(--green);font-weight:var(--wb);font-size:12.5px;margin:14px 0 5px}
.hopt{width:100%;border-collapse:collapse;margin:0 0 12px;font-size:12px}
.hopt td{border-bottom:1px solid var(--soft);padding:7.5px 10px 7.5px 0;color:var(--dim);vertical-align:top;line-height:1.5}
.hopt td:first-child{color:var(--green);width:38%}
.hopt tr:last-child td{border-bottom:0}
.hshot{border:1px solid var(--line);border-radius:var(--r);background:var(--field);padding:12px 14px;margin:0 0 12px}
.hshot .hcap{color:var(--faint);font-size:10.5px;margin-top:8px}
.hshot .srccard{margin:0;pointer-events:none}
.hshot .lays{display:grid;grid-template-columns:repeat(3,minmax(0,281px));gap:12px}
.hshot .srccard.lay{min-height:0;display:flex;flex-direction:column;gap:9px;padding:12px 14px 10px}
.hshot .lay svg{display:block;width:100%;height:auto}
.hshot .lay .srchead{margin:0}
.hshot .hrow{display:flex;align-items:center;gap:10px;padding:8px 0;border-bottom:1px solid var(--soft)}
.hshot .hrow:last-of-type{border-bottom:0}
.hshot .hrow label{flex:1;color:var(--green);font-size:12.5px}
.hshot .hrow label .hs{display:block;color:var(--dim);font-size:10.5px;margin-top:2px}
.hpill{display:inline-flex;align-items:center;gap:10px;border:1px solid var(--line);border-radius:var(--r);background:var(--panel);padding:8px 12px}
.hpill .hdot{width:7px;height:7px;background:var(--rec);flex:none}
.hbars{display:inline-flex;align-items:flex-end;gap:2px;height:16px}
.hbars i{width:3px;background:var(--hi);display:block}
.hcard{display:flex;align-items:flex-start;gap:12px;border:1px solid var(--line);border-radius:var(--r);background:var(--field);padding:11px 13px}
.hcard .ht{flex:1}
.hcard .ht b{font-size:13px}
.hcard .ht span{display:block;color:var(--dim);font-size:11px;margin-top:2px}
.hpick{width:15px;height:15px;border:1px solid var(--dim);border-radius:var(--dotr);position:relative;flex:none}
.hpick.on{border-color:var(--hi)}
.hpick.on::after{content:"";position:absolute;top:3px;left:3px;width:7px;height:7px;border-radius:var(--dotr);background:var(--hi);box-shadow:var(--higlow)}
.hfld{border:1px solid var(--line);background:var(--field);color:var(--green);font-size:12px;padding:4px 9px;min-width:70px}
.hnum{display:inline-flex;align-items:stretch}
.hnum .hfld{border-right:0}
.hnum .hspin{display:flex;flex-direction:column;width:20px;border:1px solid var(--line)}
.hnum .hspin i{flex:1;display:flex;align-items:center;justify-content:center;color:var(--dim);font-size:7px;font-style:normal}
.hnum .hspin i+i{border-top:1px solid var(--soft)}
.hbtn{border:1px solid var(--btnline);border-radius:calc(var(--r) * .5);background:none;color:var(--dim);font:inherit;font-size:11.5px;padding:4px 12px;letter-spacing:var(--ls);text-transform:var(--caps)}
.hkey{border:1px solid var(--line);background:var(--keybg);border-radius:calc(var(--r) * .5);padding:2px 9px;color:var(--green);font-size:12px}
.hchips{display:flex;gap:6px;flex-wrap:wrap}
.hchip{display:inline-flex;align-items:center;gap:7px;border:1px solid var(--line);border-radius:calc(var(--r) * .5);background:var(--field);padding:3px 9px;font-size:12px;color:var(--dim)}
.hchip i{width:8px;height:8px;flex:none;background:var(--hi);display:block}
.hled{width:8px;height:8px;background:var(--hi);box-shadow:var(--higlow);display:inline-block;flex:none;margin-top:5px}
.hflow{display:flex;align-items:center;gap:8px;flex-wrap:wrap;margin:0 0 12px}
.hflow span{border:1px solid var(--line);background:var(--field);padding:5px 10px;font-size:11.5px;color:var(--green)}
.hflow em{color:var(--faint);font-style:normal}
.hwarn{border:1px solid var(--amber);color:var(--amber);font-size:11.5px;padding:7px 10px;margin:0 0 11px}
.hbad{border:1px solid var(--bad);color:var(--bad);font-size:11.5px;padding:7px 10px;margin:0 0 11px}
.toc{display:flex;flex-wrap:wrap;gap:6px 14px;margin:6px 0 4px;max-width:80ch}
.swatches{display:flex;gap:6px;margin-left:auto}
.swatch{width:16px;height:16px;border:1px solid var(--line);border-radius:calc(var(--r) * .35);cursor:pointer;padding:0;background:none;overflow:hidden}
.swatch i{display:block;width:100%;height:100%}
.swatch.on{border-color:var(--hi);box-shadow:var(--higlow)}
.swatch:focus-visible{outline:1px solid var(--green);outline-offset:2px}
.toc a{color:var(--dim);font-size:12px;text-decoration:none;border-bottom:1px dotted var(--line)}
.toc a:hover{color:var(--green);border-bottom-color:var(--dim)}
.toc a:focus-visible{outline:1px solid var(--green);outline-offset:2px}
.about .wh:target,.about .wh.hit{color:var(--green);text-shadow:var(--glow)}
.about p.hit,.about li.hit{background:var(--navon);box-shadow:inset 2px 0 0 var(--hi);padding-left:7px}
.about p.warn{color:var(--amber);border-left:2px solid var(--amber);padding-left:9px}
.about b{font-weight:var(--wb);text-shadow:var(--glow)}
.about .wh{color:var(--green);font-weight:var(--wb);font-size:13px;letter-spacing:0;margin:18px 0 6px;border-bottom:1px solid var(--soft);padding-bottom:7px}
.deprow{padding:9px 0 7.5px;border-bottom:1px solid var(--soft);font-size:12px}
.deprow:last-child{border-bottom:0}
.dphead{display:flex;align-items:baseline;gap:10px;flex-wrap:wrap}
.dphead .dn{color:var(--green);font-weight:var(--wb);font-size:12.5px}
.dphead .dl{color:var(--faint);font-size:11px}
.deprow .dw{color:var(--dim);line-height:1.55;margin-top:3px;max-width:80ch}
.deprow .du{display:inline-block;margin-top:4px;color:var(--dim);font-size:11.5px;cursor:pointer;border-bottom:1px dotted var(--line)}
.deprow .du:hover{color:var(--green);border-bottom-color:var(--dim);text-shadow:var(--glow)}
.about ul{margin:4px 0 10px 20px;padding:0}
.about li{margin:4px 0;line-height:1.55;color:var(--green);user-select:text}
.mock{background:var(--panel);border:1px solid var(--line);border-radius:var(--r);padding:10px 14px;margin:8px 0;max-width:420px}
.mock-pill{display:flex;align-items:center;gap:10px}
.mock-dot{width:11px;height:11px;border-radius:50%;background:var(--rec);box-shadow:0 0 8px var(--rec);flex:none}
.mock-bars{display:flex;gap:2px;align-items:center}
.mock-bars i{display:block;width:3px;border-radius:var(--barr,0);background:var(--hi)}
.mock-ask{display:flex;align-items:center;gap:8px;margin-top:9px;padding-top:9px;border-top:1px solid var(--line);flex-wrap:wrap;font-size:13px;color:var(--dim)}
.mock-x{margin-left:auto;color:var(--dim)}
.mock-btn{border:1px solid var(--line);border-radius:calc(var(--r) * .5);padding:5px 14px;color:var(--dim);font-size:13px}
.mock-btn.on{border-color:var(--green);color:var(--green);text-shadow:var(--glow)}
.mock-cd{position:relative}
.mock-cd::after{content:"";position:absolute;left:0;right:38%;bottom:-4px;height:2px;background:var(--hi);box-shadow:var(--higlow)}
.mock-mi{padding:4px 6px;color:var(--green);font-size:13px}
.mock-mi.dim{color:var(--faint)}
.mock-sep{border:none;border-top:1px solid var(--soft);margin:4px 0}
.mock-row{display:flex;align-items:center;gap:8px;padding:4px 0;font-size:13px;border-bottom:1px solid var(--soft)}
.mock-row:last-child{border-bottom:none}
.mock-radio{width:12px;height:12px;border-radius:50%;border:1px solid var(--dim);flex:none}
.mock-radio.on{background:var(--hi);box-shadow:var(--higlow)}
.mock-cb{width:13px;height:13px;border:1px solid var(--dim);flex:none;display:inline-flex;align-items:center;justify-content:center;font-size:10px;color:var(--bg)}
.mock-cb.on{background:var(--hi)}
.mock-note{color:var(--dim);font-size:12px}
</style></head><body>
<div class="header">
 <div class="logo"><svg viewBox="0 0 64 64">
  <rect x="2" y="2" width="60" height="60" rx="12" fill="var(--panel)" stroke="var(--line)" stroke-width="2"/>
  <g class="mk mic" stroke="var(--hi)" stroke-width="4" fill="none" stroke-linecap="round">
   <rect x="26" y="12" width="12" height="20" rx="6" fill="var(--hi)"/>
   <path d="M19 27a13 13 0 0 0 26 0"/>
   <line x1="32" y1="40" x2="32" y2="46"/>
   <line x1="24" y1="49" x2="40" y2="49"/>
  </g>
  <g class="mk face" fill="none" stroke-linecap="round">
   <circle cx="32" cy="35" r="19" fill="var(--on)" stroke="var(--selbg)" stroke-width="3"/>
   <path d="M19 19l4 8M45 19l-4 8" stroke="var(--selbg)" stroke-width="3.5"/>
   <circle cx="26" cy="33" r="2.8" fill="var(--hi)"/>
   <circle cx="38" cy="33" r="2.8" fill="var(--hi)"/>
   <path d="M28 41q4 3.4 8 0" stroke="var(--hi)" stroke-width="3"/>
  </g>
  <g stroke="var(--hi)" stroke-width="2.5" fill="none" stroke-linecap="round">
   <path class="wave" d="M13 20a17 17 0 0 0 0 14" style="animation-delay:.2s"/>
   <path class="wave" d="M51 20a17 17 0 0 1 0 14" style="animation-delay:.6s"/>
  </g>
 </svg></div>
 <h1>{{APP}}</h1>
 <label class="omni"><svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><circle cx="10.5" cy="10.5" r="6.5"/><line x1="15.5" y1="15.5" x2="21" y2="21"/></svg><input id="omni" type="text" placeholder="{{S_SEARCH}}" autocomplete="off"><span class="ocount" id="ocount"></span><span class="okey">Ctrl K</span></label>
 <div class="capbtns">
  <button class="cap" onclick="appMin()" title="{{S_WND_MIN}}">&#9472;</button>
  <button class="cap" id="cap_max" onclick="toggleMax()" title="{{S_WND_MAX}}">&#9744;</button>
  <button class="cap close" onclick="appClose()" title="{{S_WND_CLOSE}}">&#10005;</button>
 </div>
</div>
<div class="rsz t" data-edge="12"></div>
<div class="rsz b" data-edge="15"></div>
<div class="rsz l" data-edge="10"></div>
<div class="rsz r" data-edge="11"></div>
<div class="rsz tl" data-edge="13"></div>
<div class="rsz tr" data-edge="14"></div>
<div class="rsz bl" data-edge="16"></div>
<div class="rsz br" data-edge="17"></div>
<div class="tip" id="tip" role="tooltip"></div>
<div class="shell">
<nav class="snav" id="snav" role="tablist">
 <span class="ngrp">{{S_GRP_GENERAL}}</span>
 <button class="nav" role="tab" aria-selected="false" data-p="state"><span class="nlabel">{{S_NAV_STATE}}</span></button>
 <button class="nav" role="tab" aria-selected="false" data-p="system"><span class="nlabel">{{S_NAV_SYSTEM}}</span><span class="nbadge warn" id="badge_system"></span></button>
 <button class="nav" role="tab" aria-selected="false" data-p="library"><span class="nlabel">{{S_NAV_LIBRARY}}</span></button>
 <button class="nav" role="tab" aria-selected="false" data-p="mic"><span class="nlabel">{{S_NAV_MIC}}</span><span class="nbadge" id="badge_mic"></span></button>
 <button class="nav" role="tab" aria-selected="false" data-p="history"><span class="nlabel">{{S_NAV_HISTORY}}</span><span class="nbadge" id="badge_history"></span></button>
 <span class="ngrp">{{S_GRP_SPEECH}}</span>
 <button class="nav" role="tab" aria-selected="false" data-p="dictation"><span class="nlabel">{{S_NAV_DICT}}</span></button>
 <button class="nav" role="tab" aria-selected="false" data-p="models"><span class="nlabel">{{S_NAV_MODELS}}</span><span class="nbadge" id="badge_models"></span></button>
 <button class="nav" role="tab" aria-selected="false" data-p="text"><span class="nlabel">{{S_NAV_TEXT}}</span></button>
 <button class="nav" role="tab" aria-selected="false" data-p="post"><span class="nlabel">{{S_NAV_POST}}</span></button>
 <button class="nav" role="tab" aria-selected="false" data-p="subs"><span class="nlabel">{{S_NAV_SUBS}}</span></button>
 <button class="nav" role="tab" aria-selected="false" data-p="meetings"><span class="nlabel">{{S_NAV_MEET}}</span></button>
 <span class="ngrp">{{S_GRP_INFO}}</span>
 <button class="nav" role="tab" aria-selected="false" data-p="stats"><span class="nlabel">{{S_NAV_STATS}}</span></button>
 <button class="nav" role="tab" aria-selected="false" data-p="help"><span class="nlabel">{{S_NAV_HELP}}</span></button>
 <button class="nav" role="tab" aria-selected="false" data-p="about"><span class="nlabel">{{S_NAV_ABOUT}}</span></button>
 <button class="nav" role="tab" aria-selected="false" data-p="contacts"><span class="nlabel">{{S_NAV_CONTACTS}}</span></button>
</nav>

<div class="content">
<div class="page" role="tabpanel" aria-hidden="true" id="p-state">
 <label class="blklbl stlbl">{{S_ST_SUMMARY}}</label>
 <div class="sthero" id="state_hero">
  <i class="led" id="state_hero_led"></i>
  <div class="sthtxt">
   <div class="sthbig" id="state_hero_title">—</div>
   <div class="sthsub" id="state_hero_sub">{{S_STATE_HINT}}</div>
  </div>
  <div class="stkeys" id="state_keys">
   <span class="stcombo" id="state_hotkey"></span>
   <button type="button" class="iconbtn stgo" data-goto="dictation:hotkey" title="{{S_ST_HOTKEY_GO}}">&#8599;</button>
  </div>
  <button type="button" class="mini pri" id="state_enable" style="display:none">{{S_ST_ENABLE}}</button>
  <button type="button" class="mini danger" id="state_srv_go" style="display:none">{{S_SRV_DOWN_GO}}</button>
 </div>
 <div class="sthero" id="subs_hero" data-phase="off">
  <i class="led" id="subs_hero_led"></i>
  <div class="sthtxt">
   <div class="sthbig" id="subs_hero_title">{{S_SUBS_OFF}}</div>
   <div class="sthsub" id="subs_hero_sub">{{S_SUBS_HERO_HINT}}</div>
  </div>
  <div class="stkeys" id="subs_hero_keys">
   <div class="stkrow">
    <span class="stcombo" id="subs_hero_combo" style="display:none"></span>
    <button type="button" class="hotkey-val" id="subs_hero_assign" title="{{S_CHANGE}}">{{S_LANG_KEY_SET}}</button>
    <button type="button" class="iconbtn stgo" id="subs_hero_goto" data-goto="subs:subs_main" title="{{S_ST_GOTO}}">&#8599;</button>
   </div>
   <button type="button" class="mini pri" id="subs_hero_go" title="{{S_SUBS_START}}">{{S_SUBS_HERO_START}}</button>
  </div>
  <div class="stsubsw"><div class="stswcol"><label class="stsw"><input type="checkbox" id="st_tr_on"><span>{{S_SUBS_TR}}</span></label><label class="stsw"><input type="checkbox" id="st_save_on"><span>{{S_SUBS_SAVE}}</span></label></div><div class="stlays" id="st_lays" role="radiogroup" aria-label="{{S_SUBS_LAYOUT}}"><label class="stlay" data-v="rows" title="{{S_SUBS_LAYOUT_ROWS}}"><input type="radio" name="st_layout" value="rows" aria-label="{{S_SUBS_LAYOUT_ROWS}}"><svg class="laythumb" width="251" height="60" viewBox="0 0 251 60" aria-hidden="true"><rect x="0.5" y="0.50" width="250" height="59.00" rx="2.33" style="fill:var(--bg);stroke:var(--line)"/><circle cx="7.30" cy="7.59" r="2.4" style="fill:var(--ok)"/><path d="M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79" style="stroke:var(--dim);stroke-width:1;fill:none"/><rect x="2.92" y="15.00" width="245.16" height="1.00" style="fill:var(--line)"/><rect x="4.67" y="19.87" width="188.50" height="4.00" rx="2.00" style="fill:var(--dim)"/><rect x="4.67" y="30.35" width="91.83" height="4.00" rx="2.00" style="fill:var(--dim)"/><rect x="4.67" y="40.83" width="217.49" height="4.00" rx="2.00" style="fill:var(--green)"/><rect x="4.67" y="51.30" width="145.00" height="4.00" rx="2.00" style="fill:var(--green)"/><rect x="2.92" y="38.00" width="245.16" height="1.00" style="fill:var(--line)"/><rect x="116.50" y="36.50" width="18" height="4" rx="2" style="fill:var(--bg);stroke:var(--dim);stroke-width:1"/></svg></label><label class="stlay" data-v="columns" title="{{S_SUBS_LAYOUT_COLS}}"><input type="radio" name="st_layout" value="columns" aria-label="{{S_SUBS_LAYOUT_COLS}}"><svg class="laythumb" width="251" height="60" viewBox="0 0 251 60" aria-hidden="true"><rect x="0.5" y="0.50" width="250" height="59.00" rx="2.33" style="fill:var(--bg);stroke:var(--line)"/><circle cx="7.30" cy="7.59" r="2.4" style="fill:var(--ok)"/><path d="M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79" style="stroke:var(--dim);stroke-width:1;fill:none"/><rect x="2.92" y="15.00" width="245.16" height="1.00" style="fill:var(--line)"/><rect x="4.67" y="19.87" width="107.33" height="4.00" rx="2.00" style="fill:var(--dim)"/><rect x="4.67" y="30.35" width="77.00" height="4.00" rx="2.00" style="fill:var(--dim)"/><rect x="4.67" y="40.83" width="97.99" height="4.00" rx="2.00" style="fill:var(--dim)"/><rect x="4.67" y="51.30" width="58.33" height="4.00" rx="2.00" style="fill:var(--dim)"/><rect x="130.67" y="19.87" width="92.53" height="4.00" rx="2.00" style="fill:var(--green)"/><rect x="130.67" y="30.35" width="108.72" height="4.00" rx="2.00" style="fill:var(--green)"/><rect x="130.67" y="40.83" width="69.40" height="4.00" rx="2.00" style="fill:var(--green)"/><rect x="130.67" y="51.30" width="83.28" height="4.00" rx="2.00" style="fill:var(--green)"/><rect x="126.00" y="15.00" width="1.00" height="42.08" style="fill:var(--line)"/><rect x="124.50" y="28.59" width="4" height="18" rx="2" style="fill:var(--bg);stroke:var(--dim);stroke-width:1"/></svg></label><label class="stlay" data-v="only" title="{{S_SUBS_LAYOUT_ONLY}}"><input type="radio" name="st_layout" value="only" aria-label="{{S_SUBS_LAYOUT_ONLY}}"><svg class="laythumb" width="251" height="60" viewBox="0 0 251 60" aria-hidden="true"><rect x="0.5" y="0.50" width="250" height="59.00" rx="2.33" style="fill:var(--bg);stroke:var(--line)"/><circle cx="7.30" cy="7.59" r="2.4" style="fill:var(--ok)"/><path d="M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79" style="stroke:var(--dim);stroke-width:1;fill:none"/><rect x="2.92" y="15.00" width="245.16" height="1.00" style="fill:var(--line)"/><rect x="4.67" y="19.87" width="217.49" height="4.00" rx="2.00" style="fill:var(--green)"/><rect x="4.67" y="30.35" width="174.00" height="4.00" rx="2.00" style="fill:var(--green)"/><rect x="4.67" y="40.83" width="203.00" height="4.00" rx="2.00" style="fill:var(--green)"/><rect x="4.67" y="51.30" width="145.00" height="4.00" rx="2.00" style="fill:var(--green)"/></svg></label></div></div>
 </div>
 <div class="stalerts" id="state_alerts"></div>
 <div class="stpair">
  <div class="stplate">
   <div class="stptop"><i class="led" id="state_upd_led"></i>
    <div class="stptxt"><div class="stpttl"><span id="state_upd_title">—</span><span class="stbdg" id="state_upd_badge" style="display:none"></span></div><div class="stpsub" id="state_upd_sub"></div></div>
    <button type="button" class="iconbtn stgo" data-goto="system:upd_check" title="{{S_ST_GOTO}}">&#8599;</button>
   </div>
   <button type="button" class="mini pri" id="state_upd_btn">{{S_ST_CHECK}}</button>
  </div>
  <div class="stplate">
   <div class="stptop"><i class="led" id="state_mem_led"></i>
    <div class="stptxt"><div class="stpttl" id="state_mem_title">—</div><div class="stpsub" id="state_mem_sub"></div></div>
   </div>
   <button type="button" class="mini pri" id="state_unload">{{S_UNLOAD_GO}}</button>
  </div>
 </div>
 <div class="stplate ststats" id="state_stats">
  <div class="sthead"><span class="stcap">{{S_NAV_STATS}}</span><div class="statchips sthchips" id="state_stats_chips" role="radiogroup" aria-label="{{S_STATS_PERIOD}}" style="display:none"><button type="button" class="cmdchip appchip statchip" role="radio" aria-checked="false" data-v="w">{{S_STATS_PW}}</button><button type="button" class="cmdchip appchip statchip on" role="radio" aria-checked="true" data-v="m">{{S_STATS_PM}}</button><button type="button" class="cmdchip appchip statchip" role="radio" aria-checked="false" data-v="q">{{S_STATS_PQ}}</button><button type="button" class="cmdchip appchip statchip" role="radio" aria-checked="false" data-v="h">{{S_STATS_PH}}</button><button type="button" class="cmdchip appchip statchip" role="radio" aria-checked="false" data-v="y">{{S_STATS_PY}}</button><button type="button" class="cmdchip appchip statchip" role="radio" aria-checked="false" data-v="all">{{S_STATS_PALL}}</button><button type="button" class="cmdchip appchip statchip" role="radio" aria-checked="false" data-v="custom">{{S_STATS_PCUSTOM}}</button></div><button type="button" class="iconbtn stgo" data-goto="stats" title="{{S_ST_GOTO}}">&#8599;</button></div>
  <div class="sthsub" id="state_stats_empty">{{S_STATS_CARD_EMPTY}}</div>
  <div class="statfigs" id="state_stats_figs" style="display:none">
   <div class="statfig"><span class="statk">{{S_STATS_TODAY}}</span><b class="statnum" id="state_stats_today"></b><span class="stunder statu" id="state_stats_today_u"></span></div>
   <div class="statfig"><span class="statk" id="state_stats_per"></span><b class="statnum" id="state_stats_words"></b><span class="stunder statu" id="state_stats_words_u"></span></div>
   <div class="statfig"><span class="statk">{{S_STATS_F_SAVED}}</span><b class="statnum" id="state_stats_saved"></b><span class="stunder statu" id="state_stats_saved_u"></span></div>
   <div class="statchart statmini" id="state_stats_chart"></div>
  </div>
 </div>

 <label class="blklbl stlbl">{{S_ST_QUICK}}</label>
 <div class="stgrid" id="state_quick"></div>

 <label class="blklbl stlbl">{{S_ST_MODELS}}</label>
 <div class="stwide" id="state_models"></div>

</div>

<div class="page" role="tabpanel" aria-hidden="true" id="p-history">
 <div class="card">
  <div class="row"><label>{{S_HIST_ON}}<span class="sub">{{S_HIST_ON_SUB}}</span></label><input type="checkbox" id="history"></div>
  <div class="row"><label>{{S_HIST_KEEP}}</label>
   <span class="unitwrap" id="hist_keep_wrap"><input type="number" id="history_keep" min="1" max="999" step="1">
    <select id="history_unit"><option value="min">{{S_UNIT_MIN}}</option><option value="hour">{{S_UNIT_HOUR}}</option><option value="day">{{S_UNIT_DAY}}</option></select></span></div>
  <div class="row"><label>{{S_HIST_MAX}}</label>
   <span class="unitwrap" id="hist_max_wrap"><input type="number" id="history_max" min="1" max="10000" step="1"></span></div>
 </div>
 <div class="card" id="hist_skip_card">
  <label class="blklbl">{{S_HIST_SKIP}}</label>
  <div class="hint">{{S_SKIP_HINT}}</div>
  <input type="hidden" id="history_skip">
  <div class="rulefoot nowrap">
   <label class="srchbox"><svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><circle cx="10.5" cy="10.5" r="6.5"/><line x1="15.5" y1="15.5" x2="21" y2="21"/></svg><input type="text" id="skip_filter" placeholder="{{S_LIST_FILTER_PH}}" autocomplete="off"><button type="button" class="clearx" id="skip_filter_clear" tabindex="-1" style="display:none">✕</button></label>
   <button type="button" class="mini pri" id="hist_skip_add">{{S_SKIP_ADD_BTN}}</button>
  </div>
  <div id="hist_skip_list"></div>
 </div>
 <div class="card" id="histcard">
  <div class="blkhead">
   <div>
    <label class="blklbl">{{S_HIST_LIST}}</label>
    <div class="hint">{{S_HIST_LIST_HINT}}</div>
   </div>
   <button type="button" class="mini danger" id="hist_clear">{{S_HIST_CLEAR}}</button>
  </div>
  <label class="srchbox histfind"><svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><circle cx="10.5" cy="10.5" r="6.5"/><line x1="15.5" y1="15.5" x2="21" y2="21"/></svg><input id="hist_find" type="text" placeholder="{{S_HIST_FIND}}" autocomplete="off"><button type="button" class="clearx" id="hist_find_clear" tabindex="-1" style="display:none">✕</button></label>
  <div id="histbody"></div>
 </div>
</div>
<div class="page" role="tabpanel" aria-hidden="true" id="p-dictation">
 <div class="card">
  <div class="row"><label>{{S_HOTKEY}}</label>
   <button type="button" class="hotkey-val" id="hotkey" onclick="appCapture()" title="{{S_CHANGE}}"></button></div>
  <div class="row"><label>{{S_HOTMODE}}<span class="sub">{{S_SUB_HOTMODE}}</span></label>
   <select id="hotkey_mode"><option value="hold">{{S_HOTMODE_HOLD}}</option><option value="toggle">{{S_HOTMODE_TOGGLE}}</option></select></div>
  <div class="row"><label>{{S_SILENCE}}<span class="sub">{{S_SUB_SILENCE}}</span></label><input type="checkbox" id="silence_stop"></div>
  <div class="row"><label>{{S_SILENCE_MS}}<span class="sub">{{S_SUB_SILENCE_MS}}</span></label>
   <select id="silence_stop_ms"><option value="1000">1000 ms</option><option value="1500">1500 ms</option><option value="2000">2000 ms</option><option value="2500">2500 ms</option><option value="3000">3000 ms</option><option value="4000">4000 ms</option><option value="5000">5000 ms</option></select></div>
  <div class="row" data-adv><label>{{S_MINMS}}<span class="sub">{{S_SUB_MINMS}}</span></label><select id="min_record_ms"><option value="0">0 ms</option><option value="100">100 ms</option><option value="150">150 ms</option><option value="200">200 ms</option><option value="300">300 ms</option><option value="500">500 ms</option><option value="750">750 ms</option><option value="1000">1000 ms</option></select></div>
  <div class="row" data-adv><label>{{S_MAXSEC}}</label><select id="max_record_seconds"><option value="30">30 s</option><option value="60">60 s</option><option value="120">120 s</option><option value="180">180 s</option><option value="300">300 s</option></select></div>
 </div>
 <div class="card" id="behcard">
  <div class="row"><label>{{S_AUTOENTER}}<span class="sub">{{S_SUB_ENTER}}</span></label><input type="checkbox" id="auto_enter"></div>
  <div class="row" data-adv><label>{{S_RESTORE}}<span class="sub">{{S_SUB_CLIP}}</span></label><input type="checkbox" id="restore_clipboard"></div>
  <div class="row"><label>{{S_TYPEMODE}}<span class="sub">{{S_SUB_TYPE}}</span></label><input type="checkbox" id="type_mode"></div>
  <div class="row" data-adv><label>{{S_PASTE_DELAY}}<span class="sub">{{S_PASTE_DELAY_SUB}}</span></label>
   <select id="paste_delay_ms"><option value="0">0 ms</option><option value="50">50 ms</option><option value="100">100 ms</option><option value="250">250 ms</option><option value="500">500 ms</option><option value="1000">1000 ms</option></select></div>
 </div>
 <div class="card" id="ovcard">
  <label class="blklbl">{{S_SEC_OVERLAY}}</label>
  <div class="hint">{{S_OVERLAY_SUB}}</div>
  <div class="row"><label>{{S_OVERLAY}}</label><input type="checkbox" id="overlay"></div>
  <div class="row noline"><label>{{S_OV_FREE}}<span class="sub">{{S_OV_FREE_SUB}}</span></label><input type="checkbox" id="ov_free"></div>
  <div class="row"><label>{{S_OVPOS}}<span class="sub" id="ovpos_sub">{{S_OVPOS_SCHEME_SUB}}</span></label>
   <input type="hidden" id="overlay_position">
   <div class="ovscheme" id="ovscheme">
    <div class="ovcase">
     <div class="ovcrt" id="ovcrt">
      <span class="ovgrid"></span>
      <span class="ovscan"></span>
      <button type="button" class="ovzone" data-pos="top-left"></button>
      <button type="button" class="ovzone" data-pos="top"></button>
      <button type="button" class="ovzone" data-pos="top-right"></button>
      <button type="button" class="ovzone" data-pos="left"></button>
      <button type="button" class="ovzone" data-pos="center"></button>
      <button type="button" class="ovzone" data-pos="right"></button>
      <button type="button" class="ovzone" data-pos="bottom-left"></button>
      <button type="button" class="ovzone" data-pos="bottom"></button>
      <button type="button" class="ovzone" data-pos="bottom-right"></button>
      <span class="ovmini" id="ovmini" title="{{S_OVDRAG}}"></span>
     </div>
     <i class="ovvents"></i><i class="ovknob"></i><i class="ovled"></i>
    </div>
    <div class="ovneck"></div><div class="ovbase"></div>
   </div></div>
  <div class="row"><label>{{S_OVPOS_CARET}}<span class="sub">{{S_OVPOS_SUB}}</span></label><input type="checkbox" id="ov_caret"></div>
  <div class="row" id="ovmon_row" style="display:none"><label>{{S_OVMON}}<span class="sub">{{S_OVMON_SUB}}</span></label>
   <select id="overlay_monitor"></select></div>
  <div class="row"><label>{{S_OVTEXT}}<span class="sub">{{S_OVTEXT_SUB}}</span></label><input type="checkbox" id="overlay_text"></div>
 </div>
</div>

<div class="page" role="tabpanel" aria-hidden="true" id="p-mic">
 <div class="card">
  <div class="row"><label>{{S_MIC}}</label>
   <select id="mic_device"><option value="">{{S_MIC_DEFAULT}}</option></select>
   <button class="iconbtn" id="mic_refresh" title="{{S_MIC_REFRESH}}">&#8635;</button></div>
  <div class="row lvlrow"><label>{{S_MIC_LEVEL}}</label>
   <span class="mpct" id="mic_hint"></span>
   <span class="miclevel grow" id="mic_bar"><i></i><i></i><i></i><i></i><i></i><i></i><i></i></span></div>
  <div class="row"><label>{{S_MIC_CHECK}}<span class="sub">{{S_MIC_CHECK_SUB}}</span></label>
   <button type="button" class="mini pri" id="mic_check">{{S_PROF_TEST}}</button></div>
  <div class="row"><label>{{S_BEEP}}</label><input type="checkbox" id="beep"></div>
  <div class="row" data-adv><label>{{S_SOUND}}</label>
   <button class="mini narrow" onclick="appPreviewSound(document.getElementById('sound_theme').value)">&#9654;</button>
   <select id="sound_theme">
    <option value="speech">{{S_SND_SPEECH}}</option>
    <option value="chime">{{S_SND_CHIME}}</option>
    <option value="soft">{{S_SND_SOFT}}</option>
    <option value="marimba">{{S_SND_MARIMBA}}</option>
    <option value="blip">{{S_SND_BLIP}}</option>
    <option value="pop">{{S_SND_POP}}</option>
   </select></div>
  <div class="micverdict" id="mic_verdict"></div>
  <div class="note warn" id="mic_err"></div>
 </div>
</div>

<div class="page" role="tabpanel" aria-hidden="true" id="p-library">
 <div class="card" id="lib_have">
  <div class="row noline"><label class="blklbl">{{S_LLM_BLOCK}}</label><span class="libtotal" id="lib_have_total"></span></div>
  <div id="lib_have_list"></div>
  <div class="hint" id="lib_have_none" style="display:none">{{S_LIB_NONE}}</div>
  <div class="row" id="idle_row"><label>{{S_IDLE_UNLOAD}}<span class="sub">{{S_IDLE_UNLOAD_SUB}}</span></label>
   <select id="models_idle_minutes"><option value="0">{{S_IDLE_NEVER}}</option><option value="5">{{S_IDLE_5}}</option><option value="10">{{S_IDLE_10}}</option><option value="30">{{S_IDLE_30}}</option><option value="60">{{S_IDLE_60}}</option></select></div>
  <div class="row noline"><label>{{S_MCHECK}}<span class="sub">{{S_MCHECK_SUB}}</span></label>
   <button type="button" class="mini" id="mcheck">{{S_MCHECK_GO}}</button></div>
  <div class="micverdict" id="mcheck_out"></div>
 </div>
 <div class="card" id="lib_get">
  <label class="blklbl">{{S_LIB_GET}}</label>
  <div class="hint" id="lib_get_hint"></div>
  <div id="lib_get_list"></div>
  <div class="hint" id="lib_get_all" style="display:none">{{S_LIB_GET_ALL}}</div>
 </div>
 <div class="card" id="lib_hf">
  <div class="blkhead"><div><label class="blklbl">{{S_LIB_HF}}</label></div><span class="hfhome" role="link" tabindex="0" id="lib_hf_home" title="huggingface.co">Hugging Face ↗</span></div>
  <div class="hint">{{S_LIB_HF_HINT}}</div>
  <div id="proc-search"></div>
 </div>
 <div class="card" id="lib_own">
  <label class="blklbl">{{S_MFOLDER}}</label>
  <div class="hint">{{S_OWNM_SUB}}</div>
  <div class="ownm">
   <div class="tl">
    <div class="tls"><i>1</i>
     <div class="tlc"><b>{{S_OWNM_S1}}</b><span class="tlsub">{{S_OWNM_S1S}} <span class="code">models\</span></span></div>
     <div class="tla"><button type="button" class="mini" onclick="appOpenModelsFolder()">{{S_OPEN_FOLDER}}</button></div>
    </div>
    <div class="tls"><i>2</i>
     <div class="tlc"><b>{{S_OWNM_S2}}</b><span class="tlsub">{{S_OWNM_S2S}}</span>
      <div class="fmts">
       <div class="fmtc"><div class="fr"><b>Whisper (GGML)</b><span class="cnt">{{S_OWNM_ONEFILE}}</span></div>
        <div class="chips"><span class="code">ggml-*.bin</span></div></div>
       <div class="fmtc"><div class="fr"><b>Sherpa-ONNX</b><span class="cnt">{{S_OWNM_FOLDERF}}</span></div>
        <div class="chips"><span class="code">encoder.onnx</span><span class="code">decoder.onnx</span><span class="code">tokens.txt</span></div></div>
      </div>
     </div>
    </div>
    <div class="tls"><i>3</i>
     <div class="tlc"><b>{{S_OWNM_S3}}</b><span class="tlsub tlok">✓ {{S_OWNM_S3S}}</span></div>
    </div>
   </div>
  </div>
 </div>
</div>

<div class="page" role="tabpanel" aria-hidden="true" id="p-models">
 <div class="card">
  <div class="row"><label>{{S_RECLANG}}<span class="sub">{{S_SRCLANG_SUB}}</span></label>
   <select id="language">
    <option value="auto">{{S_RECAUTO}}</option>
    <option value="de">Deutsch</option><option value="en">English</option>
    <option value="es">Español</option><option value="fr">Français</option>
    <option value="it">Italiano</option><option value="pl">Polski</option>
    <option value="uk">Українська</option><option value="ru">Русский</option>
   </select></div>
  <div class="row"><label>{{S_TR_DEFAULT}}<span class="sub warn" id="tr_unavail" style="display:none"></span></label><input type="checkbox" id="tr_default">
   <div class="trgetw" id="tr_getw" style="display:none"><button type="button" class="mini" id="tr_getw_btn"></button><span class="note bad" id="tr_getw_err"></span></div></div>
  <div class="row"><label>{{S_TR_TARGET}}<span class="sub">{{S_SUB_TRTARGET}}</span></label>
   <select id="translate_target">
    <option value="de">Deutsch</option><option value="en">English</option>
    <option value="es">Español</option><option value="fr">Français</option>
    <option value="it">Italiano</option><option value="pl">Polski</option>
    <option value="uk">Українська</option><option value="ru">Русский</option>
   </select></div>
  <div class="row"><label>{{S_TR_ASK}}</label>
   <select id="translate_ask">
    <option value="never">{{S_TR_ASK_NEVER}}</option>
    <option value="always">{{S_TR_ASK_ALWAYS}}</option>
    <option value="timeout">{{S_TR_ASK_TIMEOUT}}</option>
   </select></div>
  <div class="row"><label>{{S_TR_SECONDS}}</label><select id="translate_ask_seconds"><option value="2">2 s</option><option value="3">3 s</option><option value="4">4 s</option><option value="5">5 s</option><option value="7">7 s</option><option value="10">10 s</option></select></div>
  <div class="row"><label>{{S_TR_LANGS}}<span class="sub">{{S_TR_LANGS_SUB}}</span></label>
   <span id="trlangs" style="display:grid;grid-template-columns:repeat(4,minmax(64px,max-content));gap:9px 20px">
    <label style="flex:none"><input type="checkbox" id="tl_de"> DE</label>
    <label style="flex:none"><input type="checkbox" id="tl_en"> EN</label>
    <label style="flex:none"><input type="checkbox" id="tl_es"> ES</label>
    <label style="flex:none"><input type="checkbox" id="tl_fr"> FR</label>
    <label style="flex:none"><input type="checkbox" id="tl_it"> IT</label>
    <label style="flex:none"><input type="checkbox" id="tl_pl"> PL</label>
    <label style="flex:none"><input type="checkbox" id="tl_uk"> UK</label>
    <label style="flex:none"><input type="checkbox" id="tl_ru"> RU</label>
   </span></div>
 </div>
 <div class="card">
  <label class="blklbl">{{S_PRESETS}}</label>
  <div class="hint">{{S_PRESETS_HINT}}</div>
  <div id="langlist"></div>
 </div>
</div>

<div class="page" role="tabpanel" aria-hidden="true" id="p-text">
 <div class="card">
  <div class="row"><label>{{S_PUNCT}}<span class="sub">{{S_SUB_PUNCT}}</span></label>
   <select id="punctuation">
    <option value="model">{{S_PUNCT_MODEL}}</option>
    <option value="llm">{{S_PUNCT_LLM}}</option>
    <option value="off">{{S_PUNCT_OFF}}</option>
   </select></div>
 </div>
 <div class="card">
  <label class="blklbl">{{S_SUB_DICT}}</label>
  <div class="hint">{{S_DICT_HINT}}</div>
  <div class="note warn" id="dict_warn" style="display:none"></div>
  <div class="rulefoot nowrap">
   <label class="srchbox"><svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><circle cx="10.5" cy="10.5" r="6.5"/><line x1="15.5" y1="15.5" x2="21" y2="21"/></svg><input type="text" id="dict_filter" placeholder="{{S_LIST_FILTER_PH}}" autocomplete="off"><button type="button" class="clearx" id="dict_filter_clear" tabindex="-1" style="display:none">✕</button></label>
   <button type="button" class="mini pri" id="dict_add">{{S_DICT_ADD}}</button>
  </div>
  <div id="dictbody"></div>
 </div>
 <div class="card" data-adv>
  <label class="blklbl">{{S_SEC_REPLACE}}</label>
  <div class="hint">{{S_REPLACE_HINT}}</div>
  <div class="rulefoot nowrap">
   <label class="srchbox"><svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><circle cx="10.5" cy="10.5" r="6.5"/><line x1="15.5" y1="15.5" x2="21" y2="21"/></svg><input type="text" id="repl_filter" placeholder="{{S_LIST_FILTER_PH}}" autocomplete="off"><button type="button" class="clearx" id="repl_filter_clear" tabindex="-1" style="display:none">✕</button></label>
   <button type="button" class="mini pri" id="repl_add">{{S_REPL_ADD}}</button>
  </div>
  <div id="replbody"></div>
 </div>
 <div class="card" data-adv>
  <label class="blklbl">{{S_SEC_CMD}}</label>
  <div class="hint">{{S_CMD_HINT}}</div>
  <div class="rulefoot nowrap">
   <label class="srchbox"><svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><circle cx="10.5" cy="10.5" r="6.5"/><line x1="15.5" y1="15.5" x2="21" y2="21"/></svg><input type="text" id="cmd_filter" placeholder="{{S_LIST_FILTER_PH}}" autocomplete="off"><button type="button" class="clearx" id="cmd_filter_clear" tabindex="-1" style="display:none">✕</button></label>
   <button type="button" class="mini pri" id="cmd_add">{{S_CMD_ADD}}</button>
  </div>
  <div id="cmdbody"></div>
 </div>
</div>

<div class="page" role="tabpanel" aria-hidden="true" id="p-post">
 <div class="card">
  <div class="row noline"><label class="blklbl">{{S_POST_ENABLE}}<span class="sub warn" id="post_warn" style="display:none"></span></label><input type="checkbox" id="post_enabled"></div>
  <div class="hint">{{S_POST_HINT}}</div>
 </div>
 <div class="card" id="post_model_card">
  <label class="blklbl">{{S_POST_MODEL}}</label>
  <div class="srccard" id="src_local">
   <h3 class="srchead"><input type="radio" name="postsrc" class="srcpick" id="pick_local">{{S_SRC_LOCAL}}</h3>
   <div class="sum" id="llm_sum"></div>
   <div id="llm_dl"></div>
   <div id="post_jump"></div>
  </div>
  <div class="srccard" id="src_api">
   <h3 class="srchead"><input type="radio" name="postsrc" class="srcpick" id="pick_api">{{S_POSTAPI}}</h3>
   <div class="hint">{{S_POSTAPI_HINT}}</div>
   <div class="sum" id="api_sum"></div>
   <div class="note warn" id="postapi_warn"></div>
   <div class="note bad" id="postapi_err"></div>
   <div class="acts"><button type="button" class="mini" id="api_test">{{S_API_TEST}}</button><button type="button" class="mini danger" id="api_clear" style="display:none">{{S_API_CLEAR}}</button><button type="button" class="mini" id="api_edit">{{S_POSTAPI_SETUP}}</button></div>
   <div hidden>
    <input type="text" id="post_api_url">
    <input type="text" id="post_api_model">
    <input type="number" id="post_api_timeout_s" min="5" max="900" step="5" value="120">
   </div>
  </div>
 </div>
 <div class="card" id="post_prompts_card">
  <div class="blkhead">
   <div>
    <label class="blklbl">{{S_SUB_PROMPTS}}</label>
    <div class="hint">{{S_LLM_HINT}}</div>
   </div>
   <button type="button" class="mini pri" id="profadd">{{S_PROF_ADD}}</button>
  </div>
  <div id="profbody"></div>
 </div>
</div>


<div class="page" role="tabpanel" aria-hidden="true" id="p-subs">
 <div class="card" id="subs_main">
  <div class="row noline"><label class="blklbl"><span id="subs_state">{{S_SUBS_OFF}}</span></label></div>
  <div class="hint">{{S_SUBS_HINT}}</div>
  <div class="note warn" id="subs_notice">{{S_SUBS_NOTICE}}</div>
  <button type="button" class="mini pri" id="subs_go">{{S_SUBS_START}}</button>
  <div class="row"><label>{{S_SUBS_KEY}}<span class="sub">{{S_SUBS_KEY_SUB}}</span></label>
   <button type="button" class="hotkey-val" id="subs_key" title="{{S_CHANGE}}"></button></div>
 </div>
 <div class="card" id="subs_listen_card">
  <div class="row noline whohead"><label class="blklbl">{{S_LISTEN_TITLE}}</label></div>
  <div class="hint">{{S_LISTEN_LEAD}}</div>
  <div class="srccard trcard" id="subs_listen_all" data-src="all">
   <h3 class="srchead"><input type="radio" name="subslisten" class="srcpick" id="subs_listen_pick_all">{{S_LISTEN_ALL}}</h3>
   <div class="hint">{{S_LISTEN_ALL_HINT}}</div>
  </div>
  <div class="srccard trcard" id="subs_listen_app" data-src="apps">
   <h3 class="srchead"><input type="radio" name="subslisten" class="srcpick" id="subs_listen_pick_app">{{S_LISTEN_APPS}}</h3>
   <div class="hint">{{S_LISTEN_APPS_HINT}}</div>
   <div class="hint nonote nowhy" id="subs_listen_cant" style="color:var(--amber);display:none">{{S_LISTEN_CANT}}</div>
   <div id="subs_listen_body"></div>
  </div>
  <div class="row" id="subs_listen_mic_row"><label>{{S_LISTEN_MIC}}<span class="sub">{{S_LISTEN_MIC_SUB}}</span></label><input type="checkbox" id="subtitles_mic"></div>
 </div>
 <div class="card">
  <div class="row noline"><label>{{S_SUBS_LANG}}<span class="sub">{{S_SUBS_LANG_SUB}}</span></label>
   <select id="subtitles_language">
    <option value="auto">{{S_RECAUTO}}</option>
    <option value="de">Deutsch</option><option value="en">English</option>
    <option value="es">Español</option><option value="fr">Français</option>
    <option value="it">Italiano</option><option value="pl">Polski</option>
    <option value="uk">Українська</option><option value="ru">Русский</option>
   </select></div>
  <div class="hint" id="subs_model"></div>
  <div class="row noline" id="subs_case_row" style="display:none"><label><span class="sub warn" id="subs_case"></span></label>
   <button type="button" class="mini" id="subs_case_go">{{S_SUBS_GO_MODELS}}</button></div>
  <div class="hint" id="subs_remote" style="display:none">{{S_SUBS_REMOTE}}</div>
 </div>
 <div class="card" id="subs_tr_card">
  <div class="row noline"><label class="blklbl">{{S_SUBS_TR}}<span class="sub warn" id="subs_tr_warn" style="display:none"></span></label><input type="checkbox" id="subtitles_translate_on"></div>
  <div class="row" id="subs_tr_lang_row"><label>{{S_SUBS_TR_LANG}}</label>
   <select id="subtitles_translate">
    <option value="de">Deutsch</option><option value="en">English</option>
    <option value="es">Español</option><option value="fr">Français</option>
    <option value="it">Italiano</option><option value="pl">Polski</option>
    <option value="uk">Українська</option><option value="ru">Русский</option>
   </select></div>
  <div id="subs_sent"><div class="row" id="subs_sent_row"><label>{{S_SUBS_SENT}}<span class="sub">{{S_SUBS_SENT_SUB}}</span></label><input type="checkbox" id="subtitles_sentences"><span class="pact" id="subs_sent_dl" style="display:none"><span class="mpct" id="subs_sent_pct"></span><button type="button" class="iconbtn danger" id="subs_sent_x">&#10005;</button></span></div><div class="postnone" id="subs_sent_none"><div class="hint nonote">{{S_SUBS_SENT_NONE}}</div><div class="acts"><button type="button" class="mini pri"></button></div></div></div>
 </div>
 <div class="card" id="subs_who_card">
  <div class="row noline whohead"><label class="blklbl">{{S_SUBS_WHO_TITLE}}</label></div>
  <div class="srccard trcard idle" id="subs_src_quality" data-who="quality">
   <h3 class="srchead"><input type="radio" name="subssrc" class="srcpick" id="subs_pick_quality">{{S_SUBS_WHO_QUALITY}}</h3>
   <div class="hint">{{S_SUBS_Q_HINT}}</div>
   <div class="hint">{{S_SUBS_Q_AUTO}}</div>
   <div id="subs_q_models"></div>
   <div class="sum">
    <div class="plates"><div class="acts"><span class="psize" id="subs_q_size" style="display:none"></span><span class="mpct" id="subs_q_pct" style="display:none"></span><span class="psize" id="subs_q_state" style="display:none"></span><button type="button" class="iconbtn danger" id="subs_q_x" style="display:none">&#10005;</button></div></div>
   </div>
  </div>
  <div class="srccard trcard idle" id="subs_src_fast" data-who="fast">
   <h3 class="srchead"><input type="radio" name="subssrc" class="srcpick" id="subs_pick_fast">{{S_SUBS_WHO_FAST}}</h3>
   <div class="hint">{{S_SUBS_F_HINT}}</div>
   <div class="hint" id="subs_f_exe" style="display:none">{{S_SUBS_FPK_EXE}}</div>
   <div class="sum">
    <div class="sumrow"><span class="sumk">{{S_SUBS_FPK}}</span><span class="sumv flangs" id="subs_f_pairs"></span></div>
    <div class="sumrow" id="subs_f_used_row" style="display:none"><span class="sumk">{{S_SUBS_F_USED}}</span><span class="sumv" id="subs_f_used"></span></div>
   </div>
   <div class="hint" id="subs_f_note" style="display:none"></div>
   <div class="acts"><button type="button" class="mini" id="subs_f_add">{{S_SUBS_F_ADD}}</button></div>
  </div>
  <div class="srccard trcard idle" id="subs_src_api" data-who="server">
   <h3 class="srchead"><input type="radio" name="subssrc" class="srcpick" id="subs_pick_api">{{S_SUBS_WHO_SERVER}}</h3>
   <div class="hint">{{S_SUBS_API_HINT}}</div>
   <div class="sum" id="subs_api_sum"></div>
   <div class="note warn" id="subs_api_warn"></div>
   <div class="note bad" id="subs_api_err"></div>
   <div class="acts"><button type="button" class="mini" id="subs_api_test">{{S_API_TEST}}</button><button type="button" class="mini danger" id="subs_api_clear" style="display:none">{{S_API_CLEAR}}</button><button type="button" class="mini" id="subs_api_edit">{{S_POSTAPI_SETUP}}</button></div>
  </div>
 </div>
 <div class="card" id="subs_win_card">
  <label class="blklbl">{{S_SUBS_WINDOW}}</label>
  <div class="row pickrow" id="subs_lay_row"><label>{{S_SUBS_LAYOUT}}</label><div class="lays" id="subs_lays" role="radiogroup" aria-label="{{S_SUBS_LAYOUT}}"><label class="srccard lay" data-v="rows" title="{{S_SUBS_LAYOUT_TIP}}"><svg class="laythumb" width="251" height="60" viewBox="0 0 251 60" aria-hidden="true"><rect x="0.5" y="0.50" width="250" height="59.00" rx="2.33" style="fill:var(--bg);stroke:var(--line)"/><circle cx="7.30" cy="7.59" r="2.4" style="fill:var(--ok)"/><path d="M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79" style="stroke:var(--dim);stroke-width:1;fill:none"/><rect x="2.92" y="15.00" width="245.16" height="1.00" style="fill:var(--line)"/><rect x="4.67" y="19.87" width="188.50" height="4.00" rx="2.00" style="fill:var(--dim)"/><rect x="4.67" y="30.35" width="91.83" height="4.00" rx="2.00" style="fill:var(--dim)"/><rect x="4.67" y="40.83" width="217.49" height="4.00" rx="2.00" style="fill:var(--green)"/><rect x="4.67" y="51.30" width="145.00" height="4.00" rx="2.00" style="fill:var(--green)"/><rect x="2.92" y="38.00" width="245.16" height="1.00" style="fill:var(--line)"/><rect x="116.50" y="36.50" width="18" height="4" rx="2" style="fill:var(--bg);stroke:var(--dim);stroke-width:1"/></svg><span class="srchead"><input type="radio" name="subtitles_layout" class="srcpick" value="rows">{{S_SUBS_LAYOUT_ROWS}}</span></label><label class="srccard lay" data-v="columns" title="{{S_SUBS_LAYOUT_TIP}}"><svg class="laythumb" width="251" height="60" viewBox="0 0 251 60" aria-hidden="true"><rect x="0.5" y="0.50" width="250" height="59.00" rx="2.33" style="fill:var(--bg);stroke:var(--line)"/><circle cx="7.30" cy="7.59" r="2.4" style="fill:var(--ok)"/><path d="M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79" style="stroke:var(--dim);stroke-width:1;fill:none"/><rect x="2.92" y="15.00" width="245.16" height="1.00" style="fill:var(--line)"/><rect x="4.67" y="19.87" width="107.33" height="4.00" rx="2.00" style="fill:var(--dim)"/><rect x="4.67" y="30.35" width="77.00" height="4.00" rx="2.00" style="fill:var(--dim)"/><rect x="4.67" y="40.83" width="97.99" height="4.00" rx="2.00" style="fill:var(--dim)"/><rect x="4.67" y="51.30" width="58.33" height="4.00" rx="2.00" style="fill:var(--dim)"/><rect x="130.67" y="19.87" width="92.53" height="4.00" rx="2.00" style="fill:var(--green)"/><rect x="130.67" y="30.35" width="108.72" height="4.00" rx="2.00" style="fill:var(--green)"/><rect x="130.67" y="40.83" width="69.40" height="4.00" rx="2.00" style="fill:var(--green)"/><rect x="130.67" y="51.30" width="83.28" height="4.00" rx="2.00" style="fill:var(--green)"/><rect x="126.00" y="15.00" width="1.00" height="42.08" style="fill:var(--line)"/><rect x="124.50" y="28.59" width="4" height="18" rx="2" style="fill:var(--bg);stroke:var(--dim);stroke-width:1"/></svg><span class="srchead"><input type="radio" name="subtitles_layout" class="srcpick" value="columns">{{S_SUBS_LAYOUT_COLS}}</span></label><label class="srccard lay" data-v="only" title="{{S_SUBS_TR_ONLY_SUB}}"><svg class="laythumb" width="251" height="60" viewBox="0 0 251 60" aria-hidden="true"><rect x="0.5" y="0.50" width="250" height="59.00" rx="2.33" style="fill:var(--bg);stroke:var(--line)"/><circle cx="7.30" cy="7.59" r="2.4" style="fill:var(--ok)"/><path d="M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79" style="stroke:var(--dim);stroke-width:1;fill:none"/><rect x="2.92" y="15.00" width="245.16" height="1.00" style="fill:var(--line)"/><rect x="4.67" y="19.87" width="217.49" height="4.00" rx="2.00" style="fill:var(--green)"/><rect x="4.67" y="30.35" width="174.00" height="4.00" rx="2.00" style="fill:var(--green)"/><rect x="4.67" y="40.83" width="203.00" height="4.00" rx="2.00" style="fill:var(--green)"/><rect x="4.67" y="51.30" width="145.00" height="4.00" rx="2.00" style="fill:var(--green)"/></svg><span class="srchead"><input type="radio" name="subtitles_layout" class="srcpick" value="only">{{S_SUBS_LAYOUT_ONLY}}</span></label></div></div>
  <input type="checkbox" id="subtitles_translation_only" hidden>
  <div class="row"><label>{{S_SUBS_ROWS}}<span class="sub" id="subs_rows_sub">{{S_SUBS_ROWS_SUB}}</span></label>
   <select id="subtitles_lines"><option value="2">2</option><option value="3">3</option><option value="4">4</option><option value="5">5</option><option value="6">6</option><option value="7">7</option><option value="8">8</option></select></div>
  <div class="row" id="subs_size_row"><label>{{S_SUBS_SIZE}}</label>
   <div class="sizectl"><span class="sub" id="subs_size_name"></span><div class="sizetiles" id="subs_size_tiles" role="radiogroup" aria-label="{{S_SUBS_SIZE}}"><label class="sizetile" data-v="s" title="{{S_SUBS_SIZE_S}}"><input type="radio" name="subs_size_pick" value="s" aria-label="{{S_SUBS_SIZE_S}}"><span class="sizebox"><span class="sizeaa" style="font-size:15px;bottom:6.400px">Aa</span></span></label><label class="sizetile" data-v="m" title="{{S_SUBS_SIZE_M}}"><input type="radio" name="subs_size_pick" value="m" aria-label="{{S_SUBS_SIZE_M}}"><span class="sizebox"><span class="sizeaa" style="font-size:19px;bottom:5.900px">Aa</span></span></label><label class="sizetile" data-v="l" title="{{S_SUBS_SIZE_L}}"><input type="radio" name="subs_size_pick" value="l" aria-label="{{S_SUBS_SIZE_L}}"><span class="sizebox"><span class="sizeaa" style="font-size:25px;bottom:5.150px">Aa</span></span></label></div></div>
   <select id="subtitles_size" hidden><option value="s">{{S_SUBS_SIZE_S}}</option><option value="m">{{S_SUBS_SIZE_M}}</option><option value="l">{{S_SUBS_SIZE_L}}</option></select></div>
  <div class="row"><label>{{S_SUBS_BOX}}<span class="sub">{{S_SUBS_BOX_SUB}}</span></label>
   <button type="button" class="mini" id="subs_box_reset">{{S_SUBS_BOX_BTN}}</button></div>
  <div class="row noline"><label>{{S_SUBS_FREE}}<span class="sub">{{S_SUBS_FREE_SUB}}</span></label><input type="checkbox" id="subs_free"></div>
  <div class="row"><label>{{S_SUBS_POS}}<span class="sub" id="subspos_sub">{{S_SUBS_POS_SCHEME_SUB}}</span></label>
   <input type="hidden" id="subtitles_position">
   <div id="subs_scheme_slot"></div></div>
  <div class="row" id="subsmon_row" style="display:none"><label>{{S_SUBS_MON}}<span class="sub">{{S_SUBS_MON_SUB}}</span></label>
   <select id="subtitles_monitor"></select></div>
 </div>
 <div class="card">
  <div class="row"><label>{{S_SUBS_SAVE}}<span class="sub">{{S_SUBS_SAVE_SUB}}</span></label><input type="checkbox" id="subtitles_save"></div>
  <div class="row"><label>{{S_SUBS_FOLDER}}<span class="sub"><span class="code">transcripts\</span></span></label>
   <button type="button" class="mini" id="subs_folder">{{S_OPEN_FOLDER}}</button></div>
 </div>
</div>

<div class="page" role="tabpanel" aria-hidden="true" id="p-meetings">
 <div class="stalerts" id="meet_notice"></div>
 <div id="meet_home">
  <div class="mttop"><div><label class="blklbl">{{S_NAV_MEET}}</label><div class="hint">{{S_MEET_HINT}}</div></div>
   <label class="srchbox histfind" id="meet_findbox" style="display:none"><svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><circle cx="10.5" cy="10.5" r="6.5"/><line x1="15.5" y1="15.5" x2="21" y2="21"/></svg><input type="text" id="meet_find" placeholder="{{S_MEET_FIND}}" autocomplete="off"><button type="button" class="clearx" id="meet_find_clear" tabindex="-1" style="display:none">✕</button></label></div>
  <div class="mtcards" id="meet_list"></div>
  <div class="card" id="meet_set">
   <label class="blklbl">{{S_MEET_SUM}}</label>
   <div class="row"><label>{{S_MEET_AUTO}}<span class="sub">{{S_MEET_AUTO_SUB}}</span></label><input type="checkbox" id="meeting_auto"></div>
   <div class="row noline"><label>{{S_MEET_LANG}}</label>
    <select id="meeting_language">
     <option value="de">Deutsch</option><option value="en">English</option>
     <option value="es">Español</option><option value="fr">Français</option>
     <option value="it">Italiano</option><option value="pl">Polski</option>
     <option value="uk">Українська</option><option value="ru">Русский</option>
    </select></div>
   <div id="meet_who" style="display:none"></div>
  </div>
 </div>
 <div id="meet_open" style="display:none"></div>
</div>

<div class="page" role="tabpanel" aria-hidden="true" id="p-system">
 <div class="card">
  <div class="grp">
   <div class="row"><label>{{S_UILANG}}</label>
    <select id="ui_language">
     <option value="auto">{{S_AUTO}}</option>
     <option value="de">Deutsch</option>
     <option value="en">English</option>
     <option value="es">Español</option>
     <option value="fr">Français</option>
     <option value="it">Italiano</option>
     <option value="pl">Polski</option>
     <option value="uk">Українська</option>
     <option value="ru">Русский</option>
    </select></div>
   <div class="row dsrow"><label>{{S_SKIN}}<span class="sub">{{S_SKIN_SUB}}</span></label>
    <select id="skin" hidden>
     <option value="editor">{{S_THEME_EDITOR}}</option>
     <option value="fluent">{{S_SKIN_FLUENT}}</option>
     <option value="studio">{{S_SKIN_STUDIO}}</option>
     <option value="soft">{{S_SKIN_SOFT}}</option>
     <option value="paper">{{S_SKIN_PAPER}}</option>
     <option value="neon">{{S_THEME_NEON}}</option>
     <option value="terminal">{{S_SKIN_TERMINAL}}</option>
    </select>
    <div class="stlays" id="skin_cards" role="radiogroup" aria-label="{{S_SKIN}}"></div></div>
   <div class="row" id="colour_row"><label>{{S_THEME}}<span class="sub">{{S_THEME_SUB}}</span></label>
    <span class="swatches" id="theme_swatches"></span>
    <select id="theme">
     <option value="green">{{S_THEME_GREEN}}</option>
     <option value="amber">{{S_THEME_AMBER}}</option>
     <option value="blue">{{S_THEME_BLUE}}</option>
     <option value="pink">{{S_THEME_PINK}}</option>
    </select></div>
  </div>
  <div class="grp">
   <div class="row"><label>{{S_AUTORUN}}<span class="sub">{{S_AUTORUN_SUB}}</span></label><input type="checkbox" id="autorun"></div>
   <div class="row"><label>{{S_UPD_AUTO}}<span class="sub">{{S_SUB_UPD}}</span></label><input type="checkbox" id="check_updates"></div>
   <div class="row"><label>{{S_UPD}}</label>
    <button class="mini pri eq" id="upd_check">{{S_UPD_CHECK}}</button></div>
   <div id="upd_out" style="font-size:12px;color:var(--amber)"></div>
  </div>
  <div class="grp">
   <div class="row"><label>{{S_LOG}}<span class="sub">{{S_LOG_SUB}}</span></label>
    <button class="mini eq" id="log_open">{{S_LOG_OPEN}}</button></div>
   <div class="row"><label>{{S_RELOAD_CFG}}<span class="sub">{{S_RELOAD_CFG_SUB}}</span></label>
    <button class="mini eq" id="cfg_reload">{{S_RELOAD_CFG_BTN}}</button></div>
   <div class="row"><label>{{S_RESET_ALL}}<span class="sub">{{S_RESET_ALL_SUB}}</span></label>
    <button class="mini danger eq" id="cfg_reset">{{S_RESET_ALL_BTN}}</button></div>
  </div>
 </div>
 <div class="card" id="stt_srv_card">
  <label class="blklbl">{{S_STT_SRV}}</label>
  <div class="hint">{{S_STT_SRV_HINT}}</div>
  <div class="srccard" id="srv_local">
   <h3 class="srchead"><input type="radio" name="srvsrc" class="srvpick" id="pick_srv_local">{{S_SRV_LOCAL}}</h3>
   <div class="sum" id="srv_local_sum"></div>
   <div class="acts"><button type="button" class="mini" id="srv_local_edit">{{S_PROF_EDIT}}</button></div>
  </div>
  <div class="srccard" id="srv_remote">
   <h3 class="srchead"><input type="radio" name="srvsrc" class="srvpick" id="pick_srv_remote">{{S_SRV_REMOTE}}</h3>
   <div class="hint">{{S_SRV_REMOTE_HINT}}</div>
   <div class="sum" id="srv_remote_sum"></div>
   <div class="note warn" id="remote_warn"></div>
   <div class="acts"><button type="button" class="mini" id="srv_test">{{S_API_TEST}}</button><button type="button" class="mini" id="srv_remote_edit">{{S_PROF_EDIT}}</button></div>
  </div>
  <div hidden>
   <select id="threads"><option value="1">1</option><option value="2">2</option><option value="4">4</option><option value="6">6</option><option value="8">8</option><option value="12">12</option><option value="16">16</option></select>
   <input type="checkbox" id="server_autostart">
   <input type="text" id="server_port">
   <input type="text" id="server_url">
  </div>
 </div>
</div>

<div class="page" role="tabpanel" aria-hidden="true" id="p-stats">
 <div class="card stattop">
  <label class="blklbl">{{S_STATS_SUMMARY}}</label>
  <div class="sthero stathero" id="stats_hero" style="display:none">
   <i class="led"></i>
   <div class="sthtxt"><div class="sthbig">{{S_STATS_EMPTY_TITLE}}</div><div class="sthsub">{{S_STATS_EMPTY_SUB}}</div></div>
   <div class="stkeys"><span class="stcombo" id="stats_combo"></span></div>
  </div>
  <div class="statper" id="stats_per">
   <div class="statchips" id="stats_chips" role="radiogroup" aria-label="{{S_STATS_PERIOD}}">
    <button type="button" class="cmdchip appchip statchip" role="radio" aria-checked="false" data-v="w">{{S_STATS_PW}}</button><button type="button" class="cmdchip appchip statchip on" role="radio" aria-checked="true" data-v="m">{{S_STATS_PM}}</button><button type="button" class="cmdchip appchip statchip" role="radio" aria-checked="false" data-v="q">{{S_STATS_PQ}}</button><button type="button" class="cmdchip appchip statchip" role="radio" aria-checked="false" data-v="h">{{S_STATS_PH}}</button><button type="button" class="cmdchip appchip statchip" role="radio" aria-checked="false" data-v="y">{{S_STATS_PY}}</button><button type="button" class="cmdchip appchip statchip" role="radio" aria-checked="false" data-v="all">{{S_STATS_PALL}}</button><button type="button" class="cmdchip appchip statchip" role="radio" aria-checked="false" data-v="custom">{{S_STATS_PCUSTOM}}</button>
   </div>
   <span class="statrange" id="stats_range"></span>
   <div class="row noline statdaterow" id="stats_daterow" style="display:none"><label for="stats_from">{{S_STATS_FROM}}</label><button type="button" class="statdate" id="stats_from" aria-haspopup="dialog" aria-expanded="false"><span></span><svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="3.5" y="5" width="17" height="15.5" rx="1.5"/><path d="M3.5 10h17"/><path d="M8 3v4"/><path d="M16 3v4"/></svg></button><label for="stats_to">{{S_STATS_TO}}</label><button type="button" class="statdate" id="stats_to" aria-haspopup="dialog" aria-expanded="false"><span></span><svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="3.5" y="5" width="17" height="15.5" rx="1.5"/><path d="M3.5 10h17"/><path d="M8 3v4"/><path d="M16 3v4"/></svg></button></div>
  </div>
  <div class="stgrid statthree">
   <div class="stcard statfcard"><div class="sthead"><span class="stcap">{{S_STATS_F_COUNT}}</span></div><b class="statnum" id="stats_count">0</b><div class="stunder statu" id="stats_count_u"></div></div>
   <div class="stcard statfcard"><div class="sthead"><span class="stcap">{{S_STATS_F_WORDS}}</span></div><b class="statnum" id="stats_words">0</b><div class="stunder statu" id="stats_words_u"></div></div>
   <div class="stcard statfcard"><div class="sthead"><span class="stcap">{{S_STATS_F_SPEECH}}</span></div><b class="statnum" id="stats_speech">0</b><div class="stunder statu" id="stats_speech_u"></div></div>
  </div>
  <div class="stcard statfcard statsaved">
   <div class="sthead"><span class="stcap">{{S_STATS_F_SAVED}}</span></div>
   <div class="statsavedv"><b class="statnum" id="stats_saved"></b><span class="stunder statu" id="stats_saved_u"></span></div>
   <div class="row noline statwpm"><label for="stats_typing_wpm">{{S_STATS_WPM_LBL}}<span class="sub">{{S_STATS_WPM_SUB}}</span></label><span class="val" id="stats_wpm_v"></span><input type="range" id="stats_typing_wpm" min="10" max="150" step="5" value="40"></div>
  </div>
 </div>
 <div class="card" id="stats_days"><label class="blklbl" id="stats_days_lbl">{{S_STATS_BYDAY}}</label><div class="hint" id="stats_days_hint">{{S_STATS_BYDAY_HINT}}</div><div class="statchart" id="stats_chart"></div></div>
 <div class="card" id="stats_langs"><label class="blklbl">{{S_STATS_LANGS}}</label><div class="hint">{{S_STATS_LANGS_HINT}}</div><div class="statrows" id="stats_langs_rows"></div></div>
 <div class="card" id="stats_apps"><label class="blklbl">{{S_STATS_APPS}}</label><div class="hint">{{S_STATS_APPS_HINT}}</div><div class="statrows" id="stats_apps_rows"></div></div>
 <div class="card" id="stats_speed"><label class="blklbl">{{S_STATS_SPEED}}</label><div class="hint">{{S_STATS_SPEED_HINT}}</div><div class="statrows speed" id="stats_speed_rows"></div></div>
 <div class="card" id="stats_subs">
  <label class="blklbl">{{S_STATS_SUBS}}</label>
  <div class="stgrid stattwo">
   <div class="stcard statfcard"><div class="sthead"><span class="stcap">{{S_STATS_LISTENED}}</span></div><b class="statnum" id="stats_listen"></b></div>
   <div class="stcard statfcard"><div class="sthead"><span class="stcap">{{S_STATS_TRANSLATED}}</span></div><b class="statnum" id="stats_tr"></b><div class="stunder statu" id="stats_tr_u"></div></div>
  </div>
  <div class="hint statpairs" id="stats_pairs_hint">{{S_STATS_PAIRS_HINT}}</div>
  <div class="statrows pairs" id="stats_pairs"></div>
 </div>
 <div class="card statfoot"><div class="blkhead"><div><div class="hint">{{S_STATS_PRIVACY}}</div></div><button type="button" class="mini danger" id="stats_reset">{{S_STATS_RESET}}</button></div></div>
</div>

<div class="page about" role="tabpanel" aria-hidden="true" id="p-about">
 <div class="card">
  <p style="font-size:15px;letter-spacing:2px"><b>{{APP}}</b> <span id="ver2"></span></p>
  {{S_ABOUT_HTML}}
 </div>
 <div class="card">
  <p class="wh">{{S_ABOUT_DEPS}}</p>
  <div class="hint">{{S_ABOUT_DEPS_HINT}}</div>
  <div id="deps"></div>
 </div>
</div>

<div class="page about" role="tabpanel" aria-hidden="true" id="p-help">
 <button type="button" class="iconbtn helpwide" id="help_wide" style="display:none"></button>
 <div class="helpwrap">
  <div class="card helpbody" id="helpbody">{{S_HELP_HTML}}</div>
  <nav class="helptoc" id="helptoc" aria-label="{{S_HELP_TOC}}"><div class="toch">{{S_HELP_TOC}}</div></nav>
 </div>
</div>

<div class="page about" role="tabpanel" aria-hidden="true" id="p-contacts">
 <div class="card">
  <label class="blklbl">{{S_CONTACT_TITLE}}</label>
  <div class="hint">{{S_CONTACT_HINT}}</div>
  <div class="cards" id="contact_cards">
   <div class="scard ccard">
    <span class="k">{{S_CONTACT_MAIL}}</span>
    <span class="cwhy">{{S_CONTACT_MAIL_WHY}}</span>
    <div class="caddr"><span class="v cval" id="contact_mail"></span><button type="button" class="iconbtn ccopy" id="mail_copy" title="{{S_CONTACT_COPY}}" aria-label="{{S_CONTACT_COPY}}"></button></div>
    <button type="button" class="mini pri cmain" id="mail_write">{{S_CONTACT_WRITE}}</button>
   </div>
   <div class="scard ccard">
    <span class="k">{{S_CONTACT_REPO}}</span>
    <span class="cwhy">{{S_CONTACT_REPO_WHY}}</span>
    <div class="caddr"><span class="v cval" id="contact_repo"></span></div>
    <button type="button" class="mini pri cmain" id="repo_open">{{S_CONTACT_OPEN}}</button>
   </div>
   <div class="scard ccard">
    <span class="k">{{S_CONTACT_ISSUES}}</span>
    <span class="cwhy">{{S_CONTACT_ISSUES_WHY}}</span>
    <div class="caddr"><span class="v cval" id="contact_issues"></span></div>
    <button type="button" class="mini pri cmain" id="issues_open">{{S_CONTACT_REPORT}}</button>
   </div>
  </div>
 </div>
</div>
</div>
</div>

<div class="statusbar" id="statusbar">
 <span class="led" id="st_led"></span>
 <span id="st_main">—</span>
 <span class="stsaved" id="st_saved"></span>
 <span class="ver">v<span id="ver"></span></span>
</div>

<div class="wiz" id="wiz">
 <div class="wizhead" id="wizhead">
  <div class="logo"><svg viewBox="0 0 64 64">
   <rect x="2" y="2" width="60" height="60" rx="12" fill="var(--panel)" stroke="var(--line)" stroke-width="2"/>
   <g class="mk mic" stroke="var(--hi)" stroke-width="4" fill="none" stroke-linecap="round">
    <rect x="26" y="12" width="12" height="20" rx="6" fill="var(--hi)"/>
    <path d="M19 27a13 13 0 0 0 26 0"/>
    <line x1="32" y1="40" x2="32" y2="46"/>
    <line x1="24" y1="49" x2="40" y2="49"/>
   </g>
   <g class="mk face" fill="none" stroke-linecap="round">
    <circle cx="32" cy="35" r="19" fill="var(--on)" stroke="var(--selbg)" stroke-width="3"/>
    <path d="M19 19l4 8M45 19l-4 8" stroke="var(--selbg)" stroke-width="3.5"/>
    <circle cx="26" cy="33" r="2.8" fill="var(--hi)"/>
    <circle cx="38" cy="33" r="2.8" fill="var(--hi)"/>
    <path d="M28 41q4 3.4 8 0" stroke="var(--hi)" stroke-width="3"/>
   </g>
   <g stroke="var(--hi)" stroke-width="2.5" fill="none" stroke-linecap="round">
    <path class="wave" d="M13 20a17 17 0 0 0 0 14" style="animation-delay:.2s"/>
    <path class="wave" d="M51 20a17 17 0 0 1 0 14" style="animation-delay:.6s"/>
   </g>
  </svg></div>
  <h2>{{APP}}</h2>
  <div class="capbtns">
   <button class="cap" onclick="appMin()">&#9472;</button>
   <button class="cap close" onclick="appClose()">&#10005;</button>
  </div>
 </div>
 <div class="wizbody" id="wizbody">
  <div class="wizstep on" id="wz0">
   <div class="wizh">{{S_WIZ_HELLO}}</div>
   <div class="wiztext">{{S_WIZ_HELLO_TEXT}}</div>
   <div class="wizrow"><label for="wiz_lang">{{S_RECLANG}}</label>
    <select id="wiz_lang">
     <option value="de">Deutsch</option><option value="en">English</option>
     <option value="es">Español</option><option value="fr">Français</option>
     <option value="it">Italiano</option><option value="pl">Polski</option>
     <option value="uk">Українська</option><option value="ru">Русский</option>
     <option value="auto">{{S_RECAUTO}}</option>
    </select></div>
   <div class="wiztext">{{S_WIZ_MODEL_TEXT}}</div>
   <div class="wizplan" id="wiz_plan"><div class="wizmname" id="wiz_mname"></div><div class="wiztext" id="wiz_mdesc"></div><div class="wizout" id="wiz_mpick"></div></div>
   <div class="wizrow" id="wiz_dlrow" style="display:none"><span class="wizbar"><i id="wiz_dlbar"></i></span><span class="mpct" id="wiz_dlpct"></span></div>
   <div class="wizrow"><span class="wizout" id="wiz_dlout"></span>
    <button type="button" class="btn" id="wiz_retry" style="display:none">{{S_WIZ_RETRY}}</button>
    <button type="button" class="btn ghost" id="wiz_dl_skip" style="display:none">{{S_WIZ_SKIP_DL}}</button></div>
   <div class="wiztext" id="wiz_skipnote" style="display:none">{{S_WIZ_SKIP_NOTE}}</div>
   <div class="wizrow" id="wiz_uirow" style="display:none"><label for="wiz_ui">{{S_UILANG}}</label>
    <select id="wiz_ui">
     <option value="auto">{{S_AUTO}}</option>
     <option value="en">English</option>
     <option value="ru">Русский</option>
     <option value="uk">Українська</option>
     <option value="de">Deutsch</option>
     <option value="fr">Français</option>
     <option value="es">Español</option>
     <option value="it">Italiano</option>
     <option value="pl">Polski</option>
    </select></div>
   <div class="wiztext">{{S_WIZ_LATER}}</div>
  </div>
  <div class="wizstep" id="wz1">
   <div class="wizh">{{S_WIZ_T_TRY}}</div>
   <div class="wiztext">{{S_WIZ_INPUT_TEXT}}</div>
   <div class="wizrow"><label>{{S_HOTKEY}}</label>
    <button type="button" class="wizkey" id="wiz_hot" title="{{S_CHANGE}}">—</button></div>
   <div class="wizrow"><label for="wiz_mic">{{S_MIC}}</label><select id="wiz_mic"></select></div>
   <div class="wizrow"><span class="wizlvl" id="wiz_micbar"><i></i><i></i><i></i><i></i><i></i><i></i><i></i></span><span class="wizout" id="wiz_michint"></span></div>
   <div class="wiztext" id="wiz_trytext"></div>
   <textarea class="wiztry" id="wiz_try" placeholder="{{S_WIZ_TRY_PH}}"></textarea>
   <div class="wizout" id="wiz_tryout"></div>
  </div>
  <div class="wizstep" id="wz2">
   <div class="wizbig">&#10003;</div>
   <div class="wizh">{{S_WIZ_T_DONE}}</div>
   <div class="wiztext">{{S_WIZ_DONE_TEXT}}</div>
   <div class="wiztext" id="wiz_donedl" style="display:none">{{S_WIZ_DONE_DL}}</div>
   <div class="row" style="max-width:430px"><label class="lbl" for="wiz_auto">{{S_AUTORUN}}<span class="sub">{{S_AUTORUN_SUB}}</span></label><input type="checkbox" id="wiz_auto"></div>
  </div>
 </div>
 <div class="wizfoot">
  <span class="wizdots" id="wizdots"></span>
  <button type="button" class="btn ghost" id="wiz_skip">{{S_WIZ_SKIP}}</button>
  <span class="wizgap"></span>
  <button type="button" class="btn ghost" id="wiz_back">{{S_WIZ_BACK}}</button>
  <button type="button" class="btn" id="wiz_next">{{S_WIZ_NEXT}}</button>
 </div>
</div>



<script>
window.onerror = function(m, s, l, c){ if(window.appJSError) appJSError(String(m) + " @line " + l + ":" + c); };
const CFG = {{CFG}};
const bools = ["beep","auto_enter","restore_clipboard","overlay","overlay_text","type_mode","silence_stop","server_autostart","check_updates","history"];
const texts = ["history_skip","post_api_model"];
let exeStored = CFG.server_exe || "";
let remoteURL = (CFG.server_url || "").trim();
let sttSource = CFG.stt_source === "remote" ? "remote" : "local";
let srvSyncing = false;
let postSyncing = false;
let srvChecked = "";
let whisperNow = false;
let postURL = (CFG.post_api_url || "").trim();
let postEnabled = CFG.post_enabled !== false;
let postSource = CFG.post_source === "api" ? "api" : "local";
const nums  = ["threads","min_record_ms","max_record_seconds","silence_stop_ms","translate_ask_seconds","server_port","paste_delay_ms","history_max","post_api_timeout_s"];
const sels  = ["ui_language","language","sound_theme","translate_target","translate_ask","hotkey_mode","theme","skin"];
const trAll = ["de","en","es","fr","it","pl","uk","ru"];
const L = {{L_JSON}};
const I_DL = '<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><path d="M12 3v12"/><path d="M6 11l6 6 6-6"/><path d="M4 21h16"/></svg>';
const I_EJECT = '<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><path d="M12 4l7 9H5z"/><path d="M5 19h14"/></svg>';
const I_COPY = '<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="9" y="9" width="12" height="12"/><path d="M5 15V4a1 1 0 0 1 1-1h9"/></svg>';
const I_PASTE = '<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 3v12"/><path d="M7 11l5 5 5-5"/><path d="M4 21h16"/></svg>';
const I_CAL_PREV = '<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M15 5l-7 7 7 7"/></svg>';
const I_CAL_NEXT = '<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M9 5l7 7-7 7"/></svg>';
const I_REFRESH = '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><path d="M20 11a8 8 0 1 0-.6 4"/><path d="M20 4v7h-7"/></svg>';
const I_FIND = '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><circle cx="10.5" cy="10.5" r="6.5"/><line x1="15.5" y1="15.5" x2="21" y2="21"/></svg>';

let profiles = (CFG.profiles || []).map(p=>Object.assign({}, p));
let activeProfiles = (CFG.active_profiles || []).slice();
let translateDefault = !!CFG.translate_default;
let translateHotkey = CFG.translate_hotkey || "";
let langKeys = Object.assign({}, CFG.lang_hotkeys || {});
let subsKey = CFG.subtitles_hotkey || "";
let subsSave = CFG.subtitles_save !== false;
let subsRunning = false;
let subsTr = null;
let subsBoxReset = false;
let expandedID = null;
let captureFor = null;

function esc(s){ const d=document.createElement("span"); d.textContent=s||""; return d.innerHTML.replace(/"/g,"&quot;").replace(/'/g,"&#39;"); }
async function toggleMax(){
  const max = await appMaxRestore();
  paintMaxButton(max);
}
function paintMaxButton(max){
  const b = document.getElementById("cap_max");
  if(!b) return;
  b.innerHTML = max ? "&#10064;" : "&#9744;";
  b.title = max ? L.wndrestore : L.wndmax;
}
function initWindowButtons(){
  document.querySelectorAll(".rsz").forEach(strip=>{
    strip.addEventListener("mousedown", e=>{
      if(e.button === 0) appResizeEdge(Number(strip.dataset.edge));
    });
  });
  if(window.appMaximized) appMaximized().then(paintMaxButton);
}
const THEMES = {{THEME_LIST}};
function lookKey(skin, colour){
  return THEMES[skin + ":" + colour] ? skin + ":" + colour : skin;
}
function putThemeVars(style, vars){
  (vars || "").split(";").forEach(part=>{
    const at = part.indexOf(":");
    if(at > 0) style.setProperty(part.slice(0, at).trim(), part.slice(at + 1));
  });
}
function applyThemeVars(id){
  const p = THEMES[id] || THEMES["terminal:green"];
  if(!p) return;
  putThemeVars(document.documentElement.style, p.vars);
  document.documentElement.dataset.skin = p.skin || id;
}
const SKIN_THUMB = '<span class="dt-side"><i></i><i class="on"></i><i></i></span><span class="dt-main"><span class="dt-title"></span><span class="dt-card"><b class="dt-aa">Aa</b><span class="dt-sw"></span><span class="dt-btn"></span></span></span><span class="dt-scan"></span>';
function buildSkinCards(){
  const skin = document.getElementById("skin");
  const box = document.getElementById("skin_cards");
  if(!skin || !box) return;
  box.innerHTML = "";
  let longest = 0;
  [...skin.options].forEach(o=>{
    const card = document.createElement("label");
    card.className = "stlay";
    card.dataset.v = o.value;
    const pick = document.createElement("input");
    pick.type = "radio";
    pick.name = "skin_pick";
    pick.value = o.value;
    pick.setAttribute("aria-label", o.textContent);
    const thumb = document.createElement("span");
    thumb.className = "dthumb";
    thumb.dataset.skin = o.value;
    thumb.setAttribute("aria-hidden", "true");
    thumb.innerHTML = SKIN_THUMB;
    const name = document.createElement("span");
    name.className = "dname";
    name.textContent = o.textContent;
    longest = Math.max(longest, [...o.textContent].length);
    card.append(pick, thumb, name);
    box.appendChild(card);
  });
  box.style.setProperty("--dmin", "calc(" + longest + "ch + 10px)");
  box.style.setProperty("--dcount", String(skin.options.length));
  box.addEventListener("change", e=>{
    e.stopPropagation();
    if(e.target.name !== "skin_pick" || !e.target.checked) return;
    skin.value = e.target.value;
    skin.dispatchEvent(new Event("change", {bubbles: true}));
  });
  box.addEventListener("keydown", e=>{
    if(e.target.name !== "skin_pick") return;
    const picks = [...box.querySelectorAll("input[name=skin_pick]")];
    const at = picks.indexOf(e.target);
    const step = {ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1}[e.key];
    if(step){
      e.preventDefault();
      const next = picks[(at + step + picks.length) % picks.length];
      next.focus();
      next.click();
    } else if(e.key === "Enter" || e.key === " "){
      e.preventDefault();
      e.target.click();
    }
  });
}
function paintSkinCards(){
  const skin = document.getElementById("skin");
  const colour = document.getElementById("theme");
  const box = document.getElementById("skin_cards");
  if(!skin || !box) return;
  box.querySelectorAll(".stlay").forEach(card=>{
    const on = card.dataset.v === skin.value;
    card.classList.toggle("on", on);
    card.querySelector("input").checked = on;
  });
  box.querySelectorAll(".dthumb").forEach(t=>{
    const p = THEMES[lookKey(t.dataset.skin, colour ? colour.value : "")] || THEMES[t.dataset.skin + ":green"];
    if(p) putThemeVars(t.style, p.vars);
  });
}
function paintLook(){
  const skin = document.getElementById("skin");
  const colour = document.getElementById("theme");
  const row = document.getElementById("colour_row");
  const box = document.getElementById("theme_swatches");
  if(!skin || !colour) return;
  const ownColours = !THEMES[skin.value + ":" + colour.value] && !THEMES[skin.value + ":green"];
  if(row) row.style.display = ownColours ? "none" : "";
  applyThemeVars(lookKey(skin.value, colour.value));
  paintSkinCards();
  if(box) box.querySelectorAll(".swatch").forEach(b=>b.classList.toggle("on", b.dataset.theme === colour.value));
  setTimeout(equalizeEq, 0);
}
function initTheme(){
  const skin = document.getElementById("skin");
  const colour = document.getElementById("theme");
  const box = document.getElementById("theme_swatches");
  if(!skin || !colour || !box) return;
  box.innerHTML = "";
  [...colour.options].forEach(o=>{
    const id = o.value;
    const look = THEMES["terminal:" + id];
    if(!look) return;
    const b = document.createElement("button");
    b.type = "button";
    b.className = "swatch" + (id === colour.value ? " on" : "");
    b.dataset.theme = id;
    b.title = o.textContent;
    const i = document.createElement("i");
    i.style.background = look.accent;
    b.appendChild(i);
    b.onclick = ()=>{ colour.value = id; colour.dispatchEvent(new Event("change", {bubbles:true})); };
    box.appendChild(b);
  });
  buildSkinCards();
  skin.addEventListener("change", paintLook);
  colour.addEventListener("change", paintLook);
  paintLook();
}
function srvExeDefault(){
  return CFG.server_exe_default || "whisper-server.exe";
}
function srvExeShown(){
  const stored = (exeStored || "").trim();
  return !stored || stored === srvExeDefault() ? "" : stored;
}
function srvSumLine(box, k, v, off){
  const r = document.createElement("div");
  r.className = "sumrow";
  const a = document.createElement("span");
  a.className = "sumk";
  a.textContent = k;
  const b = document.createElement("span");
  b.className = "sumv" + (off ? " off" : "");
  b.textContent = v;
  r.appendChild(a); r.appendChild(b);
  box.appendChild(r);
}
function renderSrvCards(){
  const localSum = document.getElementById("srv_local_sum");
  const remoteSum = document.getElementById("srv_remote_sum");
  if(!localSum || !remoteSum) return;
  const remote = sttSource === "remote";
  const auto = document.getElementById("server_autostart").checked;
  const exe = srvExeShown();
  localSum.innerHTML = "";
  srvSumLine(localSum, L.srvkthreads, document.getElementById("threads").value);
  srvSumLine(localSum, L.srvkauto, auto ? L.srvon : L.srvoff, !auto);
  srvSumLine(localSum, L.srvkport, document.getElementById("server_port").value);
  srvSumLine(localSum, L.srvkfile, exe || L.srvnear, !exe);
  remoteSum.innerHTML = "";
  srvSumLine(remoteSum, L.srvkaddr, remote ? remoteURL : L.srvnoaddr, !remote);
  srvSumLine(remoteSum, L.srvkcheck, srvChecked || L.srvnocheck, !srvChecked);
  const note = document.getElementById("remote_warn");
  if(note){
    if(remote && !remoteURL) note.textContent = whisperNow ? L.srvwarnnow : L.srvwarnlater;
    else note.textContent = remote ? L.remotewarn : "";
    note.classList.toggle("bad", remote && !remoteURL && whisperNow);
  }
  srvSyncing = true;
  [["srv_local", "pick_srv_local", !remote], ["srv_remote", "pick_srv_remote", remote]].forEach(pair=>{
    const card = document.getElementById(pair[0]);
    if(card){
      card.classList.toggle("on", pair[2]);
      card.classList.toggle("idle", !pair[2]);
    }
    const sw = document.getElementById(pair[1]);
    if(sw) sw.checked = pair[2];
  });
  srvSyncing = false;
  const test = document.getElementById("srv_test");
  if(test) test.disabled = !remoteURL;
  const edit = document.getElementById("srv_remote_edit");
  if(edit) edit.textContent = remoteURL ? L.profedit : L.apisetup;
}
async function editSrvLocal(){
  const threadsEl = document.getElementById("threads");
  const autoEl = document.getElementById("server_autostart");
  const portEl = document.getElementById("server_port");
  const threads = document.createElement("select");
  [...threadsEl.options].forEach(o=>{
    const c = document.createElement("option");
    c.value = o.value; c.textContent = o.textContent;
    threads.appendChild(c);
  });
  threads.value = threadsEl.value;
  threads.style.minWidth = "86px";
  const auto = document.createElement("input");
  auto.type = "checkbox"; auto.checked = autoEl.checked;
  const port = document.createElement("input");
  port.type = "text"; port.value = portEl.value;
  port.style.flex = "0 0 86px"; port.style.width = "86px";
  const exe = document.createElement("input");
  exe.type = "text";
  exe.value = srvExeShown() || (CFG.server_exe_path_default || srvExeDefault());
  const ok = await formModal(L.fmsave, body=>{
    body.appendChild(fmRow(threads, L.threads, L.threadssub));
    body.appendChild(fmRow(auto, L.srvautostart, L.srvautostartsub));
    body.appendChild(fmRow(port, L.srvport, L.srvportsub));
    const sep = document.createElement("div");
    sep.className = "fmsep";
    body.appendChild(sep);
    const field = document.createElement("div");
    field.className = "fmfield";
    const lbl = document.createElement("label");
    lbl.textContent = L.serverexe;
    const sub = document.createElement("span");
    sub.className = "sub";
    sub.textContent = L.serverexesub;
    field.appendChild(lbl); field.appendChild(sub); field.appendChild(clearWrap(exe));
    body.appendChild(field);
  }, null, L.srvlocaldlg, false);
  if(!ok) return;
  const typed = exe.value.trim();
  const def = CFG.server_exe_path_default || srvExeDefault();
  if(typed && typed !== def && typed !== exeStored && !await askConfirm(L.exewarn, L.exeedit, null, L.mtexe)) return;
  threadsEl.value = threads.value;
  autoEl.checked = auto.checked;
  portEl.value = String(parseInt(port.value) || CFG.server_port || 8910);
  exeStored = !typed || typed === def ? srvExeDefault() : typed;
  renderSrvCards();
  doSave();
}
async function editSrvRemote(){
  const url = document.createElement("input");
  url.type = "text"; url.value = remoteURL; url.placeholder = "http://192.168.1.50:8080";
  const ok = await formModal(L.fmsave, body=>{
    const field = document.createElement("div");
    field.className = "fmfield";
    const lbl = document.createElement("label");
    lbl.textContent = L.srvaddr;
    const sub = document.createElement("span");
    sub.className = "sub";
    sub.textContent = L.srvaddrsub;
    field.appendChild(lbl); field.appendChild(sub); field.appendChild(clearWrap(url));
    body.appendChild(field);
    const sep = document.createElement("div");
    sep.className = "fmsep";
    body.appendChild(sep);
    const note = document.createElement("div");
    note.className = "note warn";
    note.textContent = L.remotewarn;
    body.appendChild(note);
  }, null, L.mtremote, false);
  if(!ok) return;
  const fresh = url.value.trim();
  if(fresh === remoteURL) return;
  if(fresh && !await askConfirm(L.remoteask.replace("%s", fresh), null, null, L.mtremote)) return;
  remoteURL = fresh;
  srvChecked = "";
  document.getElementById("server_url").value = fresh;
  renderSrvCards();
  doSave();
}
function pickSrvSource(remote){
  const want = remote ? "remote" : "local";
  if(sttSource === want) return;
  sttSource = want;
  srvChecked = "";
  renderSrvCards();
  doSave();
}
const DEPS = [
  ["whisper.cpp", "whisper", "MIT", "https://github.com/ggerganov/whisper.cpp"],
  ["llama.cpp", "llama", "MIT", "https://github.com/ggml-org/llama.cpp"],
  ["Vulkan-Loader", "vulkan", "Apache-2.0", "https://github.com/KhronosGroup/Vulkan-Loader"],
  ["bergamot-translator", "bergamot", "MPL-2.0", "https://github.com/browsermt/bergamot-translator"],
  ["sherpa-onnx", "sherpa", "Apache-2.0", "https://github.com/k2-fsa/sherpa-onnx"],
  ["ggml", "ggml", "MIT", "https://github.com/ggml-org/ggml"],
  ["ONNX Runtime", "onnx", "MIT", "https://github.com/microsoft/onnxruntime"],
  ["go-webview2", "webview", "MIT", "https://github.com/jchv/go-webview2"],
  ["WebView2 Runtime", "wv2rt", "Microsoft", "https://developer.microsoft.com/microsoft-edge/webview2/"],
  ["malgo", "malgo", "Unlicense", "https://github.com/gen2brain/malgo"],
  ["miniaudio", "miniaudio", "MIT-0", "https://github.com/mackron/miniaudio"],
  ["gorilla/websocket", "ws", "BSD-2", "https://github.com/gorilla/websocket"],
  ["golang.org/x/sys", "xsys", "BSD-3", "https://github.com/golang/sys"],
  ["go-winloader", "winloader", "MIT", "https://github.com/jchv/go-winloader"],
  ["IBM Plex Mono", "plex", "OFL-1.1", "https://github.com/IBM/plex"],
  ["Hugging Face", "hf", "", "https://huggingface.co/"],
];
function renderDeps(){
  const box = document.getElementById("deps");
  if(!box || box.dataset.done) return;
  box.dataset.done = "1";
  DEPS.forEach(dep=>{
    const row = document.createElement("div");
    row.className = "deprow";
    const head = document.createElement("div");
    head.className = "dphead";
    const name = document.createElement("span");
    name.className = "dn";
    name.textContent = dep[0];
    const lic = document.createElement("span");
    lic.className = "dl";
    lic.textContent = dep[2];
    head.appendChild(name);
    if(dep[2]) head.appendChild(lic);
    const what = document.createElement("div");
    what.className = "dw";
    what.textContent = L["dep" + dep[1]] || "";
    const url = document.createElement("span");
    url.className = "du";
    url.textContent = dep[3].replace(/^https?:\/\//, "").replace(/\/$/, "");
    url.onclick = ()=>appDepLink(dep[3]);
    row.appendChild(head); row.appendChild(what); row.appendChild(url);
    box.appendChild(row);
  });
}
function breakAddress(el, text){
  if(!el) return;
  el.textContent = "";
  text.split(/(?=@)|(?<=\/)/).forEach((part, i)=>{
    if(i) el.appendChild(document.createElement("wbr"));
    el.appendChild(document.createTextNode(part));
  });
}
function initContacts(){
  const mail = document.getElementById("contact_mail");
  if(!mail) return;
  const repoUrl = (CFG._repo || "").replace(/^https?:\/\//, "");
  breakAddress(mail, CFG._mail || "");
  breakAddress(document.getElementById("contact_repo"), repoUrl);
  breakAddress(document.getElementById("contact_issues"), repoUrl + "/issues");
  const wbtn = document.getElementById("mail_write");
  if(wbtn) wbtn.onclick = ()=>appMailLink();
  const copy = document.getElementById("mail_copy");
  if(copy){
    copy.innerHTML = I_COPY;
    copy.onclick = async ()=>{
      const r = JSON.parse(await appMailCopy());
      toast(r.message, r.severity);
    };
  }
  const rbtn = document.getElementById("repo_open");
  if(rbtn) rbtn.onclick = ()=>appRepoLink();
  const ibtn = document.getElementById("issues_open");
  if(ibtn) ibtn.onclick = ()=>appIssuesLink();
}
function initSrvCards(){
  const card = document.getElementById("stt_srv_card");
  if(!card) return;
  const localEdit = document.getElementById("srv_local_edit");
  if(localEdit) localEdit.onclick = e=>{ e.stopPropagation(); editSrvLocal(); };
  const remoteEdit = document.getElementById("srv_remote_edit");
  if(remoteEdit) remoteEdit.onclick = e=>{ e.stopPropagation(); editSrvRemote(); };
  const test = document.getElementById("srv_test");
  if(test) test.onclick = async e=>{
    e.stopPropagation();
    const was = test.textContent;
    test.disabled = true;
    test.textContent = L.apitestrun;
    let r = {ok: false, message: "", severity: "error"};
    try {
      r = JSON.parse(await appSttTest(remoteURL));
    } catch(err){
      r.message = String(err);
    }
    test.disabled = false;
    test.textContent = was;
    srvChecked = r.message;
    renderSrvCards();
    toast(r.message, r.severity);
  };
  document.querySelectorAll("input.srvpick").forEach(sw=>{
    sw.addEventListener("change", e=>{
      e.stopPropagation();
      if(srvSyncing || !sw.checked) return;
      pickSrvSource(sw.id === "pick_srv_remote");
    });
  });
  [["srv_local", false], ["srv_remote", true]].forEach(([id, remote])=>{
    const c = document.getElementById(id);
    if(c) c.addEventListener("click", ()=>pickSrvSource(remote));
  });
  renderSrvCards();
}
const I_TOC_ON = '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="3" y1="6" x2="14" y2="6"/><line x1="3" y1="12" x2="14" y2="12"/><line x1="3" y1="18" x2="14" y2="18"/><path d="M17 8l4 4-4 4"/></svg>';
const I_TOC_OFF = '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="10" y1="6" x2="21" y2="6"/><line x1="10" y1="12" x2="21" y2="12"/><line x1="10" y1="18" x2="21" y2="18"/><path d="M7 8l-4 4 4 4"/></svg>';
const HELP_WIDE_CSS = 1180;
let helpPrevWidth = 0;
let helpWantedCss = 0;
let helpQuietUntil = 0;
let helpTocHidden = false;
function helpTocShown(){
  return window.innerWidth >= 921 && !helpTocHidden;
}
function helpWideSync(){
  const btn = document.getElementById("help_wide");
  if(!btn) return;
  const page = document.getElementById("p-help");
  if(page) page.classList.toggle("tochidden", helpTocHidden);
  const shown = helpTocShown();
  btn.style.display = "";
  btn.innerHTML = shown ? I_TOC_OFF : I_TOC_ON;
  btn.title = shown ? L.helptochide : L.helptocshow;
}
function initHelpWide(){
  const btn = document.getElementById("help_wide");
  if(!btn || !window.appWindowWidth) return;
  btn.onclick = async ()=>{
    const ratio = window.devicePixelRatio || 1;
    const hiding = helpTocShown();
    helpTocHidden = hiding;
    const wantsWidth = hiding ? helpPrevWidth > 0 : window.innerWidth < 921;
    helpWideSync();
    if(!wantsWidth){
      if(helpMark) helpMark();
      return;
    }
    const want = hiding ? helpPrevWidth : Math.round(HELP_WIDE_CSS * ratio);
    helpQuietUntil = Date.now() + 1200;
    let r = null;
    try { r = JSON.parse(await appWindowWidth(want)); } catch(e){ r = null; }
    if(!r) return;
    helpPrevWidth = hiding ? 0 : r.prev;
    helpWantedCss = Math.round(r.width / ratio);
    helpQuietUntil = Date.now() + 1200;
    setTimeout(()=>{ helpWideSync(); if(helpMark) helpMark(); }, 80);
    setTimeout(()=>{ helpWideSync(); if(helpMark) helpMark(); }, 400);
  };
  window.addEventListener("resize", ()=>{
    const settling = Date.now() < helpQuietUntil;
    if(!settling && helpPrevWidth > 0 && helpWantedCss && Math.abs(window.innerWidth - helpWantedCss) > 48) helpPrevWidth = 0;
    helpWideSync();
  });
  helpWideSync();
}
let helpMark = null;
function buildToc(){
  const body = document.getElementById("helpbody");
  const toc = document.getElementById("helptoc");
  const scroller = document.querySelector(".content");
  if(!body || !toc || toc.dataset.done) return;
  const heads = [...body.querySelectorAll(".wh")];
  if(heads.length < 3) return;
  toc.dataset.done = "1";
  const links = heads.map((h, i)=>{
    if(!h.id) h.id = "wh" + i;
    const a = document.createElement("a");
    a.href = "#" + h.id;
    a.textContent = h.textContent;
    a.onclick = e=>{
      e.preventDefault();
      revealTarget(h);
    };
    toc.appendChild(a);
    return a;
  });
  const mark = ()=>{
    if(!scroller || !body.offsetParent) return;
    const line = scroller.scrollTop + 26;
    let at = 0;
    heads.forEach((h, i)=>{ if(h.offsetTop <= line) at = i; });
    links.forEach((a, i)=>a.classList.toggle("on", i === at));
    const on = links[at];
    if(!on) return;
    if(on.offsetTop < toc.scrollTop) toc.scrollTop = on.offsetTop - 20;
    if(on.offsetTop > toc.scrollTop + toc.clientHeight - 30) toc.scrollTop = on.offsetTop - toc.clientHeight + 40;
  };
  if(scroller) scroller.addEventListener("scroll", mark);
  helpMark = mark;
  mark();
}
function labelPages(){
  document.querySelectorAll(".nav").forEach(b=>{
    const page = document.getElementById("p-" + b.dataset.p);
    const label = b.querySelector(".nlabel");
    if(!page || !label) return;
    page.setAttribute("aria-label", label.textContent.trim());
    b.setAttribute("aria-controls", page.id);
  });
}
function ariaFromTitle(root){
  const scope = root && root.querySelectorAll ? root : document;
  scope.querySelectorAll("button[title]:not([aria-label]),select[title]:not([aria-label])").forEach(b=>{
    const t = b.textContent.trim();
    if(!t || t.length <= 2 || b.classList.contains("iconbtn")) b.setAttribute("aria-label", b.getAttribute("title"));
  });
  scope.querySelectorAll("[title]").forEach(el=>{
    const text = el.getAttribute("title");
    if(!text){ el.removeAttribute("title"); return; }
    el.dataset.tip = text;
    el.removeAttribute("title");
  });
}
let tipTimer = null;
function hideTip(){
  clearTimeout(tipTimer);
  const tip = document.getElementById("tip");
  if(tip) tip.classList.remove("on");
}
function showTip(el){
  const tip = document.getElementById("tip");
  if(!tip) return;
  tip.textContent = el.dataset.tip;
  tip.classList.add("on");
  const box = el.getBoundingClientRect();
  const size = tip.getBoundingClientRect();
  let left = box.left + box.width / 2 - size.width / 2;
  left = Math.max(6, Math.min(left, window.innerWidth - size.width - 6));
  let top = box.top - size.height - 6;
  if(top < 6) top = box.bottom + 6;
  tip.style.left = Math.round(left) + "px";
  tip.style.top = Math.round(Math.max(6, top)) + "px";
}
function initTips(){
  document.addEventListener("mouseover", e=>{
    const el = e.target.closest ? e.target.closest("[data-tip]") : null;
    if(!el){ hideTip(); return; }
    clearTimeout(tipTimer);
    tipTimer = setTimeout(()=>showTip(el), 320);
  });
  document.addEventListener("mouseout", e=>{
    if(e.target.closest && e.target.closest("[data-tip]")) hideTip();
  });
  document.addEventListener("mousedown", hideTip);
  document.addEventListener("scroll", hideTip, true);
}
if(typeof MutationObserver === "function"){
  new MutationObserver(list=>{
    list.forEach(m=>m.addedNodes.forEach(n=>{ if(n.nodeType === 1) ariaFromTitle(n.parentNode || n); }));
  }).observe(document.documentElement, {childList:true, subtree:true});
}


let selLLM = null;
let hfRepos = [];
let hfOpenRepo = null;
let hfFiles = [];
let hfQuery = "";
let hfSearched = false;
function fitLabel(f, need){
  const col = f==="ok" ? "var(--green)" : (f==="warn" ? "var(--amber)" : "var(--bad)");
  const tip = f==="ok" ? L.fitok : (f==="warn" ? L.fitwarn : L.fitbad);
  return '<span title="'+esc(tip)+'" style="color:'+col+';font-size:12px;white-space:nowrap">&#9679; &#8776;'+gbLabel(need)+'</span>';
}
let llmRam = null;
let postTestErr = "";
let llmPicked = false;
function punctMode(){
  const el = document.getElementById("punctuation");
  return (el && el.value) || CFG.punctuation || "model";
}
function updatePostWarn(){
  const el = document.getElementById("post_warn");
  if(!el) return;
  let text = "";
  if(postEnabled){
    if(postTestErr) text = L.postbad.replace("%s", postTestErr);
    else if(postSource === "api" && !postURL) text = L.postnoapi;
    else if(postSource !== "api" && !llmPicked) text = L.postnomodel;
    else if(!activeProfiles.length && punctMode() !== "llm") text = L.postnoprompt;
  }
  el.textContent = text;
  el.style.display = text ? "" : "none";
}
function llmSize(mb){
  return sizeLabel(mb);
}
function renderLLMSummary(st){
  const box = document.getElementById("llm_sum");
  if(!box) return;
  const installed = st.installed || [];
  box.innerHTML = "";
  const line = (k, v, off)=>{
    const r = document.createElement("div");
    r.className = "sumrow";
    const a = document.createElement("span");
    a.className = "sumk";
    a.textContent = k;
    const b = document.createElement("span");
    b.className = "sumv" + (off ? " off" : "");
    b.textContent = v;
    r.appendChild(a); r.appendChild(b);
    box.appendChild(r);
    return r;
  };
  const cur = installed.find(m=>m.file === selLLM) || installed.find(m=>m.active);
  if(installed.length){
    const row = line(L.llmsummodel, "");
    const pick = document.createElement("select");
    pick.id = "llm_pick";
    if(!cur){
      const none = document.createElement("option");
      none.value = "";
      none.textContent = L.llmnopick;
      pick.appendChild(none);
    }
    installed.forEach(m=>{
      const o = document.createElement("option");
      o.value = m.file;
      o.textContent = m.file;
      pick.appendChild(o);
    });
    pick.value = cur ? cur.file : "";
    pick.addEventListener("click", e=>e.stopPropagation());
    pick.onchange = async e=>{
      e.stopPropagation();
      if(!pick.value) return;
      selLLM = pick.value;
      await doSave();
      refreshLLM();
    };
    row.classList.add("sumpick");
    row.replaceChild(pick, row.querySelector(".sumv"));
    if(cur) line(L.llmsumsize, llmSize(cur.size));
    if(st.ram) line(L.llmsumram, L.ramof.replace("%s", ((st.ram_free || st.ram) / 1024).toFixed(1)).replace("%s", (st.ram / 1024).toFixed(0)));
  } else {
    const none = document.createElement("div");
    none.className = "postnone";
    none.innerHTML = '<div class="hint nonote">'+esc(L.postnone)+'</div><div class="jumpgrid"><span>'+esc(L.postfindone)+'</span>'+blockChip("lib_hf", L.libhf)+'</div>';
    box.appendChild(none);
  }
  const jump = document.getElementById("post_jump");
  if(jump) jump.innerHTML = installed.length ? '<div class="jumpgrid"><span>'+esc(L.postfind)+'</span>'+blockChip("lib_hf", L.libhf)+'<span>'+esc(L.postdrop)+'</span>'+blockChip("lib_have", L.llmblock)+'</div>' : "";
  const dlBox = document.getElementById("llm_dl");
  if(!dlBox) return;
  dlBox.innerHTML = "";
  (st.downloads || []).filter(d=>d.pct >= 0).forEach(d=>{
    const row = document.createElement("div");
    row.className = "llmdl";
    const nm = document.createElement("span");
    nm.className = "nm";
    nm.textContent = L.dlgoing + " " + d.file;
    row.appendChild(nm);
    const track = document.createElement("span");
    track.className = "mtrack";
    const fill = document.createElement("i");
    fill.style.width = Math.max(2, d.pct) + "%";
    track.appendChild(fill);
    row.appendChild(track);
    const pct = document.createElement("span");
    pct.className = "mpct";
    pct.textContent = d.pct > 0 ? d.pct + "%" : "…";
    row.appendChild(pct);
    const stop = document.createElement("button");
    stop.type = "button";
    stop.className = "iconbtn danger";
    stop.title = L.dlcancel;
    stop.innerHTML = "&#10005;";
    stop.onclick = async ()=>{ await appModelCancel("llm-" + d.file); refreshLLM(); };
    row.appendChild(stop);
    dlBox.appendChild(row);
  });
}
async function refreshLLM(){
  const st = JSON.parse(await appLLM());
  const installed = st.installed || [];
  if(selLLM !== null && !installed.find(m=>m.file === selLLM)) selLLM = null;
  if(selLLM === null){
    const act = installed.find(m=>m.active);
    if(act) selLLM = act.file;
  }

  const sc = document.querySelector(".content");
  const keepScroll = sc ? sc.scrollTop : 0;
  llmRam = st;
  llmPicked = !!(installed.find(m=>m.file === selLLM) || installed.find(m=>m.active));
  updatePostWarn();
  renderLLMSummary(st);
  let busy = (st.downloads || []).some(d=>d.pct >= 0);

  const ramline = document.getElementById("hf_ramline");
  if(ramline) ramline.innerHTML = L.ramavail
    .replace("%s", '<b>'+((st.ram_free||st.ram)/1024).toFixed(1)+'</b>')
    .replace("%s", (st.ram/1024).toFixed(0));
  const fitline = document.getElementById("hf_fitline");
  if(fitline) fitline.innerHTML =
    '<span class="dot" style="color:var(--green)">&#9679;</span>'+L.fitok+
    '<span class="dot" style="color:var(--amber)">&#9679;</span>'+L.fitwarn+
    '<span class="dot" style="color:var(--bad)">&#9679;</span>'+L.fitbad;

  renderProfiles(document.getElementById("profbody"), {state: (installed.length || st.external) ? "installed" : "absent"});
  if(hfOpenRepo) renderHF();
  renderLibrary();
  if(sc) sc.scrollTop = keepScroll;
  if(busy) setTimeout(refreshLLM, 900);
}
function initHFBox(){
  const sbody = document.getElementById("proc-search");
  if(!sbody) return;
  sbody.innerHTML = '<div class="srchrow"><div class="srchbox" id="hf_box"><button type="button" class="iconbtn" id="hf_find" title="'+esc(L.hfgo)+'" aria-label="'+esc(L.hfgo)+'">'+I_FIND+'</button>'+
    '<input type="text" id="hf_q" placeholder="'+L.hfph+'">'+
    '<button type="button" class="iconbtn" id="hf_clr" title="'+esc(L.hfclear)+'" aria-label="'+esc(L.hfclear)+'" style="display:none">&#10005;</button></div></div>'+
    '<div class="ramline" id="hf_ramline"></div>'+
    '<div class="ramline fitleg" id="hf_fitline"></div>'+
    '<div class="filtrow"><label class="fitrow"><input type="checkbox" id="hf_fit" checked> '+L.hffit+'</label>'+
    '<span class="fcount" id="hf_count"></span></div>'+
    '<div id="hf_results"></div>';
  const qEl = document.getElementById("hf_q");
  const clr = document.getElementById("hf_clr");
  const updClr = ()=>{ clr.style.display = qEl.value ? "block" : "none"; };
  qEl.value = hfQuery;
  updClr();
  qEl.oninput = ()=>{ hfQuery = qEl.value; updClr(); };
  clr.onclick = ()=>{ qEl.value = ""; hfQuery = ""; updClr(); hfSearched = false; hfRepos = []; hfOpenRepo = null; hfFiles = []; renderHF(); qEl.focus(); };
  document.getElementById("hf_find").onclick = e=>{ e.preventDefault(); doHFSearch(); };
  document.getElementById("hf_box").onclick = e=>{ if(e.target.id === "hf_box") qEl.focus(); };
  qEl.onkeydown = e=>{ if(e.key === "Enter") doHFSearch(); };
  document.getElementById("hf_fit").onchange = renderHF;
  renderHF();
}
async function doHFSearch(){
  const q = document.getElementById("hf_q").value;
  hfOpenRepo = null; hfFiles = [];
  hfSearched = true;
  const res = JSON.parse(await appLLMSearch(q));
  hfRepos = res.repos || [];
  if(res.error) toast(res.error);
  renderHF();
}
function hfShowResults(){
  ["hf_ramline", "hf_fitline", "hf_results"].forEach(id=>{ const e = document.getElementById(id); if(e) e.style.display = hfSearched ? "" : "none"; });
  const f = document.querySelector("#proc-search .filtrow");
  if(f) f.style.display = hfSearched ? "" : "none";
}
function hfFileAct(repo, f){
  const st = llmRam || {};
  let html;
  if((st.installed || []).some(m=>m.file === f.file)) html = '<span class="mstate">'+esc(L.hfhave)+'</span>';
  else {
    const d = (st.downloads || []).find(x=>x.file === f.file && x.pct >= 0);
    if(d) html = '<span class="mpct">'+(d.pct > 0 ? d.pct + "%" : "…")+'</span><button type="button" class="iconbtn danger" title="'+esc(L.dlcancel)+'" aria-label="'+esc(L.dlcancel)+'" data-hfcancel="'+esc(f.file)+'">&#10005;</button>';
    else html = '<button type="button" class="iconbtn" title="'+esc(L.dl)+'" aria-label="'+esc(L.dl)+'" data-repo="'+esc(repo)+'" data-file="'+esc(f.file)+'" data-size="'+(f.size||0)+'">'+I_DL+'</button>';
  }
  return '<span class="hfact">'+html+'</span>';
}
function renderHF(){
  hfShowResults();
  const box = document.getElementById("hf_results");
  if(!box) return;
  box.innerHTML = "";
  const count = document.getElementById("hf_count");
  if(count) count.textContent = hfSearched ? L.llmfound.replace("%d", hfRepos.length) : L.llmnosearch;
  if(!hfRepos.length){
    const none = document.createElement("div");
    none.className = "searchempty";
    none.textContent = hfSearched ? L.listnothing.replace("%s", hfQuery) : L.llmsearchhint;
    box.appendChild(none);
    return;
  }
  hfRepos.forEach(r=>{
    const div = document.createElement("div");
    div.className = "mrow";
    div.innerHTML = '<button type="button" class="hfrepo" aria-expanded="'+(hfOpenRepo===r.id)+'">'+
      '<span class="mdesc">'+(hfOpenRepo===r.id?"▾ ":"▸ ")+esc(r.id)+'</span>'+
      '<span title="'+L.upd+'" class="hfupd">'+esc(r.updated||"")+'</span>'+
      '<span class="msize">↓'+(r.downloads>=1000000?(r.downloads/1000000).toFixed(1)+"M":(r.downloads/1000).toFixed(0)+"k")+'</span></button>'+
      '<button type="button" class="hflink" title="huggingface.co/'+esc(r.id)+'">↗</button>';
    div.querySelector(".hflink").onclick = e=>{ e.stopPropagation(); appHFPage(r.id); };
    div.querySelector(".hfrepo").onclick = async ()=>{
      if(hfOpenRepo === r.id){ hfOpenRepo = null; hfFiles = []; renderHF(); return; }
      hfOpenRepo = r.id; hfFiles = [];
      renderHF();
      const res = JSON.parse(await appLLMFiles(r.id));
      if(res.error){ toast(res.error); return; }
      hfFiles = res.files || [];
      renderHF();
    };
    box.appendChild(div);
    if(hfOpenRepo === r.id){
      const fitBox = document.getElementById("hf_fit");
      const fitOnly = !fitBox || fitBox.checked;
      const shown = fitOnly ? hfFiles.filter(f=>f.fit !== "bad") : hfFiles;
      shown.forEach(f=>{
        const fd = document.createElement("div");
        fd.className = "mrow";
        fd.style.paddingLeft = "22px";
        fd.innerHTML = '<span class="mdesc" style="flex:1">'+esc(f.file)+'</span>'+
          '<span class="msize">'+sizeLabel(f.size||0)+'</span>'+
          '<span>'+fitLabel(f.fit, f.need)+'</span>'+
          hfFileAct(r.id, f);
        box.appendChild(fd);
      });
      if(shown.length < hfFiles.length){
        const hid = document.createElement("div");
        hid.className = "mrow";
        hid.style.cssText = "padding-left:22px;color:var(--dim);font-size:12px";
        hid.textContent = L.hfhidden.replace("%s", String(hfFiles.length - shown.length));
        box.appendChild(hid);
      }
      box.querySelectorAll("button[data-repo]").forEach(b=>{
        b.onclick = async e=>{
          e.stopPropagation();
          await appLLMDlFile(b.dataset.repo, b.dataset.file, parseInt(b.dataset.size) || 0);
          refreshLLM();
        };
      });
      box.querySelectorAll("button[data-hfcancel]").forEach(b=>{
        b.onclick = async e=>{ e.stopPropagation(); await appModelCancel("llm-" + b.dataset.hfcancel); refreshLLM(); };
      });
    }
  });
}

function renderProfiles(body, st){
  body.innerHTML = "";
  const rows = profiles;
  if(!rows.length){
    const empty = document.createElement("div");
    empty.className = "ruleempty";
    empty.textContent = L.noprompts;
    body.appendChild(empty);
  }
  const list = document.createElement("div");
  list.className = "plist";
  rows.forEach(p=>{
    const div = document.createElement("div");
    div.className = "prow";
    div.dataset.id = p.id;
    const checked = activeProfiles.includes(p.id) ? " checked" : "";
    let html = '<span class="grip" title="'+L.pdrag+'">&#8942;&#8942;</span>';
    html += '<input type="checkbox" class="profcb" value="'+esc(p.id)+'"'+checked+'>';
    html += '<span class="pnm">'+esc(p.name)+'</span>';
    html += '<button class="iconbtn" title="'+L.pedit+'" data-a="edit" data-id="'+esc(p.id)+'">&#9998;</button>';
    html += '<button class="iconbtn danger" title="'+L.del+'" data-a="pdel" data-id="'+esc(p.id)+'">&#10005;</button>';
    div.innerHTML = html;
    div.querySelector(".grip").addEventListener("pointerdown", e=>startPromptDrag(e, div, list));
    list.appendChild(div);
  });
  body.appendChild(list);
  body.querySelectorAll("input.profcb").forEach(r=>{
    r.onchange = ()=>{
      if(r.checked){
        if(!activeProfiles.includes(r.value)) activeProfiles.push(r.value);
      } else {
        activeProfiles = activeProfiles.filter(x=>x!==r.value);
      }
      updatePostWarn();
    };
  });
  body.querySelectorAll("button[data-a]").forEach(b=>{
    b.onclick = async ()=>{
      const id = b.dataset.id;
      if(b.dataset.a === "edit"){
        editPromptDialog(profiles.find(x=>x.id===id), false);
        return;
      }
      const p = profiles.find(x=>x.id===id);
      if(!await askConfirm(L.confirmdel.replace("%s", p ? p.name : id), L.del, null, L.mtdelprompt)) return;
      profiles = profiles.filter(x=>x.id!==id);
      activeProfiles = activeProfiles.filter(x=>x!==id);
      if(expandedID === id) expandedID = null;
      refreshLLM();
      await doSave();
    };
  });
}

function startPromptDrag(e, row, list){
  if(e.button !== undefined && e.button !== 0) return;
  e.preventDefault();
  const rows = [...list.querySelectorAll(".prow")];
  const from = rows.indexOf(row);
  const box = row.getBoundingClientRect();
  const grabY = e.clientY - box.top;
  const ghost = row.cloneNode(true);
  ghost.classList.add("ghost");
  ghost.style.width = box.width + "px";
  ghost.style.transform = "translate(" + box.left + "px," + box.top + "px)";
  document.body.appendChild(ghost);
  row.classList.add("dragging");
  const line = document.createElement("div");
  line.className = "dropline";
  list.appendChild(line);
  let to = from;
  const place = clientY=>{
    const lb = list.getBoundingClientRect();
    let idx = rows.length;
    for(let i = 0; i < rows.length; i++){
      const rb = rows[i].getBoundingClientRect();
      if(clientY < rb.top + rb.height / 2){ idx = i; break; }
    }
    to = idx;
    const anchor = idx < rows.length ? rows[idx].getBoundingClientRect().top : rows[rows.length - 1].getBoundingClientRect().bottom;
    line.style.top = (anchor - lb.top - 1) + "px";
  };
  place(e.clientY);
  const move = ev=>{
    ghost.style.transform = "translate(" + box.left + "px," + (ev.clientY - grabY) + "px)";
    place(ev.clientY);
  };
  const up = async ()=>{
    document.removeEventListener("pointermove", move);
    document.removeEventListener("pointerup", up);
    ghost.remove();
    line.remove();
    row.classList.remove("dragging");
    let target = to;
    if(target > from) target--;
    if(target !== from && target >= 0){
      const item = profiles.splice(from, 1)[0];
      profiles.splice(target, 0, item);
      await doSave();
    }
    refreshLLM();
  };
  document.addEventListener("pointermove", move);
  document.addEventListener("pointerup", up);
}
async function editPromptDialog(p, fresh){
  if(!p) return;
  const name = document.createElement("input");
  name.type = "text"; name.className = "pfname"; name.value = p.name || ""; name.placeholder = L.pnameph;
  const prompt = document.createElement("textarea");
  prompt.className = "pfprompt";
  prompt.value = p.prompt || "";
  const sample = document.createElement("input");
  sample.type = "text"; sample.className = "pfsample"; sample.placeholder = L.ptestph;
  const out = document.createElement("div");
  out.className = "pfout";
  out.id = "pf_result";
  const ok = await formModal(fresh ? L.fmadd : L.fmsave, body=>{
    body.appendChild(fmRow(clearWrap(name), L.pname));
    const pw = document.createElement("div");
    const pl = document.createElement("label");
    pl.className = "plabel";
    pl.textContent = L.pprompt;
    pw.appendChild(pl);
    pw.appendChild(prompt);
    body.appendChild(pw);
    const tw = document.createElement("div");
    const tl = document.createElement("label");
    tl.className = "plabel";
    tl.textContent = L.ptest;
    tw.appendChild(tl);
    const trow = document.createElement("div");
    trow.className = "tryrow";
    trow.appendChild(clearWrap(sample));
    const run = document.createElement("button");
    run.type = "button";
    run.className = "mini";
    run.innerHTML = "&#9654;";
    run.onclick = ()=>{
      const s = sample.value.trim();
      if(!s) return;
      out.textContent = "…";
      appLLMTest(prompt.value, s);
    };
    trow.appendChild(run);
    tw.appendChild(trow);
    tw.appendChild(out);
    body.appendChild(tw);
  }, null, fresh ? L.pfnew : L.pfedit, true);
  if(!ok) return;
  const nm = name.value.trim();
  if(!nm) return;
  p.name = nm;
  p.prompt = prompt.value;
  if(fresh) profiles.push(p);
  refreshLLM();
  await doSave();
}

function updShow(latest, newer){
  const out = document.getElementById("upd_out");
  out.innerHTML = "";
  if(newer){
    out.appendChild(document.createTextNode(L.updavail.replace("%s", latest) + " "));
    const b = document.createElement("button");
    b.className = "mini";
    b.textContent = L.updgo;
    b.onclick = ()=>{ out.textContent = L.upddl; appDoUpdate(curTab); };
    out.appendChild(b);
  } else {
    out.textContent = L.updnone;
  }
}
async function updCheck(){
  const out = document.getElementById("upd_out");
  out.textContent = "…";
  const r = JSON.parse(await appCheckUpdate());
  if(r.error){ out.textContent = L.upderr; return; }
  updShow(r.latest, r.newer);
}
function updProgress(p){
  const out = document.getElementById("upd_out");
  if(out) out.textContent = L.upddl + " " + p + "%";
  stateUpdNote(L.upddl + " " + p + "%", "");
}
function updError(e){
  const out = document.getElementById("upd_out");
  if(out) out.textContent = L.upderr + ": " + e;
  stateUpdNote(L.upderr + ": " + e, "bad");
}

let micTimer = null;
async function refreshMics(){
  const sel = document.getElementById("mic_device");
  const mics = JSON.parse(await appMics());
  const chosen = sel.value || CFG.mic_device || "";
  sel.innerHTML = '<option value="">' + L.micdefault + '</option>';
  mics.forEach(m=>{
    const o = document.createElement("option");
    o.value = m.id;
    o.textContent = m.name;
    sel.appendChild(o);
  });
  sel.value = [...sel.options].some(o=>o.value===chosen) ? chosen : "";
  micChosen = sel.value;
}
const meterNow = {};
const MIC_FLOOR = 0.008;
const MIC_TOP = 0.35;
const MIC_DB_FLOOR = 20 * Math.log10(MIC_FLOOR);
const MIC_DB_TOP = 20 * Math.log10(MIC_TOP);
function meterPitch(box){
  const w = parseFloat(getComputedStyle(box).getPropertyValue("--lvlw")) || 4;
  return w + 2;
}
const METER_MIN_BARS = 7;
function micHeard(level){
  if(!(level > MIC_FLOOR)) return 0;
  const db = 20 * Math.log10(Math.min(1, level));
  const part = (db - MIC_DB_FLOOR) / (MIC_DB_TOP - MIC_DB_FLOOR);
  return Math.max(0, Math.min(1, part));
}
function meterFall(id, target){
  const prev = meterNow[id] || 0;
  const now = target > prev ? target : Math.max(target, prev - 0.12);
  meterNow[id] = now;
  return now;
}
function fitMeter(box){
  if(!box.classList.contains("grow")) return;
  const room = box.clientWidth;
  if(!room) return;
  const pitch = meterPitch(box);
  const want = Math.max(METER_MIN_BARS, Math.floor((room + 2) / pitch));
  if(want === box.children.length) return;
  box.innerHTML = new Array(want).fill("<i></i>").join("");
}
function paintMeter(box, level){
  fitMeter(box);
  const bars = box.querySelectorAll("i");
  if(!bars.length) return;
  const lit = Math.round(meterFall(box.id, micHeard(level)) * bars.length);
  bars.forEach((b, i)=>{ b.classList.toggle("on", i < lit); });
}
function startMeter(barId, pageId, hintId){
  return setInterval(async ()=>{
    const box = document.getElementById(barId);
    if(!box) return;
    const page = document.getElementById(pageId);
    if(!page || !page.classList.contains("active")){
      paintMeter(box, 0);
      return;
    }
    const lvl = await appMicLevel();
    paintMeter(box, lvl);
    if(hintId){
      const hint = document.getElementById(hintId);
      if(hint) hint.textContent = lvl > 0.02 ? "" : L.micquiet;
    }
  }, 120);
}
async function applyMic(){
  const micSel = document.getElementById("mic_device");
  const r = JSON.parse(await appMicSelect(micSel.value));
  const note = document.getElementById("mic_err");
  if(!r.ok){
    micSel.value = micChosen;
    if(note) note.textContent = r.message || "";
    toast(r.message, "error");
    return;
  }
  micChosen = micSel.value;
  if(note) note.textContent = "";
  doSave();
}
async function micCheck(){
  const btn = document.getElementById("mic_check");
  const out = document.getElementById("mic_verdict");
  if(!btn || !out) return;
  btn.disabled = true;
  out.className = "micverdict";
  out.textContent = L.micchecking;
  try {
    const r = JSON.parse(await appMicCheck());
    out.textContent = r.text;
    out.className = "micverdict " + (r.verdict === "ok" ? "ok" : "bad");
  } finally {
    btn.disabled = false;
  }
}
async function modelsCheck(){
  const btn = document.getElementById("mcheck");
  const out = document.getElementById("mcheck_out");
  if(!btn || !out) return;
  btn.disabled = true;
  out.className = "micverdict";
  out.textContent = L.mchecking;
  try {
    const r = JSON.parse(await appCheckModels());
    out.textContent = r.text;
    out.className = "micverdict " + (r.ok ? "ok" : "bad");
  } finally {
    btn.disabled = false;
  }
}
function startMicMeter(){
  if(micTimer) return;
  micTimer = startMeter("mic_bar", "p-mic", "mic_hint");
}

function comboCaptured(combo, warn){
  if(warn) toast(warn, "warn");
  const target = captureFor;
  captureFor = null;
  if(!target) return;
  if(target === "subs"){
    if(combo) setSubsKey(combo);
    return;
  }
  if(String(target).startsWith("lang:")){
    if(combo) setLangKey(target.slice(5), combo);
    return;
  }
  refreshLLM();
}

function llmTestResult(out){
  const el = document.getElementById("pf_result");
  if(el) el.textContent = out;
  postTestErr = String(out || "").startsWith("⚠") ? String(out).replace(/^⚠\s*/, "") : "";
  updatePostWarn();
}

let micChosen = "";
let activeModelId = null;
let pendingDl = null;
let pendingAssign = null;
function subsEl(id){ return document.getElementById(id); }
function paintSubsKey(){
  const btn = subsEl("subs_key");
  if(btn) btn.textContent = subsKey || L.langkeyset;
  paintSubsHeroKey();
}
function paintSubsHeroKey(){
  const box = subsEl("subs_hero_combo");
  if(!box) return;
  if(box.dataset.combo !== subsKey){
    box.dataset.combo = subsKey;
    box.innerHTML = "";
    subsKey.split("+").filter(Boolean).forEach((part, idx)=>{
      if(idx){
        const plus = document.createElement("span");
        plus.className = "stplus";
        plus.textContent = "+";
        box.appendChild(plus);
      }
      const key = document.createElement("span");
      key.className = "herokey";
      key.textContent = part.trim();
      box.appendChild(key);
    });
  }
  box.style.display = subsKey ? "" : "none";
  const assign = subsEl("subs_hero_assign");
  if(assign){ assign.textContent = L.langkeyset; assign.style.display = subsKey ? "none" : ""; }
}
let listenSrc = CFG.subtitles_source === "apps" ? "apps" : "all";
let listenApps = Array.isArray(CFG.subtitles_apps) ? CFG.subtitles_apps.slice() : [];
let listenData = null, listenBusy = false, listenCap = true, listenLv = {}, listenTimer = 0, listenSeen = false, listenObs = null;
const LISTEN_BARS = 12;
function listenHas(f){ const k = String(f).toLowerCase(); return listenApps.some(a=>String(a).toLowerCase() === k); }
function listenEff(){ return listenSrc === "apps" && listenCap ? "apps" : "all"; }
const UK_VOWELS = "аеєиіїоуюяaeiouy";
function ukAnd(a, b){
  const last = String(a).trim().slice(-1).toLowerCase(), first = String(b).trim().charAt(0).toLowerCase();
  const letter = c=>c !== "" && c.toLowerCase() !== c.toUpperCase();
  return letter(last) && UK_VOWELS.includes(last) && letter(first) && !UK_VOWELS.includes(first) ? " й " : " і ";
}
function listenAnd(a, b){ return CFG._ui_lang === "uk" ? ukAnd(a, b) : L.listenand; }
function listenJoin(items){
  if(items.length < 2) return items.join("");
  return items.slice(0, -1).join(L.listensep) + listenAnd(items[items.length - 2], items[items.length - 1]) + items[items.length - 1];
}
function listenNames(names, mic, ctx){
  const items = [];
  if(names.length <= 2) items.push(...names);
  else items.push(names[0], pluralOf(ctx === "off" ? L.listenmoreoff : ctx === "wait" ? L.listenmorewait : L.listenmoreon, names.length - 1));
  if(mic) items.push(ctx === "off" ? L.listenmicoff : L.listenmicon);
  return listenJoin(items);
}
function listenHeroLine(st, base){
  const ls = st.listen;
  if(!ls) return null;
  const phase = st.phase || "off", mic = ls.mic === "on";
  if(ls.whole){
    if(!mic) return null;
    if(phase === "off") return L.listenoffall;
    return phase === "listening" ? L.listenonall + " · " + base : null;
  }
  const chosen = ls.chosen || [], playing = ls.playing || [];
  if(phase === "off") return chosen.length ? fmtText(L.listenoff, listenNames(chosen, mic, "off")) : fmtText(L.listenoffnone, L.navsubs);
  if(phase !== "listening") return null;
  if(ls.waiting){
    if(!chosen.length) return fmtText(L.listenwait0, L.navsubs);
    return fmtText(chosen.length === 1 ? L.listenwait1 : L.listenwaitn, listenNames(chosen, false, "wait"));
  }
  if(ls.quiet && mic){
    if(!chosen.length) return L.listenmicq0 + " · " + base;
    return (chosen.length === 1 ? fmtText(L.listenmicq1, chosen[0]) : L.listenmicqn) + " · " + base;
  }
  return fmtText(L.listenon, listenNames(playing, mic, "on")) + " · " + base;
}
function listenStateLine(st){
  const ls = st.listen;
  if(!ls || ls.whole || st.phase !== "listening" || !ls.waiting) return "";
  const chosen = ls.chosen || [];
  if(!chosen.length) return L.listenstate0;
  return fmtText(chosen.length === 1 ? L.listenstate1 : L.listenstaten, listenNames(chosen, false, "wait"));
}
async function listenLoad(fresh){
  if(listenBusy || !window.appListen) return;
  listenBusy = true;
  try{
    const r = JSON.parse(await appListen(!!fresh));
    listenData = r;
    listenCap = !!r.capable;
  }catch(e){}
  listenBusy = false;
  renderListen();
}
function listenOpen(){ if(!listenData) listenLoad(false); else renderListen(); }
function listenIcon(p){
  const b = v=>"data:image/png;base64," + v;
  if(p.icon16) return '<img class="appico" src="'+b(p.icon16)+'"'+(p.icon32 ? ' srcset="'+b(p.icon16)+' 1x, '+b(p.icon32)+' 2x"' : '')+' width="16" height="16" alt="" aria-hidden="true">';
  return '<span class="appico letter" aria-hidden="true">'+esc(String(p.name || p.file).charAt(0).toUpperCase())+'</span>';
}
function listenLive(p){
  if(p.state === "gone") return "gone";
  const lv = listenLv[String(p.file).toLowerCase()];
  if(lv) return lv.a ? "play" : "quiet";
  return p.state === "play" ? "play" : "quiet";
}
function listenCard(p, i){
  const on = listenHas(p.file);
  const meter = '<span class="miclevel appmeter'+(on ? "" : " idle")+'" id="lsn_lvl_'+i+'" aria-hidden="true">'+new Array(LISTEN_BARS).fill("<i></i>").join("")+'</span>';
  return '<div class="pcard pickable'+(on ? " cur" : "")+'" data-app="'+esc(p.file)+'"><span class="ptop"><input type="checkbox" class="psw"'+(on ? " checked" : "")+' data-sw="'+esc(p.file)+'" aria-label="'+esc(p.name || p.file)+'">'+
    '<span class="pname"><span class="pnm">'+listenIcon(p)+'<span class="pnmt">'+esc(p.name || p.file)+'</span></span><span class="pdesc"><i class="led"></i><span class="lsnword"></span></span></span>'+meter+'</span></div>';
}
function listenToggle(file, on){
  const has = listenHas(file);
  if(on === has) return;
  if(on) listenApps.push(file); else listenApps = listenApps.filter(a=>String(a).toLowerCase() !== String(file).toLowerCase());
  renderListen();
}
function listenSpin(btn){
  const svg = btn && btn.querySelector("svg");
  if(svg){ svg.classList.remove("spin"); void svg.offsetWidth; svg.classList.add("spin"); }
}
function renderListen(){
  const all = subsEl("subs_listen_all"), app = subsEl("subs_listen_app");
  if(!all || !app) return;
  const m = listenEff(), cant = !listenCap;
  all.classList.toggle("on", m === "all"); all.classList.toggle("idle", m !== "all");
  app.classList.toggle("on", m === "apps"); app.classList.toggle("idle", m !== "apps");
  app.classList.toggle("nofit", cant);
  subsEl("subs_listen_pick_all").checked = m === "all";
  const pa = subsEl("subs_listen_pick_app");
  pa.checked = m === "apps";
  pa.disabled = cant;
  subsEl("subs_listen_cant").style.display = cant ? "" : "none";
  listenBody();
}
function listenBody(){
  const body = subsEl("subs_listen_body");
  if(!body) return;
  if(listenEff() !== "apps"){ body.innerHTML = ""; body.dataset.sig = ""; listenWatch(); return; }
  const progs = (listenData && listenData.programs) || [];
  const sig = JSON.stringify([!!listenData, progs.map(p=>[p.file, p.name, p.state]), listenApps.map(a=>String(a).toLowerCase()), L.listenhead]);
  if(body.dataset.sig !== sig){
    body.dataset.sig = sig;
    const refresh = '<button type="button" class="iconbtn" id="subs_listen_refresh" title="'+esc(L.listenrefresh)+'" aria-label="'+esc(L.listenrefresh)+'">'+I_REFRESH+'</button>';
    let html = "";
    if(listenData && !progs.length) html = '<div class="postnone"><div class="hint nonote">'+esc(L.listenempty)+'</div><div class="acts"><button type="button" class="mini pri" id="subs_listen_reread">'+esc(L.listenrefresh)+'</button></div></div>';
    else html = '<div class="pickhead"><span>'+esc(L.listenhead)+'</span>'+refresh+'</div>'+(listenData ? '<div id="subs_listen_apps">'+progs.map(listenCard).join("")+'</div>' : '');
    html += '<div class="hint">'+esc(L.listenwhole)+'</div><div class="note warn" id="subs_listen_note" style="display:none"></div>';
    body.innerHTML = html;
    const r1 = subsEl("subs_listen_refresh");
    if(r1) r1.onclick = e=>{ e.stopPropagation(); listenSpin(r1); listenLoad(true); };
    const r2 = subsEl("subs_listen_reread");
    if(r2) r2.onclick = e=>{ e.stopPropagation(); listenLoad(true); };
    body.querySelectorAll(".pcard[data-app]").forEach(c=>{
      c.addEventListener("click", e=>{
        e.stopPropagation();
        if(e.target.closest("input.psw")) return;
        const sw = c.querySelector("input.psw");
        if(sw) sw.click();
      });
    });
    body.querySelectorAll("input.psw").forEach(sw=>{
      sw.addEventListener("click", e=>e.stopPropagation());
      sw.addEventListener("change", ()=>listenToggle(sw.dataset.sw, sw.checked));
    });
  }
  listenPaint();
  listenWatch();
}
function listenPaint(){
  const progs = (listenData && listenData.programs) || [];
  const box = subsEl("subs_listen_apps");
  const live = {};
  progs.forEach((p, i)=>{
    const st = listenLive(p);
    live[String(p.file).toLowerCase()] = st;
    const card = box && box.children[i];
    if(!card) return;
    const dot = card.querySelector(".pdesc .led"), word = card.querySelector(".lsnword"), meter = card.querySelector(".appmeter");
    dot.className = "led" + (st === "play" ? " on" : st === "gone" ? " warn" : "");
    word.textContent = st === "play" ? L.listenplay : st === "gone" ? L.listengone : L.listenquiet;
    meter.classList.toggle("gone", st === "gone");
    meter.classList.toggle("idle", !listenHas(p.file));
    const lv = listenLv[String(p.file).toLowerCase()];
    paintMeter(meter, st === "play" && lv ? lv.l : 0);
  });
  const note = subsEl("subs_listen_note");
  if(!note) return;
  const chosen = progs.filter(p=>listenHas(p.file));
  let text = "";
  if(progs.length && !listenApps.length) text = L.listennone;
  else if(listenApps.length && !chosen.some(p=>live[String(p.file).toLowerCase()] === "play")) text = L.listenwait;
  note.textContent = text;
  note.style.display = text ? "" : "none";
}
async function listenTick(){
  if(!window.appListenLevels) return;
  try{ listenLv = JSON.parse(await appListenLevels()) || {}; }catch(e){ listenLv = {}; }
  listenPaint();
}
function listenRun(){
  const page = subsEl("p-subs");
  const on = listenSeen && !document.hidden && !!subsEl("subs_listen_apps") && !!page && page.classList.contains("active");
  if(on && !listenTimer){ listenTick(); listenTimer = setInterval(listenTick, 200); }
  if(!on && listenTimer){ clearInterval(listenTimer); listenTimer = 0; }
}
function listenWatch(){
  const box = subsEl("subs_listen_apps");
  if(!window.IntersectionObserver){ listenSeen = !!box; listenRun(); return; }
  if(!listenObs) listenObs = new IntersectionObserver(es=>{ listenSeen = es.some(e=>e.isIntersecting); listenRun(); });
  listenObs.disconnect();
  listenSeen = false;
  if(box) listenObs.observe(box);
  listenRun();
}
document.addEventListener("visibilitychange", ()=>listenRun());
function initListen(){
  const mic = subsEl("subtitles_mic");
  if(!mic) return;
  mic.checked = !!CFG.subtitles_mic;
  [["subs_listen_pick_all", "all"], ["subs_listen_pick_app", "apps"]].forEach(([id, v])=>{
    const r = subsEl(id);
    r.addEventListener("change", ()=>{ if(r.checked){ listenSrc = v; renderListen(); if(v === "apps") listenOpen(); } });
  });
  document.querySelectorAll("#subs_listen_card .srccard[data-src]").forEach(c=>{
    c.addEventListener("click", e=>{
      if(e.target.closest(".srcpick, .pcard, button, input")) return;
      if(!c.classList.contains("idle") || c.classList.contains("nofit")) return;
      const r = c.querySelector("input.srcpick");
      r.checked = true;
      r.dispatchEvent(new Event("change", {bubbles: true}));
    });
  });
  renderListen();
}
function renderSubsHero(s){
  const box = subsEl("subs_hero");
  if(!box) return;
  const st = (s && s.subtitles) || {phase: "off"};
  const phase = st.phase || "off";
  const busy = phase === "loading" || phase === "restarting";
  box.dataset.phase = phase;
  const led = subsEl("subs_hero_led");
  if(led){ led.classList.toggle("on", phase === "listening"); led.classList.toggle("warn", busy); }
  let title = L.subsoff;
  if(phase === "loading") title = L.subsloading.replace("%s", st.model || "");
  else if(phase === "restarting") title = L.subsrestart;
  else if(phase === "listening") title = L.subson;
  let sub = phase === "off" ? L.subsherohint : (st.mode === "live" ? L.subsherolive : L.subsherophrases).replace("%s", st.model || "");
  const lsn = listenHeroLine(st, sub);
  if(lsn !== null) sub = lsn;
  const waiting = phase === "listening" && !!(st.listen && st.listen.waiting);
  if(led && phase === "listening"){ led.classList.toggle("on", !waiting); led.classList.toggle("warn", waiting); }
  const t = subsEl("subs_hero_title");
  if(t) t.textContent = title;
  const h = subsEl("subs_hero_sub");
  if(h) h.textContent = sub;
  const go = subsEl("subs_hero_go");
  if(go){
    const full = phase === "off" ? L.subsstart : L.subsstop;
    go.textContent = phase === "off" ? L.subsherostart : L.subsherostop;
    go.dataset.tip = full;
    go.setAttribute("aria-label", full);
  }
  paintSubsHeroKey();
}
async function subsToggle(btn){
  btn.disabled = true;
  await appSubtitles(subsRunning ? "stop" : "start");
  setTimeout(async ()=>{ await refreshState(); btn.disabled = false; }, 400);
}
async function setSubsKey(combo){
  const prev = subsKey;
  subsKey = combo;
  const r = await doSave();
  if(r && r.severity === "error") subsKey = prev;
  paintSubsKey();
}
function renderSubsState(s){
  const st = (s && s.subtitles) || {phase: "off"};
  subsRunning = !!st.phase && st.phase !== "off";
  let text = L.subsoff;
  if(st.phase === "loading") text = L.subsloading.replace("%s", st.model || "");
  else if(st.phase === "restarting") text = L.subsrestart;
  else if(st.phase === "listening") text = (st.mode === "live" ? L.subslive : L.subsphrases).replace("%s", st.model || "");
  const lw = listenStateLine(st);
  if(lw) text = lw;
  if(st.listen && typeof st.listen.capable === "boolean" && st.listen.capable !== listenCap){ listenCap = st.listen.capable; renderListen(); }
  const line = subsEl("subs_state");
  if(line){ line.textContent = text; line.dataset.phase = st.phase || "off"; }
  const go = subsEl("subs_go");
  if(go) go.textContent = subsRunning ? L.subsstop : L.subsstart;
}
async function refreshSubsModel(){
  const sel = subsEl("subtitles_language");
  if(!sel || !window.appSubtitlesModel) return;
  const info = JSON.parse(await appSubtitlesModel(sel.value));
  const name = info.name || "—";
  let line = "";
  let warn = "";
  if(!info.name || !info.installed) warn = L.subsmabsent.replace("%s", name);
  else {
    line = (info.mode === "live" ? L.subsmlive : L.subsmphrases).replace("%s", name);
    if(info.whisper && !info.remote) warn = L.subsmwhisper.replace("%s", name);
  }
  const model = subsEl("subs_model");
  if(model){ model.textContent = line; model.style.display = line ? "" : "none"; }
  const cas = subsEl("subs_case");
  if(cas) cas.textContent = warn;
  const row = subsEl("subs_case_row");
  if(row){ row.style.display = warn ? "" : "none"; row.dataset.lang = info.lang || sel.value; }
  const remote = subsEl("subs_remote");
  if(remote) remote.style.display = info.remote && info.installed ? "" : "none";
}
function trmWhy(code){
  return ({vulkan: L.trmwvulkan, device: L.trmwdevice, memory: L.trmwmemory, timeout: L.trmwtimeout, port: L.trmwport, exe: L.trmwexe})[code] || L.trmwcrash;
}
let subsWho = CFG.subtitles_translator || "fast";
let subsModelPick = CFG.subtitles_model || "";
let subsArmed = "", subsArmTimer = 0;
function subsOn(){ return !!(subsEl("subtitles_translate_on")||{}).checked; }
let punctNow = CFG._punct || null;
let sentDirty = false;
let sentNone = null;
function punctInfo(){ return punctNow || {name: "Horizon Punctuation Small", state: "absent", pct: 0, err: "", size: 289, ram: 340, langs: 89, on: !!CFG.subtitles_sentences, running: false}; }
async function punctAct(action){
  const r = await appPunctModel(action);
  if(r) toast(r, "ok");
  refreshState();
}
function renderSubsSent(){
  const row = subsEl("subs_sent_row"), sw = subsEl("subtitles_sentences");
  if(!row || !sw) return;
  const p = punctInfo(), st = p.state, ready = st === "ready", dl = st === "downloading", on = subsOn();
  if(!sentDirty) sw.checked = !!p.on;
  sw.style.display = ready ? "" : "none";
  sw.disabled = !ready || !on;
  row.classList.toggle("noline", !ready && !dl);
  row.classList.toggle("dimmed", !on);
  subsEl("subs_sent_dl").style.display = dl ? "" : "none";
  subsEl("subs_sent_pct").textContent = p.pct > 0 ? p.pct + "%" : "…";
  const x = subsEl("subs_sent_x");
  x.title = L.dlcancel;
  x.setAttribute("aria-label", L.dlcancel);
  if(!sentNone) sentNone = subsEl("subs_sent_none");
  if(!sentNone) return;
  const offer = !ready && !dl;
  if(offer && !sentNone.isConnected) subsEl("subs_sent").appendChild(sentNone);
  if(!offer && sentNone.isConnected) sentNone.remove();
  const note = sentNone.querySelector(".nonote");
  note.textContent = p.err ? fmtText(L.trmerr, p.err) : L.subssentnone;
  note.style.color = p.err ? "var(--amber)" : "";
  sentNone.querySelector("button").textContent = fmtText(L.trmget, p.name, sizeLabel(p.size || 0));
}
function subsTo(){ return (subsEl("subtitles_translate")||{}).value || "en"; }
function subsSpeech(){ return (subsEl("subtitles_language")||{}).value || "auto"; }
function subsModel(){ return (subsTr && subsTr.model) || {state: "absent", size: 0, fits: false, name: "", models: []}; }
function trmRows(){ return subsModel().models || []; }
function trmGB(mb){ return String(Math.round((mb || 0) / 1024)); }
function trmFeat(r){
  if(r.own) return fmtText(L.trmowntip, r.file);
  return ({"gemma-4-e4b": L.trmfg4, "gemma-3-4b": L.trmfg3, "translategemma-4b": L.trmftg, "eurollm-9b": L.trmfeu})[r.id] || "";
}
function trmNoFit(r, whole){
  const why = r.reason || "small";
  const card = subsModel().card_mb || 0;
  if(why === "integrated") return L.trmint;
  if(why === "none") return L.trmnocard;
  if(why === "unknown" || !card) return L.trmunknown;
  const need = Math.round((r.card_need || 0) / 1024);
  const have = Math.round(card / 1024) < need ? String(Math.round(card / 1024)) : (card / 1024).toFixed(1);
  return fmtText(whole ? L.trmsmall : L.trmnofit, need, have);
}
function trmCard(r){
  const cur = !!r.chosen;
  const busy = r.state === "downloading" || r.state === "checking";
  const off = busy || !r.fits;
  const chip = r.rec ? '<span class="pchip">'+esc(L.recchip)+'</span>' : "";
  const info = '<span class="pinfo" data-tip="'+esc(trmFeat(r))+'">i</span>';
  const bars = r.own ? "" : modelBarsHtml(r);
  let note = "";
  if(r.own) note = '<span class="pdesc" style="color:var(--amber)">'+esc(L.trmownwarn)+'</span>';
  else if(!r.fits) note = '<span class="pdesc" style="color:var(--amber)">'+esc(trmNoFit(r))+'</span>';
  let meta = "";
  if(!r.own) meta += '<span class="pmt">'+esc(fmtText(L.trmvram, trmGB(r.vram)))+'</span>';
  if(!r.own && !r.topic) meta += '<span class="pmt">'+esc(L.trmnotopic)+'</span>';
  meta += '<span class="pram">'+esc(fmtText(L.trmdisk, sizeLabel(r.size || 0)))+'</span>';
  let act = "";
  if(busy) act = '<span class="mpct">'+(r.pct > 0 ? r.pct + "%" : "…")+'</span><button class="iconbtn danger" title="'+esc(L.dlcancel)+'" data-a="cancel" data-id="'+esc(r.id)+'">&#10005;</button>';
  else if(cur) act = '<span class="pcur">&#10003;</span>';
  const sw = '<input type="checkbox" class="psw"'+(cur ? ' checked' : '')+(off ? ' disabled' : '')+' data-sw="'+esc(r.id)+'">';
  return '<div class="pcard'+(cur ? ' cur' : '')+'" data-id="'+esc(r.id)+'"><span class="ptop">'+sw+'<span class="pname"><span class="pnm">'+esc(r.name)+'</span>'+chip+info+'</span>'+bars+'</span>'+
    note+'<span class="pmeta">'+meta+'<span class="pact">'+act+'</span></span></div>';
}
async function pickTrModel(id){
  subsModelPick = id;
  trmRows().forEach(r=>{ r.chosen = r.id === id; });
  renderSubsTr();
  await doSave();
  refreshState();
}
function renderSubsModels(){
  const box = subsEl("subs_q_models");
  if(!box) return;
  const rows = trmRows().filter(r=>r.own || r.state === "ready" || r.state === "downloading" || r.state === "checking");
  const rec = trmRows().find(r=>r.rec);
  const sig = JSON.stringify([rows.map(r=>[r.id, r.state, r.pct, r.chosen, r.fits, r.reason]), rec && [rec.fits, rec.reason], subsModel().card_mb, L.recchip]);
  if(box.dataset.sig === sig) return;
  box.dataset.sig = sig;
  const more = '<div class="hint jumpline"><span>'+esc(L.langgetother)+'</span>'+blockChip("lib_get", L.libget)+'</div>';
  if(!rows.length){
    let get = "";
    if(rec && rec.fits) get = '<div class="acts"><button type="button" class="mini pri" id="subs_q_get">'+esc(fmtText(L.trmget, rec.name, sizeLabel(rec.size || 0)))+'</button></div>';
    else if(rec) get = '<div class="hint nonote nowhy" style="color:var(--amber)">'+esc(trmNoFit(rec, true))+'</div>';
    box.innerHTML = '<div class="postnone"><div class="hint nonote">'+esc(L.trmnone)+'</div>'+get+(rec && !rec.fits ? '' : more)+'</div>';
    const b = subsEl("subs_q_get");
    if(b) b.onclick = e=>{ e.stopPropagation(); trModelAct("download:" + rec.id); };
    return;
  }
  box.innerHTML = rows.map(trmCard).join("") + more;
  box.querySelectorAll("button[data-a=cancel]").forEach(b=>{
    b.onclick = e=>{ e.stopPropagation(); trModelAct("cancel:" + b.dataset.id); };
  });
  box.querySelectorAll("input.psw").forEach(sw=>{
    sw.addEventListener("click", e=>e.stopPropagation());
    sw.addEventListener("change", e=>{
      e.stopPropagation();
      if(sw.checked) pickTrModel(sw.dataset.sw);
      else sw.checked = true;
    });
  });
}
function subsFast(){ return (subsTr && subsTr.fast) || {exe: true, pairs: [], offer: [], used: 0}; }
function langName(code){
  const o = document.querySelector('#subtitles_translate option[value="' + code + '"]');
  return o ? o.textContent : code;
}
function pairName(from, to){ return langName(from) + " → " + langName(to); }
function pairChain(p){ return ((p.packs || []).length > 1 ? [p.from, "en", p.to] : [p.from, p.to]).map(langName).join(" → "); }
function subsTip(el, text){
  el.removeAttribute("title");
  el.dataset.tip = text;
  if(el.tagName === "BUTTON") el.setAttribute("aria-label", text);
}
function subsPair(from, to){ return (subsFast().pairs || []).find(p=>p.from === from && p.to === to) || null; }
function subsArm(key, action){
  if(subsArmed === key){
    subsArmed = "";
    clearTimeout(subsArmTimer);
    action();
    return;
  }
  subsArmed = key;
  clearTimeout(subsArmTimer);
  subsArmTimer = setTimeout(()=>{ subsArmed = ""; renderSubsTr(); }, 4000);
  renderSubsTr();
}
function subsWarnText(){
  if(!subsOn()) return "";
  const to = subsTo(), sp = subsSpeech();
  if(sp !== "auto" && sp === to) return L.substrsame;
  const tr = subsTr || {};
  if(tr.choice !== subsWho) return "";
  const miss = tr.missing || "";
  if(subsWho === "quality"){
    const st = subsModel().state;
    if(miss === "card") return L.subsmisscard;
    if(miss === "model") return st === "downloading" || st === "checking" ? L.subsmissmodelget : L.subsmissmodel;
    if(miss === "start") return subsModel().down ? L.subsmissstart + " " + L.trmdown.replace("%s", ()=>trmWhy(subsModel().down)) : L.subsmissstart;
    return "";
  }
  if(subsWho === "fast"){
    if(miss === "pack"){
      const from = String(tr.pair || "").split("-")[0] || (sp !== "auto" ? sp : "");
      const p = subsPair(from, to);
      return (p && p.state === "downloading" ? L.subsmisspackget : L.subsmisspack).replace("%s", ()=>pairName(from, to));
    }
    if(miss === "packs") return (subsFast().pairs || []).some(p=>p.to === to && p.state === "downloading") ? L.subsmisspacksget : L.subsmisspacks;
    if(miss === "lang") return L.subsmisslang;
    if(miss === "faststart") return L.subsmissfast;
    return "";
  }
  return miss === "server" ? L.subsmissserver : "";
}
function renderSubsQuality(){
  const m = subsModel(), st = m.state || "absent", fits = !!m.fits;
  const show = (id, on)=>{ const el = subsEl(id); if(el) el.style.display = on ? "" : "none"; return el; };
  subsEl("subs_src_quality").classList.toggle("nofit", !fits);
  const canGet = fits && (st === "absent" || st === "bad" || st === "error");
  show("subs_q_size", canGet).textContent = fmtText(L.notinstsize, sizeLabel(m.size || 0));
  show("subs_q_pct", st === "downloading").textContent = (m.pct || 0) + "%";
  const ready = st === "ready";
  const state = show("subs_q_state", ready || st === "checking");
  state.textContent = st === "checking" ? L.trmcheck : (m.running ? L.trmrunning : L.trmready);
  const x = show("subs_q_x", st === "downloading" || st === "bad");
  const armed = st !== "downloading" && subsArmed === "q";
  x.textContent = armed ? L.trmdelsure : "✕";
  x.classList.toggle("armed", armed);
  subsTip(x, st === "downloading" ? L.trmcancel : L.trmdel);
  renderSubsModels();
}
function renderSubsFast(){
  const f = subsFast(), to = subsTo(), sp = subsSpeech(), box = subsEl("subs_f_pairs");
  const pairs = f.pairs || [];
  const shape = pairs.map(p=>p.key).join(",");
  if(box.dataset.shape !== shape){
    box.dataset.shape = shape;
    box.innerHTML = "";
    pairs.forEach(p=>{
      const el = document.createElement("span");
      el.className = "flang";
      el.id = "subs_pair_" + p.key;
      const name = document.createElement("span");
      name.className = "fname";
      const dl = document.createElement("button");
      dl.type = "button";
      dl.className = "iconbtn";
      dl.dataset.dl = p.key;
      dl.innerHTML = '<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><path d="M12 3v12"/><path d="M6 11l6 6 6-6"/><path d="M4 21h16"/></svg>';
      const x = document.createElement("button");
      x.type = "button";
      x.className = "iconbtn danger";
      x.dataset.pair = p.key;
      el.appendChild(name);
      el.appendChild(dl);
      el.appendChild(x);
      box.appendChild(el);
    });
    if(!pairs.length) box.textContent = L.fnone;
  }
  box.classList.toggle("off", !pairs.length);
  pairs.forEach(p=>{
    const el = subsEl("subs_pair_" + p.key);
    if(!el) return;
    const name = el.querySelector(".fname"), x = el.querySelector("button[data-pair]"), dl = el.querySelector("button[data-dl]");
    name.textContent = pairName(p.from, p.to);
    let extra = "";
    if(p.state === "downloading") extra = L.fget.replace("%s", ()=>String(p.pct || 0));
    else if(p.state === "checking") extra = L.fpkcheck;
    else if(p.state === "bad") extra = L.fpkbad;
    else if(p.state === "error") extra = L.fpkerr.replace("%s", ()=>p.err || "");
    else if(p.state === "absent") extra = L.fpkabsent;
    dl.style.display = ["absent", "bad", "error"].includes(p.state) ? "" : "none";
    subsTip(dl, L.trmdl);
    if(extra){
      const b = document.createElement("span");
      b.className = "fbusy";
      b.textContent = " — " + extra;
      name.appendChild(b);
    }
    const armed = subsArmed === "pair:" + p.key && p.state !== "downloading";
    x.textContent = armed ? L.trmdelsure : "✕";
    x.classList.toggle("armed", armed);
    subsTip(x, p.state === "downloading" ? L.trmcancel : L.trmdel);
    subsTip(el, pairChain(p) + " · " + sizeLabel(p.size || 0));
  });
  const used = f.used || 0;
  subsEl("subs_f_used_row").style.display = used ? "" : "none";
  subsEl("subs_f_used").textContent = sizeLabel(used);
  subsEl("subs_f_exe").style.display = f.exe === false ? "" : "none";
  const into = pairs.filter(p=>p.to === to);
  let note = "";
  if(sp === "auto" && into.length) note = L.fauto;
  else if(sp !== "auto" && sp !== to){
    const p = subsPair(sp, to);
    if(p && (p.packs || []).length > 1 && p.state === "ready") note = L.ftwo.replace("%s", ()=>pairName(sp, to)).replace("%s", ()=>L["fto" + to] || langName(to));
  }
  const n = subsEl("subs_f_note");
  n.textContent = note;
  n.style.display = note ? "" : "none";
  subsEl("subs_f_add").disabled = !(f.offer || []).length;
}
function renderSubsTr(){
  const sw = subsEl("subtitles_translate_on");
  if(!sw) return;
  const on = sw.checked;
  subsEl("subtitles_translate").disabled = !on;
  subsEl("subs_tr_lang_row").classList.toggle("dimmed", !on);
  subsEl("subtitles_translation_only").disabled = !on;
  subsEl("subs_who_card").classList.toggle("offdim", !on);
  const fits = !!subsModel().fits;
  [["quality", "subs_src_quality", "subs_pick_quality"], ["fast", "subs_src_fast", "subs_pick_fast"], ["server", "subs_src_api", "subs_pick_api"]].forEach(([w, card, pick])=>{
    const c = subsEl(card), p = subsEl(pick);
    c.classList.toggle("on", subsWho === w);
    c.classList.toggle("idle", subsWho !== w);
    p.checked = subsWho === w;
    p.disabled = !on || (w === "quality" && !fits);
  });
  renderSubsQuality();
  renderSubsFast();
  renderSubsSent();
  syncStateSwitches();
  syncLayout();
  const warn = subsWarnText();
  const wl = subsEl("subs_tr_warn");
  wl.textContent = warn;
  wl.style.display = warn ? "" : "none";
  renderLibrary();
}
async function trModelAct(action){
  const r = await appTrModel(action);
  if(r) toast(r, "ok");
  refreshState();
}
async function fastPackAct(action, key){
  const r = await appFastPack(action, key);
  if(r) toast(r, "ok");
  refreshState();
}
async function subsChoose(who){
  if(!subsOn() || subsWho === who){ renderSubsTr(); return; }
  const m = subsModel();
  if(who === "quality"){
    if(!m.fits){ renderSubsTr(); return; }
    if(m.state === "absent" || m.state === "error"){
      renderSubsTr();
      if(!await askConfirm(L.dlask.replace("%s", ()=>m.name || "").replace("%s", ()=>sizeLabel(m.size || 0)), L.dlstart, null, L.mtdl)){ renderSubsTr(); return; }
      subsWho = who;
      renderSubsTr();
      await doSave();
      trModelAct("download:" + (m.id || ""));
      return;
    }
  }
  if(who === "fast"){
    const sp = subsSpeech(), to = subsTo();
    if(sp !== "auto" && sp !== to){
      const p = subsPair(sp, to);
      if(!p || (p.state !== "ready" && p.state !== "downloading" && p.state !== "checking")){
        const key = sp + "-" + to;
        const offer = (subsFast().offer || []).find(o=>o.from === sp);
        const need = p ? p.need : (offer ? offer.need : 0);
        if(!need){
          subsWho = who;
          renderSubsTr();
          await doSave();
          if(!p) fastPackAct("add", key);
          return;
        }
        renderSubsTr();
        if(!await askConfirm(L.packask.replace("%s", ()=>pairName(sp, to)).replace("%s", ()=>sizeLabel(need || 0)), L.dlstart, null, L.packdlg)){ renderSubsTr(); return; }
        subsWho = who;
        renderSubsTr();
        await doSave();
        fastPackAct("add", key);
        return;
      }
    }
  }
  subsWho = who;
  renderSubsTr();
  doSave();
}
function openAddPack(){
  const f = subsFast(), to = subsTo();
  const offer = f.offer || [];
  if(!offer.length) return;
  const bg = document.createElement("div");
  bg.className = "modal-bg";
  const box = document.createElement("div");
  box.className = "modal formmodal";
  box.id = "subs_add_dlg";
  box.setAttribute("role", "dialog");
  box.setAttribute("aria-modal", "true");
  mTitle(box, L.addtitle);
  const list = document.createElement("div");
  list.id = "subs_add_list";
  box.appendChild(list);
  const hint = document.createElement("div");
  hint.className = "hint";
  hint.id = "subs_add_hint";
  hint.textContent = L.addhint;
  hint.style.display = offer.some(o=>o.via) ? "" : "none";
  box.appendChild(hint);
  const row = document.createElement("div");
  row.className = "modal-btns";
  const no = document.createElement("button");
  no.type = "button";
  no.className = "btn ghost";
  no.id = "subs_add_cancel";
  no.textContent = L.cancel;
  row.appendChild(no);
  box.appendChild(row);
  const from = document.activeElement;
  const close = ()=>{
    bg.remove();
    document.removeEventListener("keydown", onKey, true);
    unlockBg();
    if(from && from.focus) from.focus();
  };
  function onKey(e){ if(e.key === "Escape"){ e.preventDefault(); close(); } }
  offer.forEach(o=>{
    const b = document.createElement("button");
    b.type = "button";
    b.className = "arow";
    b.id = "subs_add_" + o.from;
    const n = document.createElement("span");
    n.className = "aname";
    n.textContent = pairName(o.from, to);
    const sz = document.createElement("span");
    sz.className = "asize";
    sz.textContent = o.need ? sizeLabel(o.need) : L.addhave;
    b.appendChild(n);
    b.appendChild(sz);
    b.onclick = ()=>{ close(); fastPackAct("add", o.from + "-" + to); };
    list.appendChild(b);
  });
  no.onclick = close;
  bg.onclick = e=>{ if(e.target === bg) close(); };
  document.addEventListener("keydown", onKey, true);
  bg.appendChild(box);
  lockBg();
  document.body.appendChild(bg);
  no.focus();
}
function subsGotoModels(){
  const row = subsEl("subs_case_row");
  const lang = (row && row.dataset.lang) || "auto";
  jumpTo("models:lang=" + lang);
}
function syncSizeTiles(){
  const sel = subsEl("subtitles_size"), box = subsEl("subs_size_tiles");
  if(!sel || !box) return;
  box.querySelectorAll("input").forEach(i=>{
    i.checked = i.value === sel.value;
    i.closest(".sizetile").classList.toggle("on", i.checked);
    if(i.checked) subsEl("subs_size_name").textContent = i.getAttribute("aria-label");
  });
}
let subsLayoutKeep = "rows";
function subsLayout(){
  return subsLayoutKeep === "columns" ? "columns" : "rows";
}
function subsLayoutPick(){
  const only = subsEl("subtitles_translation_only");
  return only && only.checked ? "only" : subsLayout();
}
function paintLays(box, cls){
  if(!box) return;
  const tr = subsEl("subtitles_translate_on");
  const off = !(tr && tr.checked);
  const pick = subsLayoutPick();
  box.classList.toggle("off", off);
  box.querySelectorAll("input").forEach(i=>{
    i.checked = i.value === pick;
    i.disabled = off;
    i.closest(cls).classList.toggle("on", i.checked);
  });
}
function syncLayout(){
  paintLays(subsEl("subs_lays"), ".lay");
  paintLays(subsEl("st_lays"), ".stlay");
  const pick = subsLayoutPick();
  const sub = subsEl("subs_rows_sub");
  if(sub) sub.textContent = pick === "only" ? L.subsrowsonly : pick === "columns" ? L.subsrowscols : L.subsrowssub;
}
function pickLayout(v){
  if(v !== "only") subsLayoutKeep = v === "columns" ? "columns" : "rows";
  const only = subsEl("subtitles_translation_only");
  if(only){
    only.checked = v === "only";
    only.dispatchEvent(new Event("change", {bubbles: true}));
  }
  syncLayout();
}
function fitStateLays(){
  const col = document.querySelector("#subs_hero .stswcol"), box = subsEl("st_lays");
  const card = box && box.querySelector(".stlay"), pic = card && card.querySelector("svg");
  if(!col || !card || !pic) return;
  const h = col.getBoundingClientRect().height;
  if(h <= 0) return;
  const cs = getComputedStyle(card);
  const px = k=>parseFloat(cs[k]) || 0;
  const vb = pic.viewBox.baseVal;
  const tall = h - px("paddingTop") - px("paddingBottom") - px("borderTopWidth") - px("borderBottomWidth");
  const wide = px("paddingLeft") + px("paddingRight") + px("borderLeftWidth") + px("borderRightWidth");
  box.style.setProperty("--cardw", Math.round(tall * vb.width / vb.height + wide) + "px");
}
function syncStateSwitches(){
  const sv = subsEl("st_save_on"), rSv = subsEl("subtitles_save");
  if(sv && rSv) sv.checked = rSv.checked;
  const tr = subsEl("st_tr_on"), rTr = subsEl("subtitles_translate_on");
  if(!tr || !rTr) return;
  tr.checked = rTr.checked;
  syncLayout();
}
function initSubsExtras(){
  const sel = subsEl("subtitles_size"), box = subsEl("subs_size_tiles");
  if(sel && box){
    box.addEventListener("change", e=>{
      e.stopPropagation();
      sel.value = e.target.value;
      sel.dispatchEvent(new Event("change", {bubbles: true}));
      syncSizeTiles();
    });
    sel.addEventListener("change", syncSizeTiles);
    syncSizeTiles();
  }
  subsLayoutKeep = CFG.subtitles_layout === "columns" ? "columns" : "rows";
  ["subs_lays", "st_lays"].forEach(id=>{
    const box = subsEl(id);
    if(box) box.addEventListener("change", e=>{
      e.stopPropagation();
      if(e.target && e.target.name) pickLayout(e.target.value);
    });
  });
  const onlyBox = subsEl("subtitles_translation_only");
  if(onlyBox) onlyBox.addEventListener("change", syncLayout);
  syncLayout();
  const stCol = document.querySelector("#subs_hero .stswcol");
  if(stCol && window.ResizeObserver) new ResizeObserver(fitStateLays).observe(stCol);
  fitStateLays();
  [["st_tr_on", "subtitles_translate_on"], ["st_save_on", "subtitles_save"]].forEach(([mine, real])=>{
    const a = subsEl(mine), b = subsEl(real);
    if(!a || !b) return;
    a.addEventListener("change", e=>{
      e.stopPropagation();
      b.checked = a.checked;
      b.dispatchEvent(new Event("change", {bubbles: true}));
      syncStateSwitches();
    });
    b.addEventListener("change", syncStateSwitches);
  });
  syncStateSwitches();
}
function initSubs(){
  const sel = subsEl("subtitles_language");
  if(!sel) return;
  sel.value = CFG.subtitles_language || "auto";
  const saveBox = subsEl("subtitles_save");
  saveBox.checked = subsSave;
  saveBox.addEventListener("change", ()=>{ subsSave = saveBox.checked; });
  subsEl("subtitles_lines").value = String(CFG.subtitles_lines || 3);
  subsEl("subtitles_size").value = CFG.subtitles_size || "m";
  const trOn = subsEl("subtitles_translate_on");
  trOn.checked = !!CFG.subtitles_translate_on;
  const trSel = subsEl("subtitles_translate");
  trSel.value = CFG.subtitles_translate || "en";
  if(!trSel.value) trSel.value = "en";
  subsEl("subtitles_translation_only").checked = !!CFG.subtitles_translation_only;
  const sentSw = subsEl("subtitles_sentences");
  sentSw.checked = !!CFG.subtitles_sentences;
  sentSw.addEventListener("change", ()=>{ sentDirty = true; });
  sentNone = subsEl("subs_sent_none");
  sentNone.querySelector("button").onclick = e=>{ e.stopPropagation(); punctAct("download:on"); };
  subsEl("subs_sent_x").onclick = e=>{ e.stopPropagation(); punctAct("cancel"); };
  initSubsExtras();
  paintSubsKey();
  sel.addEventListener("change", refreshSubsModel);
  sel.addEventListener("change", renderSubsTr);
  trSel.addEventListener("change", renderSubsTr);
  trOn.addEventListener("change", renderSubsTr);
  [["subs_pick_quality", "quality"], ["subs_pick_fast", "fast"], ["subs_pick_api", "server"]].forEach(([id, who])=>{
    subsEl(id).addEventListener("change", e=>{
      e.stopPropagation();
      if(subsEl(id).checked) subsChoose(who); else renderSubsTr();
    });
  });
  document.querySelectorAll("#subs_who_card .srccard[data-who]").forEach(card=>{
    card.addEventListener("click", e=>{
      if(e.target.closest(".acts, .srcpick, .flang")) return;
      if(card.classList.contains("idle")) subsChoose(card.dataset.who);
    });
  });
  subsEl("subs_f_pairs").addEventListener("click", e=>{
    const get = e.target.closest("button[data-dl]");
    if(get){
      e.stopPropagation();
      fastPackAct("add", get.dataset.dl);
      return;
    }
    const x = e.target.closest("button[data-pair]");
    if(!x) return;
    e.stopPropagation();
    const key = x.dataset.pair;
    const p = (subsFast().pairs || []).find(q=>q.key === key);
    if(p && p.state === "downloading"){ fastPackAct("remove", key); return; }
    subsArm("pair:" + key, ()=>fastPackAct("remove", key));
  });
  subsEl("subs_f_add").onclick = e=>{ e.stopPropagation(); openAddPack(); };
  subsEl("subs_q_x").onclick = e=>{
    e.stopPropagation();
    const id = subsModel().id || "";
    if(subsModel().state === "downloading"){ trModelAct("cancel:" + id); return; }
    subsArm("q", ()=>trModelAct("delete:" + id));
  };
  subsEl("subs_go").onclick = ()=>subsToggle(subsEl("subs_go"));
  const heroGo = subsEl("subs_hero_go");
  if(heroGo) heroGo.onclick = ()=>subsToggle(heroGo);
  const heroAssign = subsEl("subs_hero_assign");
  if(heroAssign) heroAssign.onclick = ()=>{ captureFor = "subs"; appCaptureCombo(); };
  subsEl("subs_key").onclick = ()=>{ captureFor = "subs"; appCaptureCombo(); };
  subsEl("subs_folder").onclick = ()=>appOpenTranscripts();
  initSubsScheme();
  initListen();
  subsEl("subs_box_reset").onclick = async ()=>{
    subsBoxReset = true;
    const r = await doSave();
    if(r && r.severity !== "error") toast(L.subsboxdone, "ok");
  };
  subsEl("subs_case_go").onclick = subsGotoModels;
  refreshSubsModel();
  renderSubsTr();
}
async function refreshState(){
  const s = JSON.parse(await appState());
  const set = (id, v)=>{ const el = document.getElementById(id); if(el) el.textContent = v; };
  const led = (id, on, warn)=>{
    const el = document.getElementById(id);
    if(!el) return;
    el.classList.toggle("on", !!on);
    el.classList.toggle("warn", !!warn);
  };
  showPostErr(s.post_err || "");
  renderSubsState(s);
  renderSubsHero(s);
  subsPlaceFromState(s.subs_place);
  subsTr = s.subs_tr || null;
  if(s.punct) punctNow = s.punct;
  renderSubsTr();
  meetTab.update(s.meet);

  const hero = document.getElementById("state_hero");
  const off = s.enabled === false;
  const down = !!(s.stt_broken && s.whisper_now);
  const trouble = off || down || !!s.backend_err;
  if(hero){
    hero.classList.toggle("warn", trouble && !down);
    hero.classList.toggle("bad", down);
  }
  set("state_hero_title", off ? L.stoff : down ? L.srvdown : (s.backend_err ? s.status : L.stready));
  set("state_hero_sub", off ? L.stoffsub : down ? L.srvdownwhy : (s.backend_err ? s.backend_err : L.sthint));
  led("state_hero_led", !trouble && s.ready, trouble);
  const heroLed = document.getElementById("state_hero_led");
  if(heroLed) heroLed.classList.toggle("bad", down);
  const heroFix = document.getElementById("state_srv_go");
  if(heroFix) heroFix.style.display = down ? "" : "none";
  paintCombo(document.getElementById("state_hotkey"), s.hotkey);

  const keys = document.getElementById("state_keys");
  if(keys) keys.style.display = off || down ? "none" : "";
  const enable = document.getElementById("state_enable");
  if(enable) enable.style.display = off ? "" : "none";

  const alerts = document.getElementById("state_alerts");
  if(alerts){
    const rows = [];
    const sttDown = !!(s.stt_broken && s.whisper_now);
    if(s.backend_err && !sttDown) rows.push({cls: "bad", text: s.backend_err, btn: L.retry, act: async ()=>{ await appRetryBackend(); refreshState(); }});
    if(s.post_err) rows.push({cls: "bad", text: s.post_err, btn: L.berropen, act: ()=>jumpTo("post:post_model_card")});
    const sig = JSON.stringify(rows.map(r=>[r.cls, r.text]));
    if(alerts.dataset.sig !== sig){
      alerts.dataset.sig = sig;
      alerts.innerHTML = "";
      rows.forEach(r=>{
        const box = document.createElement("div");
        box.className = "stalert " + r.cls;
        const dot = document.createElement("i");
        dot.className = "led " + r.cls;
        const txt = document.createElement("span");
        txt.className = "statext";
        txt.textContent = r.text;
        txt.dataset.tip = r.text;
        const btn = document.createElement("button");
        btn.type = "button"; btn.className = "mini small"; btn.textContent = r.btn;
        btn.onclick = r.act;
        box.appendChild(dot); box.appendChild(txt); box.appendChild(btn);
        alerts.appendChild(box);
      });
    }
  }

  const hasUpd = !!s.upd_version;
  set("state_upd_title", hasUpd ? L.stupdhave.replace("%s", s.upd_version) : L.stver.replace("%s", CFG._version || ""));
  const updBadge = document.getElementById("state_upd_badge");
  if(updBadge){
    updBadge.textContent = hasUpd ? L.stoutdated : L.stlatest;
    updBadge.className = "stbdg " + (hasUpd ? "warn" : "on");
    updBadge.style.display = "";
  }
  led("state_upd_led", !hasUpd, hasUpd);
  const updSub = document.getElementById("state_upd_sub");
  if(updSub && !updSub.dataset.sticky){
    updSub.textContent = (!hasUpd && s.upd_checked > 0) ? L.stchecked.replace("%s", histWhen(s.upd_checked)) : "";
  }

  led("state_upd_led", !hasUpd, hasUpd);
  const updBtn = document.getElementById("state_upd_btn");
  if(updBtn){
    updBtn.textContent = hasUpd ? L.updgo : L.stcheck;
    updBtn.dataset.mode = hasUpd ? "update" : "check";
  }

  const freeMB = s.ram_free_mb || 0;
  const totalMB = s.ram_mb || 0;
  set("state_mem_title", L.stmem.replace("%s", (freeMB / 1024).toFixed(1)).replace("%s", (totalMB / 1024).toFixed(0)));
  set("state_mem_sub", L.stmemsub
    .replace("%s", s.loaded_now || L.stmemnone)
    .replace("%s", pluralCount((s.installed_models || []).length))
    .replace("%s", ((s.disk_mb || 0) / 1024).toFixed(1)));
  led("state_mem_led", freeMB > totalMB * 0.25, freeMB <= totalMB * 0.25);
  const unload = document.getElementById("state_unload");
  if(unload) unload.disabled = !s.loaded_now || !!unload.dataset.busy;

  renderQuickCards(s);
  renderStateModels(s);
  renderStatsCard(s);

  const sttDown = !!(s.stt_broken && s.whisper_now);
  const mainText = sttDown ? L.srvdown : (s.status_line || s.status);
  set("st_main", mainText);
  led("st_led", s.ready && !sttDown);
  const stMain = document.getElementById("st_main");
  if(stMain){
    stMain.classList.toggle("bad", sttDown);
    stMain.title = mainText || "";
  }
  const stLed = document.getElementById("st_led");
  if(stLed) stLed.classList.toggle("bad", sttDown);
  if(whisperNow !== !!s.whisper_now){
    whisperNow = !!s.whisper_now;
    renderSrvCards();
  }
  const badge = (id, v, full, cls)=>{
    const el = document.getElementById(id);
    if(!el) return;
    el.textContent = v || "";
    if(full || v) el.dataset.tip = full || v; else delete el.dataset.tip;
    el.classList.toggle("miss", cls === "miss");
    el.classList.toggle("bad", cls === "bad");
  };
  const missing = (s.assigned || []).some(r=>r.state === "missing");
  badge("badge_mic", s.badges && s.badges.mic, s.mic);
  badge("badge_models", s.badges && s.badges.models, missing ? L.badgemiss : L.badgemodels, missing ? "miss" : "");
  badge("badge_system", s.badges && s.badges.system, L.badgesystem, sttDown ? "bad" : "");
  badge("badge_history", s.badges && s.badges.history, L.badgehist);
}
function langsPretty(langs){
  const one = String(langs || "").trim();
  if(!one || one.includes(",")) return one.toLowerCase();
  const full = langName(one);
  return full === one ? one : full.toLowerCase();
}
function langName(code){

  const sel = document.getElementById("language");
  if(!sel) return code;
  const want = String(code || "").toLowerCase();
  const hit = [...sel.options].find(o=>o.value.toLowerCase() === want);
  return hit ? hit.textContent : code;
}
function soundName(){
  const sel = document.getElementById("sound_theme");
  if(!sel || sel.selectedIndex < 0) return "";
  return sel.options[sel.selectedIndex].textContent;
}
function sizeLabel(mb){
  return mb >= 1024 ? gbLabel(mb) : L.stmb.replace("%s", String(mb || 0));
}
function gbLabel(mb){

  return L.stgb.replace("%s", ((mb || 0) / 1024).toFixed(1));
}
function stateUpdNote(text, cls){
  const el = document.getElementById("state_upd_sub");
  if(!el) return;
  el.textContent = text;
  el.className = "stpsub" + (cls ? " " + cls : "");
  el.dataset.sticky = text ? "1" : "";
}
function stateCard(cap, tab, value, on, under){

  const card = document.createElement("div");
  card.className = "stcard";
  const head = document.createElement("div");
  head.className = "sthead";
  const capEl = document.createElement("span");
  capEl.className = "stcap";
  capEl.textContent = cap;
  const go = document.createElement("button");
  go.type = "button"; go.className = "iconbtn stgo"; go.title = L.stgoto;
  go.innerHTML = "&#8599;";
  go.onclick = ()=>jumpTo(tab);
  head.appendChild(capEl); head.appendChild(go);
  const val = document.createElement("div");
  val.className = "stval";
  const dot = document.createElement("i");
  dot.className = "led" + (on ? " on" : "");
  const txt = document.createElement("span");
  txt.textContent = value;
  txt.dataset.tip = value;
  val.appendChild(dot); val.appendChild(txt);
  const sub = document.createElement("div");
  sub.className = "stunder";
  sub.textContent = under || "";
  card.appendChild(head); card.appendChild(val); card.appendChild(sub);
  return card;
}
function renderQuickCards(s){
  const box = document.getElementById("state_quick");
  if(!box) return;
  const overlayOn = CFG.overlay !== false;
  const beepOn = CFG.beep !== false;
  const sig = [s.mic, s.mic_ok, s.active_lang, s.active_model, overlayOn, beepOn, soundName(), s.autostart].join("|");
  if(box.dataset.sig === sig) return;
  box.dataset.sig = sig;
  box.innerHTML = "";
  const mic = stateCard(L.navmic, "mic:mic_device", s.mic, s.mic_ok, s.mic_ok ? L.stmicok : L.stmicbad);
  const bar = document.createElement("span");
  bar.className = "miclevel grow";
  bar.id = "state_mic_bar";
  bar.innerHTML = new Array(7).fill("<i></i>").join("");
  mic.insertBefore(bar, mic.lastChild);
  box.appendChild(mic);
  box.appendChild(stateCard(L.stlang, "models:language", langName(s.active_lang), true, L.strecog.replace("%s", s.active_model)));
  box.appendChild(stateCard(L.stoverlay, "dictation:overlay", overlayOn ? L.stonf : L.stofff, overlayOn, L.stoverlaysub));
  box.appendChild(stateCard(L.stbeep, "mic:beep", beepOn ? L.stonm : L.stoffm, beepOn, soundName()));
  box.appendChild(stateCard(L.stautorun, "system:autorun", s.autostart ? L.stonm : L.stoffm, s.autostart, s.autostart ? "" : L.stautorunsub));
}
function modelRow(name, note, badgeText, badgeCls, on){
  const row = document.createElement("div");
  row.className = "strow";
  const nm = document.createElement("span");
  nm.className = "stnm";
  const dot = document.createElement("i");
  dot.className = "led" + (on ? " on" : "");
  nm.appendChild(dot);
  nm.appendChild(document.createTextNode(name));
  if(badgeText){
    const b = document.createElement("span");
    b.className = "stbdg" + (badgeCls ? " " + badgeCls : "");
    b.textContent = badgeText;
    nm.appendChild(b);
  }
  const wu = document.createElement("span");
  wu.className = "stwu";
  wu.textContent = note || "";
  wu.dataset.tip = note || "";
  row.appendChild(nm); row.appendChild(wu);
  return row;
}
function renderStateModels(s){
  const box = document.getElementById("state_models");
  if(!box) return;
  const postOn = s.post_on !== false;
  const sig = JSON.stringify([s.assigned, s.idle_models, s.active_model, postOn, s.post_model, s.post_size, s.post_prompts, s.post_remote, s.post_installed, s.llm]);
  if(box.dataset.sig === sig) return;
  box.dataset.sig = sig;
  box.innerHTML = "";

  const asr = document.createElement("div");
  asr.className = "stcard";
  const ahead = document.createElement("div");
  ahead.className = "sthead";
  const acap = document.createElement("span");
  acap.className = "stcap";
  acap.textContent = L.stasr;
  const ago = document.createElement("button");
  ago.type = "button"; ago.className = "iconbtn stgo"; ago.title = L.stgoto;
  ago.innerHTML = "&#8599;";
  ago.onclick = ()=>jumpTo("models:langlist");
  ahead.appendChild(acap); ahead.appendChild(ago);
  asr.appendChild(ahead);
  const rows = (s.assigned || []).slice().sort((a, b)=>{
    const aCur = a.model === s.active_model ? 0 : 1;
    const bCur = b.model === s.active_model ? 0 : 1;
    return aCur - bCur;
  });
  rows.forEach(r=>{
    const cur = r.model === s.active_model;
    asr.appendChild(modelRow(r.model, langsPretty(r.langs), cur ? L.stactive : "", cur ? "on" : "", cur));
  });
  (s.idle_models || []).forEach(m=>{
    asr.appendChild(modelRow(m.name, L.stdisk.replace("%s", gbLabel(m.size)), "", "", false));
  });
  box.appendChild(asr);

  const post = document.createElement("div");
  post.className = "stcard";
  const phead = document.createElement("div");
  phead.className = "sthead";
  const pcap = document.createElement("span");
  pcap.className = "stcap";
  pcap.textContent = L.stpost;
  const pbdg = document.createElement("span");
  pbdg.className = "stbdg " + (postOn ? "on" : "warn");
  pbdg.textContent = postOn ? L.stonf : L.stofff;
  const pgo = document.createElement("button");
  pgo.type = "button"; pgo.className = "iconbtn stgo"; pgo.title = L.stgoto;
  pgo.innerHTML = "&#8599;";
  pgo.onclick = ()=>jumpTo("post:post_model_card");
  pcap.style.flex = "0 0 auto";
  const pspace = document.createElement("span");
  pspace.className = "stspace";
  phead.appendChild(pcap); phead.appendChild(pbdg); phead.appendChild(pspace); phead.appendChild(pgo);
  post.appendChild(phead);
  const marks = [];
  marks.push(s.post_remote ? L.postapi : L.stlocal);
  if(s.post_size) marks.push(gbLabel(s.post_size));
  if(s.post_prompts) marks.push(L.llmsumcount + ": " + s.post_prompts);
  let postName = s.post_model;
  if(!postName) postName = s.post_remote ? s.llm : L.llmsummodel + ": " + (s.post_installed ? L.llmnopick : L.notinstalled);
  const postLive = postOn && !!(s.post_model || s.post_remote);
  post.appendChild(modelRow(postName, marks.join(" · "), postOn ? "" : L.stidle, postOn ? "" : "warn", postLive));
  box.appendChild(post);
}
let statsData = null;
let statsCardNow = null;
let statsWpm = 40;
let statsSel = {period: "m", from: "", to: ""};
const STATS_NB = " ";
const STATS_KEYS = ["w", "m", "q", "h", "y", "all", "custom"];
function statsUI(){ return CFG._ui_lang || "en"; }
function statsClampWpm(v){
  v = parseInt(v, 10);
  if(!(v > 0)) return 40;
  return Math.min(150, Math.max(10, Math.round(v / 5) * 5));
}
function statsNum(n, digits){
  const d = digits || 0;
  try{ return new Intl.NumberFormat(statsUI(), {minimumFractionDigits: d, maximumFractionDigits: d}).format(n); }
  catch(e){ return d ? Number(n).toFixed(d) : String(Math.round(n)); }
}
function statsPct(p){
  try{ return new Intl.NumberFormat(statsUI(), {style: "percent", maximumFractionDigits: 0}).format(p / 100); }
  catch(e){ return Math.round(p) + "%"; }
}
function pluralOf(forms, n){
  const map = {};
  String(forms || "").split("|").forEach(p=>{
    const at = p.indexOf(":");
    if(at > 0) map[p.slice(0, at)] = p.slice(at + 1);
  });
  let cat = "other";
  try{ cat = new Intl.PluralRules(statsUI()).select(n); }catch(e){ cat = n === 1 ? "one" : "other"; }
  return (map[cat] || map.other || "%d").replace("%d", statsNum(n));
}
function statsHM(min){
  min = Math.max(0, Math.round(min));
  const h = Math.floor(min / 60), m = min % 60;
  if(!h) return fmtText(L.statsm, statsNum(m));
  if(!m) return fmtText(L.statsh, statsNum(h));
  return fmtText(L.statshm, statsNum(h), statsNum(m));
}
function statsSaved(words, speechMs, wpm){
  const typing = Math.round((words || 0) / statsClampWpm(wpm));
  const speech = Math.round((speechMs || 0) / 60000);
  return { typing: typing, speech: speech, saved: Math.max(0, typing - speech) };
}
function statsWhy(sv){
  return fmtText(sv.typing > sv.speech ? L.statswhy : L.statswhynone, statsHM(sv.typing), statsHM(sv.speech));
}
function statsShares(values){
  const total = values.reduce((n, v)=>n + v, 0);
  if(!total) return values.map(()=>0);
  const raw = values.map(v=>v * 100 / total);
  const out = raw.map(Math.floor);
  let left = 100 - out.reduce((n, v)=>n + v, 0);
  raw.map((v, i)=>[v - Math.floor(v), i]).sort((a, b)=>b[0] - a[0] || a[1] - b[1]).forEach(([, i])=>{ if(left > 0){ out[i]++; left--; } });
  return out;
}
function statsDay(key){
  const p = String(key || "").split("-").map(Number);
  return new Date(p[0] || 1970, (p[1] || 1) - 1, p[2] || 1);
}
function statsKey(d){
  const pad = n=>String(n).padStart(2, "0");
  return d.getFullYear() + "-" + pad(d.getMonth() + 1) + "-" + pad(d.getDate());
}
function statsAddDays(d, n){ return new Date(d.getFullYear(), d.getMonth(), d.getDate() + n); }
function statsToday(){
  const k = (statsData && statsData.today) || (statsCardNow && statsCardNow.today);
  if(k) return statsDay(k);
  const n = new Date();
  return new Date(n.getFullYear(), n.getMonth(), n.getDate());
}
function statsDate(d, opts){
  try{ return new Intl.DateTimeFormat(statsUI(), opts).format(d); }catch(e){ return d.toDateString(); }
}
function statsDates(a, b, opts){
  try{
    const f = new Intl.DateTimeFormat(statsUI(), opts);
    if(statsKey(a) === statsKey(b)) return f.format(a);
    return f.formatRange ? f.formatRange(a, b) : f.format(a) + " – " + f.format(b);
  }catch(e){ return statsKey(a) + " – " + statsKey(b); }
}
function statsCap(s){ return s ? s.charAt(0).toLocaleUpperCase(statsUI()) + s.slice(1) : s; }
function statsRange(p){
  const a = statsDay(p.from), b = statsDay(p.to);
  const years = a.getFullYear() !== b.getFullYear() || p.key === "y" || p.key === "all";
  return statsDates(a, b, years ? {day: "numeric", month: "long", year: "numeric"} : {day: "numeric", month: "long"});
}
function statsShort(from, to){
  const a = statsDay(from), b = statsDay(to);
  const o = a.getFullYear() !== b.getFullYear() ? {day: "numeric", month: "short", year: "2-digit"} : {day: "numeric", month: "short"};
  return statsDates(a, b, o).replace(/\.(?=\s|$| | )/g, "");
}
function statsNormal(sel){
  let period = String(sel.period || "").trim().toLowerCase();
  if(STATS_KEYS.indexOf(period) < 0) period = "m";
  const ok = s=>/^\d{4}-\d{2}-\d{2}$/.test(s || "") && statsKey(statsDay(s)) === s;
  let from = sel.from || "", to = sel.to || "";
  if(!ok(from) || !ok(to)){
    from = ""; to = "";
    if(period === "custom") period = "m";
  }else if(from > to){
    const t = from; from = to; to = t;
  }
  return {period: period, from: from, to: to};
}
function statsInText(period, from, to){
  if(period === "custom" && from && to) return statsShort(from, to);
  return L["statsin" + period] || L.statsinm;
}
function statsEl(tag, cls, text){
  const e = document.createElement(tag);
  if(cls) e.className = cls;
  if(text !== undefined) e.textContent = text;
  return e;
}
function statsSet(id, text, faint){
  const e = document.getElementById(id);
  if(!e) return;
  e.textContent = text;
  if(faint !== undefined) e.classList.toggle("faint", !!faint);
}
function statsShow(id, on){
  const e = document.getElementById(id);
  if(e) e.style.display = on ? "" : "none";
}
function paintCombo(box, combo){
  if(!box || box.dataset.combo === combo) return;
  box.dataset.combo = combo || "";
  box.innerHTML = "";
  (combo || "").split("+").forEach((part, idx)=>{
    if(idx) box.appendChild(statsEl("span", "stplus", "+"));
    box.appendChild(statsEl("span", "herokey", part.trim()));
  });
}
function statsPaintChips(){
  document.querySelectorAll("#stats_chips .statchip, #state_stats_chips .statchip").forEach(b=>{
    const on = b.dataset.v === statsSel.period;
    b.classList.toggle("on", on);
    b.setAttribute("aria-checked", on ? "true" : "false");
    if(b.dataset.v === "custom") b.textContent = b.closest("#state_stats_chips") && statsSel.period === "custom" && statsSel.from ? statsShort(statsSel.from, statsSel.to) : L.statspcustom;
  });
}
function statsFitHead(){
  const head = document.querySelector("#state_stats .sthead");
  const chips = document.getElementById("state_stats_chips");
  if(!head || !chips || !chips.getClientRects().length) return;
  head.classList.remove("wrap");
  const cap = head.querySelector(".stcap"), go = head.querySelector(".stgo");
  const rg = document.createRange();
  rg.selectNodeContents(cap);
  const gap = parseFloat(getComputedStyle(head).columnGap) || 8;
  const chipGap = parseFloat(getComputedStyle(chips).columnGap) || 0;
  const need = [...chips.children].reduce((n, c)=>n + c.getBoundingClientRect().width, 0) + chipGap * (chips.children.length - 1);
  const free = head.clientWidth - rg.getBoundingClientRect().width - (go ? go.getBoundingClientRect().width : 0) - gap * 2 - 4;
  head.classList.toggle("wrap", need > free);
}
function renderStatsCard(s){
  if(s) statsCardNow = s.stats || {};
  const c = statsCardNow || {};
  const any = !!c.any;
  statsShow("state_stats_empty", !any);
  statsShow("state_stats_figs", any);
  statsShow("state_stats_chips", any);
  if(!any) return;
  statsPaintChips();
  statsSet("state_stats_today", pluralOf(L.statswords, c.today_words || 0));
  statsSet("state_stats_today_u", pluralOf(L.statsdicts, c.today_dictations || 0));
  statsSet("state_stats_per", statsInText(c.period, c.from, c.to));
  statsSet("state_stats_words", pluralOf(L.statswords, c.words || 0));
  statsSet("state_stats_words_u", pluralOf(L.statsdicts, c.dictations || 0));
  statsSet("state_stats_saved", "≈" + STATS_NB + statsHM(statsSaved(c.words, c.speech_ms, statsWpm).saved));
  statsSet("state_stats_saved_u", pluralOf(L.statsatwpm, statsWpm));
  const box = document.getElementById("state_stats_chart");
  if(box){
    const sig = JSON.stringify([c.unit, c.from, c.to, c.bars]);
    if(box.dataset.sig !== sig){
      box.dataset.sig = sig;
      statsChart(box, c, {mini: true});
    }else statsSize(box);
  }
  statsFitHead();
}
function statsGuide(max){
  const step = Math.pow(10, Math.floor(Math.log10(max)));
  let best = 0;
  [0.5, 1, 2, 2.5, 5, 10].map(k=>k * step).forEach(c=>{
    const g = Math.floor(max / c) * c;
    if(g <= max && g > best && g >= max * 0.6) best = g;
  });
  return best || Math.floor(max / step) * step;
}
function statsBarTip(unit, a, b, words){
  if(unit === "week") return fmtText(L.statsweektip, statsDates(a, b, {day: "numeric", month: "long"}), words);
  if(unit === "month") return statsCap(statsDate(a, {month: "long", year: "numeric"})) + ": " + words;
  return statsDate(a, {day: "numeric", month: "long"}) + ": " + words;
}
function statsChart(box, p, opts){
  opts = opts || {};
  box.innerHTML = "";
  const unit = p.unit || "day";
  const today = statsKey(statsToday());
  const bars = (p.bars || []).map(b=>{
    const a = statsDay(b.from), z = statsDay(b.to);
    return { v: b.words || 0, a: a, cur: b.from <= today && today <= b.to, tip: statsBarTip(unit, a, z, pluralOf(L.statswords, b.words || 0)) };
  });
  const n = bars.length;
  if(!n) return;
  const max = Math.max.apply(null, bars.map(b=>b.v));
  const top = max * 1.08 || 1;
  const plot = statsEl("div", "statplot");
  if(max > 0 && !opts.mini){
    const guide = statsGuide(max);
    const gl = statsEl("div", "statguide");
    gl.style.bottom = (guide / top * 100) + "%";
    gl.appendChild(statsEl("span", "", statsNum(guide)));
    plot.appendChild(gl);
  }
  const cols = statsEl("div", "statcols");
  bars.forEach(b=>{
    const c = statsEl("span", "statcol" + (b.cur ? " cur" : ""));
    const i = statsEl("i");
    i.style.height = (b.v / top * 100) + "%";
    c.appendChild(i);
    c.dataset.tip = b.tip;
    cols.appendChild(c);
  });
  cols.setAttribute("role", "img");
  cols.setAttribute("aria-label", bars.map(b=>b.tip).join("; "));
  plot.appendChild(cols);
  box.appendChild(plot);
  if(!opts.mini){
    const years = new Set(bars.map(b=>b.a.getFullYear())).size > 1;
    const dates = statsEl("div", "statdates");
    dates.setAttribute("aria-hidden", "true");
    bars.forEach(b=>{
      let text;
      if(unit === "month") text = statsDate(b.a, years ? {month: "short", year: "2-digit"} : {month: "short"});
      else if(unit === "day" && b.cur) text = String(L.statstoday || "").toLocaleLowerCase(statsUI());
      else text = statsDate(b.a, {day: "numeric", month: "short"});
      dates.appendChild(statsEl("span", b.cur ? "cur" : "", text));
    });
    box.appendChild(dates);
  }
  box.dataset.n = String(n);
  statsSize(box);
}
function statsSize(box){
  const plot = box && box.querySelector(".statplot");
  if(!plot) return;
  const n = Number(box.dataset.n) || 1;
  const W = plot.clientWidth;
  if(!W) return;
  const slot = W / n;
  const gap = n <= 7 ? Math.max(4, slot * 0.4) : n <= 16 ? Math.max(3, slot * 0.3) : n <= 31 ? Math.max(1.5, slot * 0.25) : Math.max(1, slot * 0.2);
  box.style.setProperty("--bw", (Math.round(Math.max(1.5, Math.min(24, slot - gap)) * 10) / 10) + "px");
  const dates = box.querySelector(".statdates");
  if(!dates) return;
  const spans = [...dates.children];
  const left = plot.getBoundingClientRect().left;
  const xs = [...plot.querySelectorAll(".statcol")].map(c=>{ const r = c.getBoundingClientRect(); return r.left + r.width / 2 - left; });
  spans.forEach(s=>{ s.style.display = ""; s.style.left = "0px"; });
  const ws = spans.map(s=>s.getBoundingClientRect().width);
  const at = i=>Math.max(0, Math.min(W - ws[i], xs[i] - ws[i] / 2));
  let picks = [];
  for(let k = 1; k <= spans.length; k++){
    picks = [];
    for(let i = spans.length - 1; i >= 0; i -= k) picks.push(i);
    let fits = true;
    for(let j = 1; j < picks.length; j++){
      const r = picks[j - 1], l = picks[j];
      if(at(l) + ws[l] + 10 > at(r)){ fits = false; break; }
    }
    if(fits) break;
  }
  spans.forEach((s, i)=>{
    if(picks.indexOf(i) >= 0) s.style.left = at(i) + "px";
    else s.style.display = "none";
  });
}
function statsRows(box, list){
  box.innerHTML = "";
  list.forEach(r=>{
    const nm = statsEl("span", "statnm", r.name);
    nm.dataset.tip = r.name;
    const tr = statsEl("span", "mtrack" + (r.other ? " other" : ""));
    const i = statsEl("i");
    i.style.width = Math.max(0, Math.min(100, r.bar)) + "%";
    tr.appendChild(i);
    box.appendChild(nm);
    box.appendChild(tr);
    box.appendChild(statsEl("b", "statpct", r.main));
    if(r.extra !== undefined) box.appendChild(statsEl("span", "statcnt", r.extra));
  });
}
function statsFigures(p){
  const saved = document.getElementById("stats_saved");
  if(!p){
    ["stats_count", "stats_words", "stats_speech"].forEach(id=>statsSet(id, statsNum(0), true));
    ["stats_count_u", "stats_words_u", "stats_speech_u", "stats_saved_u"].forEach(id=>statsSet(id, ""));
    if(saved) statsSet("stats_saved", statsHM(0), true);
    return;
  }
  const count = p.dictations || 0, words = p.words || 0, speechMs = p.speech_ms || 0;
  const sv = statsSaved(words, speechMs, statsWpm);
  statsSet("stats_count", statsNum(count), false);
  statsSet("stats_count_u", count ? pluralOf(L.statsper, Math.round(words / count)) : "");
  statsSet("stats_words", statsNum(words), false);
  statsSet("stats_words_u", fmtText(L.statstodayn, statsNum(p.today_words || 0)));
  statsSet("stats_speech", statsNum(sv.speech), false);
  statsSet("stats_speech_u", speechMs > 0 ? pluralOf(L.statswpm, Math.round(words / (speechMs / 60000))) : "");
  statsSet("stats_saved", "≈" + STATS_NB + statsHM(sv.saved), false);
  statsSet("stats_saved_u", statsWhy(sv));
}
function statsPeriodNow(){
  const rep = statsData || {};
  return rep.period && rep.period.key === statsSel.period ? rep.period : null;
}
function renderStats(){
  const page = document.getElementById("p-stats");
  if(!page) return;
  const rep = statsData || {};
  const p = rep.period || null;
  const empty = rep.empty !== false || !p;
  statsShow("stats_hero", empty);
  statsShow("stats_per", !empty);
  ["stats_days", "stats_langs", "stats_apps", "stats_speed", "stats_subs"].forEach(id=>statsShow(id, false));
  const wpm = document.getElementById("stats_typing_wpm");
  if(wpm){
    wpm.value = String(statsWpm);
    statsWpmPaint(wpm);
    wpm.disabled = empty;
  }
  statsSet("stats_wpm_v", pluralOf(L.statswpm, statsWpm));
  const reset = document.getElementById("stats_reset");
  if(reset) reset.disabled = empty;
  if(empty){
    statsCalClose(false);
    paintCombo(document.getElementById("stats_combo"), CFG.hotkey || "");
    statsFigures(null);
    return;
  }
  statsPaintChips();
  statsSet("stats_range", statsRange(p));
  const custom = statsSel.period === "custom";
  statsShow("stats_daterow", custom);
  if(custom){
    statsField(document.getElementById("stats_from"), p.from);
    statsField(document.getElementById("stats_to"), p.to);
  }else statsCalClose(false);
  statsFigures(p);
  statsShow("stats_days", true);
  const unit = p.unit || "day";
  statsSet("stats_days_lbl", unit === "week" ? L.statsbyweek : unit === "month" ? L.statsbymonth : L.statsbyday);
  statsSet("stats_days_hint", unit === "week" ? L.statsweekhint : unit === "month" ? L.statsmonthhint : L.statsdayhint);
  statsChart(document.getElementById("stats_chart"), p);
  const has = (p.dictations || 0) > 0;
  const langs = p.langs || [];
  const langPct = statsShares(langs.map(l=>l.words));
  statsShow("stats_langs", has && langs.length > 0);
  statsRows(document.getElementById("stats_langs_rows"), langs.map((l, i)=>({ name: langName(l.code), bar: langPct[i], main: statsPct(langPct[i]), extra: pluralOf(L.statswords, l.words) })));
  const apps = p.apps || [];
  const appPct = statsShares(apps.map(a=>a.words));
  statsShow("stats_apps", has && apps.length > 0);
  statsRows(document.getElementById("stats_apps_rows"), apps.map((a, i)=>({ name: a.other ? L.statsother : a.name, bar: appPct[i], main: statsPct(appPct[i]), extra: pluralOf(L.statswords, a.words), other: !!a.other })));
  const models = (p.models || []).filter(m=>m.dictations > 0);
  const avg = models.map(m=>m.wait_ms / m.dictations / 1000);
  const slow = Math.max.apply(null, avg.concat([0.001]));
  statsShow("stats_speed", models.length > 0);
  statsRows(document.getElementById("stats_speed_rows"), models.map((m, i)=>({ name: m.name || m.key, bar: avg[i] / slow * 100, main: fmtText(L.statssec, statsNum(avg[i], 1)), extra: pluralOf(L.statsdicts, m.dictations) })));
  const listen = p.subs_ms || 0, trMs = p.tr_ms || 0;
  statsShow("stats_subs", listen > 0);
  statsSet("stats_listen", statsHM(listen / 60000));
  statsSet("stats_tr", statsHM(trMs / 60000));
  statsSet("stats_tr_u", listen > 0 && trMs > 0 ? fmtText(L.statstrshare, statsPct(Math.round(trMs / listen * 100))) : "");
  const pairs = p.pairs || [];
  statsShow("stats_pairs_hint", pairs.length > 0);
  statsShow("stats_pairs", pairs.length > 0);
  statsRows(document.getElementById("stats_pairs"), pairs.map(x=>({ name: langName(x.from) + " → " + langName(x.to), bar: trMs ? x.ms / trMs * 100 : 0, main: statsHM(x.ms / 60000) })));
}
async function refreshStats(){
  try{ statsData = JSON.parse(await appStats(statsSel.period, statsSel.from, statsSel.to)); }catch(e){ statsData = null; }
  renderStats();
}
async function statsChoose(sel, jump){
  statsSel = statsNormal(sel);
  CFG.stats_period = statsSel.period;
  CFG.stats_from = statsSel.from;
  CFG.stats_to = statsSel.to;
  statsPaintChips();
  const tab = refreshStats();
  if(jump){
    statsShow("stats_daterow", true);
    statsField(document.getElementById("stats_from"), statsSel.from);
    statsField(document.getElementById("stats_to"), statsSel.to);
    jumpTo("stats:stats_from");
    const c = document.querySelector(".content");
    if(c) c.scrollTop = 0;
  }
  await tab;
  if(jump){
    const c = document.querySelector(".content");
    if(c) c.scrollTop = 0;
  }
  await doSave();
  refreshState();
}
function statsPick(k, jump){
  if(k === "custom"){
    let from = statsSel.from, to = statsSel.to;
    if(!from){
      const c = statsCardNow || {};
      const p = statsPeriodNow();
      from = p ? p.from : c.from;
      to = p ? p.to : c.to;
    }
    return statsChoose({period: "custom", from: from, to: to}, jump);
  }
  return statsChoose({period: k, from: statsSel.from, to: statsSel.to}, false);
}
function statsField(b, v){
  if(!b) return;
  b.dataset.value = v;
  const d = statsDay(v);
  let text = v;
  try{ text = new Intl.DateTimeFormat(statsUI(), {day: "2-digit", month: "2-digit", year: "numeric"}).format(d); }catch(e){}
  b.querySelector("span").textContent = text;
  b.setAttribute("aria-label", (b.id === "stats_from" ? L.statsfroma : L.statstoa) + ", " + statsDate(d, {day: "numeric", month: "long", year: "numeric"}));
}
let statsCal = null;
function statsMinDay(){
  const rep = statsData || {};
  return rep.first ? statsDay(rep.first) : statsToday();
}
function statsCalClose(back){
  if(!statsCal) return;
  const c = statsCal;
  statsCal = null;
  c.el.remove();
  c.field.setAttribute("aria-expanded", "false");
  document.removeEventListener("mousedown", c.outside, true);
  document.removeEventListener("keydown", c.esc, true);
  window.removeEventListener("resize", c.place);
  document.removeEventListener("scroll", c.place, true);
  if(back) c.field.focus();
}
function statsCalOpen(field){
  if(statsCal && statsCal.field === field){ statsCalClose(true); return; }
  statsCalClose(false);
  const sel = statsDay(field.dataset.value || statsKey(statsToday()));
  const el = statsEl("div", "statcal");
  el.setAttribute("role", "dialog");
  el.setAttribute("aria-label", L.statscal);
  document.body.appendChild(el);
  statsCal = {el: el, field: field, view: new Date(sel.getFullYear(), sel.getMonth(), 1), focus: sel};
  const c = statsCal;
  c.outside = e=>{ if(!el.contains(e.target) && !field.contains(e.target)) statsCalClose(false); };
  c.esc = e=>{ if(e.key === "Escape"){ e.preventDefault(); e.stopPropagation(); statsCalClose(true); } };
  c.place = ()=>statsCalPlace();
  document.addEventListener("mousedown", c.outside, true);
  document.addEventListener("keydown", c.esc, true);
  window.addEventListener("resize", c.place);
  document.addEventListener("scroll", c.place, true);
  field.setAttribute("aria-expanded", "true");
  el.addEventListener("keydown", statsCalKey);
  statsCalDraw(true);
}
function statsCalPlace(){
  if(!statsCal) return;
  const r = statsCal.field.getBoundingClientRect(), el = statsCal.el;
  const w = el.offsetWidth, h = el.offsetHeight, W = document.documentElement.clientWidth, H = document.documentElement.clientHeight, m = 6;
  let top = r.bottom + 4;
  if(top + h > H - m) top = r.top - 4 - h;
  if(top < m) top = Math.max(m, H - h - m);
  el.style.left = Math.round(Math.max(m, Math.min(r.left, W - w - m))) + "px";
  el.style.top = Math.round(top) + "px";
}
function statsCalClamp(d){
  const lo = statsMinDay(), hi = statsToday();
  return d < lo ? lo : d > hi ? hi : d;
}
function statsCalPick(d){
  if(!statsCal || d < statsMinDay() || d > statsToday()) return;
  const own = statsCal.field.id;
  let from = own === "stats_from" ? statsKey(d) : document.getElementById("stats_from").dataset.value;
  let to = own === "stats_to" ? statsKey(d) : document.getElementById("stats_to").dataset.value;
  statsCalClose(true);
  statsChoose({period: "custom", from: from, to: to}, false);
}
function statsCalMove(k){
  const v = statsCal.view;
  statsCal.view = new Date(v.getFullYear(), v.getMonth() + k, 1);
  const last = new Date(statsCal.view.getFullYear(), statsCal.view.getMonth() + 1, 0).getDate();
  statsCal.focus = statsCalClamp(new Date(statsCal.view.getFullYear(), statsCal.view.getMonth(), Math.min(statsCal.focus.getDate(), last)));
  statsCalDraw(false);
}
function statsCalDraw(focus){
  const el = statsCal.el, v = statsCal.view, lo = statsMinDay(), hi = statsToday();
  el.innerHTML = "";
  const head = statsEl("div", "statcalhead");
  const prev = statsEl("button", "iconbtn statcalnav");
  prev.type = "button"; prev.innerHTML = I_CAL_PREV; prev.title = L.statscalprev; prev.setAttribute("aria-label", L.statscalprev);
  const next = statsEl("button", "iconbtn statcalnav");
  next.type = "button"; next.innerHTML = I_CAL_NEXT; next.title = L.statscalnext; next.setAttribute("aria-label", L.statscalnext);
  prev.disabled = new Date(v.getFullYear(), v.getMonth(), 0) < lo;
  next.disabled = new Date(v.getFullYear(), v.getMonth() + 1, 1) > hi;
  prev.onclick = ()=>statsCalMove(-1);
  next.onclick = ()=>statsCalMove(1);
  const title = statsEl("div", "statcaltitle", statsCap(statsDate(v, {month: "long", year: "numeric"})));
  title.setAttribute("aria-live", "polite");
  head.append(prev, title, next);
  el.appendChild(head);
  const wd = statsEl("div", "statcalgrid statcalwd");
  wd.setAttribute("aria-hidden", "true");
  const monday = statsAddDays(hi, -((hi.getDay() + 6) % 7));
  for(let i = 0; i < 7; i++) wd.appendChild(statsEl("span", "", statsDate(statsAddDays(monday, i), {weekday: "short"}).replace(/\.$/, "")));
  el.appendChild(wd);
  const grid = statsEl("div", "statcalgrid");
  const start = statsAddDays(v, -((v.getDay() + 6) % 7));
  let a = document.getElementById("stats_from").dataset.value, b = document.getElementById("stats_to").dataset.value;
  if(a && b && a > b){ const t = a; a = b; b = t; }
  const own = statsCal.field.dataset.value, todayKey = statsKey(hi), focusKey = statsKey(statsCal.focus);
  for(let i = 0; i < 42; i++){
    const d = statsAddDays(start, i), key = statsKey(d);
    const btn = statsEl("button", "statday", String(d.getDate()));
    btn.type = "button";
    btn.dataset.d = key;
    if(d.getMonth() !== v.getMonth()) btn.classList.add("out");
    if(d < lo || d > hi){ btn.classList.add("off"); btn.setAttribute("aria-disabled", "true"); }
    if(a && b && key >= a && key <= b) btn.classList.add("inrange");
    if(key === own){ btn.classList.add("sel"); btn.setAttribute("aria-pressed", "true"); }
    if(key === todayKey) btn.classList.add("today");
    btn.setAttribute("aria-label", statsDate(d, {day: "numeric", month: "long", year: "numeric"}));
    btn.tabIndex = key === focusKey ? 0 : -1;
    btn.onclick = ()=>statsCalPick(d);
    grid.appendChild(btn);
  }
  el.appendChild(grid);
  const foot = statsEl("div", "statcalfoot");
  const today = statsEl("button", "mini", L.statscaltoday);
  today.type = "button";
  today.onclick = ()=>statsCalPick(hi);
  foot.appendChild(today);
  el.appendChild(foot);
  statsCalPlace();
  if(focus){
    const f = grid.querySelector('[tabindex="0"]');
    if(f) f.focus();
  }
}
function statsCalKey(e){
  if(!statsCal || !e.target.classList || !e.target.classList.contains("statday")) return;
  const steps = {ArrowLeft: -1, ArrowRight: 1, ArrowUp: -7, ArrowDown: 7};
  const f = statsCal.focus;
  let d = null;
  if(steps[e.key] !== undefined) d = statsAddDays(f, steps[e.key]);
  else if(e.key === "PageUp" || e.key === "PageDown"){
    const t = new Date(f.getFullYear(), f.getMonth() + (e.key === "PageUp" ? -1 : 1), 1);
    d = new Date(t.getFullYear(), t.getMonth(), Math.min(f.getDate(), new Date(t.getFullYear(), t.getMonth() + 1, 0).getDate()));
  }
  else if(e.key === "Home") d = statsAddDays(f, -((f.getDay() + 6) % 7));
  else if(e.key === "End") d = statsAddDays(f, 6 - ((f.getDay() + 6) % 7));
  if(!d) return;
  e.preventDefault();
  e.stopPropagation();
  statsCal.focus = statsCalClamp(d);
  statsCal.view = new Date(statsCal.focus.getFullYear(), statsCal.focus.getMonth(), 1);
  statsCalDraw(true);
}
function statsWpmPaint(el){
  if(!el) return;
  const lo = Number(el.min) || 0, hi = Number(el.max) || 100;
  el.style.setProperty("--p", String(Math.max(0, Math.min(1, (Number(el.value) - lo) / ((hi - lo) || 1)))));
}
function statsWpmInput(v){
  statsWpm = statsClampWpm(v);
  CFG.stats_typing_wpm = statsWpm;
  statsWpmPaint(document.getElementById("stats_typing_wpm"));
  statsSet("stats_wpm_v", pluralOf(L.statswpm, statsWpm));
  const rep = statsData || {};
  const p = rep.period;
  if(p && rep.empty === false){
    const sv = statsSaved(p.words, p.speech_ms, statsWpm);
    statsSet("stats_saved", "≈" + STATS_NB + statsHM(sv.saved), false);
    statsSet("stats_saved_u", statsWhy(sv));
  }
  renderStatsCard(null);
}
function initStats(){
  statsWpm = statsClampWpm(CFG.stats_typing_wpm);
  statsSel = statsNormal({period: CFG.stats_period, from: CFG.stats_from, to: CFG.stats_to});
  const wpm = document.getElementById("stats_typing_wpm");
  if(wpm){
    wpm.value = String(statsWpm);
    statsWpmPaint(wpm);
    wpm.addEventListener("input", ()=>statsWpmInput(wpm.value));
  }
  document.querySelectorAll("#stats_chips .statchip").forEach(b=>{
    b.onclick = ()=>statsPick(b.dataset.v, false);
  });
  document.querySelectorAll("#state_stats_chips .statchip").forEach(b=>{
    b.onclick = ()=>statsPick(b.dataset.v, b.dataset.v === "custom");
  });
  ["stats_from", "stats_to"].forEach(id=>{
    const b = document.getElementById(id);
    if(b) b.addEventListener("click", ()=>statsCalOpen(b));
  });
  if(window.ResizeObserver){
    const ro = new ResizeObserver(()=>{
      statsSize(document.getElementById("stats_chart"));
      statsSize(document.getElementById("state_stats_chart"));
      statsFitHead();
    });
    ["stats_chart", "state_stats_chart", "state_stats"].forEach(id=>{ const e = document.getElementById(id); if(e) ro.observe(e); });
  }
  const reset = document.getElementById("stats_reset");
  if(reset) reset.onclick = async ()=>{
    if(!await askConfirm(L.statsresetask, L.statsreset, null, L.mtstats)) return;
    await appStatsReset();
    await refreshStats();
    refreshState();
  };
  statsPaintChips();
  renderStats();
  refreshStats();
}
function initStateScreen(){
  const enable = document.getElementById("state_enable");
  if(enable) enable.onclick = async ()=>{ await appToggleEnabled(); refreshState(); };
  const unload = document.getElementById("state_unload");
  if(unload) unload.onclick = async ()=>{
    if(unload.dataset.busy) return;
    unload.dataset.busy = "1";
    unload.disabled = true;
    await appUnloadEngines();
    delete unload.dataset.busy;
    toast(L.unloaded, "ok");
    refreshState();
  };
  const srvGo = document.getElementById("state_srv_go");
  if(srvGo) srvGo.onclick = ()=>jumpTo("system:stt_srv_card");
  const updBtn = document.getElementById("state_upd_btn");
  if(updBtn) updBtn.onclick = async ()=>{
    if(updBtn.dataset.busy) return;
    if(updBtn.dataset.mode === "update"){
      stateUpdNote(L.stupddl, "");
      appDoUpdate(curTab);
      return;
    }
    updBtn.dataset.busy = "1";
    const was = updBtn.textContent;
    updBtn.textContent = L.micchecking;
    const r = JSON.parse(await appCheckUpdate());
    delete updBtn.dataset.busy;
    updBtn.textContent = was;
    if(r.error){ stateUpdNote(L.upderr, "bad"); return; }
    stateUpdNote(r.newer ? L.updavail.replace("%s", r.latest) : L.stupdok, r.newer ? "" : "ok");
    refreshState();
  };

  document.querySelectorAll("[data-goto]").forEach(b=>{ b.onclick = ()=>jumpTo(b.dataset.goto); });
  setInterval(refreshState, 1500);
  startMeter("state_mic_bar", "p-state", null);
  refreshState();
}
let langModels = Object.assign({}, CFG.lang_models || {});
const DEFAULT_MODEL = CFG._default_model || "nemotron-3.5";
let modelRowsCache = [];
const TR_GETW = "medium-q5_0";
let trGetwAsked = false;
const presetLangs = [["auto", ""], ["de", "Deutsch"], ["en", "English"], ["es", "Español"], ["fr", "Français"], ["it", "Italiano"], ["pl", "Polski"], ["uk", "Українська"], ["ru", "Русский"]];
function rowById(id){ return modelRowsCache.find(m=>m.id===id) || null; }
function eligibleFor(m, lang){
  if(lang === "auto") return !!m.auto;
  return m.langs === "*" || (m.langs || "").split(",").includes(lang);
}
function effectiveFor(lang){
  const own = langModels[lang];
  if(own && rowById(own)) return own;
  if(lang !== "auto"){
    const uni = langModels["auto"];
    if(uni && rowById(uni)) return uni;
  }
  return DEFAULT_MODEL;
}
function curLang(){
  const el = document.getElementById("language");
  return (el && el.value) || "auto";
}
async function assignModel(lang, id){
  const row = rowById(id);
  if(!row) return;
  if(!eligibleFor(row, lang)){
    toast(L.notforlang.replace("%s", row.name), "warn");
    return;
  }
  const trSw = document.getElementById("tr_default");
  if(trSw && trSw.checked && !trSw.disabled && !row.translate && !trWhisperFallback()){
    if(!await askConfirm(L.trmodeldlg.replace("%s", row.name), L.trconfirm, null, L.mttroff)){
      refreshModels();
      return;
    }
    trSw.checked = false;
  }
  if(row.state === "absent" && !row.manual){
    const size = row.size ? sizeLabel(row.size) : "";
    if(!await askConfirm(L.dlask.replace("%s", row.name).replace("%s", size), L.dlstart, null, L.mtdl)){
      refreshModels();
      return;
    }
    pendingDl = row.id;
    pendingAssign = {lang: lang, id: row.id, had: Object.prototype.hasOwnProperty.call(langModels, lang), prev: langModels[lang]};
    await appModelDl(row.id);
  }
  langModels[lang] = id;
  await doSave();
  refreshModels();
}
let openLang = null;
const REC_MODEL = CFG._rec_models || {};
function langWord(m){
  if(m.custom) return L.langsq;
  if(m.langs === "*") return L.langsc.replace("%d", "99");
  const parts = (m.langs || "").split(",").filter(Boolean);
  if(parts.length > 1) return L.langsc.replace("%d", String(parts.length));
  const native = (presetLangs.find(p=>p[0]===m.langs) || [])[1];
  return native || (m.langs || "").toUpperCase();
}
function trWord(m){
  if(!m.translate) return "";
  if(m.trlangs) return L.translist.replace("%s", m.trlangs.toUpperCase().split(",").join(", "));
  const n = m.langs === "*" ? 99 : (m.langs || "").split(",").filter(Boolean).length;
  return L.tren.replace("%d", String(n));
}
function renderLangs(){
  const box = document.getElementById("langlist");
  if(!box) return;
  const sc = document.querySelector(".content");
  const keepScroll = sc ? sc.scrollTop : 0;
  box.innerHTML = "";
  const dls = modelRowsCache.filter(m=>m.state === "downloading");
  if(dls.length){
    const d = document.createElement("div");
    d.className = "dlline";
    d.textContent = "⇩ " + L.dlgoing + " " + dls.map(m=>m.name + " · " + (m.pct > 0 ? m.pct + "%" : "…")).join(" · ");
    box.appendChild(d);
  }
  presetLangs.forEach(([lang, native])=>{
    const inherit = lang !== "auto" && !(langModels[lang] && rowById(langModels[lang]));
    const m = rowById(effectiveFor(lang));
    const row = document.createElement("div");
    row.className = "lrow" + (inherit ? " dim" : "") + (openLang === lang ? " open" : "");
    row.dataset.lang = lang;
    const pct = m && m.state === "downloading" ? ' <span class="mpct" data-id="' + m.id + '">' + (m.pct > 0 ? m.pct + "%" : "…") + '</span>' : "";
    row.innerHTML = '<span class="plang">' + (lang === "auto" ? L.recauto : native) + '</span>' +
      '<span class="lmodel">' + (inherit ? L.asauto + ' · ' : '') + esc(m ? m.name : "—") + pct + '</span>' +
      (langKeys[lang] ? '<span class="lkey">' + esc(langKeys[lang]) + '</span>' : '') +
      '<span class="larr">' + (openLang === lang ? "▲" : "▼") + '</span>';
    row.onclick = ()=>{ openLang = openLang === lang ? null : lang; renderLangs(); };
    box.appendChild(row);
    if(openLang === lang) box.appendChild(buildPicker(lang));
  });
  if(sc) sc.scrollTop = keepScroll;
}
function buildLangKeyRow(lang){
  const key = langKeys[lang] || "";
  const row = document.createElement("div");
  row.className = "lkeyrow";
  row.innerHTML = '<span class="lkeylbl">' + L.langkey + '</span>' +
    '<button type="button" class="hotkey-val" data-k="cap">' + (key ? esc(key) : L.langkeyset) + '</button>' +
    (key ? '<button type="button" class="iconbtn danger" data-k="clear" title="' + L.langkeyclear + '">&#10005;</button>' : '') +
    '<span class="hint">' + L.langkeyhint + '</span>';
  row.querySelector('[data-k="cap"]').onclick = (e)=>{ e.stopPropagation(); captureFor = "lang:" + lang; appCaptureCombo(); };
  const clear = row.querySelector('[data-k="clear"]');
  if(clear) clear.onclick = (e)=>{ e.stopPropagation(); setLangKey(lang, ""); };
  return row;
}
async function setLangKey(lang, combo){
  const prev = langKeys[lang];
  if(combo) langKeys[lang] = combo; else delete langKeys[lang];
  const r = await doSave();
  if(r && r.severity === "error"){
    if(prev) langKeys[lang] = prev; else delete langKeys[lang];
  }
  renderLangs();
}
function pluralCount(n){
  return pluralOf(L.libcount, n);
}
function fmtText(text, ...vals){
  let out = String(text || "");
  vals.forEach(v=>{ out = out.replace("%s", ()=>String(v)); });
  return out;
}
function jumpChip(target, text, tip){
  return '<span class="hfhome jump" role="link" tabindex="0" data-jump="'+esc(target)+'" title="'+esc(tip)+'">'+esc(text)+' →</span>';
}
function blockChip(id, block){
  return jumpChip("library:" + id, L.navlib + ": " + block, fmtText(L.jumpblock, L.navlib, block));
}
function useSpot(kind){
  if(kind === "asr") return jumpChip("models:langlist", L.navlangs, fmtText(L.jumpblock, L.navlangs, L.presets));
  if(kind === "llm") return jumpChip("post:src_local", L.navpost, fmtText(L.jumpcard, L.navpost, L.srclocal));
  return jumpChip("subs:subs_src_quality", L.navsubs, fmtText(L.jumpcard, L.navsubs, L.whoq));
}
let jumpTimer = 0;
function jumpTarget(id){
  if(!id) return null;
  if(id.indexOf("lang=") === 0){
    const lang = id.slice(5);
    openLang = lang;
    renderLangs();
    return document.querySelector('#langlist .lrow[data-lang="' + lang + '"]');
  }
  const el = document.getElementById(id);
  if(!el) return null;
  if(el.matches(".row, .srccard, .librow, .lrow, .wh, .blklbl, .stcard, .stplate")) return el;
  if(el.matches("input, select, textarea, button")) return el.closest(".row, .srccard") || el;
  const card = el.closest(".srccard");
  if(card) return card;
  const block = el.closest(".card") || el;
  return block.querySelector(".blklbl") || block;
}
function flashJump(el){
  clearTimeout(jumpTimer);
  document.querySelectorAll(".jumphit").forEach(x=>x.classList.remove("jumphit"));
  void el.offsetWidth;
  el.classList.add("jumphit");
  jumpTimer = setTimeout(()=>el.classList.remove("jumphit"), 2400);
}
function revealTarget(el){
  const content = document.querySelector(".content");
  if(content) content.scrollTop += el.getBoundingClientRect().top - content.getBoundingClientRect().top - 14;
  flashJump(el);
  const own = el.matches("input, select, textarea, button, [tabindex]:not([tabindex='-1'])") ? el : null;
  let ctl = own || el.querySelector("input:not([type=hidden]):not([disabled]), select:not([disabled]), textarea:not([disabled]), button:not([disabled]), [tabindex]:not([tabindex='-1'])");
  if(!ctl){
    if(!el.hasAttribute("tabindex")) el.setAttribute("tabindex", "-1");
    ctl = el;
  }
  if(ctl.focus) ctl.focus({preventScroll: true});
}
function jumpTo(spec){
  spec = String(spec || "");
  const at = spec.indexOf(":");
  let tab = at < 0 ? spec : spec.slice(0, at);
  const id = at < 0 ? "" : spec.slice(at + 1);
  if(typeof tabAlias === "object" && tabAlias[tab]) tab = tabAlias[tab];
  clearTimeout(jumpTimer);
  document.querySelectorAll(".jumphit").forEach(x=>x.classList.remove("jumphit"));
  show(tab);
  const el = jumpTarget(id);
  if(!el) return;
  revealTarget(el);
}
function initJumps(){
  document.addEventListener("click", e=>{
    const j = e.target.closest && e.target.closest("[data-jump]");
    if(!j) return;
    e.preventDefault();
    e.stopPropagation();
    jumpTo(j.dataset.jump);
  }, true);
  document.addEventListener("keydown", e=>{
    if(e.key !== "Enter" && e.key !== " ") return;
    const j = e.target.closest && e.target.closest("[data-jump]");
    if(!j) return;
    e.preventDefault();
    e.stopPropagation();
    jumpTo(j.dataset.jump);
  }, true);
}
function modelBarsHtml(m){
  const bar = (label, v)=>'<span class="mbar"><span class="mbl">'+label+'</span><span class="mtrack"><i style="width:'+(v*20)+'%"></i></span></span>';
  return (m.accuracy || m.speed) ? '<span class="mbars">'+bar(L.acc, m.accuracy||0)+bar(L.spd, m.speed||0)+'</span>' : "";
}
function modelMetaHtml(m){
  const langNames = m.langs && m.langs !== "*" ? m.langs.split(",").map(c=>trLangName(c.trim())).join(", ") : "";
  const langChip = '<span class="pmt"'+(langNames && m.langs.includes(",") ? ' data-tip="'+esc(langNames)+'"' : '')+'>'+esc(langWord(m))+'</span>';
  const trNames = m.translate && m.trlangs ? m.trlangs.split(",").map(c=>trLangName(c.trim())).join(", ") : "";
  const trChip = m.translate ? '<span class="pmt"'+(trNames ? ' data-tip="'+esc(trNames)+'"' : '')+'>'+esc(trWord(m))+'</span>' : '';
  return langChip + trChip + (m.ram ? '<span class="pram">'+esc(fmtText(L.ramabout, sizeLabel(m.ram)))+'</span>' : '');
}
function libSlot(html){ return '<span class="libslot">'+(html || "")+'</span>'; }
function libIcon(cls, title, act, html){
  return '<button type="button" class="'+cls+'" title="'+esc(title)+'" aria-label="'+esc(title)+'" data-lib="'+act+'">'+html+'</button>';
}
function libAct(m, o){
  if(m.state === "downloading") return '<span class="mpct">'+(m.pct > 0 ? m.pct + "%" : "…")+'</span>'+libSlot()+libSlot(libIcon("iconbtn danger", L.dlcancel, "cancel", "&#10005;"));
  const size = '<span class="psize">'+(m.size ? sizeLabel(m.size) : "")+'</span>';
  if(m.state === "absent") return size+libSlot()+libSlot(o.canGet === false || m.manual ? "" : libIcon("iconbtn", L.dl, "dl", I_DL));
  return size+libSlot(m.loaded && o.on.unload ? libIcon("iconbtn", L.llmeject, "unload", I_EJECT) : "")+libSlot(libIcon("iconbtn danger", L.del, "del", "&#10005;"));
}
function libUse(text, kind){
  if(text) return esc(text);
  return '<span class="libidle">'+esc(L.libunused)+'</span><span class="libturn">'+esc(L.libturnon)+' '+useSpot(kind)+'</span>';
}
function libraryRow(m, o){
  const row = document.createElement("div");
  row.className = "lrow librow";
  row.dataset.key = o.key;
  const info = o.info && m.desc ? '<span class="pinfo" data-tip="'+esc(m.desc)+'">i</span>' : "";
  const chip = m.loaded ? '<span class="pchip">'+esc(L.llminmem)+'</span>' : "";
  const meta = chip + (o.meta !== undefined ? o.meta : modelMetaHtml(m));
  row.innerHTML = '<div class="libmain">' +
      '<div class="libl1"><span class="pname"><span class="pnm">'+esc(m.name)+'</span>'+info+'</span><span class="lmodel">'+(o.note || "")+'</span></div>' +
      (meta ? '<div class="libl2">'+meta+'</div>' : "") + (o.extra || "") +
    '</div>' +
    '<div class="libbars">'+(o.kind === "asr" ? modelBarsHtml(m) : "")+'</div>' +
    '<span class="pact">'+libAct(m, o)+'</span>';
  row.querySelectorAll("[data-lib]").forEach(b=>{
    b.onclick = async e=>{
      e.stopPropagation();
      const fn = o.on[b.dataset.lib];
      if(fn) await fn();
    };
  });
  row.querySelectorAll("[data-terms]").forEach(t=>{
    const terms = ()=>o.terms ? o.terms() : appTrModel("terms:" + t.dataset.terms);
    t.onclick = e=>{ e.stopPropagation(); terms(); };
    t.onkeydown = e=>{ if(e.key === "Enter" || e.key === " "){ e.preventDefault(); terms(); } };
  });
  return row;
}
function asrUse(m){
  const langs = presetLangs.map(p=>p[0]).filter(l=>effectiveFor(l) === m.id);
  const subs = effectiveFor(subsSpeech()) === m.id;
  if(!langs.length) return subs ? L.libusesubs : "";
  const names = langs.length === presetLangs.length ? L.alllangs : langsPretty(langs.map(l=>l === "auto" ? L.recauto : l.toUpperCase()).join(", "));
  return fmtText(subs ? L.libusedictsubs : L.libusedict, names);
}
function autoReplacement(goneId){
  const ok = modelRowsCache.filter(m=>m.id !== goneId && m.auto && (m.state === "installed" || m.state === "active"));
  for(const id of [REC_MODEL.auto || DEFAULT_MODEL, CFG._legacy_model]){
    const hit = ok.find(m=>m.id === id);
    if(hit) return hit;
  }
  return ok.slice().sort((a, b)=>(b.accuracy || 0) - (a.accuracy || 0) || a.name.localeCompare(b.name))[0] || null;
}
async function libDeleteAsr(m){
  const use = asrUse(m);
  const autoHit = effectiveFor("auto") === m.id;
  const repl = autoHit ? autoReplacement(m.id) : null;
  let ask = fmtText(L.confirmdel, m.name);
  if(use && autoHit && repl) ask = fmtText(L.libdelauto, m.name, use, repl.name);
  else if(use && autoHit) ask = fmtText(L.libdellast, m.name, use);
  else if(use){
    const autoId = effectiveFor("auto");
    const autoHave = modelRowsCache.some(r=>r.id === autoId && (r.state === "installed" || r.state === "active"));
    ask = fmtText(autoHave ? L.libdellangs : L.libdelnoauto, m.name, use);
  }
  if(!await askConfirm(ask, L.del, null, L.mtdel)) return;
  let changed = false;
  Object.keys(langModels).forEach(l=>{
    if(l !== "auto" && langModels[l] === m.id){ delete langModels[l]; changed = true; }
  });
  if(autoHit){
    if(repl) langModels.auto = repl.id;
    else delete langModels.auto;
    changed = true;
  }
  if(changed) await doSave();
  toast(await appModelDel(m.id, true));
  await refreshModels();
  refreshState();
}
let librarySig = "";
function renderLibrary(){
  const have = document.getElementById("lib_have_list"), get = document.getElementById("lib_get_list");
  if(!have || !get) return;
  const asr = modelRowsCache.slice().sort((a, b)=>a.name.localeCompare(b.name));
  const llm = ((llmRam && llmRam.installed) || []).slice().sort((a, b)=>a.file.localeCompare(b.file));
  const trms = trmRows().filter(r=>!r.own);
  const trmUsed = subsOn() && subsWho === "quality";
  const ownUse = file=>trmUsed && trmRows().some(r=>r.own && r.chosen && r.file === file);
  const pn = punctInfo();
  const punctUsed = pn.state === "ready" && !!pn.on;
  const sig = JSON.stringify([asr.map(m=>[m.id, m.state, m.pct, m.loaded, m.err, asrUse(m)]), llm, selLLM, trms.map(r=>[r.id, r.state, r.pct, r.fits, r.running, r.err, r.chosen]), trmRows().filter(r=>r.own && r.chosen).map(r=>r.file), subsModel().card_mb, trmUsed, [pn.state, pn.pct, pn.err, pn.running, punctUsed]]);
  if(sig === librarySig) return;
  librarySig = sig;

  const asrHave = asr.filter(m=>m.state === "installed" || m.state === "active");
  const trHave = trms.filter(r=>r.state === "ready");
  const punctHave = pn.state === "ready";
  const count = asrHave.length + llm.length + trHave.length + (punctHave ? 1 : 0);
  const mb = asrHave.reduce((s, m)=>s + (m.size || 0), 0) + llm.reduce((s, m)=>s + (m.size || 0), 0) + trHave.reduce((s, r)=>s + (r.size || 0), 0) + (punctHave ? pn.size || 0 : 0);
  document.getElementById("lib_have_total").textContent = count ? pluralCount(count) + " · " + sizeLabel(mb) : "";

  const haveList = [], getList = [];
  asrHave.forEach(m=>{
    haveList.push([m, {key: "asr:" + m.id, kind: "asr", info: true, note: libUse(asrUse(m), "asr"), on: {
      del: ()=>libDeleteAsr(m),
      unload: async ()=>{ await appUnloadRecognition(); toast(L.unloaded, "ok"); await refreshModels(); setTimeout(refreshModels, 1200); }
    }}]);
  });
  llm.forEach(f=>{
    const use = [selLLM === f.file ? L.libusepost : "", ownUse(f.file) ? L.libusetr : ""].filter(Boolean).join("; ");
    const m = {id: "llm:" + f.file, name: f.file, size: f.size, state: "installed", loaded: f.loaded};
    haveList.push([m, {key: "llm:" + f.file, kind: "llm", meta: f.need ? '<span class="pram">'+esc(fmtText(L.ramabout, sizeLabel(f.need)))+'</span>' : "", note: libUse(use, "llm"), on: {
      unload: async ()=>{ await appLLMUnload(); refreshLLM(); },
      del: async ()=>{
        if(!await askConfirm(use ? fmtText(L.libdelused, f.file, use) : fmtText(L.confirmdel, f.file), L.del, null, L.mtdel)) return;
        toast(await appLLMDel(f.file));
        if(selLLM === f.file) selLLM = null;
        refreshLLM();
        refreshState();
      }
    }}]);
  });
  const trmItem = r=>({id: "trm:" + r.id, name: r.name, desc: fmtText(L.trmlibtip, trmFeat(r)), size: r.size, pct: r.state === "checking" ? 0 : r.pct, loaded: !!r.running,
    state: r.state === "ready" ? "installed" : (r.state === "downloading" || r.state === "checking" ? "downloading" : "absent")});
  const trmMeta = r=>(r.rec ? '<span class="pmt">'+esc(L.trmrec)+'</span>' : "") + '<span class="pmt">'+esc(fmtText(L.trmvram, trmGB(r.vram)))+'</span>' +
    (r.fits ? '<span class="pmt">'+esc(L.trmfits)+'</span>' : '<span class="pdesc libwarn">'+esc(trmNoFit(r))+'</span>') +
    '<span class="hfhome" role="link" tabindex="0" data-terms="'+esc(r.id)+'" title="'+esc(L.trmterms)+'">'+esc(L.termsplate)+'</span>';
  trHave.forEach(r=>{
    const m = trmItem(r);
    const use = r.chosen && trmUsed ? L.libusetr : "";
    haveList.push([m, {key: m.id, kind: "trm", info: true, meta: trmMeta(r), note: use || r.fits ? libUse(use, "trm") : '<span class="libidle">'+esc(L.libunused)+'</span>', on: {
      del: async ()=>{
        if(!await askConfirm(use ? fmtText(L.libdelused, r.name, use) : fmtText(L.confirmdel, r.name), L.del, null, L.mtdel)) return;
        trModelAct("delete:" + r.id);
      }
    }}]);
  });
  const punctItem = {id: "punct", name: pn.name, desc: L.puncttip, size: pn.size, pct: pn.pct, loaded: !!pn.running,
    state: punctHave ? "installed" : (pn.state === "downloading" ? "downloading" : "absent")};
  const punctMeta = '<span class="pmt">'+esc(String(L.langsc || "").replace("%d", String(pn.langs || 0)))+'</span>' +
    '<span class="pram">'+esc(fmtText(L.ramabout, sizeLabel(pn.ram || 0)))+'</span>' +
    '<span class="hfhome" role="link" tabindex="0" data-terms="punct" title="'+esc(L.trmterms)+'">'+esc(L.termsplate)+'</span>';
  const punctTerms = ()=>appPunctModel("terms");
  if(punctHave) haveList.push([punctItem, {key: "punct", kind: "punct", info: true, meta: punctMeta, terms: punctTerms, note: esc(punctUsed ? L.punctused : L.punctfor), on: {
    del: async ()=>{
      if(!await askConfirm(punctUsed ? fmtText(L.punctdelused, pn.name, L.punctused) : fmtText(L.confirmdel, pn.name), L.del, null, L.mtdel)) return;
      await punctAct("delete");
    }
  }}]);
  asr.filter(m=>!m.custom && (m.state === "absent" || m.state === "downloading")).forEach(m=>{
    const notes = [];
    if(m.state === "absent" && m.manual) notes.push('<div class="libnote"><span class="pdesc libwarn">'+esc(L.manualnote)+'</span><button type="button" class="mini" data-lib="link">'+esc(L.manuallink)+' &#8599;</button></div>');
    if(m.state === "absent" && m.err) notes.push('<span class="pdesc perr">'+esc(m.err)+'</span>');
    getList.push([m, {key: "asr:" + m.id, kind: "asr", note: esc(m.desc || ""), extra: notes.join(""), on: {
      dl: async ()=>{ await appModelDl(m.id); pendingDl = m.id; refreshModels(); },
      cancel: async ()=>{ await appModelCancel(m.id); if(pendingDl === m.id) pendingDl = null; await undoAssign(m.id); refreshModels(); },
      link: async ()=>{ appModelLink(m.id); }
    }}]);
  });
  trms.filter(r=>r.state !== "ready").forEach(r=>{
    const m = trmItem(r);
    const notes = [];
    if(r.state === "bad") notes.push('<span class="pdesc perr">'+esc(L.trmbad)+'</span>');
    if(r.state === "error") notes.push('<span class="pdesc perr">'+esc(fmtText(L.trmerr, r.err || ""))+'</span>');
    getList.push([m, {key: m.id, kind: "trm", info: true, meta: trmMeta(r), note: esc(fmtText(L.trmlibfor, trmFeat(r))), extra: notes.join(""), canGet: !!r.fits, on: {
      dl: async ()=>{ trModelAct("download:" + r.id); },
      cancel: async ()=>{ trModelAct("cancel:" + r.id); }
    }}]);
  });
  if(!punctHave) getList.push([punctItem, {key: "punct", kind: "punct", info: true, meta: punctMeta, terms: punctTerms, note: esc(L.punctfor),
    extra: pn.state === "absent" && pn.err ? '<span class="pdesc perr">'+esc(fmtText(L.trmerr, pn.err))+'</span>' : "", on: {
    dl: async ()=>{ await punctAct("download"); },
    cancel: async ()=>{ await punctAct("cancel"); }
  }}]);

  [[have, haveList], [get, getList]].forEach(([box, list])=>{
    box.innerHTML = "";
    list.forEach(([m, o])=>box.appendChild(libraryRow(m, o)));
    box.style.display = list.length ? "" : "none";
  });
  document.getElementById("lib_have_none").style.display = haveList.length ? "none" : "";
  const hint = [];
  const isTrm = m=>String(m.id).indexOf("trm:") === 0;
  if(getList.some(([m])=>!isTrm(m) && m.id !== "punct")) hint.push(L.libgetasr);
  if(getList.some(([m])=>isTrm(m))) hint.push(fmtText(L.libgettrm, (trmRows().find(r=>r.rec) || {}).name || ""));
  if(getList.length) hint.push(L.libgetmove);
  const hintEl = document.getElementById("lib_get_hint");
  hintEl.textContent = hint.join(" ");
  hintEl.style.display = hint.length ? "" : "none";
  document.getElementById("lib_get_all").style.display = getList.length ? "none" : "";
}
function buildPicker(lang){
  const pick = document.createElement("div");
  pick.className = "lpick";
  pick.appendChild(buildLangKeyRow(lang));
  const eff = effectiveFor(lang);
  const explicit = lang === "auto" || !!(langModels[lang] && rowById(langModels[lang]));
  const rec = REC_MODEL[lang];
  const list = modelRowsCache.filter(m=>eligibleFor(m, lang) && (m.state !== "absent" || m.id === rec || (m.id === eff && explicit)))
    .sort((a,b)=>((a.state === "absent") - (b.state === "absent")) || a.name.localeCompare(b.name));
  list.forEach(m=>{
    const cur = m.id === eff && explicit;
    const card = document.createElement("div");
    card.className = "pcard" + (cur ? " cur" : "");
    card.dataset.id = m.id;
    const chip = m.id === rec ? '<span class="pchip">'+L.recchip+'</span>' : "";
    const bars = modelBarsHtml(m);
    let act = "";
    if(m.state === "downloading") act = '<span class="mpct" data-id="'+m.id+'">'+(m.pct>0?m.pct+"%":"…")+'</span><button class="iconbtn danger" title="'+L.dlcancel+'" data-a="cancel" data-id="'+m.id+'">&#10005;</button>';
    else if(m.state === "absent" && m.manual) act = '<button class="mini" data-a="link" data-id="'+m.id+'">'+L.manuallink+' &#8599;</button>';
    else if(m.state === "absent") act = '<span class="psize">'+esc(fmtText(L.notinstsize, sizeLabel(m.size || 0)))+'</span>';
    else if(cur) act = '<span class="pcur">&#10003;</span>';
    const note = m.state === "absent" && m.manual ? '<span class="pdesc" style="color:var(--amber)">'+L.manualnote+'</span>' : "";
    const errNote = m.state === "absent" && m.err ? '<span class="pdesc perr">'+esc(m.err)+'</span>' : "";
    const meta = modelMetaHtml(m);
    const sw = '<input type="checkbox" class="psw"'+(cur?' checked':'')+((m.state === "absent" && m.manual)?' disabled':'')+' data-sw="'+m.id+'">';
    const info = m.desc ? '<span class="pinfo" data-tip="'+esc(m.desc)+'">i</span>' : "";
    card.innerHTML = '<span class="ptop">'+sw+'<span class="pname"><span class="pnm">'+esc(m.name)+'</span>'+chip+info+'</span>'+bars+'</span>'+
      note+errNote+
      '<span class="pmeta">'+meta+'<span class="pact">'+act+'</span></span>';
    pick.appendChild(card);
  });
  if(!list.length){
    const none = document.createElement("div");
    none.className = "hint nonote";
    none.textContent = L.langnone;
    pick.appendChild(none);
  }
  const more = document.createElement("div");
  more.className = "hint jumpline";
  more.innerHTML = '<span>'+esc(L.langgetother)+'</span>'+blockChip("lib_get", L.libget);
  pick.appendChild(more);
  if(lang !== "auto" && langModels[lang]){
    const back = document.createElement("button");
    back.type = "button";
    back.className = "mini";
    back.textContent = L.backauto;
    back.onclick = async ()=>{ delete langModels[lang]; await doSave(); refreshModels(); };
    pick.appendChild(back);
  }
  wireModelActions(pick);
  pick.querySelectorAll("input.psw").forEach(sw=>{
    sw.addEventListener("click", e=>e.stopPropagation());
    sw.addEventListener("change", async e=>{
      e.stopPropagation();
      const id = sw.dataset.sw;
      if(sw.checked){ assignModel(lang, id); }
      else if(lang !== "auto" && langModels[lang] === id){
        delete langModels[lang];
        await doSave();
        refreshModels();
      } else {
        sw.checked = true;
      }
    });
  });
  return pick;
}
function wireModelActions(root){
  root.querySelectorAll("button[data-a]").forEach(b=>{
    b.onclick = async (e)=>{
      e.stopPropagation();
      if(b.dataset.a === "link"){ appModelLink(b.dataset.id); return; }
      if(b.dataset.a !== "cancel") return;
      await appModelCancel(b.dataset.id);
      if(pendingDl === b.dataset.id) pendingDl = null;
      await undoAssign(b.dataset.id);
      refreshModels();
    };
  });
}
function modelsSignature(rows){
  return rows.map(m=>[m.id, m.state, (m.serves||[]).join("+"), m.loaded?1:0, m.err||""].join(":")).join("|")
    + "@" + openLang + "@" + JSON.stringify(langModels) + "@" + JSON.stringify(langKeys) + "@" + curLang();
}
async function undoAssign(id, why){
  const mine = pendingAssign && pendingAssign.id === id;
  if(mine){
    const a = pendingAssign;
    pendingAssign = null;
    if(langModels[a.lang] === a.id){
      if(a.had) langModels[a.lang] = a.prev; else delete langModels[a.lang];
      await doSave();
      refreshModels();
      refreshState();
    }
  }
  if(why) toast(why, "error");
}
async function refreshModels(){

  const rows = JSON.parse(await appModels());
  modelRowsCache = rows;
  const activeRow = rows.find(m=>m.state==="active");
  activeModelId = activeRow ? activeRow.id : null;
  updateDictWarn();
  if(pendingDl){
    const row = rows.find(m=>m.id===pendingDl);
    if(!row){ pendingDl = null; }
    else if(row.state === "installed" || row.state === "active"){ pendingDl = null; pendingAssign = null; toast(L.mdlready, "ok"); refreshState(); }
    else if(row.state === "absent" && row.err){ pendingDl = null; undoAssign(row.id, row.err); }
  }
  const el = document.getElementById("langlist");
  const sig = modelsSignature(rows);
  let busy = rows.some(m=>m.state === "downloading");
  if(el.dataset.sig === sig && busy){
    rows.filter(m=>m.state === "downloading").forEach(m=>{
      el.querySelectorAll('.mpct[data-id="'+m.id+'"]').forEach(p=>{ p.textContent = m.pct > 0 ? m.pct + "%" : "…"; });
    });
    const dl = el.querySelector(".dlline");
    if(dl) dl.textContent = "⇩ " + L.dlgoing + " " + rows.filter(m=>m.state === "downloading").map(m=>m.name + " · " + (m.pct > 0 ? m.pct + "%" : "…")).join(" · ");
  } else {
    el.dataset.sig = sig;
    renderLangs();
  }
  syncTrControls();
  refreshSubsModel();
  renderLibrary();
  if(busy || pendingDl) setTimeout(refreshModels, 900);
}
function lockBg(){
  document.querySelectorAll(".content, .snav, .header").forEach(el=>el.setAttribute("inert", ""));
}
function unlockBg(){
  if(document.querySelector(".modal-bg")) return;
  document.querySelectorAll(".content, .snav, .header").forEach(el=>el.removeAttribute("inert"));
}
function mTitle(box, title){
  if(!title) return;
  const h = document.createElement("div");
  h.className = "mtitle";
  h.textContent = title;
  box.appendChild(h);
}
function askConfirm(text, okText, cancelText, title){
  return new Promise(resolve=>{
    const bg = document.createElement("div");
    bg.className = "modal-bg";
    const box = document.createElement("div");
    box.className = "modal";
    mTitle(box, title);
    const p = document.createElement("p");
    p.textContent = text;
    const row = document.createElement("div");
    row.className = "modal-btns";
    const yes = document.createElement("button");
    yes.type = "button";
    yes.className = "btn yes";
    yes.textContent = okText || L.ok;
    const no = document.createElement("button");
    no.type = "button";
    no.className = "btn ghost";
    no.textContent = cancelText || L.cancel;
    const from = document.activeElement;
    const done = v => {
      bg.remove();
      document.removeEventListener("keydown", onKey, true);
      unlockBg();
      if(from && from.focus) from.focus();
      resolve(v);
    };
    function onKey(e){
      if(e.key === "Escape"){ e.preventDefault(); done(false); return; }
      if(e.key === "Enter"){
        e.preventDefault();
        done(document.activeElement === yes);
        return;
      }
      if(e.key === "Tab"){
        e.preventDefault();
        (document.activeElement === no ? yes : no).focus();
      }
    }
    yes.onclick = ()=>done(true);
    no.onclick = ()=>done(false);
    bg.onclick = e => { if(e.target === bg) done(false); };
    document.addEventListener("keydown", onKey, true);
    row.appendChild(no);
    row.appendChild(yes);
    box.appendChild(p);
    box.appendChild(row);
    box.setAttribute("role", "dialog");
    box.setAttribute("aria-modal", "true");
    bg.appendChild(box);
    lockBg();
    document.body.appendChild(bg);
    no.focus();
  });
}
function toast(msg, severity, ms){
  if(!msg) return;
  const t = document.getElementById("st_saved");
  if(!t) return;
  t.textContent = msg;
  t.className = "stsaved" + (severity === "error" ? " bad" : severity === "warn" ? " warn" : "");
  clearTimeout(toast._t);
  toast._t = setTimeout(()=>{ t.textContent = ""; t.className = "stsaved"; }, ms || ((severity === "error" || severity === "warn") ? 6000 : 2200));
}

const numSels = ["threads","min_record_ms","max_record_seconds","silence_stop_ms","translate_ask_seconds","paste_delay_ms"];
function load(){
  document.getElementById("punctuation").value = CFG.punctuation || "model";
  document.getElementById("punctuation").addEventListener("change", updatePostWarn);
  trAll.forEach(l=>{ document.getElementById("tl_"+l).checked = (CFG.translate_ask_langs||[]).includes(l); });
  const trd = document.getElementById("tr_default");
  trd.checked = translateDefault || (CFG.translate_ask || "never") !== "never";
  trd.onchange = ()=>{ syncTrControls(); };
  document.getElementById("tr_getw_btn").onclick = trGetWhisper;
  const askSel = document.getElementById("translate_ask");
  let askPrev = askSel.value;
  askSel.addEventListener("change", async e=>{
    const tgt = document.getElementById("translate_target").value;
    const others = trAll.filter(l=>l !== tgt && document.getElementById("tl_"+l).checked);
    if(askSel.value === "never" && others.length > 0){
      e.stopPropagation();
      if(!await askConfirm(L.tronedlg.replace("%s", trLangName(tgt)), L.trconfirm, null, L.mttrone)){
        askSel.value = askPrev;
        syncTrControls();
        return;
      }
      askPrev = askSel.value;
      syncTrControls();
      doSave();
      return;
    }
    askPrev = askSel.value;
    syncTrControls();
  });
  const tgtSel = document.getElementById("translate_target");
  tgtSel.addEventListener("change", ()=>{
    const cb = document.getElementById("tl_"+tgtSel.value);
    if(cb && !cb.checked) cb.checked = true;
    syncTrControls();
  });
  trAll.forEach(l=>{
    const cb = document.getElementById("tl_"+l);
    cb.addEventListener("change", async e=>{
      if(!cb.checked && l === document.getElementById("translate_target").value){
        e.stopPropagation();
        cb.checked = true;
        await askAlert(L.trlockmsg.split("%s").join(trLangName(l)), L.trlockok, L.mttrlock);
        syncTrControls();
      }
    });
  });
  document.getElementById("language").addEventListener("change", ()=>{ syncTrControls(); });
  document.getElementById("hotkey_mode").addEventListener("change", syncSilenceRows);
  document.getElementById("silence_stop").addEventListener("change", syncSilenceRows);
  initDict();
  document.getElementById("mic_device").onchange = applyMic;
  document.getElementById("mic_refresh").onclick = refreshMics;
  const micChk = document.getElementById("mic_check");
  if(micChk) micChk.onclick = micCheck;
  const mChk = document.getElementById("mcheck");
  if(mChk) mChk.onclick = modelsCheck;
  refreshMics();
  startMicMeter();
  document.getElementById("hotkey").textContent = CFG.hotkey;
  document.getElementById("ver").textContent = CFG._version;
  document.getElementById("ver2").textContent = CFG._version;
  document.getElementById("threads").max = CFG._cpus || 16;
  bools.forEach(k=>document.getElementById(k).checked = !!CFG[k]);
  texts.forEach(k=>document.getElementById(k).value = CFG[k]||"");
  document.getElementById("server_url").value = remoteURL;
  nums.forEach(k=>document.getElementById(k).value = CFG[k]);
  const idleSel = document.getElementById("models_idle_minutes");
  if(idleSel){
    idleSel.value = String(CFG.models_idle_minutes || 0);
    if(!idleSel.value) idleSel.value = "0";
  }
  sels.forEach(k=>{
    const el=document.getElementById(k), v=CFG[k]||"auto";
    if(![...el.options].some(o=>o.value===v)){const o=document.createElement("option");o.value=v;o.textContent=v;el.appendChild(o);}
    el.value=v;
  });
  initTheme();
  numSels.forEach(k=>{
    const el = document.getElementById(k), v = String(CFG[k]);
    if(![...el.options].some(o=>o.value===v)){
      const o = document.createElement("option"); o.value = v; o.textContent = v; el.insertBefore(o, el.firstChild);
    }
    el.value = v;
  });
  syncTrControls();
  syncSilenceRows();
}
function syncSilenceRows(){
  const mode = document.getElementById("hotkey_mode");
  const sw = document.getElementById("silence_stop");
  const ms = document.getElementById("silence_stop_ms");
  if(!mode || !sw || !ms) return;
  const toggle = mode.value === "toggle";
  [[sw, !toggle], [ms, !toggle || !sw.checked]].forEach(([el, off])=>{
    const r = el.closest(".row");
    if(r) r.classList.toggle("dimmed", off);
    el.disabled = off;
  });
}
async function runPostTest(btn, url, model, timeout, key, errId){
  const was = btn.textContent;
  btn.disabled = true;
  btn.textContent = L.apitestrun;
  let r = {ok: false, message: "", severity: "error"};
  try {
    r = JSON.parse(await appPostTest(url || "", model || "", key || "", String(timeout || "")));
  } catch(e){
    r.message = String(e);
  }
  btn.disabled = false;
  btn.textContent = was;
  toast(r.message, r.severity);
  if(errId){
    const el = document.getElementById(errId);
    if(el) el.textContent = r.ok ? "" : r.message;
  } else {
    showPostErr(r.ok ? "" : r.message, true);
  }
  return r;
}
function showPostErr(msg, force){
  const el = document.getElementById("postapi_err");
  if(el) el.textContent = (force || postSource === "api") ? msg : "";
}
const API_VIEWS = [
  {sum: "api_sum", edit: "api_edit", clear: "api_clear", warn: "postapi_warn", none: ()=>L.apinone, warnText: ()=>L.postwarn},
  {sum: "subs_api_sum", edit: "subs_api_edit", clear: "subs_api_clear", warn: "subs_api_warn", none: ()=>L.subsapinone, warnText: ()=>L.subsapiwarn},
];
function syncPostWarn(){
  API_VIEWS.forEach(v=>{
    const note = document.getElementById(v.warn);
    if(note) note.textContent = postURL ? v.warnText() : "";
  });
}
async function updPostKeyState(){
  if(!window.appPostKeySet) return;
  apiKeySaved = !!(await appPostKeySet());
}
let apiKeySaved = false;
function renderApiSummary(){
  API_VIEWS.forEach(renderApiView);
}
function renderApiView(v){
  const box = document.getElementById(v.sum);
  const btn = document.getElementById(v.edit);
  if(!box) return;
  box.innerHTML = "";
  const line = (k, v, off)=>{
    const r = document.createElement("div");
    r.className = "sumrow";
    const a = document.createElement("span");
    a.className = "sumk";
    a.textContent = k;
    const b = document.createElement("span");
    b.className = "sumv" + (off ? " off" : "");
    b.textContent = v;
    r.appendChild(a); r.appendChild(b);
    box.appendChild(r);
  };
  const model = document.getElementById("post_api_model").value.trim();
  const timeout = document.getElementById("post_api_timeout_s").value;
  if(postURL){
    line(L.apisumurl, postURL);
    line(L.apisummodel, model || L.apinomodel, !model);
    line(L.apisumkey, apiKeySaved ? L.postkeyset : L.postkeynone, !apiKeySaved);
    line(L.apisumtimeout, timeout + " " + L.secshort);
  } else {
    line(L.apisumstate, v.none(), true);
  }
  if(btn) btn.textContent = postURL ? L.apiedit : L.apisetup;
  const clr = document.getElementById(v.clear);
  if(clr) clr.style.display = (postURL || apiKeySaved) ? "" : "none";
}
async function editPostAPI(fromSubs){
  const urlEl = document.getElementById("post_api_url");
  const modelEl = document.getElementById("post_api_model");
  const toEl = document.getElementById("post_api_timeout_s");
  const url = document.createElement("input");
  url.type = "text"; url.className = "apiurl"; url.value = postURL; url.placeholder = "https://api.openai.com/v1";
  const model = document.createElement("input");
  model.type = "text"; model.className = "apimodel"; model.value = modelEl.value; model.placeholder = "gpt-4.1-mini";
  const key = document.createElement("input");
  key.type = "password"; key.className = "apikey"; key.autocomplete = "off";
  const keyMask = "•".repeat(12);
  let keyTouched = false;
  key.value = apiKeySaved ? keyMask : "";
  key.addEventListener("input", ()=>{ keyTouched = true; });
  key.addEventListener("focus", ()=>{
    if(key.value !== keyMask) return;
    key.value = "";
    key.dispatchEvent(new Event("input", {bubbles: true}));
    keyTouched = false;
  });
  key.addEventListener("blur", ()=>{
    if(keyTouched || !apiKeySaved || key.value) return;
    key.value = keyMask;
    key.dispatchEvent(new Event("input", {bubbles: true}));
    keyTouched = false;
  });
  const timeout = document.createElement("input");
  timeout.type = "number";
  timeout.className = "apitimeout";
  timeout.min = "5"; timeout.max = "900"; timeout.step = "5";
  timeout.value = toEl.value || "120";
  let dropKey = false;
  const extras = [];
  if(apiKeySaved) extras.push({text: L.apikeydel, onClick: async ()=>{
    dropKey = true;
    const r = JSON.parse(await appSetPostKey(""));
    toast(r.message, r.severity);
    apiKeySaved = false;
    renderApiSummary();
  }});
  const ok = await formModal(L.fmsave, body=>{
    const sized = (el, w)=>{ el.style.flex = "0 0 " + w + "px"; el.style.width = w + "px"; return el; };
    body.appendChild(fmRow(sized(clearWrap(url), 300), L.postapiurl));
    body.appendChild(fmRow(sized(clearWrap(model), 300), L.postapimodel));
    body.appendChild(fmRow(sized(clearWrap(key), 300), L.postapikey, apiKeySaved ? L.postkeyset : ""));
    const towrap = document.createElement("span");
    towrap.className = "unitwrap";
    towrap.appendChild(numWrap(sized(timeout, 74)));
    const unit = document.createElement("span");
    unit.className = "unit";
    unit.textContent = L.secshort;
    towrap.appendChild(unit);
    body.appendChild(fmRow(towrap, L.postapitimeout));

  }, extras, L.apidlg, true);
  if(!ok || dropKey) return;
  const fresh = url.value.trim();
  if(fresh && fresh !== postURL && !await askConfirm(L.postask.replace("%s", fresh), null, null, L.mtpost)) return;
  postURL = fresh;
  urlEl.value = fresh;
  modelEl.value = model.value.trim();
  toEl.value = timeout.value;
  if(key.value && key.value !== keyMask){
    const r = JSON.parse(await appSetPostKey(key.value));
    toast(r.message, r.severity);
    await updPostKeyState();
  }
  const want = fresh ? "api" : "local";
  if(postSource !== want && !(fromSubs && want === "api")){
    postSource = want;
    applyPostState();
    refreshLLM();
  }
  syncPostWarn();
  renderApiSummary();
  updatePostWarn();
  doSave();
}
function initPostAPI(){
  const el = document.getElementById("post_api_url");
  if(!el) return;
  el.value = postURL;
  syncPostWarn();
  updPostKeyState().then(renderApiSummary);
  const edit = document.getElementById("api_edit");
  if(edit) edit.onclick = e=>{ e.stopPropagation(); editPostAPI(false); };
  const subsEdit = document.getElementById("subs_api_edit");
  if(subsEdit) subsEdit.onclick = e=>{ e.stopPropagation(); editPostAPI(true); };
  const clearServer = async (e, fromSubs)=>{
    e.stopPropagation();
    let ask = L.apiclearask;
    if(fromSubs && subsWho === "server" && subsOn()) ask += " " + L.subsapiclear;
    if(!await askConfirm(ask, L.apiclear, null, L.apidlg)) return;
    postURL = "";
    document.getElementById("post_api_url").value = "";
    document.getElementById("post_api_model").value = "";
    if(apiKeySaved){
      const r = JSON.parse(await appSetPostKey(""));
      toast(r.message, r.severity);
      apiKeySaved = false;
    }
    postSource = "local";
    postTestErr = "";
    showPostErr("", true);
    const subsErr = document.getElementById("subs_api_err");
    if(subsErr) subsErr.textContent = "";
    applyPostState();
    syncPostWarn();
    renderApiSummary();
    updatePostWarn();
    await doSave();
    refreshLLM();
  };
  const clear = document.getElementById("api_clear");
  if(clear) clear.onclick = e=>clearServer(e, false);
  const subsClear = document.getElementById("subs_api_clear");
  if(subsClear) subsClear.onclick = e=>clearServer(e, true);
  [["api_test", ""], ["subs_api_test", "subs_api_err"]].forEach(([id, errId])=>{
    const test = document.getElementById(id);
    if(test) test.onclick = e=>{
      e.stopPropagation();
      const to = document.getElementById("post_api_timeout_s");
      const md = document.getElementById("post_api_model");
      runPostTest(test, postURL, md ? md.value : "", to ? to.value : "", "", errId);
    };
  });
  const master = document.getElementById("post_enabled");
  master.checked = CFG.post_enabled !== false;
  master.addEventListener("change", e=>{ e.stopPropagation(); postEnabled = master.checked; applyPostState(); doSave(); });
  const pickPostSource = want=>{
    if(!postEnabled || postSource === want) return;
    postSource = want;
    applyPostState();
    doSave();
    refreshLLM();
  };
  document.querySelectorAll("#post_model_card input.srcpick").forEach(sw=>{
    sw.addEventListener("change", e=>{
      e.stopPropagation();
      if(postSyncing || !sw.checked) return;
      pickPostSource(sw.id === "pick_api" ? "api" : "local");
    });
  });
  [["src_local", "local"], ["src_api", "api"]].forEach(([id, want])=>{
    const card = document.getElementById(id);
    if(card) card.addEventListener("click", ()=>pickPostSource(want));
  });
  applyPostState();
}
function applyPostState(){
  updatePostWarn();
  ["post_model_card", "post_prompts_card"].forEach(id=>{
    const c = document.getElementById(id);
    if(c) c.classList.toggle("offdim", !postEnabled);
  });
  const mark = (id, pick, on)=>{
    const c = document.getElementById(id);
    if(c){
      c.classList.toggle("on", on);
      c.classList.toggle("idle", !on);
    }
    const sw = document.getElementById(pick);
    if(sw){
      sw.checked = on;
      sw.disabled = !postEnabled;
    }
  };
  postSyncing = true;
  mark("src_local", "pick_local", postSource !== "api");
  mark("src_api", "pick_api", postSource === "api");
  postSyncing = false;
}
function trWhisperFallback(){
  let best = null;
  modelRowsCache.forEach(m=>{
    if(m.engine !== "whisper" || !m.translate || m.custom) return;
    if(m.state !== "active" && m.state !== "installed") return;
    if(!best || (m.accuracy || 0) > (best.accuracy || 0)) best = m;
  });
  return best;
}
function trMuteRow(){
  if(!modelRowsCache.length) return null;
  const m = rowById(effectiveFor(curLang()));
  return m && !m.translate ? m : null;
}
function trUnavailRow(){
  const m = trMuteRow();
  if(!m) return null;
  return trWhisperFallback() ? null : m;
}
function trTargetsFor(){
  if(!modelRowsCache.length) return null;
  const m = rowById(effectiveFor(curLang()));
  if(!m || !m.translate) return trWhisperFallback() ? trAll.slice() : [];
  return m.trlangs ? m.trlangs.split(",") : trAll.slice();
}
async function trGetWhisper(){
  const get = rowById(TR_GETW);
  if(!get || get.state !== "absent") return;
  trGetwAsked = true;
  document.getElementById("tr_getw").style.display = "none";
  await appModelDl(TR_GETW);
  await refreshModels();
}
function syncTrControls(){
  const sw = document.getElementById("tr_default");
  const bad = trUnavailRow();
  if(bad && sw.checked) sw.checked = false;
  sw.disabled = !!bad;
  const on = sw.checked && !bad;
  const mode = document.getElementById("translate_ask").value;
  const tsel = document.getElementById("translate_target");
  const allowed = trTargetsFor();
  if(allowed !== null){
    [...tsel.options].forEach(o=>{ o.disabled = !allowed.includes(o.value); });
    if(on && allowed.length && !allowed.includes(tsel.value)){
      tsel.value = allowed.includes("en") ? "en" : allowed[0];
      const forced = document.getElementById("tl_"+tsel.value);
      if(forced && !forced.checked) forced.checked = true;
    }
  }
  const tgt = tsel.value;
  tsel.disabled = !on;
  document.getElementById("translate_ask").disabled = !on;
  document.getElementById("translate_ask_seconds").disabled = !on || mode !== "timeout";
  trAll.forEach(l=>{
    const na = allowed !== null && !allowed.includes(l);
    document.getElementById("tl_"+l).disabled = !on || na || (mode === "never" && l !== tgt);
  });
  const un = document.getElementById("tr_unavail");
  const get = rowById(TR_GETW);
  const going = !!get && get.state === "downloading";
  if(un){
    const mute = (sw.checked || bad || trGetwAsked) ? trMuteRow() : null;
    const stand = mute ? trWhisperFallback() : null;
    un.style.display = mute ? "" : "none";
    if(mute){
      un.textContent = stand
        ? L.trstandin.replace("%s", mute.name).replace("%s", stand.name)
        : going
          ? "⇩ " + L.dlgoing + " " + get.name + " · " + (get.pct > 0 ? get.pct + "%" : "…")
          : L.trunavail.replace("%s", mute.name);
    }
  }
  const gw = document.getElementById("tr_getw");
  if(gw){
    const offer = !!bad && !!get && !get.manual && get.state === "absent";
    gw.style.display = offer ? "" : "none";
    if(offer){
      document.getElementById("tr_getw_btn").textContent = L.trgetw.replace("%s", get.name).replace("%d", String(get.size || 0));
      document.getElementById("tr_getw_err").textContent = get.err || "";
    }
  }
  const dimRow = (el, dim)=>{ const r = el && el.closest(".row"); if(r) r.classList.toggle("dimmed", dim); };
  dimRow(sw, !!bad);
  dimRow(document.getElementById("translate_target"), !on);
  dimRow(document.getElementById("translate_ask"), !on);
  dimRow(document.getElementById("translate_ask_seconds"), !on || mode !== "timeout");
  dimRow(document.getElementById("trlangs"), !on);
}
function askAlert(text, okText, title){
  return new Promise(resolve=>{
    const bg = document.createElement("div");
    bg.className = "modal-bg";
    const box = document.createElement("div");
    box.className = "modal";
    mTitle(box, title);
    const p = document.createElement("p");
    p.textContent = text;
    const row = document.createElement("div");
    row.className = "modal-btns";
    const yes = document.createElement("button");
    yes.type = "button";
    yes.className = "btn yes";
    yes.textContent = okText || L.ok;
    const done = ()=>{
      bg.remove();
      document.removeEventListener("keydown", onKey, true);
      unlockBg();
      resolve(true);
    };
    function onKey(e){
      if(e.key === "Escape" || e.key === "Enter"){ e.preventDefault(); done(); }
    }
    yes.onclick = done;
    bg.onclick = e=>{ if(e.target === bg) done(); };
    document.addEventListener("keydown", onKey, true);
    row.appendChild(yes);
    box.appendChild(p);
    box.appendChild(row);
    box.setAttribute("role", "dialog");
    box.setAttribute("aria-modal", "true");
    bg.appendChild(box);
    document.body.appendChild(bg);
    lockBg();
    yes.focus();
  });
}
function trLangName(code){
  const hit = presetLangs.find(p=>p[0]===code);
  return hit && hit[1] ? hit[1] : (code || "").toUpperCase();
}
function setHotkey(s, warn){
  CFG.hotkey=s;
  document.getElementById("hotkey").textContent=s;
  const w = document.getElementById("wiz_hot");
  if(w) w.textContent = s;
  if(warn) toast(warn, "warn");
}
async function doSave(){
  const micSel = document.getElementById("mic_device");
  const f={hotkey:CFG.hotkey, lang_models: langModels,
    overlay_position: OVP.pos,
    overlay_monitor: (document.getElementById("overlay_monitor")||{}).value || "",
    overlay_custom: OVP.custom,
    post_api_url: postURL,
    post_enabled: postEnabled,
    post_source: postSource,
    mic_device: micSel.value,
    punctuation: document.getElementById("punctuation").value,
    ui_level: "all",
    mic_device_name: micSel.value ? micSel.options[micSel.selectedIndex].textContent : "",
    whisper_prompt: dictWords.join(", "),
    translate_hotkey: translateHotkey,
    lang_hotkeys: langKeys,
    server_url: remoteURL,
    history_keep_min: keepMinutes(),
    stt_source: sttSource,
    translate_ask_langs: trAll.filter(l=>document.getElementById("tl_"+l).checked),
    active_profiles: activeProfiles,
    replacements: repls,
    commands: cmds,
    llm_model_file: selLLM||"",
    profiles: profiles,
    subtitles_language: (subsEl("subtitles_language")||{}).value || "auto",
    subtitles_hotkey: subsKey,
    subtitles_save: subsSave,
    subtitles_lines: parseInt((subsEl("subtitles_lines")||{}).value) || 3,
    subtitles_size: (subsEl("subtitles_size")||{}).value || "m",
    subtitles_custom: OVS.customDirty ? OVS.custom : null,
    subtitles_position: OVS.posDirty ? OVS.pos : null,
    subtitles_monitor: (subsEl("subtitles_monitor")||{}).value || "",
    subtitles_box: subsBoxReset ? {} : null,
    subtitles_translate_on: subsOn(),
    subtitles_translation_only: !!(subsEl("subtitles_translation_only")||{}).checked,
    subtitles_sentences: sentDirty ? !!(subsEl("subtitles_sentences")||{}).checked : null,
    subtitles_layout: subsLayout(),
    subtitles_source: listenSrc,
    subtitles_apps: listenApps,
    subtitles_mic: !!(subsEl("subtitles_mic")||{}).checked,
    models_idle_minutes: parseInt((document.getElementById("models_idle_minutes")||{}).value) || 0,
    stats_typing_wpm: statsWpm,
    stats_period: statsSel.period,
    stats_from: statsSel.from,
    stats_to: statsSel.to,
    subtitles_translate: subsTo(),
    subtitles_translator: subsWho,
    subtitles_model: subsModelPick,
    meeting_auto: !!(subsEl("meeting_auto")||{}).checked,
    meeting_language: meetLang};
  OVS.posDirty = false;
  OVS.customDirty = false;
  subsBoxReset = false;
  bools.forEach(k=>f[k]=document.getElementById(k).checked);
  texts.forEach(k=>f[k]=document.getElementById(k).value);
  f.server_exe = exeStored;
  nums.forEach(k=>f[k]=parseInt(document.getElementById(k).value)||0);
  sels.forEach(k=>f[k]=document.getElementById(k).value);
  const trSw = document.getElementById("tr_default");
  const trOnNow = trSw.checked && !trSw.disabled;
  f.translate_default = trOnNow && f.translate_ask === "never";
  if(!trOnNow) f.translate_ask = "never";
  const langChanged = f.ui_language !== (CFG.ui_language || "auto");
  const r = JSON.parse(await appSave(JSON.stringify(f)));
  if(f.subtitles_sentences !== null) sentDirty = false;
  if(langChanged){ appReload(wizOn ? "wizard" : curTab); return null; }
  toast(r.message, r.severity);
  refreshModels();
  refreshState();
  return r;
}
function equalizeEq(){
  const btns = [...document.querySelectorAll("button.mini.eq")];
  btns.forEach(b=>{ b.style.minWidth = ""; });
  const w = Math.max(0, ...btns.map(b=>b.getBoundingClientRect().width));
  if(w > 0) btns.forEach(b=>{ b.style.minWidth = Math.ceil(w) + "px"; });
}
let meetLang = CFG.meeting_language || "";
const meetTab = (()=>{
  const MODEL = "gemma-4-e4b", WAIT = 250;
  const SECTIONS = [["decided", L.meetdecided], ["todo", L.meettodo], ["open", L.meetopen], ["topics", L.meettopics]];
  const COUNTS = [["decided", L.meetndecided], ["todo", L.meetntodo], ["open", L.meetnopen]];
  const STAGES = {queue: L.meetstqueue, subs: L.meetstsubs, model: L.meetstmodel, load: L.meetstload, read: L.meetstread, write: L.meetstwrite};
  const PARTS = {read: L.meetstreadn, write: L.meetstwriten};
  const WHY = {empty: L.meetwempty, file: L.meetwfile, window: L.meetwwindow, noserver: L.meetwnoserver};
  const QUIET = ["model", "card", "gone", "busy", "stopped"];
  const st = {meet: {rev: 0, work: [], errs: {}, server: false, bin: true}, asked: -1, rows: [], total: 0, loaded: false, data: "",
    openId: "", doc: null, mark: null, tab: "sum", ver: "", sent: {}, ended: {}, listTop: 0, sumTop: 0, top: 0, talkTop: 0, shape: "", notice: "", mode: ""};
  let page, notice, home, list, findBox, openBox, find = ()=>"", findTimer = 0, listSeq = 0, docSeq = 0;
  const byId = id=>document.getElementById(id);
  const content = ()=>document.querySelector(".content");
  const pad = n=>String(n).padStart(2, "0");
  const clock = s=>pad(Math.floor(s / 3600) % 24) + ":" + pad(Math.floor(s / 60) % 60);

  function row(){ return trmRows().find(r=>r.id === MODEL) || null; }
  function can(){ const r = row(); return st.meet.server || !r || !!r.fits; }
  function ready(){ const r = row(); return st.meet.server || (!!r && r.state === "ready"); }
  function getting(){ const r = row(); return !!r && (r.state === "downloading" || r.state === "checking"); }
  function when(at){
    const d = new Date(at), opts = {day: "numeric", month: "long"};
    if(d.getFullYear() !== new Date().getFullYear()) opts.year = "numeric";
    let day = "";
    try{ day = new Intl.DateTimeFormat(statsUI(), opts).format(d); }catch(e){ day = d.toDateString(); }
    return day + ", " + pad(d.getHours()) + ":" + pad(d.getMinutes());
  }
  const titleOf = c=>(c.sum && c.sum.title) || c.title || "";
  const nameOf = c=>titleOf(c) || when(c.at);
  const metaOf = c=>(titleOf(c) ? when(c.at) + " · " : "") + statsHM(c.minutes);
  function workOf(id){
    if(st.ended[id]) return null;
    return st.meet.work.find(j=>j.id === id) || st.sent[id] || null;
  }
  function stageText(j){
    if(j.parts > 1 && PARTS[j.stage]) return fmtText(PARTS[j.stage], j.part, j.parts);
    return STAGES[j.stage] || STAGES.queue;
  }
  function errorText(id){
    const code = String(st.meet.errs[id] || "");
    if(!code || workOf(id) || QUIET.includes(code)) return "";
    if(code.startsWith("server:")) return fmtText(L.meeterr, fmtText(L.meetwserver, code.slice(7)));
    return fmtText(L.meeterr, WHY[code] || trmWhy(code));
  }

  function make(cls, text, tag){
    const e = document.createElement(tag || "div");
    if(cls) e.className = cls;
    if(text) e.textContent = text;
    return e;
  }
  function button(name, cls, text, act, off){
    const b = make(cls, text, "button");
    b.type = "button";
    b.dataset.a = name;
    b.dataset.k = "b:" + name;
    b.disabled = !!off;
    b.onclick = e=>{ e.stopPropagation(); act(); };
    return b;
  }
  function icon(name, cls, mark, hint, act){
    const b = button(name, "iconbtn" + (cls ? " " + cls : ""), "", act);
    b.innerHTML = mark;
    b.title = hint;
    b.setAttribute("aria-label", hint);
    return b;
  }
  function pressable(e, act){
    e.tabIndex = 0;
    e.setAttribute("role", "button");
    e.onclick = ()=>{
      const s = window.getSelection();
      if(s && !s.isCollapsed && s.getRangeAt(0).intersectsNode(e)) return;
      act();
    };
    e.onkeydown = k=>{
      if(k.target !== e || (k.key !== "Enter" && k.key !== " ")) return;
      k.preventDefault();
      act();
    };
  }

  function mode(){
    const w = Math.min(content().clientWidth, st.doc ? 1180 : 900) - 32;
    if(st.doc) return w >= 760 ? "split" : "flow";
    return w >= 700 ? "two" : "one";
  }
  function layout(){
    if(curTab !== "meetings") return;
    if(mode() !== st.mode){ paint(); return; }
    const head = openBox.querySelector(".mthead");
    page.style.setProperty("--ch", Math.ceil(content().clientHeight) + "px");
    page.style.setProperty("--hh", Math.ceil(head ? head.offsetHeight : 0) + "px");
    page.style.setProperty("--nh", Math.ceil(notice.childElementCount ? notice.offsetHeight + 14 : 0) + "px");
  }

  function paintNotice(){
    const r = row(), no = !can(), ok = ready(), saving = byId("subtitles_save").checked;
    ["meeting_auto", "meeting_language"].forEach(id=>{
      byId(id).disabled = no;
      byId(id).closest(".row").classList.toggle("dimmed", no);
    });
    let who = "";
    if(st.meet.server) who = L.meetwhoserver;
    else if(ok) who = fmtText(subsOn() && subsWho === "quality" && subsModel().id === MODEL ? L.meetwho : L.meetwhoonly, r.name);
    byId("meet_who").textContent = who;
    byId("meet_who").style.display = who ? "" : "none";
    const kind = ok || !r ? "" : no ? "card" : getting() ? "get" : "need";
    const sig = JSON.stringify([saving, kind, r && r.err, r && r.name, r && r.size]);
    if(sig !== st.notice){
      st.notice = sig;
      notice.textContent = "";
      const add = (text, btn)=>{
        const a = make("stalert");
        a.append(make("led warn", "", "i"), make("statext", text, "span"));
        if(btn) a.appendChild(btn);
        notice.appendChild(a);
        return a;
      };
      if(!saving) add(L.meetnosave, button("save", "mini", L.meetsaveon, ()=>{
        const box = byId("subtitles_save");
        box.checked = true;
        box.dispatchEvent(new Event("change", {bubbles: true}));
      }));
      if(kind === "card") add(L.meetnocard);
      if(kind === "get") add("", icon("cancel", "danger", "&#10005;", L.dlcancel, ()=>trModelAct("cancel:" + MODEL))).id = "meet_getting";
      if(kind === "need") add(r.err ? fmtText(L.trmerr, r.err) : fmtText(L.meetneed, r.name, sizeLabel(r.size || 0)), button("get", "mini", L.trmdl, ()=>trModelAct("download:" + MODEL)));
    }
    const line = byId("meet_getting");
    if(line) line.querySelector(".statext").textContent = fmtText(L.meetgetting, r.name, r.pct > 0 ? r.pct + "%" : "…");
  }

  async function ask(id, again){
    if(workOf(id)) return;
    if(!ready() && !getting()){
      const r = row();
      if(!r){ refreshState(); return; }
      if(!r.fits) return;
      if(!await askConfirm(fmtText(L.dlask, r.name, sizeLabel(r.size || 0)), L.dlstart, null, L.mtdl)) return;
      if(!ready() && !getting()) await appTrModel("download:" + MODEL);
      if(workOf(id)) return;
    }
    const others = st.meet.work.length + Object.keys(st.sent).length;
    st.sent[id] = {id: id, stage: others ? "queue" : !ready() ? "model" : st.meet.server ? "read" : "load", part: 0, parts: 0};
    paint();
    const code = await appMeetingMake(id, again);
    await refreshState();
    delete st.sent[id];
    paint();
    if(code === "gone") load();
  }
  async function stop(id){
    st.ended[id] = true;
    delete st.sent[id];
    paint();
    await appMeetingStop(id);
    await refreshState();
    delete st.ended[id];
    paint();
  }
  async function remove(c){
    if(!await askConfirm(fmtText(st.meet.bin === false ? L.meetdelgone : L.meetdelask, nameOf(c)), L.del, null, L.meetdeltitle)) return;
    const code = await appMeetingDelete(c.id);
    if(code && code !== "gone") toast(code === "busy" ? L.meetbusy : code, "error");
    else if(st.openId === c.id) closeDoc();
    load();
  }
  async function copy(c){
    const r = JSON.parse(await appMeetingCopy(plain(c)));
    toast(r.text, r.ok ? "ok" : "error");
  }
  async function openFile(c){
    const v = versionOf(c);
    if(!v || !await appMeetingOpen(c.id, v.kind)) load();
  }

  async function load(){
    const n = ++listSeq, q = find();
    st.asked = st.meet.rev;
    const r = JSON.parse(await appMeetings(q));
    if(n !== listSeq) return;
    let doc = null;
    if(st.openId){
      const k = ++docSeq;
      doc = JSON.parse(await appMeeting(st.openId));
      if(n !== listSeq || k !== docSeq) return;
      if(!doc || !doc.id) doc = null;
    }
    const first = !st.loaded;
    st.loaded = true;
    if(r.rev !== undefined) st.asked = r.rev;
    st.rows = r.items || [];
    st.total = r.total || 0;
    if(st.openId && !doc) closeDoc();
    if(doc){
      if(JSON.stringify(doc.sum) !== JSON.stringify(st.doc.sum)) st.mark = null;
      st.doc = doc;
    }
    const data = JSON.stringify([st.rows, st.total, q, doc]);
    if(data === st.data) return;
    st.data = data;
    paint();
    const found = first && page.querySelector(".hit");
    if(found && found.scrollIntoView) found.scrollIntoView({block: "center"});
  }
  async function open(id){
    const k = ++docSeq, top = content().scrollTop;
    const d = JSON.parse(await appMeeting(id));
    if(k !== docSeq) return;
    if(!d || !d.id){ load(); return; }
    Object.assign(st, {listTop: top, openId: id, doc: d, mark: null, tab: "sum", ver: "", sumTop: 0, top: 0, talkTop: 0});
    if(curTab !== "meetings") return;
    paint();
    content().scrollTop = 0;
    const b = openBox.querySelector(".mtback");
    if(b) b.focus({preventScroll: true});
  }
  function closeDoc(){
    if(!st.openId) return;
    docSeq++;
    st.openId = "";
    st.doc = null;
    st.mark = null;
    st.top = st.listTop;
    paint();
    if(curTab === "meetings") content().scrollTop = st.listTop;
  }
  function back(){
    if(!st.openId) return;
    const id = st.openId;
    closeDoc();
    const was = [...list.querySelectorAll("[data-id]")].find(e=>e.dataset.id === id);
    if(was) was.focus({preventScroll: true});
  }

  function versionOf(c){
    const all = c.versions || [];
    return all.find(v=>v.kind === st.ver) || all.find(v=>v.kind === "tr") || all[0] || null;
  }
  const linesOf = c=>(versionOf(c) || {lines: []}).lines || [];
  function placeOf(lines, at){
    if(!(at >= 0) || !lines.length) return -1;
    let lo = 0, hi = lines.length;
    while(lo < hi){
      const mid = (lo + hi) >> 1;
      if(lines[mid][0] <= at) lo = mid + 1; else hi = mid;
    }
    return Math.max(0, lo - 1);
  }
  function plain(c){
    const out = [nameOf(c), metaOf(c), "", L.meetbrief, c.sum.brief];
    SECTIONS.forEach(([k, title])=>{
      const rows = c.sum[k] || [];
      if(!rows.length) return;
      out.push("", title);
      rows.forEach(x=>out.push("- " + (x.name ? x.name + ". " : "") + x.text + (x.by ? " — " + x.by : "") + (x.at >= 0 ? " (" + clock(x.at) + ")" : "")));
    });
    return out.join("\n");
  }

  function work(id){
    const w = make("mtwork", "", "span"), s = make("mpct mtstage", stageText(workOf(id)), "span");
    s.dataset.of = id;
    w.append(s, icon("stop", "danger", "&#10005;", L.meetstop, ()=>stop(id)));
    return w;
  }
  function maker(id){
    if(workOf(id)) return work(id);
    if(!can()) return null;
    const bad = !!errorText(id);
    return button("make", "mini", bad ? L.meetretry : L.meetmake, ()=>ask(id, bad));
  }
  function errorLine(id){
    const t = errorText(id);
    return t ? make("mterr", t) : null;
  }

  function card(c){
    const d = make("stcard mtcard"), err = errorLine(c.id), foot = make("mtfoot");
    d.append(make("mtname", nameOf(c)), make("mtmeta", metaOf(c)), c.sum ? make("mtbrief", c.brief) : make("mtfirst", c.first));
    if(err) d.appendChild(err);
    if(!c.sum || workOf(c.id)){
      const m = maker(c.id);
      if(m) foot.appendChild(m);
    } else COUNTS.forEach(([k, text])=>{ if(c[k]) foot.appendChild(make("stbdg", fmtText(text, statsNum(c[k])), "span")); });
    if(foot.childElementCount) d.appendChild(foot);
    d.dataset.id = c.id;
    d.dataset.k = "c:" + c.id;
    pressable(d, ()=>open(c.id));
    return d;
  }
  function paintList(){
    list.textContent = "";
    list.className = "mtcards" + (st.mode === "two" ? " two" : "");
    if(!st.loaded) return;
    const q = find();
    findBox.style.display = st.total || q ? "" : "none";
    st.rows.forEach(c=>list.appendChild(card(c)));
    if(!st.rows.length) list.appendChild(make("histempty", st.total && q ? L.nofound : L.meetempty));
  }

  function item(kind, i, x, act){
    const key = kind + ":" + i, timed = x.at >= 0;
    const r = make("mtrow" + (timed ? "" : " still") + (st.mark && st.mark.key === key ? " on" : "")), text = make("mttext", "", "span");
    if(x.name) text.appendChild(make("", x.name, "b"));
    text.appendChild(document.createTextNode(x.text || ""));
    if(x.by) text.append(" ", make("mtwho", "— " + x.by, "span"));
    r.append(make("mttime", timed ? clock(x.at) : "", "span"), text);
    r.dataset.k = key;
    if(timed){
      r.title = L.meetplace;
      pressable(r, ()=>act(key, x.at));
    }
    return r;
  }
  function section(title, inside){
    const s = make("stcard mtsec");
    s.append(make("blklbl", title), ...inside);
    return s;
  }
  function summary(c, act){
    const out = [section(L.meetbrief, [make("mtbrief", c.sum.brief)])];
    SECTIONS.forEach(([k, title])=>{
      const rows = c.sum[k] || [];
      if(rows.length) out.push(section(title, rows.map((x, i)=>item(k, i, x, act))));
    });
    return out;
  }
  function fillTalk(box, c){
    const lines = linesOf(c), names = {}, hit = st.mark ? placeOf(lines, st.mark.at) : -1;
    ((c.sum && c.sum.topics) || []).forEach(x=>{
      const i = placeOf(lines, x.at);
      if(i >= 0 && x.name) (names[i] = names[i] || []).push(x.name);
    });
    let last = "";
    lines.forEach((l, i)=>{
      (names[i] || []).forEach(n=>{ box.appendChild(make("mttopic", n)); last = ""; });
      const t = clock(l[0]), r = make("mtrow still" + (i === hit ? " on" : ""));
      r.append(make("mttime", i === hit || t !== last ? t : "", "span"), make("mttext", l[1], "span"));
      r.dataset.line = i;
      box.appendChild(r);
      last = t;
    });
  }
  function chips(items, on, act, cls, label){
    const box = make("statchips sthchips " + cls);
    box.setAttribute("role", "radiogroup");
    box.setAttribute("aria-label", label);
    items.forEach(([v, text])=>{
      const b = button(cls + ":" + v, "cmdchip appchip statchip mtchip" + (v === on ? " on" : ""), text, ()=>{ if(v !== on) act(v); });
      b.setAttribute("role", "radio");
      b.setAttribute("aria-checked", String(v === on));
      b.dataset.v = v;
      box.appendChild(b);
    });
    return box;
  }
  const talkBox = ()=>openBox.querySelector(".mtscroll") || content();
  function talkEdge(box){
    return box.getBoundingClientRect().top + (box === content() ? openBox.querySelector(".mthead").offsetHeight : 0);
  }
  const lineAt = i=>openBox.querySelector('[data-line="' + i + '"]');
  function verChips(c){
    const all = c.versions || [];
    if(all.length < 2) return null;
    return chips(all.map(v=>[v.kind, v.kind === "tr" ? L.meettr : L.meetorig]), versionOf(c).kind, v=>{
      const box = talkBox(), edge = talkEdge(box), end = box.getBoundingClientRect().bottom, lines = linesOf(c);
      const seen = [...openBox.querySelectorAll("[data-line]")].map(r=>[r, r.getBoundingClientRect()]);
      const at = seen.find(([r, p])=>r.classList.contains("on") && p.bottom > edge && p.top < end) || seen.find(([, p])=>p.bottom > edge + 1);
      const sec = !at ? -1 : at[0].classList.contains("on") ? st.mark.at : lines[Number(at[0].dataset.line)][0];
      st.ver = v;
      paint();
      const now = lineAt(placeOf(linesOf(c), sec));
      if(now) talkBox().scrollTop += now.getBoundingClientRect().top - at[1].top;
    }, "mtver", L.meettalk);
  }
  function toPlace(at){
    const r = lineAt(placeOf(linesOf(st.doc), at));
    if(!r) return;
    const box = talkBox(), edge = talkEdge(box);
    box.scrollTop += r.getBoundingClientRect().top - edge - Math.round((box.getBoundingClientRect().bottom - edge) / 3);
  }
  const fileButton = c=>icon("file", "", "↗", L.meetfile, ()=>openFile(c));

  function head(c, extra){
    const h = make("mthead"), t = make("mtt");
    t.append(make("sthbig", nameOf(c)), make("sthsub", metaOf(c)));
    h.append(icon("back", "mtback", I_CAL_PREV, L.meetback, back), t);
    if(c.sum) h.appendChild(workOf(c.id) ? work(c.id) : button("copy", "mini", L.meetcopy, ()=>copy(c)));
    if(extra) h.appendChild(extra);
    return h;
  }
  function ending(c){
    const e = make("mtend"), err = c.sum ? errorLine(c.id) : null, busy = !!workOf(c.id);
    if(err) e.appendChild(err);
    e.append(c.sum && can() ? button("redo", "mini", L.meetredo, ()=>ask(c.id, true), busy) : make("", "", "span"),
      button("del", "mini danger", L.meetdel, ()=>remove(c), busy));
    return e;
  }
  function nothing(c){
    const n = make("stcard mtnone"), err = errorLine(c.id), m = maker(c.id);
    n.appendChild(make("blklbl", L.meetnone));
    if(err) n.appendChild(err);
    if(m) n.appendChild(m);
    return n;
  }
  function paintSplit(c){
    const s = make("mtsplit" + (c.sum ? "" : " bare")), left = make("mtsecs"), talk = make("stcard mttalk"), th = make("sthead"), sc = make("mtscroll");
    const vers = verChips(c);
    const go = (key, at)=>{ st.mark = {key: key, at: at}; paint(); toPlace(at); };
    left.append(...(c.sum ? summary(c, go) : [nothing(c)]), ending(c));
    th.appendChild(make("blklbl", L.meettalk, "span"));
    if(vers) th.appendChild(vers);
    th.appendChild(fileButton(c));
    fillTalk(sc, c);
    talk.append(th, sc);
    s.append(left, talk);
    openBox.append(head(c), s);
  }
  function paintFlow(c){
    const bar = make("mtbar"), talk = st.tab === "talk" || !c.sum, col = make("mtsecs"), vers = talk ? verChips(c) : null;
    if(c.sum) bar.appendChild(chips([["sum", L.meetsum], ["talk", L.meettalk]], st.tab, v=>{
      if(v === "talk") st.sumTop = content().scrollTop;
      st.tab = v;
      paint();
      content().scrollTop = v === "sum" ? st.sumTop : 0;
      if(v === "talk" && st.mark) toPlace(st.mark.at);
    }, "mttabs", nameOf(c)));
    else bar.appendChild(make("blklbl", L.meettalk, "span"));
    if(talk){
      bar.appendChild(make("", "", "i"));
      if(vers) bar.appendChild(vers);
      bar.appendChild(fileButton(c));
    }
    if(!c.sum) col.appendChild(nothing(c));
    if(talk){
      const f = make("stcard mtflow");
      fillTalk(f, c);
      col.appendChild(f);
    } else col.append(...summary(c, (key, at)=>{
      st.sumTop = content().scrollTop;
      st.mark = {key: key, at: at};
      st.tab = "talk";
      paint();
      toPlace(at);
    }));
    if(!talk || !c.sum) col.appendChild(ending(c));
    openBox.append(head(c, bar), col);
  }

  function shapeNow(){
    return JSON.stringify([st.meet.work.map(j=>j.id).sort(), Object.keys(st.sent).sort(), Object.keys(st.ended).sort(), st.meet.errs, can()]);
  }
  function paintStages(){
    page.querySelectorAll(".mtstage").forEach(e=>{
      const j = workOf(e.dataset.of), t = j ? stageText(j) : "";
      if(j && e.textContent !== t) e.textContent = t;
    });
  }
  function paint(){
    const box = content(), top = box.scrollTop, inner = openBox.querySelector(".mtscroll");
    const now = document.activeElement, key = page.contains(now) ? now.dataset.k : "";
    const own = list.contains(now) ? (now.closest("[data-id]") || {dataset: {}}).dataset.id : "";
    if(inner) st.talkTop = inner.scrollTop;
    st.shape = shapeNow();
    paintNotice();
    st.mode = mode();
    page.classList.toggle("open", !!st.doc);
    home.style.display = st.doc ? "none" : "";
    openBox.style.display = st.doc ? "" : "none";
    openBox.textContent = "";
    if(!st.doc) paintList();
    else if(st.mode === "split") paintSplit(st.doc);
    else paintFlow(st.doc);
    layout();
    if(curTab !== "meetings") return;
    box.scrollTop = top;
    const sc = openBox.querySelector(".mtscroll");
    if(sc) sc.scrollTop = st.talkTop;
    if(!key || now.isConnected) return;
    const scope = own ? [...list.querySelectorAll("[data-id]")].find(e=>e.dataset.id === own) : page;
    const same = scope && (scope.dataset.k === key ? scope : [...scope.querySelectorAll("[data-k]")].find(e=>e.dataset.k === key) || (own && scope));
    if(same) same.focus({preventScroll: true});
  }

  function update(m){
    const next = Object.assign({rev: 0, work: [], errs: {}, server: false, bin: true}, m);
    next.work = next.work || [];
    next.errs = next.errs || {};
    st.meet = next;
    if(curTab !== "meetings") return;
    if(shapeNow() !== st.shape) paint();
    else {
      const was = st.notice;
      paintNotice();
      paintStages();
      if(was !== st.notice) layout();
    }
    if(next.rev !== st.asked) load();
  }
  function leave(){
    const inner = openBox.querySelector(".mtscroll");
    st.top = content().scrollTop;
    if(inner) st.talkTop = inner.scrollTop;
  }
  function enter(){
    const inner = openBox.querySelector(".mtscroll");
    if(inner) inner.scrollTop = st.talkTop;
    paint();
    content().scrollTop = st.top;
    load();
    refreshState();
  }
  function init(){
    page = byId("p-meetings");
    notice = byId("meet_notice");
    home = byId("meet_home");
    list = byId("meet_list");
    findBox = byId("meet_findbox");
    openBox = byId("meet_open");
    byId("meeting_auto").checked = !!CFG.meeting_auto;
    const lang = byId("meeting_language");
    lang.value = meetLang || statsUI();
    if(!lang.value) lang.value = "en";
    lang.addEventListener("change", ()=>{ meetLang = lang.value; });
    findBox.addEventListener("change", e=>e.stopPropagation());
    find = wireFilter("meet_find", "meet_find_clear", ()=>{
      clearTimeout(findTimer);
      findTimer = setTimeout(load, WAIT);
    });
    byId("subtitles_save").addEventListener("change", ()=>setTimeout(()=>{ paintNotice(); layout(); }, 0));
    document.addEventListener("keydown", e=>{
      if(e.key !== "Escape" || e.defaultPrevented || wizOn || curTab !== "meetings" || !st.openId || document.querySelector(".modal-bg")) return;
      if(/^(INPUT|SELECT|TEXTAREA)$/.test((document.activeElement || {}).tagName || "")) return;
      e.preventDefault();
      back();
    });
    if(window.ResizeObserver) new ResizeObserver(layout).observe(content());
  }
  return {init, update, enter, leave, back, home: closeDoc};
})();
let curTab = "state";
function show(p){
  if(curTab === "meetings" && p !== curTab) meetTab.leave();
  curTab = p;
  document.querySelectorAll(".nav").forEach(b=>{
    const on = b.dataset.p === p;
    b.classList.toggle("active", on);
    b.setAttribute("aria-selected", on ? "true" : "false");
  });
  document.querySelectorAll(".page").forEach(el=>{
    const on = el.id === "p-" + p;
    el.classList.toggle("active", on);
    el.setAttribute("aria-hidden", on ? "false" : "true");
  });
  if(p==="system") setTimeout(equalizeEq, 0);
  if(p==="state") refreshState();
  if(p==="history") refreshHistory();
  if(p==="stats") refreshStats();
  if(p==="subs"){ refreshSubsModel(); renderSubsTr(); if(listenSrc === "apps") listenOpen(); else renderListen(); }
  if(p==="post") refreshLLM();
  if(p==="library"){ refreshLLM(); refreshModels(); }
  document.querySelector(".content").scrollTop = 0;
  if(p==="meetings") meetTab.enter();
  if(p==="help" && helpMark) helpMark();
}
function bindLabels(){
  document.querySelectorAll(".row").forEach(row=>{
    const label = row.querySelector("label");
    if(!label || label.htmlFor) return;
    const field = row.querySelector('input[type=checkbox], input[type=text], input[type=number], select');
    if(field && field.id) label.htmlFor = field.id;
  });
}
let hits = [];
let hitAt = -1;
let searchFrom = null;
function searchMatches(s){
  const items = [...document.querySelectorAll(".page .row, .page .mrow, .page .sumrow, .page .sect, .page .blklbl, .page .hint, .page .mslot, .page .wizh, #p-subs .srchead, #p-library .librow, .about p, .about li")];
  const seen = new Set();
  return items.filter(r=>{
    if(r.closest(".hshot, #meet_list, #meet_open")) return false;
    if(!r.textContent.toLowerCase().includes(s)) return false;
    if(seen.has(r)) return false;
    seen.add(r);
    return true;
  });
}
function showHit(i){
  document.querySelectorAll(".hit").forEach(r=>r.classList.remove("hit"));
  document.querySelectorAll(".jumphit").forEach(r=>r.classList.remove("jumphit"));
  if(!hits.length) return;
  hitAt = (i + hits.length) % hits.length;
  const found = hits[hitAt];
  const hit = (found.matches(".srchead") && found.closest(".srccard")) || found;
  const page = hit.closest(".page");
  if(page.id === "p-meetings") meetTab.home();
  show(page.id.slice(2));
  hit.classList.add("hit");
  if(hit.scrollIntoView) hit.scrollIntoView({block:"center"});
  updSearchCount();
}
function updSearchCount(){
  const el = document.getElementById("ocount");
  if(!el) return;
  const q = document.getElementById("omni");
  if(!q || q.value.trim().length < 2){ el.textContent = ""; el.classList.remove("none"); return; }
  el.classList.toggle("none", hits.length === 0);
  el.textContent = hits.length ? (hitAt + 1) + "/" + hits.length : L.nofound;
}
function searchSettings(q){
  const s = q.trim().toLowerCase();
  if(s.length < 2){
    document.querySelectorAll(".hit").forEach(r=>r.classList.remove("hit"));
    hits = [];
    hitAt = -1;
    updSearchCount();
    return;
  }
  hits = searchMatches(s);
  hitAt = -1;
  if(!hits.length){
    document.querySelectorAll(".hit").forEach(r=>r.classList.remove("hit"));
    updSearchCount();
    return;
  }
  showHit(0);
}
function searchStep(delta){
  if(hits.length) showHit(hitAt + delta);
}
const WIZ_N = 3;
let wizOn = false, wizStep = 0, wizBase = 0, wizModel = "", wizDlId = "", wizSkippedDl = false, wizSeq = 0, wizAutoTouched = false;
function wizEl(id){ return document.getElementById(id); }
function wizShow(n){
  wizStep = Math.max(0, Math.min(WIZ_N - 1, n));
  document.querySelectorAll(".wizstep").forEach((s, i)=>s.classList.toggle("on", i === wizStep));
  const dots = wizEl("wizdots");
  dots.innerHTML = "";
  for(let i = 0; i < WIZ_N; i++){
    const d = document.createElement("i");
    if(i <= wizStep) d.classList.add("on");
    dots.appendChild(d);
  }
  wizEl("wiz_back").style.display = wizStep ? "" : "none";
  wizEl("wiz_skip").style.display = wizStep === WIZ_N - 1 ? "none" : "";
  wizEl("wiz_next").textContent = wizStep === WIZ_N - 1 ? L.wizfinish : L.wiznext;
  wizEl("wizbody").scrollTop = 0;
  if(wizStep === 0) wizLangStep(false);
  if(wizStep === 1) wizTry();
  if(wizStep === 2) wizDone();
}
function wizRecFor(lang){ return REC_MODEL[lang] || DEFAULT_MODEL; }
function wizLangName(){
  const sel = wizEl("wiz_lang");
  const opt = sel.options[sel.selectedIndex];
  return opt ? opt.textContent : sel.value;
}
function wizCard(row){
  wizEl("wiz_mname").textContent = row ? row.name + (row.size ? " · " + sizeLabel(row.size) : "") : wizModel;
  wizEl("wiz_mdesc").textContent = row ? row.desc || "" : "";
  wizEl("wiz_mpick").textContent = L.wizpicked.replace("%s", wizLangName());
}
function wizUIRow(lang){
  const ui = CFG._ui_lang || CFG.ui_language || "en";
  wizEl("wiz_uirow").style.display = ui === lang ? "none" : "";
}
async function wizLangStep(changed){
  const seq = ++wizSeq;
  const lang = wizEl("wiz_lang").value || "auto";
  wizModel = wizRecFor(lang);
  wizUIRow(lang);
  const rows = JSON.parse(await appModels());
  if(seq !== wizSeq) return;
  const row = rows.find(r=>r.id === wizModel) || null;
  wizCard(row);
  const uni = langModels.auto && rows.some(r=>r.id === langModels.auto) ? langModels.auto : DEFAULT_MODEL;
  let save = changed;
  if(row && wizModel !== uni && langModels[lang] !== wizModel){
    langModels[lang] = wizModel;
    save = true;
  }
  if(save){
    await refreshMics();
    await doSave();
  }
  if(seq !== wizSeq || !row) return;
  if(row.state === "downloading"){
    wizDlId = row.id;
    wizPaintDl(row);
    return;
  }
  if(row.state !== "absent" || row.manual || wizSkippedDl){
    wizPaintDl(wizSkippedDl ? {...row, err: ""} : row);
    return;
  }
  wizStartDl(row.id);
}
async function wizStartDl(id){
  wizSkippedDl = false;
  wizDlId = id;
  wizPaintDl({id: id, state: "downloading", pct: 0});
  await appModelDl(id);
}
function wizPaintDl(row){
  const st = row ? row.state : "absent";
  const have = st === "installed" || st === "active";
  const going = st === "downloading";
  const err = !have && !going && row && row.err ? row.err : "";
  const pct = going ? Math.max(0, Math.min(100, row.pct || 0)) : 0;
  wizEl("wiz_dlrow").style.display = going ? "" : "none";
  wizEl("wiz_dlbar").style.width = pct + "%";
  wizEl("wiz_dlpct").textContent = pct + "%";
  const retry = wizEl("wiz_retry");
  retry.style.display = have || going ? "none" : "";
  retry.textContent = err ? L.wizretry : L.dl;
  wizEl("wiz_dl_skip").style.display = going ? "" : "none";
  wizEl("wiz_skipnote").style.display = have || going ? "none" : "";
  const out = wizEl("wiz_dlout");
  out.textContent = have ? L.wizhave : going ? L.wizdlbg : err ? L.wizdlfail.replace("%s", err) : "";
  out.classList.toggle("ok", have);
}
async function wizPollDl(){
  const id = wizDlId;
  const rows = JSON.parse(await appModels());
  if(!id || id !== wizDlId) return;
  const row = rows.find(m=>m.id === id);
  if(!row) return;
  if(row.state !== "downloading"){
    wizDlId = "";
    refreshModels();
  }
  if(wizStep === 0 && id === wizModel) wizPaintDl(row);
}
async function wizTry(){
  wizEl("wiz_hot").textContent = CFG.hotkey || L.nohot;
  const src = wizEl("mic_device"), dst = wizEl("wiz_mic");
  dst.innerHTML = src.innerHTML;
  dst.value = src.value;
  const out = wizEl("wiz_tryout");
  out.textContent = L.wizwait;
  out.classList.remove("ok");
  const ta = wizEl("wiz_try");
  ta.value = "";
  setTimeout(()=>ta.focus(), 60);
  const s = JSON.parse(await appState());
  wizBase = s.last_at || 0;
  await wizTryStatus(s);
}
async function wizTryStatus(s){
  const rows = JSON.parse(await appModels());
  const rec = rows.find(r=>r.id === wizModel);
  const busy = rows.some(r=>r.state === "downloading");
  let text;
  if(rec && rec.state === "downloading") text = L.wiztrydl.replace("%d", String(rec.pct || 0)).replace("%%", "%");
  else if(s.backend_err && !busy) text = s.backend_err;
  else if(!s.ready) text = L.wiztryload;
  else {
    text = L.wiztry.replace("%s", CFG.hotkey || L.nohot);
    const act = rows.find(r=>r.state === "active");
    if(act && act.engine === "stream") text += " " + L.wiztrylive.replace("%s", act.name);
  }
  if(wizStep === 1) wizEl("wiz_trytext").textContent = text;
}
async function wizPollTry(){
  const s = JSON.parse(await appState());
  await wizTryStatus(s);
  if(!s.last_at || s.last_at <= wizBase) return;
  const out = wizEl("wiz_tryout");
  out.textContent = L.wizheard + " " + s.last;
  out.classList.add("ok");
}
async function wizDone(){
  if(!wizAutoTouched) wizEl("wiz_auto").checked = !!(await appAutorun());
  await wizPollDone();
}
async function wizPollDone(){
  const rows = JSON.parse(await appModels());
  const rec = rows.find(r=>r.id === wizModel);
  wizEl("wiz_donedl").style.display = rec && rec.state === "downloading" ? "" : "none";
}
async function wizFinish(){
  const on = await appSetAutorun(wizEl("wiz_auto").checked);
  const box = wizEl("autorun");
  if(box) box.checked = on;
  await appWizardDone();
  wizClose();
}
async function wizSkip(){
  await appWizardDone();
  wizClose();
}
function wizClose(){
  wizOn = false;
  wizEl("wiz").classList.remove("on");
  show("state");
}
function initWizard(){
  wizEl("wiz_next").onclick = ()=>{ if(wizStep === WIZ_N - 1) wizFinish(); else wizShow(wizStep + 1); };
  wizEl("wiz_back").onclick = ()=>wizShow(wizStep - 1);
  wizEl("wiz_skip").onclick = wizSkip;
  wizEl("wiz_retry").onclick = ()=>{ if(wizModel) wizStartDl(wizModel); };
  wizEl("wiz_dl_skip").onclick = async ()=>{
    wizSkippedDl = true;
    const id = wizDlId;
    wizDlId = "";
    if(id) await appModelCancel(id);
    wizPaintDl({id: id || wizModel, state: "absent"});
  };
  wizEl("wiz_auto").onchange = ()=>{ wizAutoTouched = true; };
  wizEl("wiz_hot").onclick = ()=>appCapture();
  wizEl("wiz_ui").onchange = ()=>{
    wizEl("ui_language").value = wizEl("wiz_ui").value;
    doSave();
  };
  wizEl("wiz_lang").onchange = async ()=>{
    const lang = wizEl("wiz_lang").value || "auto";
    if(wizDlId && wizDlId !== wizRecFor(lang)){
      const id = wizDlId;
      wizDlId = "";
      await appModelCancel(id);
    }
    wizSkippedDl = false;
    wizEl("language").value = lang;
    await wizLangStep(true);
  };
  wizEl("wiz_mic").onchange = async ()=>{
    const src = wizEl("mic_device"), dst = wizEl("wiz_mic");
    src.value = dst.value;
    await applyMic();
    dst.value = src.value;
  };
  wizEl("wizhead").addEventListener("mousedown", e=>{
    if(e.target.closest("button, input, select")) return;
    if(e.button === 0) appDrag();
  });
  setInterval(async ()=>{
    if(!wizOn || wizStep !== 1) return;
    const lvl = await appMicLevel();
    paintMeter(wizEl("wiz_micbar"), lvl);
    wizEl("wiz_michint").textContent = lvl > 0.02 ? "" : L.micquiet;
  }, 120);
  setInterval(()=>{
    if(!wizOn) return;
    if(wizDlId) wizPollDl();
    if(wizStep === 1) wizPollTry();
    if(wizStep === 2) wizPollDone();
  }, 800);
}
function keepMinutes(){
  const el = document.getElementById("history_keep");
  const unit = document.getElementById("history_unit");
  const n = el ? parseInt(el.value) || 0 : 0;
  const mult = unit && unit.value === "day" ? 1440 : unit && unit.value === "hour" ? 60 : 1;
  return n > 0 ? n * mult : 0;
}
function keepLabel(){
  const el = document.getElementById("history_keep");
  const unit = document.getElementById("history_unit");
  if(!el || !unit) return "";
  const name = unit.value === "day" ? L.unitday : unit.value === "hour" ? L.unithour : L.unitmin;
  return (parseInt(el.value) || 0) + " " + name;
}
function histLife(at){
  const mins = keepMinutes() || parseInt(CFG.history_keep_min) || 0;
  if(!mins || !at) return null;
  const till = new Date(at + mins * 60000);
  const leftMs = till - Date.now();
  const sameDay = leftMs < 86400000;
  const when = sameDay ? histWhen(till.getTime()) : till.toLocaleDateString(undefined, {day: "numeric", month: "short"});
  const soon = leftMs < 86400000;
  return {short: L.histtill.replace("%s", when), soon: soon, full: L.histtillfull.replace("%s", till.toLocaleString()).replace("%s", keepLabel())};
}
function histWhen(
ms){
  const d = new Date(ms);
  const pad = n=>String(n).padStart(2, "0");
  const today = new Date();
  const sameDay = d.getFullYear() === today.getFullYear() && d.getMonth() === today.getMonth() && d.getDate() === today.getDate();
  const time = pad(d.getHours()) + ":" + pad(d.getMinutes());
  return sameDay ? time : pad(d.getDate()) + "." + pad(d.getMonth() + 1) + " " + time;
}
async function refreshHistory(){
  const body = document.getElementById("histbody");
  if(!body) return;
  const q = (document.getElementById("hist_find") || {}).value || "";
  const items = JSON.parse(await appHistory(q));
  syncHistList(!items.length && !q);
  body.innerHTML = "";
  if(!items.length){
    const empty = document.createElement("div");
    empty.className = "histempty";
    empty.textContent = q ? L.nofound : L.histempty;
    body.appendChild(empty);
    return;
  }
  items.forEach(it=>{
    const row = document.createElement("div");
    row.className = "histrow";
    const meta = document.createElement("div");
    meta.className = "histmeta";
    meta.innerHTML = "<b>" + esc(histWhen(it.at)) + "</b>" + esc(it.app || "");
    row.appendChild(meta);
    const text = document.createElement("div");
    text.className = "histtext";
    text.textContent = it.text;
    text.dataset.tip = it.text;
    row.appendChild(text);
    const life = histLife(it.at);
    if(life){
      const till = document.createElement("div");
      till.className = "histlife" + (life.soon ? " warn" : "");
      till.textContent = life.short;
      till.dataset.tip = life.full;
      row.appendChild(till);
    }
    const acts = document.createElement("div");
    acts.className = "histacts";
    const copy = document.createElement("button");
    copy.type = "button";
    copy.className = "iconbtn";
    copy.title = L.histcopy;
    copy.innerHTML = I_COPY;
    copy.onclick = async ()=>{ const r = JSON.parse(await appHistoryCopy(it.at)); toast(r.text, r.ok ? "ok" : "error"); };
    acts.appendChild(copy);
    const ins = document.createElement("button");
    ins.type = "button";
    ins.className = "iconbtn";
    ins.title = L.histinsert;
    ins.innerHTML = I_PASTE;
    ins.onclick = async ()=>{
      const r = JSON.parse(await appHistoryAim(it.at));
      if(!r.ok) toast(r.text, "error");
    };
    acts.appendChild(ins);
    const del = document.createElement("button");
    del.type = "button";
    del.className = "iconbtn danger";
    del.title = L.del;
    del.innerHTML = "&#10005;";
    del.onclick = async ()=>{ await appHistoryDelete(it.at); refreshHistory(); };
    acts.appendChild(del);
    row.appendChild(acts);
    body.appendChild(row);
  });
}
function initHistory(){
  const find = document.getElementById("hist_find");
  if(!find) return;
  wireFilter("hist_find", "hist_find_clear", refreshHistory);
  let t = null;
  find.addEventListener("input", ()=>{
    clearTimeout(t);
    t = setTimeout(refreshHistory, 200);
  });
  const clear = document.getElementById("hist_clear");
  if(clear){
    clear.onclick = async ()=>{
      if(!await askConfirm(L.histask, L.histclear, null, L.mthist)) return;
      await appHistoryClear();
      refreshHistory();
      refreshState();
    };
  }
  const on = document.getElementById("history");
  if(on) on.addEventListener("change", ()=>{ syncHistControls(); refreshState(); setTimeout(refreshHistory, 300); });
  initKeepFields();
  syncHistControls();
}
function initKeepFields(){
  const keep = document.getElementById("history_keep");
  const unit = document.getElementById("history_unit");
  const max = document.getElementById("history_max");
  if(!keep || !unit || !max) return;
  const mins = parseInt(CFG.history_keep_min) || 10080;
  if(mins % 1440 === 0){ unit.value = "day"; keep.value = String(mins / 1440); }
  else if(mins % 60 === 0){ unit.value = "hour"; keep.value = String(mins / 60); }
  else { unit.value = "min"; keep.value = String(mins); }
  if(!keep.parentElement.classList.contains("numwrap")){
    const holder = document.getElementById("hist_keep_wrap");
    holder.insertBefore(numWrap(keep), holder.firstChild);
  }
  if(!max.parentElement.classList.contains("numwrap")){
    const holder = document.getElementById("hist_max_wrap");
    holder.appendChild(numWrap(max));
  }
  unit.addEventListener("change", ()=>{ doSave(); refreshHistory(); });
  [keep, max].forEach(el=>{
    el.addEventListener("change", ()=>{ doSave(); refreshHistory(); });
  });
}
function syncHistControls(){
  const on = document.getElementById("history");
  if(!on) return;
  ["history_keep","history_unit","history_max"].forEach(id=>{
    const el = document.getElementById(id);
    if(el) el.disabled = !on.checked;
  });
}
function syncHistList(empty){
  ["hist_clear","hist_find"].forEach(id=>{
    const el = document.getElementById(id);
    if(el && !(id === "hist_find" && el.value)) el.disabled = !!empty;
  });
}
let cmds = (CFG.commands || []).map(c=>({...c}));
function formModal(okText, build, extra, title, wide){
  return new Promise(resolve=>{
    const bg = document.createElement("div");
    bg.className = "modal-bg";
    const box = document.createElement("div");
    const extras = Array.isArray(extra) ? extra : (extra ? [extra] : []);
    box.className = "modal formmodal" + (extras.length || wide ? " wide" : "");
    mTitle(box, title);
    const body = document.createElement("div");
    box.appendChild(body);
    const row = document.createElement("div");
    row.className = "modal-btns";
    const no = document.createElement("button");
    no.type = "button"; no.className = "btn ghost"; no.textContent = L.cancel;
    const yes = document.createElement("button");
    yes.type = "button"; yes.className = "btn yes"; yes.textContent = okText;
    const done = v=>{
      bg.remove();
      document.removeEventListener("keydown", onKey, true);
      unlockBg();
      resolve(v);
    };
    function onKey(e){
      if(e.key === "Escape"){ e.preventDefault(); done(false); }
      else if(e.key === "Enter" && e.target.tagName !== "SELECT"){ e.preventDefault(); done(true); }
    }
    yes.onclick = ()=>done(true);
    no.onclick = ()=>done(false);
    bg.onclick = e=>{ if(e.target === bg) done(false); };
    document.addEventListener("keydown", onKey, true);
    row.appendChild(no);
    extras.forEach(x=>{
      const ex = document.createElement("button");
      ex.type = "button"; ex.className = "btn ghost"; ex.textContent = x.text;
      ex.id = x.id || (row.querySelector("#fm_extra") ? "" : "fm_extra");
      ex.onclick = ()=>{ x.onClick(ex); if(!x.keep) done(false); };
      row.appendChild(ex);
    });
    row.appendChild(yes);
    box.appendChild(row);
    box.setAttribute("role", "dialog");
    box.setAttribute("aria-modal", "true");
    bg.appendChild(box);
    document.body.appendChild(bg);
    lockBg();
    build(body);
    const f = body.querySelector('input[type=text]') || body.querySelector("input,select");
    if(f) f.focus();
  });
}
function numWrap(inp){
  const w = document.createElement("span");
  w.className = "numwrap";
  w.appendChild(inp);
  const col = document.createElement("span");
  col.className = "numspin";
  const step = dir=>{
    if(dir > 0) inp.stepUp(); else inp.stepDown();
    inp.dispatchEvent(new Event("input", {bubbles: true}));
  };
  [["&#9650;", 1], ["&#9660;", -1]].forEach(([glyph, dir])=>{
    const b = document.createElement("button");
    b.type = "button"; b.className = "numbtn"; b.tabIndex = -1;
    b.innerHTML = glyph;
    b.onclick = ()=>step(dir);
    col.appendChild(b);
  });
  w.appendChild(col);
  return w;
}
function clearWrap(inp){

  const w = document.createElement("span");
  w.className = "clearwrap";
  w.appendChild(inp);
  const x = document.createElement("button");
  x.type = "button"; x.className = "clearx"; x.tabIndex = -1; x.title = L.del; x.textContent = "✕";
  const upd = ()=>{ x.style.display = inp.value ? "" : "none"; };
  inp.addEventListener("input", upd);
  x.onclick = ()=>{ inp.value = ""; upd(); inp.focus(); inp.dispatchEvent(new Event("input", {bubbles: true})); };
  upd();
  w.appendChild(x);
  return w;
}
function fmRow(ctl, labelText, tip){
  const r = document.createElement("div");
  r.className = "fmrow";
  if(labelText){
    const l = document.createElement("label");
    l.textContent = labelText;
    if(tip){
      const s = document.createElement("span");
      s.className = "sub";
      s.textContent = tip;
      l.appendChild(s);
    }
    r.appendChild(l);
  }
  r.appendChild(ctl);
  return r;
}
function pairRow(sum, meta, onEdit, onDel){
  const row = document.createElement("div");
  row.className = "pairrow";
  const s = document.createElement("span");
  s.className = "psum";
  s.textContent = sum;
  row.appendChild(s);
  const m = document.createElement("span");
  m.className = "pmeta2";
  m.textContent = meta;
  row.appendChild(m);
  const ed = document.createElement("button");
  ed.type = "button"; ed.className = "iconbtn redit"; ed.title = L.pedit; ed.innerHTML = "&#9998;";
  ed.onclick = onEdit;
  row.appendChild(ed);
  const del = document.createElement("button");
  del.type = "button"; del.className = "iconbtn danger rdel"; del.title = L.del; del.textContent = "✕";
  del.onclick = onDel;
  row.appendChild(del);
  return row;
}
let replFilterVal = ()=>"", cmdFilterVal = ()=>"";
function wireFilter(inputId, clearId, onChange){
  const inp = document.getElementById(inputId);
  const clr = document.getElementById(clearId);
  if(!inp) return ()=>"" ;
  const upd = ()=>{ if(clr) clr.style.display = inp.value ? "" : "none"; };
  inp.addEventListener("input", ()=>{ upd(); onChange(); });
  if(clr) clr.onclick = ()=>{ inp.value = ""; upd(); inp.focus(); onChange(); };
  upd();
  return ()=>inp.value.trim().toLowerCase();
}
function listChip(text, meta, onEdit, onDel){
  const chip = document.createElement("span");
  chip.className = "cmdchip";
  const t = document.createElement("span");
  t.textContent = text;
  chip.appendChild(t);
  if(meta){
    const m = document.createElement("span");
    m.className = "cpmeta";
    m.textContent = "/ " + meta;
    chip.appendChild(m);
  }
  if(onEdit){
    const ed = document.createElement("button");
    ed.type = "button"; ed.className = "cbtn redit"; ed.title = L.pedit; ed.innerHTML = "&#9998;";
    ed.onclick = onEdit;
    chip.appendChild(ed);
  }
  const del = document.createElement("button");
  del.type = "button"; del.className = "cbtn rdel"; del.title = L.del; del.textContent = "✕";
  del.onclick = onDel;
  chip.appendChild(del);
  return chip;
}
const cmdActions = ["newline", "paragraph", "text", "cancel", "undo", "heading", "list", "capital", "quotes", "nostop"];
const cmdShapes = ["heading", "list", "capital", "quotes", "nostop"];
const cmdParamPh = {text: "cmdtextph", heading: "cmdheadingph", list: "cmdlistph", quotes: "cmdquotesph"};
function cmdActionLabel(a){
  return L["cmd" + (cmdActions.includes(a) ? a : "newline")];
}
function cmdNote(a){
  return a === "undo" ? L.cmdundonote : cmdShapes.includes(a) ? L.cmdendnote : "";
}
async function editCmd(i){
  const c = i >= 0 ? {...cmds[i]} : {id: "c" + Date.now(), phrase: "", action: "newline", text: ""};
  const phrase = document.createElement("input");
  phrase.type = "text"; phrase.className = "cphrase"; phrase.value = c.phrase || ""; phrase.placeholder = L.cmdph;
  const act = document.createElement("select");
  act.className = "caction";
  ruleOpts(act, cmdActions.map(a=>[a, cmdActionLabel(a)]), c.action || "newline");
  const txt = document.createElement("input");
  txt.type = "text"; txt.className = "ctext"; txt.value = c.text || "";
  const txtRow = fmRow(clearWrap(txt));
  const note = document.createElement("div");
  note.className = "note dim"; note.id = "cmd_note";
  const kept = {[act.value]: txt.value};
  let was = act.value;
  const sync = ()=>{
    const ph = cmdParamPh[act.value];
    txtRow.style.display = ph ? "" : "none";
    txt.placeholder = ph ? L[ph] : "";
    note.textContent = cmdNote(act.value);
  };
  act.onchange = ()=>{
    kept[was] = txt.value;
    was = act.value;
    txt.value = kept[was] || "";
    txt.dispatchEvent(new Event("input", {bubbles: true}));
    sync();
  };
  sync();
  const ok = await formModal(i >= 0 ? L.fmsave : L.fmadd, body=>{
    body.appendChild(fmRow(act, L.cmdaction, L.tipcmdaction));
    body.appendChild(fmRow(clearWrap(phrase)));
    body.appendChild(txtRow);
    body.appendChild(note);
  }, i >= 0 ? null : {text: L.cmdpreset, onClick: addPresetCmds}, i >= 0 ? L.fmtcmdedit : L.fmtcmdadd);
  if(!ok) return;
  c.phrase = phrase.value.trim();
  c.action = act.value;
  c.text = cmdParamPh[act.value] ? txt.value : "";
  if(!c.phrase) return;
  if(i >= 0) cmds[i] = c; else cmds.push(c);
  renderCmds();
  applyNow();
}
function listEmpty(body, inputId, q, noneText){
  const empty = document.createElement("div");
  empty.className = "ruleempty";
  const raw = ((document.getElementById(inputId) || {}).value || "").trim();
  empty.textContent = q ? L.listnothing.replace("%s", raw) : noneText;
  body.appendChild(empty);
}
function renderCmds(){
  const body = document.getElementById("cmdbody");
  if(!body) return;
  body.innerHTML = "";
  const q = cmdFilterVal();
  let shown = 0;
  cmds.forEach((c, i)=>{
    const meta = cmdActionLabel(c.action) + (cmdParamPh[c.action] && c.text ? " · " + c.text : "");
    if(q && !((c.phrase || "") + " " + meta).toLowerCase().includes(q)) return;
    shown++;
    body.appendChild(listChip(c.phrase || "—", meta,
      ()=>{ editCmd(i); },
      ()=>{ cmds.splice(i, 1); renderCmds(); applyNow(); }));
  });
  if(!shown) listEmpty(body, "cmd_filter", q, L.cmdempty);
}
function addPresetCmds(){
  const known = cmds.map(c=>(c.phrase || "").toLowerCase());
  [
    ["newline", L.cmdpnewline], ["paragraph", L.cmdpparagraph], ["cancel", L.cmdpcancel], ["undo", L.cmdpundo],
    ["heading", L.cmdpheading, "# "], ["list", L.cmdplist, L.cmdpand], ["capital", L.cmdpcapital],
    ["quotes", L.cmdpquotes, L.cmdpmarks], ["nostop", L.cmdpnostop]
  ].forEach(([action, phrase, text], n)=>{
    if(!phrase || known.includes(phrase.toLowerCase())) return;
    cmds.push({id: "c" + Date.now() + n, phrase: phrase, action: action, text: text || ""});
  });
  renderCmds();
  applyNow();
}
function initCmds(){
  const add = document.getElementById("cmd_add");
  if(!add) return;
  add.onclick = ()=>{ editCmd(-1); };
  cmdFilterVal = wireFilter("cmd_filter", "cmd_filter_clear", renderCmds);
  renderCmds();
}
let repls = (CFG.replacements || []).map(r=>({...r}));
async function editRepl(i){
  const r = i >= 0 ? {...repls[i]} : {id: "x" + Date.now(), from: "", to: "", whole: true, match_case: false, lang: ""};
  const from = document.createElement("input");
  from.type = "text"; from.className = "rfrom"; from.value = r.from || ""; from.placeholder = L.replfromph;
  const to = document.createElement("input");
  to.type = "text"; to.className = "rto"; to.value = r.to || ""; to.placeholder = L.repltoph;
  const langSel = document.createElement("select");
  langSel.className = "rlang";
  langSel.title = L.repllang;
  [["", L.repllangall], ["de", trLangName("de")], ["en", trLangName("en")], ["es", trLangName("es")], ["fr", trLangName("fr")], ["it", trLangName("it")], ["pl", trLangName("pl")], ["uk", trLangName("uk")], ["ru", trLangName("ru")]].forEach(([v, t])=>{
    const o = document.createElement("option");
    o.value = v; o.textContent = t;
    langSel.appendChild(o);
  });
  langSel.value = [...langSel.options].some(o=>o.value===(r.lang||"")) ? (r.lang||"") : "";
  const whole = document.createElement("input");
  whole.type = "checkbox"; whole.className = "rwhole"; whole.checked = r.whole !== false;
  const mcase = document.createElement("input");
  mcase.type = "checkbox"; mcase.className = "rcase"; mcase.checked = !!r.match_case;
  const ok = await formModal(i >= 0 ? L.fmsave : L.fmadd, body=>{
    body.appendChild(fmRow(clearWrap(from)));
    body.appendChild(fmRow(clearWrap(to)));
    body.appendChild(fmRow(langSel, L.repllang, L.tiprepllang));
    body.appendChild(fmRow(mcase, L.replcasefull, L.tipreplcase));
    body.appendChild(fmRow(whole, L.replwholefull, L.tipreplwhole));
  }, null, i >= 0 ? L.fmtrepledit : L.fmtrepladd);
  if(!ok) return;
  r.from = from.value;
  r.to = to.value;
  r.lang = langSel.value;
  r.whole = whole.checked;
  r.match_case = mcase.checked;
  if(!r.from.trim()) return;
  if(i >= 0) repls[i] = r; else repls.push(r);
  renderRepls();
  applyNow();
}
function renderRepls(){
  const body = document.getElementById("replbody");
  if(!body) return;
  body.innerHTML = "";
  const q = replFilterVal();
  let shown = 0;
  repls.forEach((r, i)=>{
    const text = (r.from || "—") + " → " + (r.to || "");
    const meta = r.lang ? r.lang.toUpperCase() : L.repllangall;
    if(q && !(text + " " + meta).toLowerCase().includes(q)) return;
    shown++;
    body.appendChild(listChip(text, meta,
      ()=>{ editRepl(i); },
      ()=>{ repls.splice(i, 1); renderRepls(); applyNow(); }));
  });
  if(!shown) listEmpty(body, "repl_filter", q, L.replempty);
}
let dictWords = (CFG.whisper_prompt || "").split(",").map(s=>s.trim()).filter(Boolean);
let dictFilterVal = ()=>"";
function renderDict(){
  const body = document.getElementById("dictbody");
  if(!body) return;
  body.innerHTML = "";
  const q = dictFilterVal();
  let shown = 0;
  dictWords.forEach((word, i)=>{
    if(q && !word.toLowerCase().includes(q)) return;
    shown++;
    body.appendChild(listChip(word, "",
      null,
      ()=>{ dictWords.splice(i, 1); renderDict(); doSave(); }));
  });
  if(!shown) listEmpty(body, "dict_filter", q, L.dictempty);
}
function updateDictWarn(){
  const warn = document.getElementById("dict_warn");
  if(!warn) return;
  const row = rowById(activeModelId);
  const bad = row && row.engine !== "whisper";
  warn.style.display = bad ? "" : "none";
  if(bad) warn.textContent = L.dictnomodel.replace("%s", row.name);
}
async function addDictWords(){
  const inp = document.createElement("input");
  inp.type = "text"; inp.className = "dword"; inp.placeholder = L.dictaddph;
  const ok = await formModal(L.fmadd, body=>{
    body.appendChild(fmRow(clearWrap(inp)));
  }, null, L.fmtdictadd);
  if(!ok) return;
  const fresh = inp.value.split(",").map(s=>s.trim()).filter(Boolean);
  const known = dictWords.map(w=>w.toLowerCase());
  fresh.forEach(w=>{
    if(known.includes(w.toLowerCase())) return;
    dictWords.push(w);
    known.push(w.toLowerCase());
  });
  renderDict();
  doSave();
}
function initDict(){
  const add = document.getElementById("dict_add");
  if(!add) return;
  add.onclick = addDictWords;
  dictFilterVal = wireFilter("dict_filter", "dict_filter_clear", renderDict);
  renderDict();
  updateDictWarn();
}
function initRepls(){
  const add = document.getElementById("repl_add");
  if(!add) return;
  add.onclick = ()=>{ editRepl(-1); };
  replFilterVal = wireFilter("repl_filter", "repl_filter_clear", renderRepls);
  renderRepls();
}
function ruleOpts(sel, items, value){
  sel.innerHTML = "";
  items.forEach(it=>{
    const o = document.createElement("option");
    o.value = it[0];
    o.textContent = it[1];
    sel.appendChild(o);
  });
  sel.value = [...sel.options].some(o=>o.value===value) ? value : items[0][0];
}
const OV_ANCHORS = {"top-left":[.12,.15],"top":[.5,.15],"top-right":[.88,.15],"left":[.12,.5],"center":[.5,.5],"right":[.88,.5],"bottom-left":[.12,.85],"bottom":[.5,.85],"bottom-right":[.88,.85]};
const OV_CELLS = {"top-left":[0,0],"top":[1,0],"top-right":[2,0],"left":[0,1],"center":[1,1],"right":[2,1],"bottom-left":[0,2],"bottom":[1,2],"bottom-right":[2,2]};
function ovScheme(o){
  o.custom = Object.assign({}, o.custom || {});
  o.last = OV_ANCHORS[o.pos] ? o.pos : "bottom";
  o.dragging = false;
  o.posDirty = false;
  o.customDirty = false;
  return o;
}
const OVP = ovScheme({ids: {box: "ovscheme", crt: "ovcrt", mini: "ovmini", store: "overlay_position", free: "ov_free", caret: "ov_caret", sub: "ovpos_sub", monRow: "ovmon_row", monSel: "overlay_monitor", master: "overlay"},
  text: {drag: "ovposdrag", scheme: "ovposscheme"}, pos: CFG.overlay_position || "bottom", custom: CFG.overlay_custom, monitor: CFG.overlay_monitor || ""});
const OVS = ovScheme({ids: {box: "swscheme", crt: "swcrt", mini: "swmini", store: "subtitles_position", free: "subs_free", sub: "subspos_sub", monRow: "subsmon_row", monSel: "subtitles_monitor", slot: "subs_scheme_slot"},
  text: {drag: "subsposdrag", scheme: "subsposscheme"}, pos: CFG.subtitles_position || "bottom", custom: CFG.subtitles_custom, monitor: CFG.subtitles_monitor || ""});
function ovEl(s, k){ return s.ids[k] ? document.getElementById(s.ids[k]) : null; }
function ovMonKey(s){
  const mons = CFG._monitors || [];
  const sel = ovEl(s || OVP, "monSel");
  const v = sel ? sel.value : "";
  if(v !== "" && v !== "cursor"){
    const m = mons[parseInt(v)];
    if(m) return m.w + "x" + m.h;
  }
  const prim = mons.find(m=>m.primary) || mons[0];
  return prim ? prim.w + "x" + prim.h : "1920x1080";
}
function syncOverlayCard(){
  const master = document.getElementById("overlay");
  const card = document.getElementById("ovcard");
  if(!master || !card) return;
  const on = master.checked;
  [...card.querySelectorAll(".row")].slice(1).forEach(r=>{
    r.classList.toggle("dimmed", !on);
    r.querySelectorAll("input,select,button").forEach(el=>{ el.disabled = !on; });
  });
  paintOvScheme(OVP);
}
function paintOvScheme(s){
  s = s || OVP;
  const box = ovEl(s, "box");
  const mini = ovEl(s, "mini");
  if(!box || !mini) return;
  const master = ovEl(s, "master");
  const shown = !master || master.checked;
  const store = ovEl(s, "store");
  if(store) store.value = s.pos;
  const caret = ovEl(s, "caret");
  if(caret) caret.checked = s.pos === "caret";
  box.classList.toggle("off", s.pos === "caret" || !shown);
  const free = s.pos === "custom";
  const crt = ovEl(s, "crt");
  if(crt) crt.classList.toggle("free", free);
  const freeBox = ovEl(s, "free");
  if(freeBox) freeBox.checked = free;
  const sub = ovEl(s, "sub");
  if(sub) sub.textContent = free ? L[s.text.drag] : L[s.text.scheme];
  box.querySelectorAll(".ovzone").forEach(z=>{
    const cell = OV_CELLS[z.dataset.pos];
    z.style.left = (cell[0] * 33.333) + "%";
    z.style.top = (cell[1] * 33.333) + "%";
  });
  let f = OV_ANCHORS[s.pos] || [.5,.85];
  if(free){
    const c = s.custom[ovMonKey(s)];
    if(c) f = [c.x, c.y];
  }
  mini.style.left = (f[0]*100) + "%";
  mini.style.top = (f[1]*100) + "%";
  mini.style.display = s.pos === "caret" ? "none" : "";
}
function ovCloneScheme(s){
  const slot = ovEl(s, "slot");
  const src = document.getElementById(OVP.ids.box);
  if(!slot || !src) return;
  const copy = src.cloneNode(true);
  copy.id = s.ids.box;
  copy.querySelector("#" + OVP.ids.crt).id = s.ids.crt;
  copy.querySelector("#" + OVP.ids.mini).id = s.ids.mini;
  slot.replaceWith(copy);
}
function initOvScheme(s){
  ovCloneScheme(s);
  const box = ovEl(s, "box");
  const mini = ovEl(s, "mini");
  const monSel = ovEl(s, "monSel");
  if(!box || !mini || !monSel) return false;
  const monRow = ovEl(s, "monRow");
  const mons = CFG._monitors || [];
  const o = document.createElement("option");
  o.value = ""; o.textContent = L.ovmoncursor;
  monSel.appendChild(o);
  mons.forEach((m, i)=>{
    const op = document.createElement("option");
    op.value = String(i);
    const label = m.name || L.ovmonn.replace("%d", i + 1);
    op.textContent = label + " (" + m.w + "×" + m.h + ")" + (m.primary ? " ★" : "");
    monSel.appendChild(op);
  });
  monSel.value = [...monSel.options].some(x=>x.value===s.monitor) ? s.monitor : "";
  if(monRow && mons.length > 1) monRow.style.display = "";
  monSel.addEventListener("change", ()=>paintOvScheme(s));
  box.querySelectorAll(".ovzone").forEach(z=>{
    z.onclick = ()=>{ s.pos = z.dataset.pos; s.last = s.pos; s.posDirty = true; paintOvScheme(s); doSave(); };
  });
  const caret = ovEl(s, "caret");
  if(caret) caret.onchange = e=>{ e.stopPropagation(); s.pos = caret.checked ? "caret" : s.last; s.posDirty = true; paintOvScheme(s); doSave(); };
  const freeBox = ovEl(s, "free");
  if(freeBox) freeBox.onchange = e=>{
    e.stopPropagation();
    if(freeBox.checked){
      const key = ovMonKey(s);
      if(!s.custom[key]){
        const a = OV_ANCHORS[s.last] || [.5,.85];
        s.custom[key] = {x: a[0], y: a[1]};
        s.customDirty = true;
      }
      s.pos = "custom";
    } else {
      s.pos = s.last;
    }
    s.posDirty = true;
    paintOvScheme(s);
    doSave();
  };
  const crt = ovEl(s, "crt");
  const dragTo = e=>{
    const r = crt.getBoundingClientRect();
    if(!r.width || !r.height) return;
    const fx = Math.max(.07, Math.min(.93, (e.clientX - r.left) / r.width));
    const fy = Math.max(.07, Math.min(.93, (e.clientY - r.top) / r.height));
    s.custom[ovMonKey(s)] = {x: +fx.toFixed(3), y: +fy.toFixed(3)};
    s.customDirty = true;
    paintOvScheme(s);
  };
  if(crt) crt.addEventListener("pointerdown", e=>{
    if(s.pos !== "custom") return;
    s.dragging = true;
    if(crt.setPointerCapture && e.pointerId !== undefined) crt.setPointerCapture(e.pointerId);
    e.preventDefault();
    dragTo(e);
  });
  if(crt) crt.addEventListener("pointermove", e=>{
    if(!s.dragging) return;
    dragTo(e);
  });
  if(crt) crt.addEventListener("pointerup", ()=>{
    if(!s.dragging) return;
    s.dragging = false;
    doSave();
  });
  return true;
}
function initOverlayScheme(){
  if(!initOvScheme(OVP)) return;
  const master = document.getElementById("overlay");
  if(master) master.addEventListener("change", syncOverlayCard);
  syncOverlayCard();
}
function initSubsScheme(){
  if(initOvScheme(OVS)) paintOvScheme(OVS);
}
function subsPlaceFromState(p){
  if(!p || OVS.dragging || OVS.posDirty || OVS.customDirty) return;
  const pos = p.position || "bottom";
  const custom = JSON.stringify(p.custom || {});
  if(pos === OVS.pos && custom === JSON.stringify(OVS.custom)) return;
  OVS.pos = pos;
  if(OV_ANCHORS[pos]) OVS.last = pos;
  OVS.custom = Object.assign({}, p.custom || {});
  paintOvScheme(OVS);
}
let skipFilterVal = ()=>"";
function skipItems(){
  const store = document.getElementById("history_skip");
  return store ? store.value.split(",").map(s=>s.trim()).filter(Boolean) : [];
}
function skipStore(items){
  const store = document.getElementById("history_skip");
  if(store) store.value = items.join(", ");
  renderSkip();
  doSave();
}
function renderSkip(){
  const box = document.getElementById("hist_skip_list");
  if(!box) return;
  box.innerHTML = "";
  const items = skipItems();
  const q = skipFilterVal();
  let shown = 0;
  items.forEach((p, i)=>{
    if(q && !p.toLowerCase().includes(q)) return;
    shown++;
    box.appendChild(listChip(p, "",
      ()=>{ editSkip(i); },
      ()=>{ const rest = skipItems(); rest.splice(i, 1); skipStore(rest); }));
  });
  if(!shown) listEmpty(box, "skip_filter", q, L.skipempty);
}
async function editSkip(index){
  const items = skipItems();
  const editing = index >= 0;
  const name = document.createElement("input");
  name.type = "text"; name.className = "skipname";
  name.value = editing ? items[index] : "";
  name.placeholder = "keepass.exe";
  const picked = new Set();
  let apps = [];
  const chipsBox = document.createElement("div");
  chipsBox.className = "appchips";
  const count = document.createElement("div");
  count.className = "pickcount";
  const recount = ()=>{
    count.textContent = picked.size
      ? L.skippicked.replace("%d", picked.size).replace("%d", apps.length)
      : L.skipnone;
  };
  const drawApps = ()=>{
    chipsBox.innerHTML = "";
    apps.forEach(a=>{
      const chip = document.createElement("button");
      chip.type = "button";
      chip.className = "cmdchip appchip" + (picked.has(a.exe) ? " on" : "");
      chip.title = a.title || a.exe;
      const sw = document.createElement("i");
      chip.appendChild(sw);
      chip.appendChild(document.createTextNode(a.exe));
      chip.onclick = ()=>{
        if(picked.has(a.exe)) picked.delete(a.exe); else picked.add(a.exe);
        chip.classList.toggle("on");
        recount();
      };
      chipsBox.appendChild(chip);
    });
    recount();
  };
  const loadApps = async ()=>{
    apps = JSON.parse(await appOpenApps());
    [...picked].forEach(p=>{ if(!apps.some(a=>a.exe === p)) picked.delete(p); });
    drawApps();
  };
  const ok = await formModal(editing ? L.fmsave : L.fmadd, body=>{
    const field = document.createElement("div");
    field.className = "fmfield";
    const lbl = document.createElement("label");
    lbl.textContent = L.skipname;
    const sub = document.createElement("span");
    sub.className = "sub";
    sub.textContent = L.skipnamesub;
    field.appendChild(lbl); field.appendChild(sub); field.appendChild(name);
    body.appendChild(field);
    if(editing) return;
    const sep = document.createElement("div");
    sep.className = "fmsep";
    body.appendChild(sep);
    const head = document.createElement("div");
    head.className = "pickhead";
    const title = document.createElement("span");
    title.textContent = L.skipopen;
    const refresh = document.createElement("button");
    refresh.type = "button"; refresh.className = "iconbtn"; refresh.title = L.skiprefresh;
    refresh.innerHTML = I_REFRESH;
    refresh.onclick = async ()=>{
      const svg = refresh.querySelector("svg");
      if(svg){ svg.classList.remove("spin"); void svg.offsetWidth; svg.classList.add("spin"); }
      await loadApps();
    };
    head.appendChild(title); head.appendChild(refresh);
    body.appendChild(head);
    body.appendChild(chipsBox);
    body.appendChild(count);
    loadApps();
  }, null, editing ? L.skipeditdlg : L.skipadddlg, false);
  if(!ok) return;
  const fresh = skipItems();
  const typed = name.value.trim();
  if(editing){
    if(!typed){ fresh.splice(index, 1); } else { fresh[index] = typed; }
  } else {
    [typed, ...picked].forEach(v=>{
      const t = (v || "").trim();
      if(t && !fresh.some(x=>x.toLowerCase() === t.toLowerCase())) fresh.push(t);
    });
  }
  skipStore(fresh);
}
function initHistSkip(){
  const add = document.getElementById("hist_skip_add");
  if(!add) return;
  add.onclick = ()=>{ editSkip(-1); };
  skipFilterVal = wireFilter("skip_filter", "skip_filter_clear", renderSkip);
  renderSkip();
}
async function initAutorun(){
  const box = document.getElementById("autorun");
  if(!box) return;
  box.checked = await appAutorun();
  box.onchange = async ()=>{
    box.checked = await appSetAutorun(box.checked);
    toast(L.upd, "ok");
  };
}
function wizStart(){
  wizOn = true;
  wizDlId = "";
  wizSkippedDl = false;
  wizAutoTouched = false;
  wizEl("wiz").classList.add("on");
  wizEl("wiz_ui").value = CFG.ui_language || "auto";
  wizEl("wiz_lang").value = CFG.language || "auto";
  if(!wizEl("wiz_lang").value) wizEl("wiz_lang").value = "auto";
  wizShow(0);
}
document.getElementById("upd_check").onclick = updCheck;
const logBtn = document.getElementById("log_open");
if(logBtn) logBtn.onclick = ()=>appOpenLog();
const cfgReloadBtn = document.getElementById("cfg_reload");
if(cfgReloadBtn) cfgReloadBtn.onclick = async ()=>{ await appReloadConfig(); toast(L.upd, "ok"); appReload(curTab); };
const cfgResetBtn = document.getElementById("cfg_reset");
if(cfgResetBtn) cfgResetBtn.onclick = async ()=>{
  if(!await askConfirm(L.resetask, L.resetbtn, null, L.mtreset)) return;
  await appResetSettings();
  appReload(curTab);
};
let applyTimer = null;
function applyNow(){
  clearTimeout(applyTimer);
  applyTimer = setTimeout(()=>{ doSave(); }, 120);
}
document.querySelector(".content").addEventListener("change", e=>{
  if(e.target.name === "mdl" || e.target.name === "llmmdl") return;
  if(e.target.id === "mic_device" || e.target.id === "autorun") return;
  applyNow();
});
(async()=>{ const s = JSON.parse(await appUpdateStatus()); if(s.latest && s.url) updShow(s.latest, true); })();
document.querySelectorAll(".nav").forEach(b=>b.onclick=()=>{
  const p = b.dataset.p;
  if(p !== curTab) show(p);
  else if(p === "meetings") meetTab.back();
});
document.querySelector(".header").addEventListener("mousedown", e=>{
  if(e.target.closest("button, input, select, textarea, a, .omni")) return;
  if(e.button===0) appDrag();
});
load();
(async ()=>{
  initStateScreen();
  initSubs();
  meetTab.init();
  initSrvCards();
  initContacts();
  renderDeps();
  initPostAPI();
  initWizard();
  initAutorun();
  initHistSkip();
  initOverlayScheme();
  initRepls();
  initCmds();
  initHistory();
  initStats();
  bindLabels();
  ariaFromTitle(document);
  initTips();
  initWindowButtons();
  labelPages();
  buildToc();
  initHelpWide();
  const omni = document.getElementById("omni");
  if(omni){
    omni.addEventListener("input", ()=>searchSettings(omni.value));
    document.addEventListener("keydown", e=>{
      if(wizOn) return;
      if((e.ctrlKey || e.metaKey) && (e.code === "KeyK" || e.key.toLowerCase() === "k")){ e.preventDefault(); searchFrom = document.activeElement; omni.focus(); omni.select(); }
      if(e.key === "Escape" && document.activeElement === omni){ omni.value = ""; searchSettings(""); omni.blur(); if(searchFrom && searchFrom.focus) searchFrom.focus(); searchFrom = null; }
      if(e.key === "Enter" && document.activeElement === omni){ e.preventDefault(); searchStep(e.shiftKey ? -1 : 1); }
    });
  }
  initHFBox();
  initJumps();
  const hfHome = document.getElementById("lib_hf_home");
  if(hfHome){
    hfHome.onclick = e=>{ e.stopPropagation(); appHFHome(); };
    hfHome.onkeydown = e=>{ if(e.key === "Enter" || e.key === " "){ e.preventDefault(); appHFHome(); } };
  }
  const profAdd = document.getElementById("profadd");
  if(profAdd) profAdd.onclick = e=>{
    e.stopPropagation();
    editPromptDialog({id: "p" + Date.now(), name: "", prompt: ""}, true);
  };
  await refreshModels();
  await refreshLLM();
  if(window.appReady) appReady();
})();
const tabAlias = {library:"library", general:"state", rec:"models", proc:"text", server:"system", about:"about", state:"state", dictation:"dictation", history:"history", mic:"mic", models:"models", text:"text", translate:"dictation", system:"system", post:"post", subs:"subs", subtitles:"subs", meetings:"meetings", help:"help", contacts:"contacts", stats:"stats", statistics:"stats"};
if(String(CFG._tab || "").indexOf(":") > 0) setTimeout(()=>jumpTo(CFG._tab), 0);
show(tabAlias[String(CFG._tab || "").split(":")[0]] || "state");
if(CFG._wizard || CFG._tab === "wizard") wizStart();
if(CFG._updated) toast(L.updatedto.replace("%s", CFG._updated), "ok", 8000);
setTimeout(()=>{ if(window.appReady) appReady(); }, 400);
</script>
</body></html>`

func jsonResult(v any) string {
	out, err := json.Marshal(v)
	if err != nil {
		return `{"ok":false,"severity":"error","message":"json"}`
	}
	return string(out)
}

const (
	settingsMinW     = 760
	settingsMinH     = 500
	settingsMaxW     = 1120
	settingsMaxH     = 940
	settingsDefaultW = 860
	settingsDefaultH = 620
)
