package connector

import (
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"maunium.net/go/mautrix/bridgev2"
	"maunium.net/go/mautrix/bridgev2/networkid"
	"maunium.net/go/mautrix/bridgev2/simplevent"
	"maunium.net/go/mautrix/event"

	"go.mau.fi/mautrix-signal/pkg/libsignalgo"
	"go.mau.fi/mautrix-signal/pkg/signalmeow/events"
)

// handleSignalChatState reports a chat's storage-service state to bridgev2: pinned as m.favourite,
// archived as m.lowpriority, the mute, and the marked-unread flag. Chats without a portal are left
// alone.
func (s *SignalClient) handleSignalChatState(evt *events.ChatState) bool {
	var portalKey networkid.PortalKey
	switch {
	case evt.GroupID != "":
		portalKey = s.makePortalKey(string(evt.GroupID))
	case evt.ThreadACI != uuid.Nil:
		portalKey = s.makeDMPortalKey(libsignalgo.NewACIServiceID(evt.ThreadACI))
	case evt.ThreadPNI != uuid.Nil:
		portalKey = s.makeDMPortalKey(libsignalgo.NewPNIServiceID(evt.ThreadPNI))
	default:
		return true
	}
	var tag event.RoomTag
	if evt.Pinned {
		tag = event.RoomTagFavourite
	} else if evt.Archived {
		tag = event.RoomTagLowPriority
	}
	mutedUntil := bridgev2.Unmuted
	if !evt.MutedUntil.IsZero() {
		mutedUntil = evt.MutedUntil
	}
	logContext := func(c zerolog.Context) zerolog.Context {
		return c.Str("action", "chat state").Str("source", "storage service")
	}
	now := time.Now()
	res := s.UserLogin.QueueRemoteEvent(&simplevent.ChatInfoChange{
		EventMeta: simplevent.EventMeta{
			Type:       bridgev2.RemoteEventChatInfoChange,
			PortalKey:  portalKey,
			Timestamp:  now,
			LogContext: logContext,
		},
		ChatInfoChange: &bridgev2.ChatInfoChange{
			ChatInfo: &bridgev2.ChatInfo{
				UserLocal: &bridgev2.UserLocalPortalInfo{MutedUntil: &mutedUntil, Tag: &tag},
			},
		},
	})
	if !res.Success {
		return false
	}
	res = s.UserLogin.QueueRemoteEvent(&simplevent.MarkUnread{
		EventMeta: simplevent.EventMeta{
			Type:       bridgev2.RemoteEventMarkUnread,
			PortalKey:  portalKey,
			Sender:     s.makeEventSender(s.Client.Store.ACI),
			Timestamp:  now,
			LogContext: logContext,
		},
		Unread: evt.MarkedUnread,
	})
	return res.Success
}
