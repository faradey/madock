package proxy

import (
	"encoding/json"
	"errors"
	"testing"
)

// TestEveryReloadOutcomeHasItsReason — a program reading proxy:reload --json
// branches on data.reason, so each failure has its own value and success has
// none. The values are written out as literals: compared with the constants,
// a renamed value would pass here and break whoever reads it.
func TestEveryReloadOutcomeHasItsReason(t *testing.T) {
	refused := errors.New("nginx: [emerg] unknown directive")
	cases := []struct {
		name        string
		current     string
		enabled     bool
		active      []string
		rerenderErr error
		running     bool
		wantReason  string
		wantProject string
		wantRender  bool
	}{
		{"reloaded", "", true, []string{"shop"}, nil, true, "", "shop", true},
		{"no project running", "", true, nil, nil, true, "no_project_running", "", false},
		{"proxy disabled in the project", "shop", false, []string{"shop"}, nil, true, "proxy_disabled", "shop", false},
		{"proxy down", "", true, []string{"shop"}, refused, false, "proxy_not_running", "shop", true},
		{"configuration refused", "shop", true, nil, refused, true, "reload_refused", "shop", true},
	}
	for _, c := range cases {
		rendered := false
		res := reload(reloadDeps{
			project:      func() (string, bool) { return c.current, c.enabled },
			active:       func() []string { return c.active },
			rerender:     func(string) error { rendered = true; return c.rerenderErr },
			proxyRunning: func() bool { return c.running },
		})
		if res.Reason != c.wantReason || res.Project != c.wantProject {
			t.Errorf("%s: reason %q project %q, want %q %q", c.name, res.Reason, res.Project, c.wantReason, c.wantProject)
		}
		if rendered != c.wantRender {
			t.Errorf("%s: rendered %v, want %v", c.name, rendered, c.wantRender)
		}
		if c.wantReason != "" && (res.Message == "" || res.ToDo == "") {
			t.Errorf("%s: a failure without a sentence for the person: %+v", c.name, res)
		}
	}
}

// TestTheReloadAnswerKeepsItsFieldNames — the field names are as much the
// interface as the reason values.
func TestTheReloadAnswerKeepsItsFieldNames(t *testing.T) {
	for _, c := range []struct {
		data ReloadJSON
		want string
	}{
		{ReloadJSON{Reloaded: true, Project: "shop"}, `{"reloaded":true,"project":"shop"}`},
		{ReloadJSON{Reason: ReasonNoProjectRunning}, `{"reloaded":false,"reason":"no_project_running"}`},
	} {
		got, err := json.Marshal(c.data)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != c.want {
			t.Errorf("got %s, want %s", got, c.want)
		}
	}
}
