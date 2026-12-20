package settingspage

import (
	"encoding/json"
	"strings"

	"holdtotype/internal/appid"
)

type Input struct {
	Page      string
	Lang      string
	Strings   map[string]map[string]string
	L         []byte
	Cfg       []byte
	Skin      string
	ThemeVars string
	ThemeList string
	Remote    bool
}

func Text(strs map[string]map[string]string, lang, key string) string {
	if v := strs[lang][key]; v != "" {
		return appid.Expand(v)
	}
	return appid.Expand(strs["en"][key])
}

func HTML(in Input) string {
	keys := map[string]string{}
	_ = json.Unmarshal(in.L, &keys)
	l := make(map[string]string, len(keys))
	for js, key := range keys {
		if strings.HasPrefix(key, "S_") {
			l[js] = Text(in.Strings, in.Lang, key)
		} else {
			l[js] = key
		}
	}
	lJSON, _ := json.Marshal(l)
	pairs := []string{"{{CFG}}", string(in.Cfg), "{{L_JSON}}", string(lJSON), "{{APP}}", appid.Name,
		"{{SKIN}}", in.Skin, "{{THEME_VARS}}", in.ThemeVars, "{{THEME_LIST}}", in.ThemeList, "{{FONT_FACE}}", ""}
	for k := range in.Strings["en"] {
		v := Text(in.Strings, in.Lang, k)
		if k == "S_ABOUT_HTML" && in.Remote {
			v += `<p class="warn">` + Text(in.Strings, in.Lang, "S_REMOTE_ABOUT") + `</p>`
		}
		pairs = append(pairs, "{{"+k+"}}", v)
	}
	return strings.NewReplacer(pairs...).Replace(in.Page)
}
