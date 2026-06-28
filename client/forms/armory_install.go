package forms

import (
	"errors"

	"charm.land/huh/v2"
	"github.com/cryptdefender3232/phantom/client/theme"
)

type ArmoryInstallOption struct {
	Value string
	Label string
}

type ArmoryInstallFormResult struct {
	SelectedNames []string
}

func ArmoryInstallForm(options []ArmoryInstallOption) (*ArmoryInstallFormResult, error) {
	if len(options) == 0 {
		return nil, errors.New("armory install options are required")
	}

	selectOptions := make([]huh.Option[string], 0, len(options))
	for _, option := range options {
		if option.Value == "" {
			return nil, errors.New("armory install option value is required")
		}
		if option.Label == "" {
			return nil, errors.New("armory install option label is required")
		}
		selectOptions = append(selectOptions, huh.NewOption(option.Label, option.Value))
	}

	result := &ArmoryInstallFormResult{}

	field := huh.NewMultiSelect[string]().
		Title("Select packages or bundles to install").
		Description("Use space to select and enter to install.").
		Options(selectOptions...).
		Height(listHeight(len(selectOptions)) + 2).
		Value(&result.SelectedNames)

	form := huh.NewForm(huh.NewGroup(field)).WithTheme(theme.HuhTheme())
	if err := runForm(form); err != nil {
		return nil, err
	}

	return result, nil
}
