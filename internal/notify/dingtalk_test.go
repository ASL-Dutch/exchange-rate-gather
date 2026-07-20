package notify

import "testing"

func TestRenderTemplate(t *testing.T) {
	out, err := renderTemplate(`月={{.Year}}-{{.Month}} err={{.Error}}`, ApiFallbackData{
		Year: "2026", Month: "07", Error: "boom",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "月=2026-07 err=boom"
	if out != want {
		t.Fatalf("got %q want %q", out, want)
	}
}
