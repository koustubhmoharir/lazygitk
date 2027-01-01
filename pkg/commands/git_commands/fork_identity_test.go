package git_commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// isolatedIdentityGit points every Git config file at a temporary folder, so that
// no test reads or writes the real global or system configuration.
func isolatedIdentityGit(t *testing.T) (globalConfig string) {
	t.Helper()
	home := t.TempDir()
	globalConfig = filepath.Join(home, "gitconfig")
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("GIT_CONFIG_GLOBAL", globalConfig)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	// The identity that the environment gives would hide the one the test sets.
	for _, name := range []string{"GIT_AUTHOR_NAME", "GIT_AUTHOR_EMAIL", "GIT_COMMITTER_NAME", "GIT_COMMITTER_EMAIL", "EMAIL"} {
		t.Setenv(name, "")
		noError(t, os.Unsetenv(name))
	}
	return globalConfig
}

// identityTestRepo makes a repository with no name or email of its own.
func identityTestRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	gitTest(t, root, "init", "-q")
	return root
}

func identityCommands(t *testing.T, root string) *IdentityCommands {
	t.Helper()
	return NewIdentityCommands(transactionCommands(t, root).GitCommon)
}

func writeGlobalIdentity(t *testing.T, globalConfig string, name string, email string) {
	t.Helper()
	noError(t, os.WriteFile(globalConfig, []byte("[user]\n\tname = "+name+"\n\temail = "+email+"\n"), 0o644))
}

func TestIdentityReadsTheLastValueWithItsScope(t *testing.T) {
	globalConfig := isolatedIdentityGit(t)
	writeGlobalIdentity(t, globalConfig, "Ann", "ann@example.com")
	root := identityTestRepo(t)

	identity, err := identityCommands(t, root).ReadIdentity()
	noError(t, err)
	assert.Equal(t, "Ann", identity.Name.Value)
	assert.Equal(t, "global", identity.Name.Scope)
	assert.Equal(t, globalConfig, identity.Name.Origin)
	assert.Equal(t, "ann@example.com", identity.Email.Value)
}

func TestIdentityMissingSettingsHaveNoScope(t *testing.T) {
	isolatedIdentityGit(t)
	root := identityTestRepo(t)

	identity, err := identityCommands(t, root).ReadIdentity()
	noError(t, err)
	assert.False(t, identity.Name.IsSet())
	assert.False(t, identity.Email.IsSet())
}

func TestIdentitySetGlobalWritesBothValues(t *testing.T) {
	globalConfig := isolatedIdentityGit(t)
	root := identityTestRepo(t)

	noError(t, identityCommands(t, root).SetIdentity(true, "Ann", "ann@example.com"))

	content, err := os.ReadFile(globalConfig)
	noError(t, err)
	assert.Contains(t, string(content), "name = Ann")
	assert.Contains(t, string(content), "email = ann@example.com")
	hasLocal, err := identityCommands(t, root).HasLocalIdentity()
	noError(t, err)
	assert.False(t, hasLocal, "a global value does not make a local one")
}

func TestIdentitySetLocalDoesNotTouchGlobal(t *testing.T) {
	globalConfig := isolatedIdentityGit(t)
	writeGlobalIdentity(t, globalConfig, "Global", "global@example.com")
	root := identityTestRepo(t)
	commands := identityCommands(t, root)

	noError(t, commands.SetIdentity(false, "Local", "local@example.com"))

	identity, err := commands.ReadIdentity()
	noError(t, err)
	assert.Equal(t, "Local", identity.Name.Value)
	assert.Equal(t, "local", identity.Name.Scope)
	assert.True(t, strings.HasSuffix(identity.Name.Origin, filepath.Join(".git", "config")), identity.Name.Origin)
	assert.Equal(t, "local@example.com", identity.Email.Value)
	content, err := os.ReadFile(globalConfig)
	noError(t, err)
	assert.Contains(t, string(content), "name = Global", "the global file is unchanged")
}

func TestIdentityRemoveLocalKeepsGlobal(t *testing.T) {
	globalConfig := isolatedIdentityGit(t)
	writeGlobalIdentity(t, globalConfig, "Global", "global@example.com")
	root := identityTestRepo(t)
	commands := identityCommands(t, root)
	noError(t, commands.SetIdentity(false, "Local", "local@example.com"))

	hasLocal, err := commands.HasLocalIdentity()
	noError(t, err)
	assert.True(t, hasLocal)

	noError(t, commands.RemoveLocalIdentity())

	hasLocal, err = commands.HasLocalIdentity()
	noError(t, err)
	assert.False(t, hasLocal)
	identity, err := commands.ReadIdentity()
	noError(t, err)
	assert.Equal(t, "Global", identity.Name.Value)
	assert.Equal(t, "global@example.com", identity.Email.Value)
}

func TestIdentityRemoveLocalWithNothingLocalDoesNothing(t *testing.T) {
	globalConfig := isolatedIdentityGit(t)
	writeGlobalIdentity(t, globalConfig, "Global", "global@example.com")
	root := identityTestRepo(t)

	noError(t, identityCommands(t, root).RemoveLocalIdentity())

	content, err := os.ReadFile(globalConfig)
	noError(t, err)
	assert.Contains(t, string(content), "name = Global")
}

func TestIdentityCommitIsRefusedWithoutNameOrEmail(t *testing.T) {
	globalConfig := isolatedIdentityGit(t)
	// Git makes no guess at an email when this is set, so the check does not depend
	// on the machine's host name.
	noError(t, os.WriteFile(globalConfig, []byte("[user]\n\tuseConfigOnly = true\n"), 0o644))
	root := identityTestRepo(t)
	commands := identityCommands(t, root)
	assert.True(t, commands.CommitIdentityMissing())

	noError(t, commands.SetIdentity(false, "Ann", "ann@example.com"))
	assert.False(t, commands.CommitIdentityMissing())
}
