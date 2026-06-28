package clientpbutil

import "github.com/cryptdefender3232/phantom/protobuf/clientpb"

func AIConversationMessageIncludesContext(message *clientpb.AIConversationMessage) bool {
	if message == nil {
		return false
	}
	if message.IncludeInContext != nil {
		return message.GetIncludeInContext()
	}
	return message.GetVisibility() == clientpb.AIConversationMessageVisibility_AI_MESSAGE_VISIBILITY_CONTEXT
}
