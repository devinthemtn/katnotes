package tui

import (
	"strings"
	"testing"

	"github.com/devinthemtn/katnotes/internal/autosync"
	"github.com/devinthemtn/katnotes/internal/config"
	"github.com/devinthemtn/katnotes/internal/notes"
)

func TestAutoSync(t *testing.T) {
	m, st, typ := parityModel(t, config.Config{})
	if m.startAutoSync() != nil {
		t.Fatal("auto_sync is off by default")
	}
	m.app.Cfg.AutoSync = true
	msg, ok := m.startAutoSync()().(autoSyncedMsg)
	if !ok || !strings.Contains(msg.r.Status, "not a git repository") {
		t.Fatalf("msg = %+v", msg)
	}

	// A pulled note shows up, but not under an open prompt.
	st.Create(notes.KindPage, "From phone", nil, "hi\n")
	n := len(m.list.Items())
	typ(":")
	if cmd := send(m, autoSyncedMsg{autosync.Result{Changed: true, Status: "pulled"}}); cmd == nil {
		t.Fatal("the next tick wasn't scheduled")
	}
	if len(m.list.Items()) != n {
		t.Error("the list changed under the prompt")
	}
	m.closeCommand()
	send(m, autoTickMsg{})
	if len(m.list.Items()) != n+1 || m.status != "pulled" {
		t.Errorf("%d items, status %q", len(m.list.Items()), m.status)
	}
}

func TestHelpLinksMobile(t *testing.T) {
	for _, w := range []int{64, helpWide} {
		if !strings.Contains(helpBody(w), mobileURL) {
			t.Errorf("no link to katnotes-mobile in help %d wide", w)
		}
	}
}
