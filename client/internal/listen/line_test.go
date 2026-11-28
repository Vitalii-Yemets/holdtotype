package listen

import (
	"reflect"
	"testing"
)

func TestLineParts(t *testing.T) {
	zoom, chrome, edge, teams := "Zoom Meetings", "Google Chrome", "Microsoft Edge", "Microsoft Teams"
	cases := []struct {
		name  string
		whole bool
		names []string
		mic   bool
		want  Line
	}{
		{"whole sound, no microphone: the line as today", true, nil, false, Line{Plain: true}},
		{"whole sound and microphone", true, nil, true, Line{Whole: true, Mic: true}},
		{"one program", false, []string{zoom}, false, Line{Names: []string{zoom}}},
		{"two programs", false, []string{zoom, chrome}, false, Line{Names: []string{zoom, chrome}}},
		{"three programs", false, []string{zoom, chrome, edge}, false, Line{Names: []string{zoom}, More: 2}},
		{"four programs", false, []string{zoom, chrome, edge, teams}, false, Line{Names: []string{zoom}, More: 3}},
		{"one program and microphone", false, []string{zoom}, true, Line{Names: []string{zoom}, Mic: true}},
		{"two programs and microphone", false, []string{zoom, chrome}, true, Line{Names: []string{zoom, chrome}, Mic: true}},
		{"three programs and microphone", false, []string{zoom, chrome, edge}, true, Line{Names: []string{zoom}, More: 2, Mic: true}},
		{"no program", false, nil, false, Line{}},
		{"no program, microphone only", false, nil, true, Line{Mic: true}},
	}
	for _, c := range cases {
		if got := Parts(c.whole, c.names, c.mic); !reflect.DeepEqual(got, c.want) {
			t.Fatalf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
	names := []string{zoom, chrome}
	l := Parts(false, names, false)
	l.Names[0] = "changed"
	if names[0] != zoom {
		t.Fatal("the parts must not share the caller's list")
	}
}
