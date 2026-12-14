package mail

import (
	"bytes"
	"strings"
	"testing"

	"github.com/faradey/madock/v4/src/helper/mailpit"
)

// The reason the command exists: an order confirmation's body has to be
// readable from a terminal, links and all.
func TestShowPrintsHeadersAndTheTextBody(t *testing.T) {
	var out, note bytes.Buffer
	printMessage(&out, &note, &mailpit.Message{
		ID:      "abc",
		From:    &mailpit.Address{Name: "Sales", Address: "sales@example.com"},
		To:      []mailpit.Address{{Name: "John Smith", Address: "john@example.com"}},
		Subject: "Your order",
		Text:    "Track it at https://second.example.com/sales/order/view/14",
		HTML:    "<a href=\"https://second.example.com/\">x</a>",
	})

	got := out.String()
	for _, want := range []string{"ID:", "abc", "Sales <sales@example.com>", "John Smith <john@example.com>", "Your order", "https://second.example.com/sales/order/view/14"} {
		if !strings.Contains(got, want) {
			t.Errorf("output lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "<a href") {
		t.Errorf("the text view printed the HTML part too:\n%s", got)
	}
	if note.Len() != 0 {
		t.Errorf("a message with a text part needs no note: %q", note.String())
	}
}

// Magento sends HTML only. An empty body under the headers would read as
// "this mail is empty", which is the wrong answer to "what URL does it carry".
func TestShowFallsBackToHTMLAndSaysSoOnTheSide(t *testing.T) {
	var out, note bytes.Buffer
	printMessage(&out, &note, &mailpit.Message{ID: "abc", HTML: "<a href=\"https://second.example.com/\">x</a>"})

	if !strings.Contains(out.String(), "https://second.example.com/") {
		t.Errorf("the HTML body is missing:\n%s", out.String())
	}
	if !strings.Contains(note.String(), "no text part") {
		t.Errorf("the fallback was not announced: %q", note.String())
	}
	if strings.Contains(out.String(), "no text part") {
		t.Errorf("the note went into the message output, where a grep would find it")
	}
}

func TestListSaysWhichSliceItShows(t *testing.T) {
	var out bytes.Buffer
	printList(&out, ListJSON{Total: 370, Matched: 96, Start: 20, Messages: []SummaryJSON{
		{ID: "a", From: "sales@example.com", To: []string{"x@example.com"}, Subject: "Your  order\n confirmation"},
	}})

	got := out.String()
	if !strings.Contains(got, "21–21 of 96") {
		t.Errorf("the footer does not place the page in the matches:\n%s", got)
	}
	if !strings.Contains(got, "Your order confirmation") {
		t.Errorf("a folded subject broke the row:\n%s", got)
	}
}

func TestAnEmptyMailboxIsNotAnEmptySearch(t *testing.T) {
	var empty, missed bytes.Buffer
	printList(&empty, ListJSON{})
	printList(&missed, ListJSON{Total: 5, Matched: 0})

	if !strings.Contains(empty.String(), "no mail") {
		t.Errorf("empty Mailpit: %q", empty.String())
	}
	if !strings.Contains(missed.String(), "0 matched") {
		t.Errorf("a search that matched nothing: %q", missed.String())
	}
}

// --json is read by programs: lists are [] rather than null, so a consumer can
// iterate without a nil check, and attachments include the inline parts.
func TestMessageJSONHasNoNullLists(t *testing.T) {
	got := toMessageJSON(&mailpit.Message{ID: "a", Inline: []mailpit.Attachment{{FileName: "logo.png"}}})
	if got.To == nil || got.Cc == nil || got.Bcc == nil || got.ReplyTo == nil {
		t.Errorf("a list is nil: %+v", got)
	}
	if len(got.Attachments) != 1 || got.Attachments[0].FileName != "logo.png" {
		t.Errorf("attachments = %+v", got.Attachments)
	}
}
