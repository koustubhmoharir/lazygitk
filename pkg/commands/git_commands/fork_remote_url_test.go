package git_commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsRelativeURL(t *testing.T) {
	assert.True(t, IsRelativeURL("../foo"))
	assert.True(t, IsRelativeURL("./foo"))
	assert.False(t, IsRelativeURL("https://example.com/foo"))
	assert.False(t, IsRelativeURL("git@example.com:foo"))
	assert.False(t, IsRelativeURL("/srv/foo"))
}

func TestOtherProtocolURL(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		want     string
		protocol URLProtocol
		refusal  URLRefusal
	}{
		{"https to ssh", "https://github.com/owner/repo.git", "git@github.com:owner/repo.git", URLProtocolSSH, URLRefusalNone},
		{"https without .git", "https://github.com/owner/repo", "git@github.com:owner/repo", URLProtocolSSH, URLRefusalNone},
		{"https trailing slash dropped", "https://github.com/owner/repo/", "git@github.com:owner/repo", URLProtocolSSH, URLRefusalNone},
		{"https user and password dropped", "https://user:secret@github.com/owner/repo.git", "git@github.com:owner/repo.git", URLProtocolSSH, URLRefusalNone},
		{"https user with at sign in password", "https://user:p@ss@github.com/owner/repo.git", "git@github.com:owner/repo.git", URLProtocolSSH, URLRefusalNone},
		{"https with default port", "https://github.com:443/owner/repo.git", "git@github.com:owner/repo.git", URLProtocolSSH, URLRefusalNone},
		{"https host in upper case", "https://GitHub.com/owner/repo.git", "git@GitHub.com:owner/repo.git", URLProtocolSSH, URLRefusalNone},
		{"scheme in upper case", "HTTPS://github.com/owner/repo.git", "git@github.com:owner/repo.git", URLProtocolSSH, URLRefusalNone},
		{"http to ssh", "http://git.example.com/team/repo.git", "git@git.example.com:team/repo.git", URLProtocolSSH, URLRefusalNone},
		{"http with default port", "http://git.example.com:80/team/repo.git", "git@git.example.com:team/repo.git", URLProtocolSSH, URLRefusalNone},
		{"https with custom port", "https://git.example.com:8443/team/repo.git", "", URLProtocolSSH, URLRefusalPort},
		{"http with custom port", "http://git.example.com:8080/team/repo.git", "", URLProtocolSSH, URLRefusalPort},
		{"https azure devops", "https://dev.azure.com/org/project/_git/repo", "", URLProtocolSSH, URLRefusalAzureDevOps},
		{"https visualstudio", "https://org.visualstudio.com/project/_git/repo", "", URLProtocolSSH, URLRefusalAzureDevOps},
		{"https azure host in upper case", "https://DEV.AZURE.COM/org/project/_git/repo", "", URLProtocolSSH, URLRefusalAzureDevOps},
		{"https codecommit", "https://git-codecommit.us-east-1.amazonaws.com/v1/repos/repo", "", URLProtocolSSH, URLRefusalCodeCommit},
		{"https with absolute path", "https://git.example.com//abs/repo.git", "", URLProtocolSSH, URLRefusalPath},
		{"https with tilde path", "https://git.example.com/~user/repo.git", "", URLProtocolSSH, URLRefusalPath},
		{"https without path", "https://git.example.com", "", URLProtocolSSH, URLRefusalUnsupported},
		{"https with only a slash", "https://git.example.com/", "", URLProtocolSSH, URLRefusalUnsupported},
		{"https without host", "https:///owner/repo", "", URLProtocolSSH, URLRefusalUnsupported},
		{"https with host starting with dash", "https://-oProxyCommand=x/repo", "", URLProtocolSSH, URLRefusalUnsupported},
		{"ssh to https", "ssh://git@github.com/owner/repo.git", "https://github.com/owner/repo.git", URLProtocolHTTPS, URLRefusalNone},
		{"ssh with default port", "ssh://git@github.com:22/owner/repo.git", "https://github.com/owner/repo.git", URLProtocolHTTPS, URLRefusalNone},
		{"ssh without user", "ssh://github.com/owner/repo", "https://github.com/owner/repo", URLProtocolHTTPS, URLRefusalNone},
		{"ssh trailing slash dropped", "ssh://github.com/owner/repo/", "https://github.com/owner/repo", URLProtocolHTTPS, URLRefusalNone},
		{"ssh with other port", "ssh://git@git.example.com:2222/team/repo.git", "", URLProtocolHTTPS, URLRefusalPort},
		{"ssh azure devops", "ssh://git@ssh.dev.azure.com/v3/org/project/repo", "", URLProtocolHTTPS, URLRefusalAzureDevOps},
		{"ssh codecommit", "ssh://git-codecommit.eu-west-1.amazonaws.com/v1/repos/repo", "", URLProtocolHTTPS, URLRefusalCodeCommit},
		{"ssh host without dot", "ssh://work/team/repo.git", "", URLProtocolHTTPS, URLRefusalHostAlias},
		{"ssh absolute path", "ssh://git@git.example.com//abs/repo.git", "", URLProtocolHTTPS, URLRefusalPath},
		{"ssh tilde path", "ssh://git@git.example.com/~user/repo.git", "", URLProtocolHTTPS, URLRefusalPath},
		{"ssh without path", "ssh://git@git.example.com", "", URLProtocolHTTPS, URLRefusalUnsupported},
		{"scp to https", "git@github.com:owner/repo.git", "https://github.com/owner/repo.git", URLProtocolHTTPS, URLRefusalNone},
		{"scp trailing slash dropped", "git@github.com:owner/repo/", "https://github.com/owner/repo", URLProtocolHTTPS, URLRefusalNone},
		{"scp without user", "github.com:owner/repo.git", "", URLProtocolHTTPS, URLRefusalNoUser},
		{"scp with absolute path", "git@git.example.com:/abs/repo.git", "", URLProtocolHTTPS, URLRefusalPath},
		{"scp with tilde path", "git@git.example.com:~user/repo.git", "", URLProtocolHTTPS, URLRefusalPath},
		{"scp host without dot", "git@work:team/repo.git", "", URLProtocolHTTPS, URLRefusalHostAlias},
		{"scp azure devops", "git@ssh.dev.azure.com:v3/org/project/repo", "", URLProtocolHTTPS, URLRefusalAzureDevOps},
		{"scp empty path", "git@git.example.com:", "", URLProtocolHTTPS, URLRefusalUnsupported},
		{"scp host starting with dash", "git@-oProxyCommand=x:repo", "", URLProtocolHTTPS, URLRefusalUnsupported},
		{"local absolute path", "/srv/git/repo.git", "", URLProtocolHTTPS, URLRefusalUnsupported},
		{"local relative path", "../repo", "", URLProtocolHTTPS, URLRefusalUnsupported},
		{"local dot path", "./repo", "", URLProtocolHTTPS, URLRefusalUnsupported},
		{"local path with colon after slash", "dir/repo:one", "", URLProtocolHTTPS, URLRefusalUnsupported},
		{"bundle", "repo.bundle", "", URLProtocolHTTPS, URLRefusalUnsupported},
		{"windows backslash path", `C:\repos\repo`, "", URLProtocolHTTPS, URLRefusalUnsupported},
		{"windows slash path", "C:/repos/repo", "", URLProtocolHTTPS, URLRefusalUnsupported},
		{"file url", "file:///srv/git/repo.git", "", URLProtocolHTTPS, URLRefusalUnsupported},
		{"git protocol", "git://git.example.com/repo.git", "", URLProtocolHTTPS, URLRefusalUnsupported},
		{"empty", "", "", URLProtocolHTTPS, URLRefusalUnsupported},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, protocol, refusal := OtherProtocolURL(tt.url)
			assert.Equal(t, tt.refusal, refusal)
			assert.Equal(t, tt.want, got)
			if refusal == URLRefusalNone {
				assert.Equal(t, tt.protocol, protocol)
			}
		})
	}
}
