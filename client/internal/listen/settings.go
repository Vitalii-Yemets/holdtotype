package listen

import (
	"encoding/json"
	"strings"
)

const (
	SourceAll  = "all"
	SourceApps = "apps"

	maxApps = 64
)

type Source string

func CleanSource(v string) Source {
	if strings.EqualFold(strings.TrimSpace(v), SourceApps) {
		return SourceApps
	}
	return SourceAll
}

func (s *Source) UnmarshalJSON(b []byte) error {
	var v string
	if json.Unmarshal(b, &v) != nil {
		*s = SourceAll
		return nil
	}
	*s = CleanSource(v)
	return nil
}

func (s Source) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(CleanSource(string(s))))
}

func (s Source) Apps() bool { return CleanSource(string(s)) == SourceApps }

type Apps []string

func CleanApps(in []string) Apps {
	out := Apps{}
	seen := map[string]bool{}
	for _, a := range in {
		f := FileOf(a)
		if f == "" {
			continue
		}
		key := strings.ToLower(f)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, f)
		if len(out) == maxApps {
			break
		}
	}
	return out
}

func (a *Apps) UnmarshalJSON(b []byte) error {
	var raw []json.RawMessage
	if json.Unmarshal(b, &raw) != nil {
		*a = Apps{}
		return nil
	}
	var list []string
	for _, r := range raw {
		var s string
		if json.Unmarshal(r, &s) == nil {
			list = append(list, s)
		}
	}
	*a = CleanApps(list)
	return nil
}

func (a Apps) MarshalJSON() ([]byte, error) {
	if a == nil {
		return []byte("[]"), nil
	}
	return json.Marshal([]string(a))
}

func (a Apps) Has(file string) bool {
	for _, x := range a {
		if strings.EqualFold(x, file) {
			return true
		}
	}
	return false
}

type Flag bool

func (f *Flag) UnmarshalJSON(b []byte) error {
	var v bool
	if json.Unmarshal(b, &v) != nil {
		*f = false
		return nil
	}
	*f = Flag(v)
	return nil
}

func FileOf(path string) string {
	path = strings.TrimSpace(strings.Trim(path, "\x00"))
	if i := strings.LastIndexAny(path, `\/`); i >= 0 {
		path = path[i+1:]
	}
	path = strings.TrimSpace(path)
	if path == "" || path == "." || path == ".." || strings.ContainsAny(path, `:*?"<>|`) {
		return ""
	}
	return path
}
