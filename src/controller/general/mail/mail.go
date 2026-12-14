// Package mail reads the mail every project on this machine has sent, from the
// shared Mailpit, without a browser.
package mail

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/faradey/madock/v4/src/command"
	"github.com/faradey/madock/v4/src/helper/cli/attr"
	"github.com/faradey/madock/v4/src/helper/cli/fmtc"
	"github.com/faradey/madock/v4/src/helper/cli/output"
	"github.com/faradey/madock/v4/src/helper/configs"
	"github.com/faradey/madock/v4/src/helper/mailpit"
)

// defaultLimit is how many messages a listing shows when --limit is not given.
const defaultLimit = 20

// ListArgs are mail:list's arguments.
type ListArgs struct {
	attr.Arguments
	Limit  int    `arg:"-n,--limit" help:"How many messages, newest first. Default 20"`
	Start  int    `arg:"--start" help:"Skip this many of the newest messages"`
	Search string `arg:"-s,--search" help:"Mailpit search, e.g. 'to:someone@example.com subject:\"order\"'"`
}

// ShowArgs are mail:show's arguments.
type ShowArgs struct {
	attr.Arguments
	ID   string `arg:"positional,required" help:"Message ID from mail:list, or 'latest'"`
	HTML bool   `arg:"--html" help:"Print the HTML body alone"`
	Raw  bool   `arg:"--raw" help:"Print the message source as it arrived, headers and every part"`
}

func init() {
	command.Register(&command.Definition{
		Aliases:    []string{"mail:list"},
		Handler:    List,
		Help:       "List the mail caught by Mailpit, newest first, from every project on this machine. Supports --json (-j)",
		Category:   "mail",
		ArgsType:   new(ListArgs),
		Global:     true,
		JSONOutput: true,
	})
	command.Register(&command.Definition{
		Aliases:    []string{"mail:show"},
		Handler:    Show,
		Help:       "Show one message caught by Mailpit: headers and text body, or --html, or --raw. Supports --json (-j)",
		Category:   "mail",
		ArgsType:   new(ShowArgs),
		Global:     true,
		JSONOutput: true,
	})
}

// SummaryJSON is one message of mail:list --json.
type SummaryJSON struct {
	ID          string    `json:"id"`
	Created     time.Time `json:"created"`
	From        string    `json:"from"`
	To          []string  `json:"to"`
	Cc          []string  `json:"cc"`
	Subject     string    `json:"subject"`
	Size        int       `json:"size"`
	Attachments int       `json:"attachments"`
	Read        bool      `json:"read"`
	Snippet     string    `json:"snippet"`
}

// ListJSON is the --json answer of mail:list.
type ListJSON struct {
	// Total is every message Mailpit holds; Matched those the search matched.
	Total    int           `json:"total"`
	Matched  int           `json:"matched"`
	Start    int           `json:"start"`
	Messages []SummaryJSON `json:"messages"`
}

// AttachmentJSON is one part of mail:show --json.
type AttachmentJSON struct {
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type"`
	Size        int    `json:"size"`
}

// MessageJSON is the --json answer of mail:show.
type MessageJSON struct {
	ID          string           `json:"id"`
	MessageID   string           `json:"message_id"`
	Date        time.Time        `json:"date"`
	From        string           `json:"from"`
	To          []string         `json:"to"`
	Cc          []string         `json:"cc"`
	Bcc         []string         `json:"bcc"`
	ReplyTo     []string         `json:"reply_to"`
	Subject     string           `json:"subject"`
	Size        int              `json:"size"`
	Text        string           `json:"text"`
	HTML        string           `json:"html"`
	Attachments []AttachmentJSON `json:"attachments"`
}

// List is mail:list.
func List() {
	args := attr.Parse(new(ListArgs)).(*ListArgs)
	fail, w := failer(args.Json)

	if args.Limit < 0 || args.Start < 0 {
		fail("--limit and --start cannot be negative")
	}
	limit := args.Limit
	if limit == 0 {
		limit = defaultLimit
	}

	client := client(fail)
	page, err := client.List(args.Start, limit, args.Search)
	if err != nil {
		fail("%v", err)
	}

	out := toListJSON(page)
	if w != nil {
		w.Print(out)
		return
	}
	printList(os.Stdout, out)
}

// Show is mail:show.
func Show() {
	args := attr.Parse(new(ShowArgs)).(*ShowArgs)
	fail, w := failer(args.Json)

	if args.HTML && args.Raw {
		fail("--html and --raw are two different answers; give one")
	}
	if args.Json && (args.HTML || args.Raw) {
		fail("--json carries both bodies already; drop --html/--raw, or drop --json")
	}

	client := client(fail)

	if args.Raw {
		raw, err := client.Raw(args.ID)
		if err != nil {
			fail("%v", notFound(err, args.ID))
		}
		os.Stdout.Write(raw)
		return
	}

	m, err := client.Message(args.ID)
	if err != nil {
		fail("%v", notFound(err, args.ID))
	}

	if w != nil {
		w.Print(toMessageJSON(m))
		return
	}

	if args.HTML {
		if m.HTML == "" {
			fail("message %s has no HTML part; mail:show %s prints its text", m.ID, m.ID)
		}
		fmt.Fprintln(os.Stdout, m.HTML)
		return
	}
	printMessage(os.Stdout, os.Stderr, m)
}

