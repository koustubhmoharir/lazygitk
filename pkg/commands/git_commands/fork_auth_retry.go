package git_commands

import (
	"fmt"
	"net/url"
	"os"
	"path"
	"regexp"
	"strings"
	"unicode"

	"github.com/jesseduffield/lazygit/pkg/utils"
)

// CanRetryGenericOAuth is deliberately a post-failure probe. Git's HTTP
// transport reports this diagnostic during ref discovery, before it sends a
// pack. Do not replay a push on a generic HTTP error or a lost connection.
//
// It returns true when the failure is Git's message for this remote and GCM
// can refresh the credentials. When the message is recognised but the retry is
// skipped, the reason names the setting or variable that prevents it. For any
// other failure the reason is empty.
func (self *SyncCommands) CanRetryGenericOAuth(remote string, push bool, failure error) (bool, string) {
	if failure == nil {
		return false, ""
	}
	urls, err := self.branchSyncEffectiveURLs(remote, push)
	if err != nil {
		return false, ""
	}
	var raw, base string
	for _, candidate := range urls {
		candidateBase := withoutUserInfo(candidate)
		if namesAuthFailure(failure.Error(), candidateBase) {
			raw, base = candidate, candidateBase
			break
		}
	}
	if raw == "" {
		return false, ""
	}
	// The failure is Git's message for this remote from here on, so each
	// skipped retry gives its reason.
	if len(urls) != 1 {
		return self.skipOAuthRetry(self.Tr.ForkAuthRetryOneURL, map[string]string{"remote": remote})
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" {
		return self.skipOAuthRetry(self.Tr.ForkAuthRetryNotHTTPS, map[string]string{"url": base})
	}
	// Git uses a password from the URL and never asks GCM for one.
	if _, hasPassword := u.User.Password(); hasPassword {
		return self.skipOAuthRetry(self.Tr.ForkAuthRetryPassword, nil)
	}
	if strings.ContainsAny(raw, "?#") {
		return self.skipOAuthRetry(self.Tr.ForkAuthRetryQuery, map[string]string{"url": base})
	}
	if disallowsInteraction(os.Getenv("GCM_INTERACTIVE")) {
		return self.skipOAuthRetry(self.Tr.ForkAuthRetryGCMInteractive, nil)
	}
	if disallowsInteraction(os.Getenv("GIT_TERMINAL_PROMPT")) {
		return self.skipOAuthRetry(self.Tr.ForkAuthRetryTerminalPrompt, nil)
	}
	// GCM's variable wins over the setting in Git's configuration.
	providerFromEnv := os.Getenv("GCM_PROVIDER")
	if !genericProvider(providerFromEnv) {
		return self.skipOAuthRetry(self.Tr.ForkAuthRetryGCMProvider, map[string]string{"provider": providerFromEnv})
	}
	// The user name stays in the URL, as it does in the helper's input, so
	// that settings scoped to that user are found.
	settings := self.credentialSettings(raw, "")
	if settings == nil {
		return self.skipOAuthRetry(self.Tr.ForkAuthRetrySettingsUnreadable, map[string]string{"url": base})
	}
	if disallowsInteraction(settings["credential.interactive"]) {
		return self.skipOAuthRetry(self.Tr.ForkAuthRetryCredentialInteractive, map[string]string{"url": base})
	}
	// Unless Git forwards the path, GCM only sees the server. A provider
	// configured solely for a project on that server is insufficient.
	shown := base
	switch strings.ToLower(settings["credential.usehttppath"]) {
	case "true", "yes", "on", "1":
	default:
		hostURL := "https://" + u.Host
		if u.User != nil {
			hostURL = "https://" + u.User.String() + "@" + u.Host
		}
		settings = self.credentialSettings(hostURL, "")
		if settings == nil {
			return self.skipOAuthRetry(self.Tr.ForkAuthRetrySettingsUnreadable, map[string]string{"url": "https://" + u.Host})
		}
		shown = "https://" + u.Host
	}
	if providerFromEnv == "" && !genericProvider(settings["credential.provider"]) {
		return self.skipOAuthRetry(self.Tr.ForkAuthRetryProvider, map[string]string{"provider": settings["credential.provider"], "url": shown})
	}
	if settings["credential.oauthclientid"] == "" {
		return self.skipOAuthRetry(self.Tr.ForkAuthRetryClientID, map[string]string{"url": shown})
	}
	if settings["credential.oauthauthorizeendpoint"] == "" {
		return self.skipOAuthRetry(self.Tr.ForkAuthRetryAuthorizeEndpoint, map[string]string{"url": shown})
	}
	if settings["credential.oauthtokenendpoint"] == "" {
		return self.skipOAuthRetry(self.Tr.ForkAuthRetryTokenEndpoint, map[string]string{"url": shown})
	}
	chain, ok := self.activeCredentialHelpers(raw)
	if !ok {
		return self.skipOAuthRetry(self.Tr.ForkAuthRetrySettingsUnreadable, map[string]string{"url": shown})
	}
	gcm := 0
	for _, helper := range chain {
		if isGCMHelper(helper) {
			gcm++
		}
	}
	switch {
	case len(chain) == 0:
		return self.skipOAuthRetry(self.Tr.ForkAuthRetryNoHelper, map[string]string{"url": shown})
	case gcm == 0:
		return self.skipOAuthRetry(self.Tr.ForkAuthRetryHelperNotGCM, map[string]string{"url": shown})
	case gcm < len(chain):
		return self.skipOAuthRetry(self.Tr.ForkAuthRetryHelperNotOnly, nil)
	}
	return true, ""
}

