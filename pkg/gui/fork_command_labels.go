package gui

import "github.com/jesseduffield/lazygit/pkg/gui/types"

// An upstream binding's dynamic label describes whichever action its shared
// key performs now. Fork routes name each semantic action independently, even
// while another mode makes it unavailable in the command palette.
func (gui *Gui) labelForkCommandVariant(binding *types.Binding) {
	var description, tooltip string
	switch binding.CommandID {
	case "file.toggle-stage":
		description, tooltip = gui.Tr.ForkToggleFileStage, gui.Tr.StageTooltip
	case "conflict.file.resolve":
		description = gui.Tr.InspectResolveConflict
	case "patch.toggle-selection":
		description = gui.Tr.ToggleSelectionForPatch
	case "patch.remove-selection":
		description = gui.Tr.ForkRemovePatchSelection
	default:
		return
	}
	binding.Description, binding.Tooltip = description, tooltip
	binding.ShortDescription = ""
	binding.DescriptionFunc, binding.ShortDescriptionFunc, binding.TooltipFunc = nil, nil, nil
}
