package telegram

// Must be 4-32 chars, contain only a-z, 0-9, and '_'
// start with a letter, not end with '_' and not contain double underscores.
func IsValidUsername(username string) bool {
	return IsValidUsernameCustomLength(username, 4, 32)
}

func IsValidUsernameCustomLength(username string, minLength, maxLength int) bool {
	length := len(username)

	if length < minLength || length > maxLength || !isLetter(username[0]) || username[length-1] == '_' {
		return false
	}

	for i := 1; i < length; i++ {
		char := username[i]

		if char == '_' {
			if username[i-1] == '_' {
				return false
			}
			continue
		}

		if !isLetter(char) && !(char >= '0' && char <= '9') {
			return false
		}
	}

	return true
}

func isLetter(b byte) bool {
	return b >= 'a' && b <= 'z'
}
