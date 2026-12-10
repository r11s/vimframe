package main

import (
	"encoding/json"
	"net"
	"testing"
	"time"
)

// dialVimLink is a Vim that is not Vim: it connects like the script does and
// says "hello" with a token. The link must accept only the right one.
func dialVimLink(t *testing.T, l *vimLink, token string) net.Conn {
	t.Helper()
	conn, err := net.Dial("tcp", l.listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	sendToLink(t, conn, map[string]any{"event": "hello", "token": token})
	return conn
}

// sendToLink writes a message as Vim does: [number, {...}].
func sendToLink(t *testing.T, conn net.Conn, event map[string]any) {
	t.Helper()
	data, err := json.Marshal([]any{0, event})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write(append(data, '\n')); err != nil {
		t.Fatal(err)
	}
}

func TestPopupMessage(t *testing.T) {
	got := make(chan Popup, 2)
	l, err := newVimLink(vimHandlers{popup: func(p Popup) { got <- p }})
	if err != nil {
		t.Fatal(err)
	}
	defer l.close()

	conn := dialVimLink(t, l, l.token)
	sendToLink(t, conn, map[string]any{"event": "popup", "selecting": true})
	sendToLink(t, conn, map[string]any{"event": "popup", "selecting": false})
	for _, want := range []bool{true, false} {
		select {
		case p := <-got:
			if p.Selecting != want {
				t.Errorf("Selecting = %v, want %v", p.Selecting, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("no popup message (want Selecting = %v)", want)
		}
	}
}

func TestPopupNeedsToken(t *testing.T) {
	got := make(chan Popup, 1)
	l, err := newVimLink(vimHandlers{popup: func(p Popup) { got <- p }})
	if err != nil {
		t.Fatal(err)
	}
	defer l.close()

	conn := dialVimLink(t, l, "not the token")
	sendToLink(t, conn, map[string]any{"event": "popup", "selecting": true})
	select {
	case <-got:
		t.Fatal("a message without the right token was accepted")
	case <-time.After(300 * time.Millisecond):
	}
}

// A link without a handler for popup must not fail.
func TestPopupWithoutHandler(t *testing.T) {
	done := make(chan struct{}, 1)
	l, err := newVimLink(vimHandlers{busy: func(Busy) { done <- struct{}{} }})
	if err != nil {
		t.Fatal(err)
	}
	defer l.close()

	conn := dialVimLink(t, l, l.token)
	sendToLink(t, conn, map[string]any{"event": "popup", "selecting": true})
	sendToLink(t, conn, map[string]any{"event": "busy"})
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the link stopped after a popup message without handler")
	}
}
