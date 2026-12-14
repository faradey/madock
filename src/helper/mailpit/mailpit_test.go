package mailpit

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// The address comes from the same prefix the compose template publishes the
// port with. Reading it any other way finds a Mailpit that is not there, or —
// on a server that publishes on a private address — misses the one that is.
func TestBaseURLFollowsThePublishedInterface(t *testing.T) {
	cases := map[string]string{
		"127.0.0.1:": "http://127.0.0.1:8025",
		"":           "http://127.0.0.1:8025",
		"0.0.0.0:":   "http://127.0.0.1:8025",
		"10.0.0.5:":  "http://10.0.0.5:8025",
		"[::1]:":     "http://[::1]:8025",
	}
	for ip, want := range cases {
		got, err := BaseURL(map[string]string{"proxy/mailpit/enabled": "true", "proxy/mailpit/interface_ip": ip})
		if err != nil {
			t.Fatalf("interface_ip %q: %v", ip, err)
		}
		if got != want {
			t.Errorf("interface_ip %q: %s, want %s", ip, got, want)
		}
	}
}

// madock-pro ships Mailpit off. Answering "does not answer on 8025" there would
// send somebody looking for a container that was never meant to run.
func TestBaseURLRefusesWhenMailpitIsDisabled(t *testing.T) {
	_, err := BaseURL(map[string]string{"proxy/mailpit/enabled": "false", "proxy/mailpit/interface_ip": "127.0.0.1:"})
	if !errors.Is(err, ErrDisabled) {
		t.Fatalf("err = %v, want ErrDisabled", err)
	}
}

func TestListSearchesOnlyWhenAskedTo(t *testing.T) {
	var gotPath, gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotQuery = r.URL.Path, r.URL.Query().Get("query")
		w.Write([]byte(`{"total":3,"messages_count":1,"start":0,"messages":[{"ID":"x","Subject":"s"}]}`))
	}))
	defer srv.Close()
	c := New(srv.URL)

	if _, err := c.List(0, 5, ""); err != nil {
		t.Fatal(err)
	}
	if gotPath != "/api/v1/messages" {
		t.Errorf("a plain listing asked %s", gotPath)
	}

	page, err := c.List(0, 5, `subject:"order"`)
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/api/v1/search" || gotQuery != `subject:"order"` {
		t.Errorf("a search asked %s with query %q", gotPath, gotQuery)
	}
	if page.Total != 3 || page.Matched != 1 || len(page.Messages) != 1 {
		t.Errorf("page = %+v", page)
	}
}

// Mailpit answers an unknown ID with its router's "404 page not found", which
// names nothing. The command has to be able to tell that apart from a broken
// Mailpit to say which ID is missing.
func TestAnUnknownMessageIsNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer srv.Close()

	if _, err := New(srv.URL).Message("nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
	if _, err := New(srv.URL).Raw("nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("raw: err = %v, want ErrNotFound", err)
	}
}

// An ID is typed by a person or pasted by a script; one with a slash must not
// reach a different endpoint.
func TestTheIDIsOneSegmentOfThePath(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.EscapedPath()
		w.Write([]byte(`{"ID":"x"}`))
	}))
	defer srv.Close()

	if _, err := New(srv.URL).Message("a/raw"); err != nil {
		t.Fatal(err)
	}
	if got != "/api/v1/message/a%2Fraw" {
		t.Errorf("path = %s", got)
	}
}

func TestNothingListeningSaysWhere(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()

	_, err := New(url).List(0, 1, "")
	if err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want a connection error", err)
	}
}
