package settingspage

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"

	"holdtotype/internal/theme"
)

const (
	edgeLoads  = 1_572_834
	edgeFails  = 1_572_835
	budget     = edgeLoads / 2
	bigCfgSize = 64 << 10
)

func goString(t *testing.T, e ast.Expr) string {
	t.Helper()
	switch x := e.(type) {
	case *ast.BasicLit:
		if x.Kind != token.STRING {
			t.Fatalf("not a string at %v", x.Pos())
		}
		s, err := strconv.Unquote(x.Value)
		if err != nil {
			t.Fatalf("%v: %v", x.Pos(), err)
		}
		return s
	case *ast.BinaryExpr:
		if x.Op != token.ADD {
			t.Fatalf("not a sum of strings at %v", x.Pos())
		}
		return goString(t, x.X) + goString(t, x.Y)
	case *ast.ParenExpr:
		return goString(t, x.X)
	}
	t.Fatalf("not a string expression: %T", e)
	return ""
}

func stringMap(t *testing.T, e ast.Expr) map[string]string {
	t.Helper()
	lit, ok := e.(*ast.CompositeLit)
	if !ok {
		t.Fatalf("not a map literal: %T", e)
	}
	out := map[string]string{}
	for _, el := range lit.Elts {
		kv := el.(*ast.KeyValueExpr)
		out[goString(t, kv.Key)] = goString(t, kv.Value)
	}
	return out
}

func parse(t *testing.T, name string) *ast.File {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "../../"+name, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

type sources struct {
	page string
	strs map[string]map[string]string
	l    []byte
}

func readSources(t *testing.T) sources {
	t.Helper()
	var src sources
	src.strs = map[string]map[string]string{}
	settings := parse(t, "settings.go")
	lMap := map[string]string{}
	for _, d := range settings.Decls {
		switch x := d.(type) {
		case *ast.GenDecl:
			for _, sp := range x.Specs {
				if v, ok := sp.(*ast.ValueSpec); ok && len(v.Names) == 1 && v.Names[0].Name == "settingsPage" {
					src.page = goString(t, v.Values[0])
				}
			}
		case *ast.FuncDecl:
			if x.Name.Name != "settingsHTML" {
				continue
			}
			ast.Inspect(x.Body, func(n ast.Node) bool {
				switch y := n.(type) {
				case *ast.AssignStmt:
					if id, ok := y.Lhs[0].(*ast.Ident); ok && id.Name == "lMap" {
						for k, v := range stringMap(t, y.Rhs[0]) {
							lMap[k] = v
						}
					}
				case *ast.RangeStmt:
					if lit, ok := y.X.(*ast.CompositeLit); ok {
						for k, v := range stringMap(t, lit) {
							lMap[k] = v
						}
					}
				}
				return true
			})
		}
	}
	for _, name := range []string{"i18n.go", "i18n_extra.go"} {
		ast.Inspect(parse(t, name), func(n ast.Node) bool {
			switch y := n.(type) {
			case *ast.ValueSpec:
				if len(y.Names) == 1 && y.Names[0].Name == "settingsStrings" {
					for _, el := range y.Values[0].(*ast.CompositeLit).Elts {
						kv := el.(*ast.KeyValueExpr)
						src.strs[goString(t, kv.Key)] = stringMap(t, kv.Value)
					}
				}
			case *ast.AssignStmt:
				if ix, ok := y.Lhs[0].(*ast.IndexExpr); ok {
					if id, ok := ix.X.(*ast.Ident); ok && id.Name == "settingsStrings" {
						src.strs[goString(t, ix.Index)] = stringMap(t, y.Rhs[0])
					}
				}
			}
			return true
		})
	}
	if src.page == "" || len(lMap) < 100 || len(src.strs) != 8 || len(src.strs["en"]) < 100 {
		t.Fatalf("the sources were not read: page %d bytes, L table %d keys, %d languages", len(src.page), len(lMap), len(src.strs))
	}
	src.l, _ = json.Marshal(lMap)
	return src
}

func widestThemeVars() string {
	widest := ""
	for _, skin := range theme.SkinIDs() {
		colours := append([]string{""}, theme.ColourIDs(skin)...)
		for _, c := range colours {
			if v := theme.Current(skin, c).CSSVars(); len(v) > len(widest) {
				widest = v
			}
		}
	}
	return widest
}

func bigCfg() []byte {
	raw, _ := json.Marshal(map[string]string{"_tab": "state", "pad": strings.Repeat("x", bigCfgSize)})
	return raw
}

func TestEveryPageFitsWebView2(t *testing.T) {
	src := readSources(t)
	vars, list, cfg := widestThemeVars(), theme.ListJSON(), bigCfg()
	for lang := range src.strs {
		page := HTML(Input{Page: src.page, Lang: lang, Strings: src.strs, L: src.l, Cfg: cfg,
			Skin: "terminal", ThemeVars: vars, ThemeList: list, Remote: true})
		if len(page) > budget {
			t.Errorf("the settings page in %s is %d bytes with a config of %d KiB, over the budget of %d bytes: "+
				"WebView2 NavigateToString loaded at most %d bytes and refused %d (measured with -pagecheck size=, 20 Dec 2026), "+
				"the budget is half of that", lang, len(page), bigCfgSize>>10, budget, edgeLoads, edgeFails)
		}
		for _, bad := range []string{"@font-face", "data:font", "{{FONT_FACE}}"} {
			if strings.Contains(page, bad) {
				t.Errorf("the settings page in %s carries %q: the fonts come through the document script, not through the page", lang, bad)
			}
		}
	}
}

func TestTextFallsBackToEnglish(t *testing.T) {
	strs := map[string]map[string]string{"en": {"S_A": "{app} a", "S_B": "b"}, "ru": {"S_A": "", "S_B": "б"}}
	if got := Text(strs, "ru", "S_A"); got != "HoldToType a" {
		t.Fatalf("got %q", got)
	}
	if got := Text(strs, "ru", "S_B"); got != "б" {
		t.Fatalf("got %q", got)
	}
}

func TestHTMLFillsThePage(t *testing.T) {
	strs := map[string]map[string]string{"en": {"S_X": "x <b>", "S_ABOUT_HTML": "about", "S_REMOTE_ABOUT": "remote"}, "de": {"S_X": "ix"}}
	l, _ := json.Marshal(map[string]string{"x": "S_X", "nohot": "—"})
	got := HTML(Input{Page: "{{FONT_FACE}}|{{CFG}}|{{L_JSON}}|{{S_X}}|{{S_ABOUT_HTML}}|{{SKIN}}", Lang: "de", Strings: strs, L: l, Cfg: []byte(`{"a":1}`), Skin: "paper", Remote: true})
	want := fmt.Sprintf("|%s|%s|ix|about<p class=\"warn\">remote</p>|paper", `{"a":1}`, `{"nohot":"—","x":"ix"}`)
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}
