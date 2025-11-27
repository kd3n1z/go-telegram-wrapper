package telegram

type ChatType string

const (
	ChatPrivate    ChatType = "private"
	ChatGroup      ChatType = "group"
	ChatSupergroup ChatType = "supergroup"
	ChatChannel    ChatType = "channel"
)

type ParseMode string

const (
	ParseModeMarkdownV2 ParseMode = "MarkdownV2"
	ParseModeHTML       ParseMode = "HTML"
	ParseModeMarkdown   ParseMode = "Markdown"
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
		Id        int64   `json:"id"`
		IsBot     bool    `json:"is_bot"`
		FirstName string  `json:"first_name"`
		Username  *string `json:"username"`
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
		MessageThreadId *int64           `json:"message_thread_id,omitempty""`
		Text            string           `json:"text"`
		ParseMode       *ParseMode       `json:"parse_mode,omitempty"`
		ReplyParameters *ReplyParameters `json:"reply_parameters,omitempty"`
	}
)
