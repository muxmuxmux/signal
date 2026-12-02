package signalmeow

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"go.mau.fi/mautrix-signal/pkg/libsignalgo"
	"go.mau.fi/mautrix-signal/pkg/signalmeow/protobuf/signalpb"
)

func TestMayDeliveryReceiptAsksForTheChat(t *testing.T) {
	sender := libsignalgo.NewACIServiceID(uuid.MustParse("11111111-2222-3333-4444-555555555555"))
	dm := &signalpb.Content{Content: &signalpb.Content_DataMessage{DataMessage: &signalpb.DataMessage{}}}
	edit := &signalpb.Content{Content: &signalpb.Content_EditMessage{EditMessage: &signalpb.EditMessage{DataMessage: &signalpb.DataMessage{}}}}
	badGroup := &signalpb.Content{Content: &signalpb.Content_DataMessage{DataMessage: &signalpb.DataMessage{GroupV2: &signalpb.GroupContextV2{MasterKey: []byte{1, 2, 3}}}}}

	cli := &Client{}
	if !cli.mayDeliveryReceipt(context.Background(), dm, sender) {
		t.Fatal("without a policy receipts go out, as upstream does")
	}
	var asked []string
	cli.MayDeliveryReceipt = func(chatID string) bool {
		asked = append(asked, chatID)
		return false
	}
	if cli.mayDeliveryReceipt(context.Background(), dm, sender) || cli.mayDeliveryReceipt(context.Background(), edit, sender) {
		t.Fatal("a refused receipt went out")
	}
	if len(asked) != 2 || asked[0] != sender.String() || asked[1] != sender.String() {
		t.Fatalf("asked %v, want the sender's 1:1 chat twice", asked)
	}
	if cli.mayDeliveryReceipt(context.Background(), badGroup, sender) || len(asked) != 2 {
		t.Fatal("a group message without a valid master key must withhold the receipt without asking")
	}
}
