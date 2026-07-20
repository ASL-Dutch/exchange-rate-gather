package notify

import (
	"strings"
	"testing"
)

func TestRenderTemplate(t *testing.T) {
	out, err := renderTemplate(`env={{.Env}} 月={{.Year}}-{{.Month}} err={{.Error}}`, ApiFallbackData{
		Env: "test", Year: "2026", Month: "07", Error: "boom",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "env=test 月=2026-07 err=boom"
	if out != want {
		t.Fatalf("got %q want %q", out, want)
	}
}

func TestRenderDefaultTemplateWithEnv(t *testing.T) {
	out, err := renderTemplate("", ApiFallbackData{
		Env: "test", Year: "2026", Month: "07", APIURL: "http://x", Error: "e", Time: "t",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "`test`") {
		t.Fatalf("want env in backticks, got %q", out)
	}
}
