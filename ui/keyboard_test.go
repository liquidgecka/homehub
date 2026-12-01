// Copyright 2026 - Brady Catherman
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/liquidgecka/homehub/activity"
)

func findTouchKeyByLabel(obj fyne.CanvasObject, label string) *touchKey {
	if k, ok := obj.(*touchKey); ok && k.label == label {
		return k
	}
	if cont, ok := obj.(*fyne.Container); ok {
		for _, child := range cont.Objects {
			if found := findTouchKeyByLabel(child, label); found != nil {
				return found
			}
		}
	}
	return nil
}

func tapTouchKey(t *testing.T, tk *TouchKeyboard, label string) {
	t.Helper()
	k := findTouchKeyByLabel(tk.popup.Content, label)
	if k == nil {
		t.Fatalf("Touch key %q not found", label)
	}
	k.Tapped(&fyne.PointEvent{})
}

func TestTouchKeyboardTextTypingShiftCapsAndSymbols(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	win := app.NewWindow("Test")
	win.Resize(fyne.NewSize(1024, 600))
	defer win.Close()
	defer CloseTouchKeyboard()

	var resetCount int
	activity.ResetTimer = func() {
		resetCount++
	}
	defer func() { activity.ResetTimer = nil }()

	entry := NewKeyboardEntry(win)
	entry.SetKeyboardTitle("Reminder Title")
	var changedText string
	entry.OnChanged = func(s string) {
		changedText = s
	}

	tk := ShowTouchKeyboard(win, entry)
	if tk == nil || !IsTouchKeyboardOpen() {
		t.Fatal("Expected TouchKeyboard to open")
	}

	// Shift once: uppercases next alpha char then auto-reverts.
	tapTouchKey(t, tk, "⇧")
	tapTouchKey(t, tk, "H")
	tapTouchKey(t, tk, "i")
	if tk.shift != shiftOff {
		t.Errorf("Expected shiftOff after typing one char, got %v", tk.shift)
	}

	// Caps lock: persists across multiple chars and toggles off.
	tapTouchKey(t, tk, "⇧") // shiftOnce
	tapTouchKey(t, tk, "⇧") // shiftCaps
	if tk.shift != shiftCaps {
		t.Errorf("Expected shiftCaps, got %v", tk.shift)
	}
	tapTouchKey(t, tk, "Space")
	tapTouchKey(t, tk, "O")
	tapTouchKey(t, tk, "K")
	tapTouchKey(t, tk, "⇪") // turn off caps
	if tk.shift != shiftOff {
		t.Errorf("Expected shiftOff after toggling caps off, got %v", tk.shift)
	}

	// Symbols and extended symbols layers.
	tapTouchKey(t, tk, "?123")
	tapTouchKey(t, tk, "1")
	tapTouchKey(t, tk, "#+=")
	tapTouchKey(t, tk, "#")
	tapTouchKey(t, tk, "123")
	tapTouchKey(t, tk, "!")
	tapTouchKey(t, tk, "ABC")

	if tk.preview.Text != "Hi OK1#!" {
		t.Fatalf("Unexpected preview text %q", tk.preview.Text)
	}

	// Cursor left/right and backspace.
	tapTouchKey(t, tk, "◀")
	tapTouchKey(t, tk, "⌫") // deletes '#'
	tapTouchKey(t, tk, "▶")
	tapTouchKey(t, tk, "a")

	if tk.preview.Text != "Hi OK1!a" {
		t.Fatalf("Unexpected preview text after edit: %q", tk.preview.Text)
	}

	// Commit via Done.
	tapTouchKey(t, tk, "Done")
	if IsTouchKeyboardOpen() {
		t.Error("Expected keyboard to close after Done")
	}
	if entry.Text != "Hi OK1!a" {
		t.Errorf("entry.Text = %q, want %q", entry.Text, "Hi OK1!a")
	}
	if changedText != "Hi OK1!a" {
		t.Errorf("OnChanged = %q, want %q", changedText, "Hi OK1!a")
	}
	if resetCount == 0 {
		t.Error("Expected activity.ResetTimer to be called on key taps")
	}
}

func TestTouchKeyboardClearAndCancel(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	win := app.NewWindow("Test")
	win.Resize(fyne.NewSize(800, 480))
	defer win.Close()
	defer CloseTouchKeyboard()

	entry := NewKeyboardEntry(win)
	entry.SetText("Original")

	tk := ShowTouchKeyboard(win, entry)
	if tk == nil {
		t.Fatal("Expected TouchKeyboard")
	}
	tapTouchKey(t, tk, "Clear")
	if tk.preview.Text != "" {
		t.Errorf("Expected empty preview after Clear, got %q", tk.preview.Text)
	}
	tapTouchKey(t, tk, "x")
	tapTouchKey(t, tk, "Cancel")

	if IsTouchKeyboardOpen() {
		t.Error("Expected keyboard closed after Cancel")
	}
	if entry.Text != "Original" {
		t.Errorf("Expected Original text preserved, got %q", entry.Text)
	}
}

