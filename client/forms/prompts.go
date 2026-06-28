package forms

import (
	"errors"
	"slices"
	"strings"

	"charm.land/huh/v2"
	"github.com/cryptdefender3232/phantom/client/theme"
	"golang.org/x/term"
)

const defaultSelectHeight = 5

func getTerminalWidth() int {
	if width, _, err := term.GetSize(1); err == nil && width > 0 {
		return width
	}
	return 200
}

func Confirm(title string, value *bool) error {
	if value == nil {
		return errors.New("confirm value is required")
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title(title).
				Value(value),
		),
	).WithTheme(theme.HuhTheme())

	return runForm(form)
}

func Input(title string, value *string) error {
	if value == nil {
		return errors.New("input value is required")
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title(title).
				Value(value),
		),
	).WithTheme(theme.HuhTheme())

	return runForm(form)
}

func Text(title string, value *string) error {
	if value == nil {
		return errors.New("text value is required")
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewText().
				Title(title).
				ExternalEditor(false).
				Value(value),
		),
	).WithTheme(theme.HuhTheme())

	return runForm(form)
}

func Select(title string, options []string, value *string) error {
	return selectPrompt(title, options, value, false)
}

func SelectRequired(title string, options []string, value *string) error {
	return selectPrompt(title, options, value, true)
}

func MultiSelect(title string, options []string, value *[]string) error {
	if value == nil {
		return errors.New("multi-select value is required")
	}
	if len(options) == 0 {
		return errors.New("multi-select options are required")
	}

	field := huh.NewMultiSelect[string]().
		Title(title).
		Options(makeStringOptions(options)...).
		Height(listHeight(len(options)) + 1).
		Value(value)

	form := huh.NewForm(huh.NewGroup(field)).
		WithTheme(theme.HuhTheme()).
		WithWidth(getTerminalWidth())
	return runForm(form)
}

func selectPrompt(title string, options []string, value *string, required bool) error {
	if value == nil {
		return errors.New("select value is required")
	}
	if len(options) == 0 {
		return errors.New("select options are required")
	}

	originalValue := *value
	ensureSelectedValue(options, value)

	field := huh.NewSelect[string]().
		Title(title).
		Options(makeStringOptions(options)...).
		Height(listHeight(len(options)) + 1).
		Value(value)

	if required {
		field.Validate(func(val string) error {
			if strings.TrimSpace(val) == "" {
				return errors.New("selection required")
			}
			return nil
		})
	}

	form := huh.NewForm(huh.NewGroup(field)).
		WithTheme(theme.HuhTheme()).
		WithWidth(getTerminalWidth())
	err := runForm(form)

	if err != nil {
		*value = originalValue
		return err
	}

	return err
}

func ensureSelectedValue(options []string, value *string) {
	if value == nil || len(options) == 0 {
		return
	}
	if *value == "" {
		*value = options[0]
		return
	}
	if slices.Contains(options, *value) {
		return
	}
	*value = options[0]
}

func makeStringOptions(options []string) []huh.Option[string] {
	converted := make([]huh.Option[string], 0, len(options))
	for _, option := range options {
		converted = append(converted, huh.NewOption(option, option))
	}
	return converted
}

func listHeight(count int) int {
	if count < 1 {
		return 1
	}
	if count > defaultSelectHeight {
		return defaultSelectHeight
	}
	return count
}