// skipOAuthRetry gives the reason for a retry that is not made.
func (self *SyncCommands) skipOAuthRetry(reason string, values map[string]string) (bool, string) {
	return false, utils.ResolvePlaceholderString(reason, values)
}

// Git writes the URL without its user name or password, with or without a
// trailing slash. Terminal output can break the line or put escape sequences
// into it, so both sides are compared with those removed.
func namesAuthFailure(output, base string) bool {
	output = terminalText(output)
	for _, name := range []string{base, base + "/"} {
		if strings.HasSuffix(output, terminalText("fatal: Authentication failed for '"+name+"'")) {
			return true
		}
	}
	return false
}

// terminalEscape matches the escape sequences that a terminal writes: CSI,
// OSC ended by BEL or ST, and two-character sequences.
var terminalEscape = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b[ -/]*[0-~]`)

// terminalText removes escape sequences, white space and control characters.
func terminalText(s string) string {
	s = terminalEscape.ReplaceAllString(s, "")
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}

// withoutUserInfo drops the user name and password from a URL, as Git's
// messages do.
func withoutUserInfo(raw string) string {
	scheme, rest, ok := strings.Cut(raw, "://")
	if !ok {
		return raw
	}
	authority, remainder, hasPath := strings.Cut(rest, "/")
	if i := strings.LastIndex(authority, "@"); i >= 0 {
		authority = authority[i+1:]
	}
	if hasPath {
		return scheme + "://" + authority + "/" + remainder
	}
	return scheme + "://" + authority
}

// An unset provider and auto both leave GCM to use the generic OAuth settings.
func genericProvider(provider string) bool {
	switch strings.ToLower(provider) {
	case "", "auto", "generic":
		return true
	}
	return false
}

func disallowsInteraction(setting string) bool {
	switch strings.ToLower(setting) {
	case "false", "no", "off", "0", "never":
		return true
	}
	return false
}

func (self *SyncCommands) credentialSettings(raw, config string) map[string]string {
	args := NewGitCmd("config").ArgIf(config != "", "--file", "-").Arg("--null", "--get-urlmatch", "credential", raw)
	out, _, err := self.cmd.New(args.ToArgv()).SetWd(self.repoPaths.WorktreePath()).SetStdin(config).DontLog().RunWithOutputs()
	if err != nil {
		return nil
	}
	entries, err := parseBranchSyncConfig(out)
	if err != nil {
		return nil
	}
	result := map[string]string{}
	for _, entry := range entries {
		result[entry.key] = entry.value
	}
	return result
}

// --get-urlmatch alone collapses repeated helper values. Give each helper
// a distinct key so Git still matches URL scopes, then apply the matching
// entries in config order, including empty values that reset the chain.
// The synthetic config contains only scopes and indices, never helper values.
// The bool is false when the configuration cannot be read.
func (self *SyncCommands) activeCredentialHelpers(raw string) ([]string, bool) {
	entries, err := self.branchSyncConfigEntries()
	if err != nil {
		return nil, false
	}
	var config strings.Builder
	var helpers []string
	for _, entry := range entries {
		key, ok := strings.CutPrefix(entry.key, "credential.")
		if !ok {
			continue
		}
		if key == "helper" {
			config.WriteString("[credential]\n")
		} else if scope, ok := strings.CutSuffix(key, ".helper"); ok {
			if strings.ContainsAny(scope, "\r\n") {
				return nil, false
			}
			fmt.Fprintf(&config, "[credential %q]\n", scope)
		} else {
			continue
		}
		fmt.Fprintf(&config, "h%d = true\n", len(helpers))
		helpers = append(helpers, entry.value)
	}
	if len(helpers) == 0 {
		return nil, true
	}
	active := self.credentialSettings(raw, config.String())
	if active == nil {
		return nil, false
	}
	var chain []string
	for i, helper := range helpers {
		if active[fmt.Sprintf("credential.h%d", i)] != "true" {
			continue
		}
		if helper == "" {
			chain = nil
		} else {
			chain = append(chain, helper)
		}
	}
	return chain, true
}

func isGCMHelper(helper string) bool {
	if helper == "manager" || helper == "manager-core" {
		return true
	}
	// Git for Windows and WSL can both use a full path to the executable.
	helper = strings.TrimSpace(helper)
	if len(helper) > 1 && (helper[0] == '"' || helper[0] == '\'') && helper[len(helper)-1] == helper[0] {
		helper = helper[1 : len(helper)-1]
	} else if strings.Contains(strings.ReplaceAll(helper, `\ `, ""), " ") {
		// An unquoted command with arguments may merely mention GCM.
		return false
	}
	helper = strings.ReplaceAll(strings.ReplaceAll(helper, `\ `, " "), `\`, "/")
	if strings.ContainsAny(helper, "\r\n\t'\";&|$<>()`") || !(path.IsAbs(helper) || len(helper) > 3 && helper[1:3] == ":/") {
		return false
	}
	switch strings.TrimSuffix(strings.ToLower(path.Base(helper)), ".exe") {
	case "git-credential-manager", "git-credential-manager-core":
		return true
	}
	return false
}
