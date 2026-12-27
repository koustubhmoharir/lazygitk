package utils

import "time"

// TimeAgo is UnixToTimeAgo as of now, for a caller whose clock a test sets.
func TimeAgo(now time.Time, timestamp int64) string {
	return formatSecondsAgo(now.Unix() - timestamp)
}