func TestTouchKeyboardNumericMode(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	win := app.NewWindow("Test")
	win.Resize(fyne.NewSize(800, 480))
	defer win.Close()
	defer CloseTouchKeyboard()

	entry := NewKeyboardEntry(win)
	entry.SetKeyboardMode(KeyboardModeNumeric)
	entry.SetKeyboardTitle("Amount")

	tk := ShowTouchKeyboard(win, entry)
	if tk == nil {
		t.Fatal("Expected TouchKeyboard")
	}

	for _, key := range []string{"-", "1", "2", ".", "5", "0", "00", "⌫"} {
		tapTouchKey(t, tk, key)
	}
	if tk.preview.Text != "-12.500" {
		t.Fatalf("Unexpected numeric preview: %q", tk.preview.Text)
	}

	// Switch to ABC and back to 123.
	tapTouchKey(t, tk, "ABC")
	tapTouchKey(t, tk, "a")
	tapTouchKey(t, tk, "123")
	tapTouchKey(t, tk, "⌫")
	tapTouchKey(t, tk, "Done")

	if entry.Text != "-12.500" {
		t.Errorf("entry.Text = %q, want %q", entry.Text, "-12.500")
	}
}

func TestTouchKeyboardTimeMode(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	win := app.NewWindow("Test")
	win.Resize(fyne.NewSize(800, 480))
	defer win.Close()
	defer CloseTouchKeyboard()

	entry := NewKeyboardEntry(win)
	entry.SetKeyboardMode(KeyboardModeTime)
	entry.SetText("08:00")

	tk := ShowTouchKeyboard(win, entry)
	if tk == nil {
		t.Fatal("Expected TouchKeyboard")
	}

	tapTouchKey(t, tk, "Clear")
	tapTouchKey(t, tk, "0")
	tapTouchKey(t, tk, "8")
	tapTouchKey(t, tk, ":30")
	if tk.preview.Text != "08:30" {
		t.Fatalf("Unexpected time preview: %q", tk.preview.Text)
	}

	tapTouchKey(t, tk, "Clear")
	for _, key := range []string{"1", "9", ":", "4", "5", "Done"} {
		tapTouchKey(t, tk, key)
	}

	if entry.Text != "19:45" {
		t.Errorf("entry.Text = %q, want %q", entry.Text, "19:45")
	}
}

func TestTouchKeyboardLifecycleAndPhysicalKeys(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	win := app.NewWindow("Test")
	win.Resize(fyne.NewSize(800, 480))
	defer win.Close()
	defer CloseTouchKeyboard()

	entry := NewKeyboardEntry(win)
	entry.SetText("Start")

	// Disabled entry should not open keyboard on Tapped.
	entry.Disable()
	entry.Tapped(&fyne.PointEvent{})
	if IsTouchKeyboardOpen() {
		t.Fatal("Disabled entry should not open touch keyboard")
	}
	entry.Enable()

	// Duplicate tap returns same active instance without stacking overlays.
	tk1 := ShowTouchKeyboard(win, entry)
	tk2 := ShowTouchKeyboard(win, entry)
	if tk1 != tk2 {
		t.Error("Expected duplicate ShowTouchKeyboard for same entry to reuse")
	}
	if got := len(win.Canvas().Overlays().List()); got != 1 {
		t.Errorf("Expected 1 overlay, got %d", got)
	}

	// Physical Escape cancels without updating entry.
	tk1.preview.TypedRune('X')
	tk1.preview.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if IsTouchKeyboardOpen() {
		t.Error("Expected Escape to close keyboard")
	}
	if entry.Text != "Start" {
		t.Errorf("Expected Start after Escape, got %q", entry.Text)
	}

	// Physical Enter commits.
	tk3 := ShowTouchKeyboard(win, entry)
	tk3.preview.TypedRune('!')
	tk3.preview.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if IsTouchKeyboardOpen() {
		t.Error("Expected Return to close keyboard")
	}
	if entry.Text != "Start!" {
		t.Errorf("Expected Start! after Return, got %q", entry.Text)
	}

	// Switching to another entry closes the first keyboard.
	other := NewKeyboardEntry(win)
	tkA := ShowTouchKeyboard(win, entry)
	tkB := ShowTouchKeyboard(win, other)
	if tkA == tkB || !tkA.isClosed() || tkB.isClosed() {
		t.Error("Expected switching targets to close previous keyboard")
	}

	CloseTouchKeyboard()
	if IsTouchKeyboardOpen() {
		t.Error("Expected CloseTouchKeyboard to dismiss active keyboard")
	}
}
