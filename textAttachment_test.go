package parsemail

import (
	"strings"
	"testing"
)

// A text file attached to an email arrives as a text part, the same media type
// as the body. Its filename or attachment disposition is what tells them apart.
func textPartEmail(textPartHeaders string) string {
	return `From: Underwriter <underwriter@example.com>
Subject: FW: New request
Content-Type: multipart/mixed; boundary="outer"

--outer
Content-Type: text/plain; charset="utf-8"

Please see the ledger.
--outer
` + textPartHeaders + `

Ledger line one
Ledger line two
--outer--
`
}

func TestParse_TextPartWithAttachmentDisposition_KeptAsAttachment(t *testing.T) {
	e, err := Parse(strings.NewReader(textPartEmail(
		"Content-Type: text/plain; charset=\"utf-8\"\nContent-Disposition: attachment",
	)))
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if e.TextBody != "Please see the ledger." {
		t.Errorf("text body = %q", e.TextBody)
	}
	got := readAttachments(t, e)
	if len(got) != 1 {
		t.Fatalf("want 1 attachment, got %d: %v", len(got), got)
	}
	if got[0].filename != "attachment" || got[0].contentType != "text/plain" {
		t.Errorf("attachment = %+v", got[0])
	}
	if got[0].data != "Ledger line one\nLedger line two" {
		t.Errorf("attachment data = %q", got[0].data)
	}
}

func TestParse_TextPartWithFilename_KeptAsAttachment(t *testing.T) {
	e, err := Parse(strings.NewReader(textPartEmail(
		"Content-Type: text/plain; charset=\"utf-8\"\nContent-Disposition: inline; filename=\"ledger.txt\"",
	)))
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if e.TextBody != "Please see the ledger." {
		t.Errorf("text body = %q", e.TextBody)
	}
	got := readAttachments(t, e)
	if len(got) != 1 || got[0].filename != "ledger.txt" {
		t.Fatalf("want ledger.txt as the only attachment, got %v", got)
	}
}

func TestParse_HtmlPartWithFilename_KeptAsAttachment(t *testing.T) {
	e, err := Parse(strings.NewReader(textPartEmail(
		"Content-Type: text/html; charset=\"utf-8\"; name=\"ledger.html\"",
	)))
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if e.HTMLBody != "" {
		t.Errorf("html body = %q", e.HTMLBody)
	}
	got := readAttachments(t, e)
	if len(got) != 1 || got[0].filename != "ledger.html" || got[0].contentType != "text/html" {
		t.Fatalf("want ledger.html as the only attachment, got %v", got)
	}
}

func TestParse_InlineTextPartWithoutFilename_StaysBody(t *testing.T) {
	e, err := Parse(strings.NewReader(textPartEmail(
		"Content-Type: text/plain; charset=\"utf-8\"\nContent-Disposition: inline",
	)))
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if e.TextBody != "Please see the ledger.Ledger line one\nLedger line two" {
		t.Errorf("text body = %q", e.TextBody)
	}
	if len(e.Attachments) != 0 {
		t.Errorf("want no attachments, got %d", len(e.Attachments))
	}
}
