package appid

import "strings"

var names = strings.NewReplacer(
	"{app}", Name,
	"{exe}", Exe,
	"{setup}", SetupExe,
	"{log}", LogFile,
	"{zip}", Portable,
)

func Expand(s string) string {
	if !strings.ContainsRune(s, '{') {
		return s
	}
	return names.Replace(s)
}
