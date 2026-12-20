package theme

import "encoding/json"

func ListJSON() string {
	type entry struct {
		Skin   string `json:"skin"`
		Colour string `json:"colour"`
		Accent string `json:"accent"`
		Vars   string `json:"vars"`
	}
	out := map[string]entry{}
	add := func(skin, colour string) {
		look := Current(skin, colour)
		p := look.Palette
		key := skin
		if look.Colours {
			key = skin + ":" + p.ID
		}
		out[key] = entry{Skin: skin, Colour: p.ID, Accent: p.Text, Vars: look.CSSVars()}
	}
	for _, skin := range SkinIDs() {
		colours := ColourIDs(skin)
		if len(colours) == 0 {
			add(skin, "")
			continue
		}
		for _, c := range colours {
			add(skin, c)
		}
	}
	data, err := json.Marshal(out)
	if err != nil {
		return "{}"
	}
	return string(data)
}
