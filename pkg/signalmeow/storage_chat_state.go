package signalmeow

import (
	"math"
	"time"

	"github.com/google/uuid"

	"go.mau.fi/mautrix-signal/pkg/libsignalgo"
	"go.mau.fi/mautrix-signal/pkg/signalmeow/events"
	"go.mau.fi/mautrix-signal/pkg/signalmeow/protobuf/signalpb"
	"go.mau.fi/mautrix-signal/pkg/signalmeow/types"
)

// chatStateKey names a conversation in the storage service: its group, else its ACI, else its PNI.
func chatStateKey(aci, pni uuid.UUID, group types.GroupIdentifier) string {
	switch {
	case group != "":
		return "group:" + string(group)
	case aci != uuid.Nil:
		return "aci:" + aci.String()
	case pni != uuid.Nil:
		return "pni:" + pni.String()
	}
	return ""
}

func storageMutedUntil(ts uint64) time.Time {
	if ts == 0 {
		return time.Time{}
	}
	if ts > math.MaxInt64 {
		ts = math.MaxInt64
	}
	return time.UnixMilli(int64(ts))
}

// pinnedChatKeys returns the chat state keys of the account record's pinned conversations.
func pinnedChatKeys(account *signalpb.AccountRecord) map[string]bool {
	out := map[string]bool{}
	for _, pin := range account.GetPinnedConversations() {
		if contact := pin.GetContact(); contact != nil {
			sid, err := libsignalgo.ServiceIDFromString(contact.GetServiceId())
			if err != nil && len(contact.GetServiceIdBinary()) > 0 {
				sid, err = libsignalgo.ServiceIDFromBytes(contact.GetServiceIdBinary())
			}
			if err != nil {
				continue
			}
			if sid.Type == libsignalgo.ServiceIDTypePNI {
				out[chatStateKey(uuid.Nil, sid.UUID, "")] = true
			} else {
				out[chatStateKey(sid.UUID, uuid.Nil, "")] = true
			}
		} else if mk := pin.GetGroupMasterKey(); len(mk) == libsignalgo.GroupMasterKeyLength {
			group, err := groupIdentifierFromMasterKey(masterKeyFromBytes(libsignalgo.GroupMasterKey(mk)))
			if err == nil {
				out[chatStateKey(uuid.Nil, uuid.Nil, group)] = true
			}
		}
	}
	return out
}

// emitChatStates reports the chat states a storage sync touched, with their pin from the account
// record. When the pinned list changed, chats that were pinned or unpinned are reported too, with
// the archive and mute last seen for them.
func (cli *Client) emitChatStates(states []*events.ChatState, oldPinned map[string]bool, accountChanged bool) {
	pinned := pinnedChatKeys(cli.Store.AccountRecord)
	cli.chatStatesLock.Lock()
	if cli.chatStates == nil {
		cli.chatStates = map[string]*events.ChatState{}
	}
	var out []*events.ChatState
	seen := map[string]bool{}
	for _, st := range states {
		key := chatStateKey(st.ThreadACI, st.ThreadPNI, st.GroupID)
		if key == "" {
			continue
		}
		st.Pinned = pinned[key] || (st.ThreadACI != uuid.Nil && st.ThreadPNI != uuid.Nil && pinned[chatStateKey(uuid.Nil, st.ThreadPNI, "")])
		cli.chatStates[key] = st
		seen[key] = true
		out = append(out, st)
	}
	if accountChanged {
		for key := range unionKeys(oldPinned, pinned) {
			if seen[key] || oldPinned[key] == pinned[key] {
				continue
			}
			prev := cli.chatStates[key]
			if prev == nil {
				continue
			}
			st := *prev
			st.Pinned = pinned[key]
			cli.chatStates[key] = &st
			out = append(out, &st)
		}
	}
	cli.chatStatesLock.Unlock()
	if len(out) > 0 {
		go func() {
			for _, st := range out {
				cli.handleEvent(st)
			}
		}()
	}
}

func unionKeys(a, b map[string]bool) map[string]bool {
	out := make(map[string]bool, len(a)+len(b))
	for k := range a {
		out[k] = true
	}
	for k := range b {
		out[k] = true
	}
	return out
}
