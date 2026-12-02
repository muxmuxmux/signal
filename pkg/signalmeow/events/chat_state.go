package events

import (
	"time"

	"github.com/google/uuid"

	"go.mau.fi/mautrix-signal/pkg/signalmeow/types"
)

// ChatState is a chat's archive, mute, marked-unread and pin state from the storage service. It
// is the full state each time, not a change; it is sent on every storage sync that touches it.
type ChatState struct {
	ThreadACI    uuid.UUID
	ThreadPNI    uuid.UUID
	GroupID      types.GroupIdentifier
	Archived     bool
	MarkedUnread bool
	// MutedUntil is zero when the chat is not muted.
	MutedUntil time.Time
	Pinned     bool
}

func (*ChatState) isSignalEvent() {}