// failer ends the command the way its output mode needs: a JSON document on
// stdout, or the message on stderr. With --json it also returns the one writer
// of the run: Begin diverts stdout, so a second Begin would write the answer to
// stderr.
func failer(asJSON bool) (func(format string, a ...any), *output.Writer) {
	if asJSON {
		w := output.Begin()
		return w.Fail, w
	}
	return func(format string, a ...any) {
		fmtc.ErrorLn(fmt.Sprintf(format, a...))
		os.Exit(1)
	}, nil
}

func client(fail func(string, ...any)) *mailpit.Client {
	base, err := mailpit.BaseURL(configs.GetGeneralConfig())
	if err != nil {
		fail("%v", err)
	}
	return mailpit.New(base)
}

// notFound names the ID that was asked for; Mailpit's own 404 says only that
// the page was not found.
func notFound(err error, id string) error {
	if errors.Is(err, mailpit.ErrNotFound) {
		return fmt.Errorf("Mailpit holds no message %q; mail:list shows the IDs", id)
	}
	return err
}

func toListJSON(page *mailpit.Page) ListJSON {
	out := ListJSON{Total: page.Total, Matched: page.Matched, Start: page.Start, Messages: []SummaryJSON{}}
	for _, s := range page.Messages {
		out.Messages = append(out.Messages, SummaryJSON{
			ID:          s.ID,
			Created:     s.Created,
			From:        address(s.From),
			To:          addresses(s.To),
			Cc:          addresses(s.Cc),
			Subject:     s.Subject,
			Size:        s.Size,
			Attachments: s.Attachments,
			Read:        s.Read,
			Snippet:     s.Snippet,
		})
	}
	return out
}

func toMessageJSON(m *mailpit.Message) MessageJSON {
	out := MessageJSON{
		ID:          m.ID,
		MessageID:   m.MessageID,
		Date:        m.Date,
		From:        address(m.From),
		To:          addresses(m.To),
		Cc:          addresses(m.Cc),
		Bcc:         addresses(m.Bcc),
		ReplyTo:     addresses(m.ReplyTo),
		Subject:     m.Subject,
		Size:        m.Size,
		Text:        m.Text,
		HTML:        m.HTML,
		Attachments: []AttachmentJSON{},
	}
	for _, a := range append(append([]mailpit.Attachment{}, m.Attachments...), m.Inline...) {
		out.Attachments = append(out.Attachments, AttachmentJSON{FileName: a.FileName, ContentType: a.ContentType, Size: a.Size})
	}
	return out
}

func printList(w io.Writer, out ListJSON) {
	if len(out.Messages) == 0 {
		if out.Total == 0 {
			fmt.Fprintln(w, "Mailpit holds no mail.")
		} else {
			fmt.Fprintf(w, "No messages here: %d matched, starting from %d.\n", out.Matched, out.Start)
		}
		return
	}

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tCREATED (UTC)\tFROM\tTO\tSUBJECT")
	for _, m := range out.Messages {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n",
			m.ID, m.Created.UTC().Format("2006-01-02 15:04:05"), m.From, strings.Join(m.To, ", "), oneLine(m.Subject))
	}
	tw.Flush()

	shown := strconv.Itoa(out.Start+1) + "–" + strconv.Itoa(out.Start+len(out.Messages))
	fmt.Fprintf(w, "\n%s of %d. One message: madock mail:show <ID>\n", shown, out.Matched)
}

// printMessage writes the headers and the text body to w. A message with no
// text part prints its HTML, and says so on note — the headers and body on
// stdout stay exactly the message.
func printMessage(w, note io.Writer, m *mailpit.Message) {
	tw := tabwriter.NewWriter(w, 0, 0, 1, ' ', 0)
	fmt.Fprintf(tw, "ID:\t%s\n", m.ID)
	fmt.Fprintf(tw, "Date:\t%s\n", m.Date.UTC().Format("2006-01-02 15:04:05 UTC"))
	fmt.Fprintf(tw, "From:\t%s\n", address(m.From))
	fmt.Fprintf(tw, "To:\t%s\n", strings.Join(addresses(m.To), ", "))
	if len(m.Cc) > 0 {
		fmt.Fprintf(tw, "Cc:\t%s\n", strings.Join(addresses(m.Cc), ", "))
	}
	if len(m.Bcc) > 0 {
		fmt.Fprintf(tw, "Bcc:\t%s\n", strings.Join(addresses(m.Bcc), ", "))
	}
	fmt.Fprintf(tw, "Subject:\t%s\n", oneLine(m.Subject))
	if n := len(m.Attachments) + len(m.Inline); n > 0 {
		fmt.Fprintf(tw, "Attachments:\t%d\n", n)
	}
	tw.Flush()
	fmt.Fprintln(w)

	switch {
	case m.Text != "":
		fmt.Fprintln(w, m.Text)
	case m.HTML != "":
		fmt.Fprintln(note, "This message has no text part; its HTML follows.")
		fmt.Fprintln(w, m.HTML)
	default:
		fmt.Fprintln(note, "This message has no body.")
	}
}

func address(a *mailpit.Address) string {
	if a == nil {
		return ""
	}
	return a.String()
}

func addresses(list []mailpit.Address) []string {
	out := []string{}
	for _, a := range list {
		out = append(out, a.String())
	}
	return out
}

// oneLine keeps a folded subject from breaking the table.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
