package git_commands

import "strings"

// Fork: the conversion behind "Use SSH" and "Use HTTPS" in the F2 menus of remotes and
// submodules. It is a pure function, so the menus can ask it about a URL before they offer the choice.

// URLProtocol is the protocol of a repository URL.
type URLProtocol int

const (
	URLProtocolHTTPS URLProtocol = iota
	URLProtocolSSH
)

// URLRefusal says why a URL has no reliable form in the other protocol. The menus name the reason.
type URLRefusal int

const (
	URLRefusalNone URLRefusal = iota
	// URLRefusalPort is a port other than the default one of the protocol.
	URLRefusalPort
	// URLRefusalAzureDevOps is an Azure DevOps host, whose SSH paths differ from its HTTPS ones.
	URLRefusalAzureDevOps
	// URLRefusalCodeCommit is an AWS CodeCommit host, whose SSH user names differ.
	URLRefusalCodeCommit
	// URLRefusalHostAlias is an SSH host without a dot, which names an entry of the SSH configuration.
	URLRefusalHostAlias
	// URLRefusalNoUser is an SCP-style SSH address without a user.
	URLRefusalNoUser
	// URLRefusalPath is a path that is absolute or starts with ~, which the other protocol reads differently.
	URLRefusalPath
	// URLRefusalUnsupported is anything that is not a network URL of a repository: local paths,
	// Windows paths, file://, git://, relative URLs, bundles and empty values.
	URLRefusalUnsupported
)

// OtherProtocolURL returns the same repository's URL in the other protocol: SSH for an HTTP(S)
// URL and HTTPS for an SSH URL. The protocol is that of the returned URL. When the URL can't be
// converted reliably, the refusal says why, the returned URL is empty, and the protocol is the
// one that the conversion was aiming at.
//
// The user and password of an HTTP(S) URL are dropped, and the SSH user of an SSH URL is not kept,
// because neither changes which repository is meant. The path is kept, with its .git suffix, and
// a trailing slash is dropped.
func OtherProtocolURL(rawURL string) (string, URLProtocol, URLRefusal) {
	if rawURL == "" {
		return "", URLProtocolHTTPS, URLRefusalUnsupported
	}
	if scheme, rest, found := strings.Cut(rawURL, "://"); found {
		switch strings.ToLower(scheme) {
		case "https":
			return httpURLToSSH(rest, "443")
		case "http":
			return httpURLToSSH(rest, "80")
		case "ssh":
			return sshURLToHTTPS(rest)
		}
		return "", URLProtocolHTTPS, URLRefusalUnsupported
	}
	return scpURLToHTTPS(rawURL)
}

// httpURLToSSH converts what follows the scheme of an HTTP(S) URL. defaultPort is the scheme's
// default, which may be given explicitly.
func httpURLToSSH(rest, defaultPort string) (string, URLProtocol, URLRefusal) {
	authority, path, found := strings.Cut(rest, "/")
	if !found {
		return "", URLProtocolSSH, URLRefusalUnsupported
	}
	_, host, port := splitAuthority(authority)
	if !validHost(host) {
		return "", URLProtocolSSH, URLRefusalUnsupported
	}
	if port != "" && port != defaultPort {
		return "", URLProtocolSSH, URLRefusalPort
	}
	if refusal := vendorRefusal(host); refusal != URLRefusalNone {
		return "", URLProtocolSSH, refusal
	}
	repo, refusal := repositoryPath(path)
	if refusal != URLRefusalNone {
		return "", URLProtocolSSH, refusal
	}
	return "git@" + host + ":" + repo, URLProtocolSSH, URLRefusalNone
}

