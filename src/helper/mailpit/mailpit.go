// Package mailpit reads the shared Mailpit that catches every project's mail.
//
// Mailpit runs once per machine, with the proxy, and every php container sends
// to it. Its web interface was the only way to read a message, which is a
// browser — and on a server, an ssh tunnel to one. A check that has to look
// inside a message (does an order confirmation carry the right store's base
// URL) could see that mail had been sent and not what it said. This is the
// same API the web interface reads, from the host the port is published on.
package mailpit

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Port is the web port the proxy template publishes; it is written there, not
// configured.
const Port = "8025"

// ErrDisabled is returned when the machine runs no Mailpit at all.
var ErrDisabled = errors.New("mailpit is disabled on this machine (proxy/mailpit/enabled is not true), so no mail is caught")

// ErrNotFound is returned for a message ID Mailpit does not hold.
var ErrNotFound = errors.New("no such message")

// BaseURL is where the web API answers, from the machine's configuration.
//
// proxy/mailpit/interface_ip is the publish prefix the compose template puts
// in front of the port: "127.0.0.1:" by default, empty for every interface. An
// address that means "every interface" is reached on loopback, which is one of
// them.
func BaseURL(conf map[string]string) (string, error) {
	if conf["proxy/mailpit/enabled"] != "true" {
		return "", ErrDisabled
	}

	host := strings.TrimSpace(conf["proxy/mailpit/interface_ip"])
	host = strings.TrimSuffix(host, ":")
	host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
	switch host {
	case "", "0.0.0.0", "::":
		host = "127.0.0.1"
	}

	return "http://" + net.JoinHostPort(host, Port), nil
}

// Client talks to one Mailpit.
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

// New returns a client with a timeout: Mailpit answers from a local SQLite
// file, so a request that takes seconds is a port nobody is serving.
func New(baseURL string) *Client {
	return &Client{BaseURL: strings.TrimSuffix(baseURL, "/"), HTTP: &http.Client{Timeout: 10 * time.Second}}
}

// Address is one mailbox of a header.
type Address struct {
	Name    string `json:"Name"`
	Address string `json:"Address"`
}

// String is the header form: `Name <address>`, or the address alone.
func (a Address) String() string {
	if a.Name == "" {
		return a.Address
	}
	return a.Name + " <" + a.Address + ">"
}

// Summary is one message of a listing.
type Summary struct {
	ID          string    `json:"ID"`
	MessageID   string    `json:"MessageID"`
	Read        bool      `json:"Read"`
	From        *Address  `json:"From"`
	To          []Address `json:"To"`
	Cc          []Address `json:"Cc"`
	Subject     string    `json:"Subject"`
	Created     time.Time `json:"Created"`
	Size        int       `json:"Size"`
	Attachments int       `json:"Attachments"`
	Snippet     string    `json:"Snippet"`
}

// Page is one page of a listing or a search, newest first.
type Page struct {
	// Total is every message Mailpit holds.
	Total int `json:"total"`
	// Matched is the messages the search matched; Total when there is none.
	Matched  int       `json:"messages_count"`
	Start    int       `json:"start"`
	Messages []Summary `json:"messages"`
}

// Attachment is one attached or inline part of a message.
type Attachment struct {
	PartID      string `json:"PartID"`
	FileName    string `json:"FileName"`
	ContentType string `json:"ContentType"`
	Size        int    `json:"Size"`
}

// Message is one message with its bodies.
type Message struct {
	ID          string       `json:"ID"`
	MessageID   string       `json:"MessageID"`
	From        *Address     `json:"From"`
	To          []Address    `json:"To"`
	Cc          []Address    `json:"Cc"`
	Bcc         []Address    `json:"Bcc"`
	ReplyTo     []Address    `json:"ReplyTo"`
	Subject     string       `json:"Subject"`
	Date        time.Time    `json:"Date"`
	Text        string       `json:"Text"`
	HTML        string       `json:"HTML"`
	Size        int          `json:"Size"`
	Attachments []Attachment `json:"Attachments"`
	Inline      []Attachment `json:"Inline"`
}

// List returns one page, newest first. A non-empty search is Mailpit's own
// search syntax (`to:someone@example.com subject:"order"`).
func (c *Client) List(start, limit int, search string) (*Page, error) {
	q := url.Values{}
	q.Set("start", strconv.Itoa(start))
	q.Set("limit", strconv.Itoa(limit))
	path := "/api/v1/messages"
	if search != "" {
		path = "/api/v1/search"
		q.Set("query", search)
	}

	var page Page
	if err := c.getJSON(path+"?"+q.Encode(), &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// Message returns one message by its Mailpit ID; "latest" is the newest.
// Mailpit marks a message read when it is fetched, as the web interface does.
func (c *Client) Message(id string) (*Message, error) {
	var m Message
	if err := c.getJSON("/api/v1/message/"+url.PathEscape(id), &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// Raw returns the message source as it arrived over SMTP.
func (c *Client) Raw(id string) ([]byte, error) {
	resp, err := c.get("/api/v1/message/" + url.PathEscape(id) + "/raw")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func (c *Client) getJSON(path string, into any) error {
	resp, err := c.get(path)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(into); err != nil {
		return fmt.Errorf("reading Mailpit's answer to %s: %w", path, err)
	}
	return nil
}

// get returns a 200 response or an error that says which of the three things
// went wrong: nothing listening, no such message, or Mailpit refusing.
func (c *Client) get(path string) (*http.Response, error) {
	resp, err := c.HTTP.Get(c.BaseURL + path)
	if err != nil {
		return nil, fmt.Errorf("Mailpit does not answer at %s: %w", c.BaseURL, err)
	}
	if resp.StatusCode == http.StatusOK {
		return resp, nil
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrNotFound
	}
	return nil, fmt.Errorf("Mailpit answered %s for %s: %s", resp.Status, path, strings.TrimSpace(string(body)))
}
