package connector

import (
	"testing"

	"maunium.net/go/mautrix/bridgev2"

	"go.mau.fi/mautrix-signal/pkg/signalmeow/events"
	"go.mau.fi/mautrix-signal/pkg/signalmeow/protobuf/signalpb"
)

// A poll end reaches the message converter, which turns it into an m.poll.end event.
func TestPollTerminateIsMessage(t *testing.T) {
	evt := &Bv2ChatEvent{ChatEvent: &events.ChatEvent{Event: &signalpb.DataMessage{PollTerminate: &signalpb.DataMessage_PollTerminate{}}}}
	if got := evt.GetType(); got != bridgev2.RemoteEventMessage {
		t.Fatalf("GetType = %v, want RemoteEventMessage", got)
	}
}