// sshURLToHTTPS converts what follows the scheme of an ssh:// URL.
func sshURLToHTTPS(rest string) (string, URLProtocol, URLRefusal) {
	authority, path, found := strings.Cut(rest, "/")
	if !found {
		return "", URLProtocolHTTPS, URLRefusalUnsupported
	}
	_, host, port := splitAuthority(authority)
	if !validHost(host) {
		return "", URLProtocolHTTPS, URLRefusalUnsupported
	}
	if port != "" && port != "22" {
		return "", URLProtocolHTTPS, URLRefusalPort
	}
	if refusal := vendorRefusal(host); refusal != URLRefusalNone {
		return "", URLProtocolHTTPS, refusal
	}
	if !strings.Contains(host, ".") {
		return "", URLProtocolHTTPS, URLRefusalHostAlias
	}
	repo, refusal := repositoryPath(path)
	if refusal != URLRefusalNone {
		return "", URLProtocolHTTPS, refusal
	}
	return "https://" + host + "/" + repo, URLProtocolHTTPS, URLRefusalNone
}

// scpURLToHTTPS converts the scp-like form, [user@]host:path, which Git reads as SSH.
func scpURLToHTTPS(rawURL string) (string, URLProtocol, URLRefusal) {
	colon := strings.IndexByte(rawURL, ':')
	if colon < 0 {
		// A local path, such as ./repo or repo.bundle.
		return "", URLProtocolHTTPS, URLRefusalUnsupported
	}
	if slash := strings.IndexByte(rawURL, '/'); slash >= 0 && slash < colon {
		// Git reads a colon after a slash as part of a local path.
		return "", URLProtocolHTTPS, URLRefusalUnsupported
	}
	hostPart, path := rawURL[:colon], rawURL[colon+1:]
	if len(hostPart) == 1 && isASCIILetter(hostPart[0]) {
		// A Windows drive, such as C:\repo or C:/repo.
		return "", URLProtocolHTTPS, URLRefusalUnsupported
	}
	_, host, _ := splitAuthority(hostPart)
	if !validHost(host) {
		return "", URLProtocolHTTPS, URLRefusalUnsupported
	}
	if refusal := vendorRefusal(host); refusal != URLRefusalNone {
		return "", URLProtocolHTTPS, refusal
	}
	if !strings.Contains(hostPart, "@") {
		return "", URLProtocolHTTPS, URLRefusalNoUser
	}
	if !strings.Contains(host, ".") {
		return "", URLProtocolHTTPS, URLRefusalHostAlias
	}
	repo, refusal := repositoryPath(path)
	if refusal != URLRefusalNone {
		return "", URLProtocolHTTPS, refusal
	}
	return "https://" + host + "/" + repo, URLProtocolHTTPS, URLRefusalNone
}

// splitAuthority splits [user[:password]@]host[:port]. The user part is the one before the last
// @, so a password containing @ does not end up in the host.
func splitAuthority(authority string) (user, host, port string) {
	if at := strings.LastIndex(authority, "@"); at >= 0 {
		user, authority = authority[:at], authority[at+1:]
	}
	host, port, _ = strings.Cut(authority, ":")
	return user, host, port
}

// validHost accepts host names and IPv4 addresses. It refuses an empty host, IPv6 brackets, and
// a leading dash, which SSH would read as one of its options.
func validHost(host string) bool {
	if host == "" || host[0] == '-' {
		return false
	}
	for i := range len(host) {
		c := host[i]
		if !isASCIILetter(c) && !(c >= '0' && c <= '9') && c != '.' && c != '-' && c != '_' {
			return false
		}
	}
	return true
}

// vendorRefusal refuses the hosts whose SSH and HTTPS addresses don't correspond.
func vendorRefusal(host string) URLRefusal {
	host = strings.ToLower(host)
	switch {
	case host == "dev.azure.com", host == "ssh.dev.azure.com", strings.HasSuffix(host, ".visualstudio.com"):
		return URLRefusalAzureDevOps
	case strings.HasPrefix(host, "git-codecommit."):
		return URLRefusalCodeCommit
	}
	return URLRefusalNone
}

// repositoryPath returns the path that both protocols share, without trailing slashes. A path
// that is absolute, or starts with ~, means something else over SSH, so it is refused.
func repositoryPath(path string) (string, URLRefusal) {
	path = strings.TrimRight(path, "/")
	switch {
	case path == "":
		return "", URLRefusalUnsupported
	case strings.HasPrefix(path, "/"), strings.HasPrefix(path, "~"):
		return "", URLRefusalPath
	}
	return path, URLRefusalNone
}

func isASCIILetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}
