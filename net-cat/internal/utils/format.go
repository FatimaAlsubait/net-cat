package utils

import (
	"strings"
	"time"
)

// messageFormat : orgnize the message with time and date
func FormatMessage(username, message string) string {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	return "[" + timestamp + "][" + username + "]:" + message
}

// IsEmptyMessage : check if the message is empty or not
func IsEmptyMessage(message string) bool {
	return strings.TrimSpace(message) == ""
}
