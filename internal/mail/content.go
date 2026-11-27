package mail

import (
	"bytes"
	"embed"
	"fmt"
	htmltemplate "html/template"
	"net/url"
	"strings"
	texttemplate "text/template"
)

// The one layout every email shares, as HTML and as plain text. Both render the same Content, so the two
// versions of a mail cannot drift apart, and html/template escapes whatever users wrote (names, reasons, reports).
// No images and nothing loaded from elsewhere: the mails work for instances nobody can reach from outside.
//
//go:embed templates/mail.html templates/mail.txt
var templateFiles embed.FS

var (
	htmlLayout = htmltemplate.Must(htmltemplate.ParseFS(templateFiles, "templates/mail.html"))
	textLayout = texttemplate.Must(texttemplate.ParseFS(templateFiles, "templates/mail.txt"))
)

// Content is what an email says: a greeting and blocks in order.
type Content struct {
	Subject string
	// Greeting is the first line; "Hello," if empty
	Greeting string
	Blocks   []Block
}

// Block is a paragraph, a button, a labelled value or quoted text of a user.
type Block struct {
	Kind, Text, Label, URL string
}

// Text is a paragraph.
func Text(format string, args ...any) Block {
	return Block{Kind: "text", Text: fmt.Sprintf(format, args...)}
}

// Button is the one thing to do: a button in HTML, the label and the address on a line of its own in plain text.
func Button(label, address string) Block {
	return Block{Kind: "button", Label: label, URL: address}
}

// Field is a labelled value like "Reason: …".
func Field(label, value string) Block {
	return Block{Kind: "field", Label: label, Text: value}
}

// Quote is text somebody else wrote (the details of a report), set apart from ours.
func Quote(text string) Block {
	return Block{Kind: "quote", Text: text}
}

// Message renders the content for a recipient. siteURL is the instance's address for the footer (may be empty).
func (c Content) Message(to, siteURL string) (Message, error) {
	greeting := c.Greeting
	if greeting == "" {
		greeting = "Hello,"
	}
	data := struct {
		Subject, Greeting, Preview, SiteURL, SiteName string
		Blocks                                        []Block
	}{Subject: c.Subject, Greeting: greeting, SiteURL: siteURL, SiteName: siteURL}
	if parsed, err := url.Parse(siteURL); err == nil && parsed.Host != "" {
		data.SiteName = parsed.Host
	}
	data.Blocks = nil
	for _, block := range c.Blocks {
		// An empty quote (a report without details) would be an empty box
		if block.Kind == "quote" && strings.TrimSpace(block.Text) == "" {
			continue
		}
		// What inboxes show next to the subject
		if block.Kind == "text" && data.Preview == "" {
			data.Preview = block.Text
		}
		data.Blocks = append(data.Blocks, block)
	}
	var text, html bytes.Buffer
	if err := textLayout.Execute(&text, data); err != nil {
		return Message{}, err
	}
	if err := htmlLayout.Execute(&html, data); err != nil {
		return Message{}, err
	}
	return Message{To: to, Subject: c.Subject, Text: strings.TrimSpace(text.String()) + "\n", HTML: html.String()}, nil
}
