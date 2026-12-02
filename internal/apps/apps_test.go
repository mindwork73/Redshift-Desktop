package apps

import (
	"regexp"
	"testing"
)

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"telegram":                          "telegram.exe",
		" Telegram.exe ":                    "Telegram.exe",
		`"C:/Program Files//Game/game.EXE"`: `C:\Program Files\Game\game.EXE`,
		`C:\Apps\tool`:                      `C:\Apps\tool.exe`,
		"":                                  "",
		"*.exe":                             "",
		".exe":                              "",
	}
	for in, want := range cases {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q)=%q want %q", in, got, want)
		}
	}
}

func TestRegexMatchesProcessPaths(t *testing.T) {
	name := regexp.MustCompile(Regex("Telegram.exe"))
	for _, p := range []string{`C:\Users\a\AppData\Roaming\Telegram Desktop\telegram.exe`, `D:\TELEGRAM.EXE`} {
		if !name.MatchString(p) {
			t.Errorf("name should match %s", p)
		}
	}
	if name.MatchString(`C:\x\notTelegram.exe`) {
		t.Error("name matched another exe")
	}
	path := regexp.MustCompile(Regex(`C:\Program Files\Game (x64)\game.exe`))
	if !path.MatchString(`c:\program files\game (x64)\GAME.exe`) || path.MatchString(`D:\Program Files\Game (x64)\game.exe`) {
		t.Error("path regex")
	}
}

func TestMergeRemove(t *testing.T) {
	l, n := Merge([]string{"b.exe"}, []string{"A", "b.EXE", "", "c.exe"})
	if n != 2 || len(l) != 3 || l[0] != "A.exe" || l[2] != "c.exe" {
		t.Fatalf("%v %d", l, n)
	}
	l = Remove(l, "a.EXE")
	if len(l) != 2 {
		t.Fatal(l)
	}
}
