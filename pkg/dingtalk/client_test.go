package dingtalk

import "testing"

func TestAccessTokenFrom(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"", ""},
		{"abc123token", "abc123token"},
		{"https://oapi.dingtalk.com/robot/send?access_token=tok_xyz&x=1", "tok_xyz"},
		{"https://oapi.dingtalk.com/robot/send", ""},
	}
	for _, c := range cases {
		if got := accessTokenFrom(c.in); got != c.want {
			t.Fatalf("accessTokenFrom(%q)=%q want %q", c.in, got, c.want)
		}
	}
}

func TestNewDisabledNoop(t *testing.T) {
	cli := New(Config{})
	if cli.Enabled() {
		t.Fatal("empty webhook should disable client")
	}
	if err := cli.SendText("x"); err != nil {
		t.Fatal(err)
	}
	if err := cli.SendMarkdown("t", "b"); err != nil {
		t.Fatal(err)
	}
}
