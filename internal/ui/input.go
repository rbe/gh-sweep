package ui

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// plainKeys are the names that the library gives to a key pressed together
// with shift or ctrl, or to its control character, and the name of the key
// that the screens know.
var plainKeys = map[string]string{
	"space": " ", "shift+space": " ",
	"shift+enter": "enter", "ctrl+enter": "enter", "ctrl+m": "enter",
	"shift+esc": "esc", "ctrl+esc": "esc", "ctrl+[": "esc",
	"shift+backspace": "backspace", "ctrl+backspace": "backspace",
	"ctrl+tab": "tab", "ctrl+i": "tab",
}

// keyName is the name of a key press as the screens know it. With ctrl, a
// letter of a keyboard layout that is not Latin has the name of the Latin
// letter on the same key, so ctrl+c works on every layout.
func keyName(msg tea.KeyPressMsg) string {
	if msg.Mod.Contains(tea.ModCtrl) && msg.Code > unicode.MaxASCII && msg.BaseCode != 0 {
		msg.Code = msg.BaseCode
	}
	name := msg.String()
	if plain, ok := plainKeys[name]; ok {
		return plain
	}
	return name
}

// editingKeys are the keys with a name that a text field reacts to.
var editingKeys = map[string]rune{
	"enter": tea.KeyEnter, "esc": tea.KeyEscape, "tab": tea.KeyTab,
	"backspace": tea.KeyBackspace, "delete": tea.KeyDelete,
	"up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight,
	"home": tea.KeyHome, "end": tea.KeyEnd,
}

// keyFromString is the key press that a screen passes on to a text field.
// Only a character has a text that the field types. A name that the field
// does not know, such as "f1", types nothing.
func keyFromString(s string) tea.KeyPressMsg {
	var mod tea.KeyMod
	name := s
	for prefix, m := range map[string]tea.KeyMod{"ctrl+": tea.ModCtrl, "alt+": tea.ModAlt, "shift+": tea.ModShift} {
		if strings.Contains(s, prefix) {
			mod |= m
			name = strings.Replace(name, prefix, "", 1)
		}
	}
	if code, ok := editingKeys[name]; ok {
		return tea.KeyPressMsg{Code: code, Mod: mod}
	}
	first, size := utf8.DecodeRuneInString(name)
	switch {
	case mod != 0 && size == len(name):
		return tea.KeyPressMsg{Code: first, Mod: mod}
	case mod == 0 && (size == len(name) || first > unicode.MaxASCII):
		return tea.KeyPressMsg{Code: first, Text: name}
	default:
		return tea.KeyPressMsg{}
	}
}

// onPaste puts pasted text into the text field of the screen. A list, a
// filter, and a question take no paste, so a deletion is always confirmed
// by hand. A paste never presses enter.
func (m model) onPaste(msg tea.PasteMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch {
	case m.screen == scrPrompt:
		// The status line holds the question of the prompt, so it stays.
		m.input, cmd = m.input.Update(msg)
	case m.screen == scrPreferences:
		m.status = ""
		cmd = m.prefs.typeInto(msg)
	case m.screen == scrAction && m.act.stage == stageForm:
		m.status = ""
		cmd = m.act.typeInto(msg)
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
