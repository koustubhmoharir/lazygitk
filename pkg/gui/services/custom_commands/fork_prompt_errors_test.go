package custom_commands

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/stretchr/testify/assert"
)

func TestPromptFormatErrors(t *testing.T) {
	generator := NewMenuGenerator(common.NewDummyCommon())

	_, err := generator.getMenuItemFromLinefn("(", "{{ .x }}", "")
	assert.ErrorContains(t, err, "The filter of a custom command's prompt is not a valid regular expression: ")

	_, err = generator.getMenuItemFromLinefn("", "{{ .x", "")
	assert.ErrorContains(t, err, "The valueFormat of a custom command's prompt is not a valid template: ")

	_, err = generator.getMenuItemFromLinefn("", "{{ .x }}", "{{ .x")
	assert.ErrorContains(t, err, "The labelFormat of a custom command's prompt is not a valid template: ")
}
