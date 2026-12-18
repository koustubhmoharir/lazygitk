package utils

import "strings"

// Fork: a file is binary the way git decides it: a NUL byte among its first BinaryDetectionSize bytes. The
// built-in diff view and the blame view both use it.

// BinaryDetectionSize is how much of a file is looked at to tell whether it is binary.
const BinaryDetectionSize = 8000

// LooksBinary reports whether content is binary the way git decides it.
func LooksBinary(content string) bool {
	head := content[:min(len(content), BinaryDetectionSize)]
	return strings.IndexByte(head, 0) >= 0
}
