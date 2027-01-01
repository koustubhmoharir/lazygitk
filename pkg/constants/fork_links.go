package constants

// ForkLinks are the fork's own links, beside upstream's in Links.
var ForkLinks = struct {
	Upstream string
	Guide    string
	Issues   string
}{
	Upstream: "https://github.com/jesseduffield/lazygit",
	Guide:    "https://github.com/koustubhmoharir/lazygitk/blob/master/docs-master/fork/Guide.md",
	Issues:   "https://github.com/koustubhmoharir/lazygitk/issues",
}
