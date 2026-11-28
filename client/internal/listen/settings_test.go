package listen

import (
	"encoding/json"
	"reflect"
	"testing"
)

type cfg struct {
	Source Source `json:"subtitles_source"`
	Apps   Apps   `json:"subtitles_apps"`
	Mic    Flag   `json:"subtitles_mic"`
	Other  int    `json:"other"`
}

func TestSettingsReadGoodValues(t *testing.T) {
	var c cfg
	if err := json.Unmarshal([]byte(`{"subtitles_source":"apps","subtitles_apps":["Zoom.exe","chrome.exe"],"subtitles_mic":true,"other":5}`), &c); err != nil {
		t.Fatal(err)
	}
	if c.Source != SourceApps || !reflect.DeepEqual([]string(c.Apps), []string{"Zoom.exe", "chrome.exe"}) || !bool(c.Mic) || c.Other != 5 {
		t.Fatalf("read %+v", c)
	}
}

func TestSettingsBrokenValuesFallBack(t *testing.T) {
	cases := []string{
		`{"subtitles_source":5,"subtitles_apps":"chrome.exe","subtitles_mic":"yes","other":7}`,
		`{"subtitles_source":"everything","subtitles_apps":{"a":1},"subtitles_mic":null,"other":7}`,
		`{"subtitles_source":null,"subtitles_apps":null,"subtitles_mic":1,"other":7}`,
	}
	for _, in := range cases {
		c := cfg{Source: SourceApps, Apps: Apps{"x.exe"}, Mic: true}
		if err := json.Unmarshal([]byte(in), &c); err != nil {
			t.Fatalf("%s: the whole config was rejected: %v", in, err)
		}
		if c.Other != 7 {
			t.Fatalf("%s: other keys were lost", in)
		}
		if c.Source != SourceAll || len(c.Apps) != 0 || bool(c.Mic) {
			t.Fatalf("%s: read %+v, want all, an empty list and false", in, c)
		}
	}
}

func TestSettingsMissingKeysKeepDefaults(t *testing.T) {
	c := cfg{Source: SourceAll, Apps: Apps{}}
	if err := json.Unmarshal([]byte(`{"other":1}`), &c); err != nil {
		t.Fatal(err)
	}
	if c.Source != SourceAll || len(c.Apps) != 0 || bool(c.Mic) {
		t.Fatalf("defaults changed: %+v", c)
	}
}

func TestAppsListIsCleaned(t *testing.T) {
	var c cfg
	in := `{"subtitles_apps":["C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe", " zoom.exe ", "CHROME.EXE", "", 7, "bad|name.exe", "..", "ms-teams.exe"]}`
	if err := json.Unmarshal([]byte(in), &c); err != nil {
		t.Fatal(err)
	}
	want := []string{"chrome.exe", "zoom.exe", "ms-teams.exe"}
	if !reflect.DeepEqual([]string(c.Apps), want) {
		t.Fatalf("apps %q, want %q", c.Apps, want)
	}
	if !c.Apps.Has("Zoom.EXE") || c.Apps.Has("slack.exe") {
		t.Fatal("Has does not compare file names without case")
	}
	many := make([]string, 100)
	for i := range many {
		many[i] = string(rune('a'+i%26)) + string(rune('a'+i/26)) + ".exe"
	}
	if n := len(CleanApps(many)); n != maxApps {
		t.Fatalf("%d programs kept, want at most %d", n, maxApps)
	}
}

func TestSettingsWriteBack(t *testing.T) {
	c := cfg{}
	out, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != `{"subtitles_source":"all","subtitles_apps":[],"subtitles_mic":false,"other":0}` {
		t.Fatalf("written %s", out)
	}
	c = cfg{Source: "APPS", Apps: Apps{"zoom.exe"}, Mic: true}
	out, _ = json.Marshal(c)
	if string(out) != `{"subtitles_source":"apps","subtitles_apps":["zoom.exe"],"subtitles_mic":true,"other":0}` {
		t.Fatalf("written %s", out)
	}
}

func TestCleanSource(t *testing.T) {
	for in, want := range map[string]Source{"apps": SourceApps, " Apps ": SourceApps, "all": SourceAll, "": SourceAll, "app": SourceAll} {
		if got := CleanSource(in); got != want {
			t.Fatalf("CleanSource(%q) = %q, want %q", in, got, want)
		}
	}
	if !Source("apps").Apps() || Source("").Apps() {
		t.Fatal("Apps() is wrong")
	}
}

func TestAppPathsAreKeptForChosenProgramsOnly(t *testing.T) {
	var c struct {
		Paths AppPaths `json:"subtitles_app_paths"`
		Other int      `json:"other"`
	}
	in := `{"subtitles_app_paths":{"zoom.exe":"C:\\Users\\u\\AppData\\Roaming\\Zoom\\bin\\Zoom.exe","chrome.exe":"C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe","slack.exe":"relative\\slack.exe","teams.exe":"C:\\x\\other.exe","bad.exe":7},"other":3}`
	if err := json.Unmarshal([]byte(in), &c); err != nil || c.Other != 3 {
		t.Fatalf("read %v %+v", err, c)
	}
	if c.Paths.Path("Zoom.exe") != `C:\Users\u\AppData\Roaming\Zoom\bin\Zoom.exe` {
		t.Fatal("a stored path is found by the file name without case")
	}
	if c.Paths.Path("slack.exe") != "" || c.Paths.Path("teams.exe") != "" || c.Paths.Path("bad.exe") != "" {
		t.Fatal("a relative path, a path to another file or a broken value is not a path")
	}
	seen := map[string]string{"msedge.exe": `C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`, "chrome.exe": `D:\Chrome\chrome.exe`}
	kept := KeepPaths(Apps{"Zoom.exe", "chrome.exe", "msedge.exe", "spotify.exe"}, c.Paths, seen)
	want := AppPaths{"zoom.exe": `C:\Users\u\AppData\Roaming\Zoom\bin\Zoom.exe`, "chrome.exe": `D:\Chrome\chrome.exe`, "msedge.exe": `C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`}
	if !reflect.DeepEqual(kept, want) {
		t.Fatalf("kept %q, want %q: the path seen now wins, a stored one stays, an unknown one is not made up", kept, want)
	}
	if got := KeepPaths(Apps{"msedge.exe"}, kept, nil); !reflect.DeepEqual(got, AppPaths{"msedge.exe": want["msedge.exe"]}) {
		t.Fatalf("a program switched off loses its path: %q", got)
	}
	var broken struct {
		Paths AppPaths `json:"subtitles_app_paths"`
	}
	if err := json.Unmarshal([]byte(`{"subtitles_app_paths":["x"]}`), &broken); err != nil || len(broken.Paths) != 0 {
		t.Fatal("a broken value becomes an empty map without rejecting the config")
	}
	out, _ := json.Marshal(struct {
		P AppPaths `json:"p"`
	}{})
	if string(out) != `{"p":{}}` {
		t.Fatalf("written %s", out)
	}
}
