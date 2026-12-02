// This file contains fork-specific helpers so that send.go can stay identical to upstream
// except for a few call sites. It keeps list/buttons messages working like they did before
// upstream switched send.go to events.UnwrapMessage (commits "use same unwrapping as receive
// for type attributes" and "update message metadata").

package whatsmeow

import (
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"
)

// unwrapMessageDeep unwraps the message with events.UnwrapMessage repeatedly until nothing more can be
// unwrapped, so nested wrappers (e.g. ViewOnceMessage -> EphemeralMessage -> ListMessage) are fully handled
// regardless of order. Unlike events.UnwrapMessage, it doesn't leave the outer MessageContextInfo copied
// into the inner message, because the original message is still used after this (retries, reporting token).
func unwrapMessageDeep(msg *waE2E.Message) *waE2E.Message {
	for range 16 {
		inner := events.UnwrapMessage(msg)
		if inner == msg {
			break
		}
		if inner != nil && msg != nil && msg.MessageContextInfo != nil && inner.MessageContextInfo == msg.MessageContextInfo {
			inner.MessageContextInfo = nil
		}
		msg = inner
	}
	return msg
}

// unwrapButtonMessage unwraps only the wrappers that are used for sending buttons and lists
// (ViewOnceMessage, ViewOnceMessageV2 and EphemeralMessage), which is what the biz node was
// originally based on.
func unwrapButtonMessage(msg *waE2E.Message) *waE2E.Message {
	for msg != nil {
		switch {
		case msg.ViewOnceMessage.GetMessage() != nil:
			msg = msg.ViewOnceMessage.GetMessage()
		case msg.ViewOnceMessageV2.GetMessage() != nil:
			msg = msg.ViewOnceMessageV2.GetMessage()
		case msg.EphemeralMessage.GetMessage() != nil:
			msg = msg.EphemeralMessage.GetMessage()
		default:
			return msg
		}
	}
	return msg
}
