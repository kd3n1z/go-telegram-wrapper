package telegram

type ChatType string

const (
	ChatPrivate    ChatType = "private"
	ChatGroup      ChatType = "group"
	ChatSupergroup ChatType = "supergroup"
	ChatChannel    ChatType = "channel"
)

// Response structs
type (
	Update struct {
		UpdateId int64    `json:"update_id"`
		Message  *Message `json:"message"`
	}

	Message struct {
		MessageId int64   `json:"message_id"`
		Date      int64   `json:"date"`
		From      *User   `json:"from"`
		Chat      Chat    `json:"chat"`
		Text      *string `json:"text"`
	}

	User struct {
		Id        int64  `json:"id"`
		IsBot     bool   `json:"is_bot"`
		FirstName string `json:"first_name"`
	}

	Chat struct {
		Id   int64    `json:"id"`
		Type ChatType `json:"type"`
	}
)

// Request structs
type (
	ReplyParameters struct {
		MessageId int64 `json:"message_id"`
	}
)

// Method parameters
type (
	SendMessageParams struct {
		ChatId          int64            `json:"chat_id"`
		Text            string           `json:"text"`
		ReplyParameters *ReplyParameters `json:"reply_parameters"`
	}
)
