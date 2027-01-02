package oscommands

import (
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

func getRunner() *cmdObjRunner {
	log := utils.NewDummyLog()
	return &cmdObjRunner{
		log:     log,
		guiIO:   NewNullGuiIO(log),
		running: NewRunningCommands(log),
	}
}

func toChanFn(f func(ct CredentialType) string) func(CredentialType, string) <-chan string {
	return func(ct CredentialType, _ string) <-chan string {
		ch := make(chan string)

		go func() {
			ch <- f(ct)
		}()

		return ch
	}
}

func TestProcessOutput(t *testing.T) {
	defaultPromptUserForCredential := func(ct CredentialType) string {
		switch ct {
		case Password:
			return "password"
		case Username:
			return "username"
		case Passphrase:
			return "passphrase"
		case PIN:
			return "pin"
		case Token:
			return "token"
		default:
			panic("unexpected credential type")
		}
	}

	scenarios := []struct {
		name                    string
		promptUserForCredential func(CredentialType) string
		output                  string
		expectedToWrite         string
	}{
		{
			name:                    "no output",
			promptUserForCredential: defaultPromptUserForCredential,
			output:                  "",
			expectedToWrite:         "",
		},
		{
			name:                    "password prompt",
			promptUserForCredential: defaultPromptUserForCredential,
			output:                  "Password:",
			expectedToWrite:         "password",
		},
		{
			name:                    "password prompt 2",
			promptUserForCredential: defaultPromptUserForCredential,
			output:                  "Bill's password:",
			expectedToWrite:         "password",
		},
		{
			name:                    "password prompt 3",
			promptUserForCredential: defaultPromptUserForCredential,
			output:                  "Password for 'Bill':",
			expectedToWrite:         "password",
		},
		{
			name:                    "username prompt",
			promptUserForCredential: defaultPromptUserForCredential,
			output:                  "Username for 'Bill':",
			expectedToWrite:         "username",
		},
		{
			name:                    "passphrase prompt",
			promptUserForCredential: defaultPromptUserForCredential,
			output:                  "Enter passphrase for key '123':",
			expectedToWrite:         "passphrase",
		},
		{
			name:                    "security key pin prompt",
			promptUserForCredential: defaultPromptUserForCredential,
			output:                  "Enter PIN for key '123':",
			expectedToWrite:         "pin",
		},
		{
			name:                    "pkcs11 key pin prompt",
			promptUserForCredential: defaultPromptUserForCredential,
			output:                  "Enter PIN for '123':",
			expectedToWrite:         "pin",
		},
		{
			name:                    "2FA token prompt",
			promptUserForCredential: defaultPromptUserForCredential,
			output:                  "testuser 2FA Token (citadel)",
			expectedToWrite:         "token",
		},
		{
			name:                    "username and password prompt",
			promptUserForCredential: defaultPromptUserForCredential,
			output:                  "Password:\nUsername for 'Alice':\n",
			expectedToWrite:         "passwordusername",
		},
		{
			name:                    "user submits empty credential",
			promptUserForCredential: func(ct CredentialType) string { return "" },
			output:                  "Password:\n",
			expectedToWrite:         "",
		},
	}

	for _, scenario := range scenarios {
		t.Run(scenario.name, func(t *testing.T) {
			runner := getRunner()
			reader := strings.NewReader(scenario.output)
			writer := &strings.Builder{}

			cmdObj := &CmdObj{task: gocui.NewFakeTask()}
			runner.processOutput(reader, writer, toChanFn(scenario.promptUserForCredential), func() error { return nil }, cmdObj)

			if writer.String() != scenario.expectedToWrite {
				t.Errorf("expected to write '%s' but got '%s'", scenario.expectedToWrite, writer.String())
			}
		})
	}
}

func TestCheckForCredentialRequest(t *testing.T) {
	scenarios := []struct {
		name         string
		output       string
		expectedType CredentialType
		expectedName string
	}{
		{
			name:         "username prompt names the URL",
			output:       "Username for 'https://github.com': ",
			expectedType: Username,
			expectedName: "https://github.com",
		},
		{
			name:         "password prompt names the URL without its password",
			output:       "Password for 'https://user:secret@github.com': ",
			expectedType: Password,
			expectedName: "https://user@github.com",
		},
		{
			name:         "password prompt without a URL names nothing",
			output:       "Password: ",
			expectedType: Password,
			expectedName: "",
		},
		{
			name:         "ssh password prompt names nothing",
			output:       "user's password: ",
			expectedType: Password,
			expectedName: "",
		},
		{
			name:         "passphrase prompt names the key file",
			output:       "Enter passphrase for key '/home/me/.ssh/id_ed25519': ",
			expectedType: Passphrase,
			expectedName: "/home/me/.ssh/id_ed25519",
		},
		{
			name:         "pin prompt names nothing",
			output:       "Enter PIN for key '123': ",
			expectedType: PIN,
			expectedName: "",
		},
		{
			name:         "token prompt names nothing",
			output:       "testuser 2FA Token (citadel)",
			expectedType: Token,
			expectedName: "",
		},
	}

	for _, scenario := range scenarios {
		t.Run(scenario.name, func(t *testing.T) {
			check := getRunner().getCheckForCredentialRequestFunc()
			var gotType CredentialType
			var gotName string
			found := false
			for _, b := range []byte(scenario.output) {
				if askFor, name, ok := check([]byte{b}); ok {
					gotType, gotName, found = askFor, name, true
				}
			}

			if !found {
				t.Fatalf("no credential request found in %q", scenario.output)
			}
			if gotType != scenario.expectedType || gotName != scenario.expectedName {
				t.Errorf("expected %v %q but got %v %q", scenario.expectedType, scenario.expectedName, gotType, gotName)
			}
		})
	}
}
