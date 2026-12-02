package connector

import (
	"context"
	"testing"

	"maunium.net/go/mautrix/bridgev2"
	"maunium.net/go/mautrix/bridgev2/database"
	"maunium.net/go/mautrix/event"

	"go.mau.fi/mautrix-signal/pkg/signalmeow/events"
)

func TestConvertCallEventCarriesTheCall(t *testing.T) {
	portal := &bridgev2.Portal{Portal: &database.Portal{}}
	cases := []struct {
		evt   events.Call
		body  string
		state string
		video bool
	}{
		{events.Call{IsRinging: true, IsVideo: true, CallID: 42}, "Incoming video call", "ringing", true},
		{events.Call{CallID: 42, Hangup: "accepted"}, "Call answered on another device", "ended", false},
		{events.Call{CallID: 42, Hangup: "declined"}, "Call declined on another device", "rejected", false},
		{events.Call{Hangup: "normal"}, "Call ended", "ended", false},
	}
	for _, c := range cases {
		msg, err := convertCallEvent(context.Background(), portal, nil, &c.evt)
		if err != nil {
			t.Fatal(err)
		}
		part := msg.Parts[0]
		wantType := event.BeeperActionMessageCallTypeVoice
		if c.video {
			wantType = event.BeeperActionMessageCallTypeVideo
		}
		if part.Content.Body != c.body || part.Extra["most.call_state"] != c.state ||
			part.Content.BeeperActionMessage == nil || part.Content.BeeperActionMessage.CallType != wantType {
			t.Errorf("%+v: %q %v", c.evt, part.Content.Body, part.Extra)
		}
		if id, _ := part.Extra["most.call_id"].(string); (c.evt.CallID != 0) != (id == "sig:42") {
			t.Errorf("%+v: call id %q", c.evt, id)
		}
	}
}
