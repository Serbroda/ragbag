package mail

import (
	"bytes"
	"io"
	"mime"
	"mime/multipart"
	netmail "net/mail"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestContentRendersTextAndHTML(t *testing.T) {
	msg, err := Content{Subject: "Confirm your Ragbag account", Greeting: "Hi Lena,", Blocks: []Block{
		Text("Please confirm your email address to start using %s.", "Ragbag"),
		Button("Confirm email address", "https://ragbag.test/verify-email/abc123"),
		Field("Reason", "none given"),
	}}.Message("lena@example.com", "https://ragbag.test")
	require.NoError(t, err)
	require.Equal(t, "lena@example.com", msg.To)
	require.Equal(t, "Confirm your Ragbag account", msg.Subject)

	// Plain text: the address on a line of its own, so every client makes it a link
	require.True(t, strings.HasPrefix(msg.Text, "Hi Lena,\n\nPlease confirm your email address to start using Ragbag.\n\n"), msg.Text)
	require.Contains(t, msg.Text, "Confirm email address:\nhttps://ragbag.test/verify-email/abc123\n")
	require.Contains(t, msg.Text, "Reason: none given\n")
	require.True(t, strings.HasSuffix(msg.Text, "Sent by Ragbag at https://ragbag.test. This is an automatic email.\n"), msg.Text)

	require.Contains(t, msg.HTML, `<a href="https://ragbag.test/verify-email/abc123"`)
	require.Contains(t, msg.HTML, "Confirm email address</a>")
	require.Contains(t, msg.HTML, "<strong>Reason:</strong> none given")
	require.Contains(t, msg.HTML, `<a href="https://ragbag.test" style="color:#78716c;">ragbag.test</a>`)
	// Nothing is loaded from elsewhere
	require.NotContains(t, msg.HTML, "<img")
	require.NotContains(t, msg.HTML, "<script")
}

func TestContentEscapesWhatUsersWrote(t *testing.T) {
	msg, err := Content{Subject: "New report", Blocks: []Block{
		Text(`Somebody reported "%s".`, `<img src=x onerror=alert(1)>`),
		Quote("<script>alert(1)</script>\nsecond line"),
		Quote("  "),
		Button("Open", "javascript:alert(1)"),
	}}.Message("admin@example.com", "")
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(msg.Text, "Hello,\n\n"), msg.Text)
	require.Contains(t, msg.Text, "<script>alert(1)</script>\nsecond line")
	require.Contains(t, msg.Text, "Sent by Ragbag. This is an automatic email.")

	require.NotContains(t, msg.HTML, "<script>")
	require.NotContains(t, msg.HTML, "<img")
	require.Contains(t, msg.HTML, "&lt;script&gt;alert(1)&lt;/script&gt;")
	// A quote without text leaves no empty box
	require.Equal(t, 1, strings.Count(msg.HTML, `class="quote"`))
	// Only web addresses become links
	require.NotContains(t, msg.HTML, `href="javascript:`)
}

func TestMessagesWithHTMLHaveBothParts(t *testing.T) {
	sender, err := NewSMTP(Config{Host: "127.0.0.1", Port: 25, From: "Ragbag <ragbag@example.com>", TLS: TLSNone})
	require.NoError(t, err)
	msg, err := Content{Subject: "Bestätigen", Blocks: []Block{Text("Ärger? Ignore it.")}}.Message("lena@example.com", "https://ragbag.test")
	require.NoError(t, err)
	to, err := netmail.ParseAddress(msg.To)
	require.NoError(t, err)
	raw, err := sender.compose(to, msg)
	require.NoError(t, err)

	parsed, err := netmail.ReadMessage(bytes.NewReader(raw))
	require.NoError(t, err)
	kind, params, err := mime.ParseMediaType(parsed.Header.Get("Content-Type"))
	require.NoError(t, err)
	require.Equal(t, "multipart/alternative", kind)
	reader := multipart.NewReader(parsed.Body, params["boundary"])
	var kinds, bodies []string
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		require.NoError(t, err)
		// NextPart decodes quoted-printable itself
		body, err := io.ReadAll(part)
		require.NoError(t, err)
		kinds = append(kinds, part.Header.Get("Content-Type"))
		bodies = append(bodies, string(body))
	}
	// Plain text first, HTML last: clients show the last part they can display
	require.Equal(t, []string{"text/plain; charset=utf-8", "text/html; charset=utf-8"}, kinds)
	require.Contains(t, bodies[0], "Ärger? Ignore it.")
	require.Contains(t, bodies[1], "Ärger? Ignore it.</p>")
}
