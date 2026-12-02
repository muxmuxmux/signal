package signalmeow

import (
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"go.mau.fi/mautrix-signal/pkg/signalmeow/events"
	"go.mau.fi/mautrix-signal/pkg/signalmeow/protobuf/signalpb"
	"go.mau.fi/mautrix-signal/pkg/signalmeow/store"
)

func pinContact(aci uuid.UUID) *signalpb.AccountRecord_PinnedConversation {
	return &signalpb.AccountRecord_PinnedConversation{Identifier: &signalpb.AccountRecord_PinnedConversation_Contact_{
		Contact: &signalpb.AccountRecord_PinnedConversation_Contact{ServiceId: aci.String()},
	}}
}

func TestEmitChatStates(t *testing.T) {
	alice, bob := uuid.New(), uuid.New()
	var mu sync.Mutex
	var got []*events.ChatState
	done := make(chan struct{}, 10)
	cli := &Client{
		Store: &store.Device{DeviceData: store.DeviceData{AccountRecord: &signalpb.AccountRecord{PinnedConversations: []*signalpb.AccountRecord_PinnedConversation{pinContact(alice)}}}},
		EventHandler: func(evt events.SignalEvent) bool {
			mu.Lock()
			got = append(got, evt.(*events.ChatState))
			mu.Unlock()
			done <- struct{}{}
			return true
		},
	}
	wait := func(n int) {
		for range n {
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("events not emitted")
			}
		}
	}
	// A storage sync with both contacts: Alice is pinned, Bob archived and muted.
	cli.emitChatStates([]*events.ChatState{
		{ThreadACI: alice},
		{ThreadACI: bob, Archived: true, MutedUntil: storageMutedUntil(1 << 62)},
	}, nil, false)
	wait(2)
	if !got[0].Pinned || got[1].Pinned || !got[1].Archived || got[1].MutedUntil.IsZero() {
		t.Fatalf("first sync = %+v %+v", got[0], got[1])
	}
	// Only the account record changes: Bob is pinned instead of Alice. Both are reported, Bob keeping his archive.
	old := pinnedChatKeys(cli.Store.AccountRecord)
	cli.Store.AccountRecord = &signalpb.AccountRecord{PinnedConversations: []*signalpb.AccountRecord_PinnedConversation{pinContact(bob)}}
	got = nil
	cli.emitChatStates(nil, old, true)
	wait(2)
	byACI := map[uuid.UUID]*events.ChatState{}
	for _, st := range got {
		byACI[st.ThreadACI] = st
	}
	if byACI[alice] == nil || byACI[alice].Pinned || byACI[bob] == nil || !byACI[bob].Pinned || !byACI[bob].Archived {
		t.Fatalf("pin change = %+v", got)
	}
	if !storageMutedUntil(0).IsZero() || storageMutedUntil(^uint64(0)).Before(time.Now()) {
		t.Fatal("mute timestamps")
	}
}
