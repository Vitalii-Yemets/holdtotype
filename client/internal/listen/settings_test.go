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
