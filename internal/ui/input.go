package ui

import (
	"strings"
	"unicode/utf8"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// keyName is the name of a key press as the screens know it. The library
// calls the space bar "space", the screens call it " ". The library also
// makes the terminal report the shift key beside space, enter, backspace,
// and esc. The screens take these as the plain keys.
func keyName(msg tea.KeyPressMsg) string {
	switch name := msg.String(); name {
	case "space", "shift+space":
		return " "
	case "shift+enter", "shift+backspace", "shift+esc":
		return strings.TrimPrefix(name, "shift+")
	default:
		return name
	}
}

// keyFromString is the key press that a screen passes on to a text field.
// A name that is not listed, such as "left" or "ctrl+u", travels as text,
// and the key map of the field matches it by that name.
func keyFromString(s string) tea.KeyPressMsg {
	switch s {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	case " ":
		return tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	default:
		first, _ := utf8.DecodeRuneInString(s)
		return tea.KeyPressMsg{Code: first, Text: s}
	}
}

// onPaste puts pasted text into the text field of the screen. A list, a
// filter, and a y/n question have no field, so a paste changes nothing
// there. A paste never presses enter.
func (m model) onPaste(msg tea.PasteMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch {
	case m.screen == scrPrompt:
		// The status line holds the question of the prompt, so it stays.
		m.input, cmd = m.input.Update(msg)
	case m.screen == scrConfirm && m.confirm.strict:
		m.status = ""
		m.input, cmd = m.input.Update(msg)
	case m.screen == scrPreferences:
		m.status = ""
		cmd = m.prefs.typeInto(msg)
	case m.screen == scrAction && m.act.stage == stageForm:
		m.status = ""
		cmd = m.act.typeInto(msg)
	case m.screen == scrAction && m.act.stage == stageConfirm && m.act.token != "":
		m.status = ""
		m.act.input, cmd = m.act.input.Update(msg)
	}
	return m, cmd
}

// newInput is a focused text field with a plain prompt and a plain cursor.
func newInput(placeholder string) textinput.Model {
	ti := textinput.New()
	ti.Placeholder = placeholder
	ti.CharLimit = 200
	ti.SetWidth(40)
	styles := ti.Styles()
	styles.Focused.Prompt = lipgloss.NewStyle()
	styles.Blurred.Prompt = lipgloss.NewStyle()
	styles.Blurred.Text = lipgloss.NewStyle()
	styles.Cursor.Color = lipgloss.NoColor{}
	ti.SetStyles(styles)
	ti.Focus()
	return ti
}
