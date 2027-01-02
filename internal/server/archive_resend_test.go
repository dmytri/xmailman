package server

import (
	"bytes"
	"context"
	"net/http"
	netmail "net/mail"
	"strings"
	"testing"
)

func TestArchiveResend(t *testing.T) {
	_, st, baseURL := newTestServer(t)
	l := setupList(t, st)
	addMember(t, st, l, "bob@example.com")
	ctx := context.Background()

	raw := []byte("From: \"Alice Example\" <alice@example.org>\r\n" +
		"To: dev@example.com\r\n" +
		"Cc: other@example.org\r\n" +
		"Subject: old post\r\n" +
		"Date: Mon, 02 Jan 2026 10:00:00 +0000\r\n" +
		"Message-ID: <old@example.org>\r\n" +
		"In-Reply-To: <root@example.org>\r\n" +
		"References: <root@example.org>\r\n\r\n" +
		"hello old post\r\n")
	if err := st.ArchiveMessage(ctx, l.ID, "<old@example.org>", "old post", "alice@example.org", raw, "<root@example.org>", "hello old post"); err != nil {
		t.Fatal(err)
	}
	entries, _ := st.ListArchive(ctx, l.ID, 10, 0)
	id := entries[0].ID
	path := "/api/lists/example.com/dev/archives/" + itoa(id) + "/send"

	// Anonymous and non-members are rejected.
	resp, _ := do(t, baseURL, "POST", path, "", nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("anonymous send status = %d, want 401", resp.StatusCode)
	}
	outsider := makeSubscriber(t, st, "outsider@example.com")
	outsiderCookies := login(t, st, baseURL, outsider.Email)
	resp, _ = do(t, baseURL, "POST", path, "", outsiderCookies)
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("non-member send status = %d, want 403", resp.StatusCode)
	}
	resp, _ = do(t, baseURL, "GET", path, "", nil)
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("GET send status = %d, want 405", resp.StatusCode)
	}

	bob := makeSubscriber(t, st, "bob@example.com")
	bobCookies := login(t, st, baseURL, bob.Email)
	resp, body := do(t, baseURL, "POST", path, "", bobCookies)
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("send status = %d, want 202; body=%s", resp.StatusCode, body)
	}
	if !strings.Contains(body, `"to":"bob@example.com"`) {
		t.Errorf("send response missing recipient: %s", body)
	}

	queued, err := st.ListQueued(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var sent string
	for _, q := range queued {
		if q.To == "bob@example.com" && strings.Contains(string(q.Body), "hello old post") {
			sent = string(q.Body)
			if q.OriginalSender != "bob@example.com" {
				t.Errorf("queued OriginalSender = %q, want bob@example.com", q.OriginalSender)
			}
		}
	}
	if sent == "" {
		t.Fatalf("no queued resend to bob; queued=%+v", queued)
	}
	msg, err := netmail.ReadMessage(bytes.NewReader([]byte(sent)))
	if err != nil {
		t.Fatalf("parse resent message: %v", err)
	}
	from, _ := netmail.ParseAddress(msg.Header.Get("From"))
	if from == nil || from.Address != "dev@example.com" || !strings.Contains(from.Name, "via dev") {
		t.Errorf("resent From = %q", msg.Header.Get("From"))
	}
	if got := msg.Header.Get("To"); got != "bob@example.com" {
		t.Errorf("resent To = %q", got)
	}
	if got := msg.Header.Get("Reply-To"); got != "dev@example.com" {
		t.Errorf("resent Reply-To = %q", got)
	}
	if got := msg.Header.Get("Cc"); got != "" {
		t.Errorf("resent Cc = %q, want empty", got)
	}
	for header, want := range map[string]string{
		"Message-ID":                "<old@example.org>",
		"In-Reply-To":               "<root@example.org>",
		"References":                "<root@example.org>",
		"X-XMailman-Archive-Resend": "yes",
	} {
		if got := msg.Header.Get(header); got != want {
			t.Errorf("resent %s = %q, want %q", header, got, want)
		}
	}
	if !strings.Contains(sent, "To unsubscribe, visit") {
		t.Errorf("resent copy missing footer")
	}
	if after, _ := st.ListArchive(ctx, l.ID, 10, 0); len(after) != 1 {
		t.Errorf("resend changed archive count: %d", len(after))
	}
}
