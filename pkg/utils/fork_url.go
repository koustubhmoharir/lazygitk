package utils

import "strings"

// WithoutURLPassword removes the password from the user info of a URL, so that
// "https://user:secret@example.com/repo" becomes "https://user@example.com/repo".
// Text that is not a URL, or a URL without a password, is returned unchanged.
func WithoutURLPassword(raw string) string {
	scheme, rest, ok := strings.Cut(raw, "://")
	if !ok {
		return raw
	}
	authority, tail := rest, ""
	if i := strings.IndexAny(rest, "/?#"); i >= 0 {
		authority, tail = rest[:i], rest[i:]
	}
	at := strings.LastIndex(authority, "@")
	if at < 0 {
		return raw
	}
	userInfo, host := authority[:at], authority[at:]
	if user, _, hasPassword := strings.Cut(userInfo, ":"); hasPassword {
		userInfo = user
	}
	return scheme + "://" + userInfo + host + tail
}
