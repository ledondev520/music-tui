package tui

import (
	"testing"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

// TestBindingMatchesKeyMatchesBubbles verifies bindingMatchesKey agrees with
// key.Matches for every binding and a set of representative key messages.
func TestBindingMatchesKeyMatchesBubbles(t *testing.T) {
	msgs := []tea.KeyMsg{
		tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}},
		tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}},
		tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}},
		tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}},
		tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'J'}},
		tea.KeyMsg{Type: tea.KeyEnter},
		tea.KeyMsg{Type: tea.KeyEsc},
		tea.KeyMsg{Type: tea.KeyUp},
		tea.KeyMsg{Type: tea.KeyDown},
		tea.KeyMsg{Type: tea.KeyCtrlC},
		tea.KeyMsg{Type: tea.KeyPgDown},
		tea.KeyMsg{Type: tea.KeySpace},
	}
	for _, bd := range keyBindings {
		kb := key.NewBinding(key.WithKeys(bd.Keys...))
		for _, msg := range msgs {
			want := key.Matches(msg, kb)
			got := bindingMatchesKey(bd, msg.String())
			if got != want {
				t.Errorf("binding %s keys=%v msg=%q: got %v want %v", bd.Action, bd.Keys, msg.String(), got, want)
			}
		}
	}
}
