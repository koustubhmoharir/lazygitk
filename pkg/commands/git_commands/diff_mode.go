package git_commands

// DiffMode says what a diff command's output is for. This decides whether it is coloured.
type DiffMode int

const (
	// DiffModeRaw is git's own coloured diff, for showing in the main view.
	DiffModeRaw DiffMode = iota
	// DiffModePlain is git's own uncoloured diff, for building patches from and copying
	// text out of rather than for looking at.
	DiffModePlain
)

// colorArg returns the value to pass to git's --color for this mode. A raw diff gets git's
// own colour, which is the point of it; a plain one is for reading as text, not for looking at.
func (self DiffMode) colorArg() string {
	if self == DiffModeRaw {
		return "always"
	}
	return "never"
}
