package mail

import (
	"bytes"
	netmail "net/mail"
	"testing"

	"github.com/barats/xmailman/internal/model"
)

func TestModifyMessageMungesFrom(t *testing.T) {
	l := model.List{
		ListName: "dev",
		Domain:   "example.com",
		Settings: model.DefaultListSettings(model.ListTypeDiscussion),
	}
	l.Settings.FooterEnabled = false

	cases := []struct {
		name     string
		from     string
		wantName string
	}{
		{
			name:     "named author",
			from:     `"Alice Example" <alice@example.org>`,
			wantName: "Alice Example via dev",
		},
		{
			name:     "bare address",
			from:     "bob@example.org",
			wantName: "bob@example.org via dev",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := []byte("From: " + tc.from + "\r\nTo: dev@example.com\r\nSubject: hi\r\n\r\nbody\r\n")
			out, err := ModifyMessage(raw, ModifyMessageOptions{
				List:           l,
				WebBaseURL:     "https://lists.example.com",
				UnsubscribeURL: "https://lists.example.com/unsubscribe?x=1",
			})
			if err != nil {
				t.Fatalf("ModifyMessage: %v", err)
			}
			msg, err := netmail.ReadMessage(bytes.NewReader(out))
			if err != nil {
				t.Fatalf("parse modified message: %v", err)
			}
			addr, err := netmail.ParseAddress(msg.Header.Get("From"))
			if err != nil {
				t.Fatalf("parse From: %v", err)
			}
			if addr.Address != "dev@example.com" {
				t.Errorf("From address = %q, want dev@example.com", addr.Address)
			}
			if addr.Name != tc.wantName {
				t.Errorf("From name = %q, want %q", addr.Name, tc.wantName)
			}
		})
	}
}
