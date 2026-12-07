package prompts

import (
	"errors"
	"fmt"

	"github.com/manifoldco/promptui"
)

// ErrInterrupted indica que o usuário cancelou o prompt com Ctrl+C.
var ErrInterrupted = errors.New("operation cancelled by user")

func RunPrompt(label string) (string, error) {
	prompt := promptui.Prompt{
		Label: label,
	}

	result, err := prompt.Run()
	if err != nil {
		if errors.Is(err, promptui.ErrInterrupt) {
			return "", ErrInterrupted
		}
		return "", fmt.Errorf("prompt %q failed: %w", label, err)
	}

	return result, nil
}

// RunPasswordPrompt solicita uma senha mascarando os caracteres digitados.
func RunPasswordPrompt(label string) (string, error) {
	prompt := promptui.Prompt{
		Label: label,
		Mask:  '*',
	}

	result, err := prompt.Run()
	if err != nil {
		if errors.Is(err, promptui.ErrInterrupt) {
			return "", ErrInterrupted
		}
		return "", fmt.Errorf("password prompt %q failed: %w", label, err)
	}

	return result, nil
}

// RunConfirmPrompt pede confirmação explícita (y/N) ao usuário antes de ações destrutivas.
func RunConfirmPrompt(label string) (bool, error) {
	prompt := promptui.Prompt{
		Label:     label,
		IsConfirm: true,
	}

	_, err := prompt.Run()
	if err != nil {
		if errors.Is(err, promptui.ErrAbort) {
			return false, nil
		}
		if errors.Is(err, promptui.ErrInterrupt) {
			return false, ErrInterrupted
		}
		return false, fmt.Errorf("confirmation prompt failed: %w", err)
	}

	return true, nil
}

// RunSelectConfigFilePrompt permite ao usuário escolher entre múltiplos arquivos synkgo-*.json.
func RunSelectConfigFilePrompt(files []string) (string, error) {
	if len(files) == 0 {
		return "", errors.New("no configuration files available")
	}
	prompt := promptui.Select{
		Label: "Multiple configuration files found. Select one",
		Items: files,
		Size:  min(len(files), 10),
	}
	_, result, err := prompt.Run()
	if err != nil {
		if errors.Is(err, promptui.ErrInterrupt) {
			return "", ErrInterrupted
		}
		return "", fmt.Errorf("config selection prompt failed: %w", err)
	}
	return result, nil
}

// RunMultiSelectTablesPrompt exibe um seletor interativo de múltiplas tabelas.
// Mantém a posição do cursor ao marcar/desmarcar, pré-marca tabelas já salvas
// e usa checkboxes ASCII de largura fixa para evitar glitches visuais no terminal.
func RunMultiSelectTablesPrompt(items []string, preselected []string) ([]string, error) {
	if len(items) == 0 {
		return nil, errors.New("no matching tables available to select")
	}

	preSet := make(map[string]struct{}, len(preselected))
	for _, p := range preselected {
		preSet[p] = struct{}{}
	}

	selected := make([]bool, len(items))
	selectedCount := 0
	for i, item := range items {
		if _, ok := preSet[item]; ok {
			selected[i] = true
			selectedCount++
		}
	}

	cursorPos := 0
	scrollPos := 0

	for {
		displayItems := make([]string, len(items)+1)
		for i, item := range items {
			mark := "[ ]"
			if selected[i] {
				mark = "[x]"
			}
			displayItems[i] = fmt.Sprintf("%s %s", mark, item)
		}
		displayItems[len(items)] = fmt.Sprintf(">>> Save & Finish (%d selected)", selectedCount)

		size := len(displayItems)
		if size > 15 {
			size = 15
		}

		prompt := promptui.Select{
			Label:        "Select tables (arrows to move, Enter to toggle, Save & Finish when done)",
			Items:        displayItems,
			Size:         size,
			HideSelected: true,
			Templates: &promptui.SelectTemplates{
				Active:   "> {{ . | cyan | bold }}",
				Inactive: "  {{ . }}",
			},
		}

		idx, _, err := prompt.RunCursorAt(cursorPos, scrollPos)
		if err != nil {
			if errors.Is(err, promptui.ErrInterrupt) {
				return nil, ErrInterrupted
			}
			return nil, fmt.Errorf("table selection prompt failed: %w", err)
		}

		if idx == len(items) {
			break
		}

		selected[idx] = !selected[idx]
		if selected[idx] {
			selectedCount++
		} else {
			selectedCount--
		}

		cursorPos = idx
		scrollPos = prompt.ScrollPosition()
	}

	var finalSelection []string
	for i, item := range items {
		if selected[i] {
			finalSelection = append(finalSelection, item)
		}
	}

	if len(finalSelection) > 0 {
		fmt.Println("\nSelected tables:")
		for _, item := range finalSelection {
			fmt.Printf("  - %s\n", item)
		}
	} else {
		fmt.Println("\nNo tables selected.")
	}

	return finalSelection, nil
}
