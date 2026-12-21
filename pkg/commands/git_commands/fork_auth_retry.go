package git_commands

import (
	"fmt"
	"net/url"
	"os"
	"path"
	"strings"
)

// CanRetryGenericOAuth is deliberately a post-failure probe. Git's HTTP
// transport reports this diagnostic during ref discovery, before it sends a
// pack. Do not replay a push on a generic HTTP error or a lost connection.
func (self *SyncCommands) CanRetryGenericOAuth(remote string, push bool, failure error) bool {
	if failure == nil {
		return false
	}
	// Git may print the server's explanation before its own fatal line.
	message := strings.TrimRight(failure.Error(), "\r\n")
	for strings.HasPrefix(message, "remote: ") {
		_, message, _ = strings.Cut(message, "\n")
	}
	raw, ok := strings.CutPrefix(message, "fatal: Authentication failed for '")
	if !ok {
		return false
	}
	raw, ok = strings.CutSuffix(raw, "'")
	if !ok || strings.ContainsAny(raw, "'?#") {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return false
	}
	urls, err := self.branchSyncEffectiveURLs(remote, push)
	if err != nil || len(urls) != 1 || (urls[0] != raw && urls[0]+"/" != raw) {
		return false
	}
	if provider := os.Getenv("GCM_PROVIDER"); provider != "" && !strings.EqualFold(provider, "generic") {
		return false
	}
	if disallowsInteraction(os.Getenv("GCM_INTERACTIVE")) || disallowsInteraction(os.Getenv("GIT_TERMINAL_PROMPT")) {
		return false
	}
	settings := self.credentialSettings(urls[0], "")
	if settings == nil || disallowsInteraction(settings["credential.interactive"]) {
		return false
	}
	// Unless Git forwards the path, GCM only sees the server. A provider
	// configured solely for a project on that server is insufficient.
	switch strings.ToLower(settings["credential.usehttppath"]) {
	case "true", "yes", "on", "1":
	default:
		settings = self.credentialSettings("https://"+u.Host, "")
	}
	return strings.EqualFold(settings["credential.provider"], "generic") &&
		settings["credential.oauthclientid"] != "" && settings["credential.oauthauthorizeendpoint"] != "" &&
		settings["credential.oauthtokenendpoint"] != "" && self.onlyGCMHelper(urls[0])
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
func (self *SyncCommands) onlyGCMHelper(raw string) bool {
	entries, err := self.branchSyncConfigEntries()
	if err != nil {
		return false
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
				return false
			}
			fmt.Fprintf(&config, "[credential %q]\n", scope)
		} else {
			continue
		}
		fmt.Fprintf(&config, "h%d = true\n", len(helpers))
		helpers = append(helpers, entry.value)
	}
	if len(helpers) == 0 {
		return false
	}
	active := self.credentialSettings(raw, config.String())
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
	return len(chain) == 1 && isGCMHelper(chain[0])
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
