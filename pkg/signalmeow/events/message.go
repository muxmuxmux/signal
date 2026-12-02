// mautrix-signal - A Matrix-signal puppeting bridge.
// Copyright (C) 2024 Tulir Asokan
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package events

import (
	"github.com/google/uuid"

	"go.mau.fi/mautrix-signal/pkg/libsignalgo"
	"go.mau.fi/mautrix-signal/pkg/signalmeow/protobuf/signalpb"
	"go.mau.fi/mautrix-signal/pkg/signalmeow/types"
)

type SignalEvent interface {
	isSignalEvent()
}

func (*ChatEvent) isSignalEvent()              {}
func (*DecryptionError) isSignalEvent()        {}
func (*Receipt) isSignalEvent()                {}
func (*ViewOnceOpen) isSignalEvent()           {}
func (*ReadSelf) isSignalEvent()               {}
func (*Call) isSignalEvent()                   {}
func (*ContactList) isSignalEvent()            {}
func (*ACIFound) isSignalEvent()               {}
func (*DeleteForMe) isSignalEvent()            {}
func (*MessageRequestResponse) isSignalEvent() {}
func (*QueueEmpty) isSignalEvent()             {}
func (*PrimaryDeviceSeen) isSignalEvent()      {}
func (*LoggedOut) isSignalEvent()              {}
func (*IdentityChange) isSignalEvent()         {}

// Story is delivered separately from chat events. Distribution is present only on
// linked-device sent syncs. The attachment and group context are in Message.
type Story struct {
	Sender          uuid.UUID
	Timestamp       uint64
	Message         *signalpb.StoryMessage
	Distribution    []*signalpb.SyncMessage_Sent_StoryMessageRecipient
	FromSentSync    bool
	RecipientUpdate bool
}

func (*Story) isSignalEvent() {}

type MessageInfo struct {
	Sender uuid.UUID
	ChatID string

	GroupRevision   uint32
	ServerTimestamp uint64
	ServerGUID      string
	ReportingToken  []byte
}

type ChatEvent struct {
	Info  MessageInfo
	Event signalpb.ChatEventContent
}

type DecryptionError struct {
	Sender    uuid.UUID
	Err       error
	Timestamp uint64
}

type Receipt struct {
	Sender  uuid.UUID
	Content *signalpb.ReceiptMessage
}

type ViewOnceOpen struct {
	*signalpb.SyncMessage_ViewOnceOpen
}

type ReadSelf struct {
	Timestamp uint64
	Messages  []*signalpb.SyncMessage_Read
}

type Call struct {
	Info      MessageInfo
	Timestamp uint64
	IsRinging bool
	// IsVideo is set for a video call offer.
	IsVideo bool
	// CallID is the offer's or hangup's call ID, 0 when the message has none.
	CallID uint64
	// Hangup is the hangup type of an ended call: "normal", "accepted" (answered on another of
	// the user's devices), "declined", "busy" or "need_permission"; "" for an offer.
	Hangup string
}

type ContactList struct {
	Contacts []*types.Recipient
	IsFromDB bool
}

type ACIFound struct {
	PNI libsignalgo.ServiceID
	ACI libsignalgo.ServiceID
}

type DeleteForMe struct {
	Timestamp uint64
	*signalpb.SyncMessage_DeleteForMe
}

type MessageRequestResponse struct {
	Timestamp uint64
	ThreadACI uuid.UUID
	GroupID   *libsignalgo.GroupIdentifier
	Type      signalpb.SyncMessage_MessageRequestResponse_Type
	Raw       *signalpb.SyncMessage_MessageRequestResponse
}

type QueueEmpty struct{}

type PrimaryDeviceSeen struct{}

type LoggedOut struct{ Error error }

type IdentityChange struct {
	ServiceID libsignalgo.ServiceID
}
