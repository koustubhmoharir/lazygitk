package dirdiff

// Windows has no pipes in the file system, so there is nothing for the listing to skip.
func mkfifo(string, uint32) error { return nil }
