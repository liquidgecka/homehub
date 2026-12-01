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

func tapPickerKey(t *testing.T, root fyne.CanvasObject, label string) {
	t.Helper()
	k := findTouchKeyByLabel(root, label)
	if k == nil {
		t.Fatalf("Picker key %q not found", label)
	}
	k.Tapped(&fyne.PointEvent{})
}

func TestTimePicker(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	cases := []struct {
		in   string
		want string
	}{
		{"00:00", "00:00"},
		{"08:00", "08:00"},
		{"12:30", "12:30"},
		{"23:59", "23:59"},
		{"", "08:00"},
		{"bad", "08:00"},
	}
	for _, tc := range cases {
		tp := NewTimePicker(tc.in)
		if got := tp.Time24(); got != tc.want {
			t.Errorf("NewTimePicker(%q).Time24() = %q, want %q", tc.in, got, tc.want)
		}
	}

	var resetCount int
	activity.ResetTimer = func() {
		resetCount++
	}
	defer func() { activity.ResetTimer = nil }()

	tp := NewTimePicker("12:59")
	_ = tp.CreateRenderer()

	// Hour wrap: 12 PM + 1 -> 1 PM (13:59), then - 1 -> 12 PM (12:59).
	tapPickerKey(t, tp.content, "+")
	if got := tp.Time24(); got != "13:59" {
		t.Errorf("After hour +, Time24() = %q, want %q", got, "13:59")
	}
	tapPickerKey(t, tp.content, "-")
	if got := tp.Time24(); got != "12:59" {
		t.Errorf("After hour -, Time24() = %q, want %q", got, "12:59")
	}

	// Minute wraps: 59 + 1 -> 00, 00 - 5 -> 55, 55 + 5 -> 00, 00 - 1 -> 59.
	tapPickerKey(t, tp.content, "+1")
	if got := tp.Time24(); got != "12:00" {
		t.Errorf("After +1 min, Time24() = %q, want %q", got, "12:00")
	}
	tapPickerKey(t, tp.content, "-5")
	if got := tp.Time24(); got != "12:55" {
		t.Errorf("After -5 min, Time24() = %q, want %q", got, "12:55")
	}
	tapPickerKey(t, tp.content, "+5")
	if got := tp.Time24(); got != "12:00" {
		t.Errorf("After +5 min, Time24() = %q, want %q", got, "12:00")
	}
	tapPickerKey(t, tp.content, "-1")
	if got := tp.Time24(); got != "12:59" {
		t.Errorf("After -1 min, Time24() = %q, want %q", got, "12:59")
	}

	// AM / PM toggle: 12:59 PM -> 12:59 AM (00:59), 1:59 PM (13:59).
	tapPickerKey(t, tp.content, "AM")
	if got := tp.Time24(); got != "00:59" {
		t.Errorf("After AM, Time24() = %q, want %q", got, "00:59")
	}
	tapPickerKey(t, tp.content, "+")
	if got := tp.Time24(); got != "01:59" {
		t.Errorf("After hour + in AM, Time24() = %q, want %q", got, "01:59")
	}
	tapPickerKey(t, tp.content, "PM")
	if got := tp.Time24(); got != "13:59" {
		t.Errorf("After PM, Time24() = %q, want %q", got, "13:59")
	}

	if resetCount == 0 {
		t.Error("Expected activity.ResetTimer to be called on picker taps")
	}

	tp.SetTime24("06:15")
	if got := tp.Time24(); got != "06:15" {
		t.Errorf("SetTime24(06:15) -> %q", got)
	}
}

func TestQuantityStepper(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	win := app.NewWindow("Test")
	win.Resize(fyne.NewSize(800, 480))
	defer win.Close()
	defer CloseTouchKeyboard()

	// Clamps below minVal.
	qs := NewQuantityStepper(win, 0, 1)
	_ = qs.CreateRenderer()
	val, err := qs.Value()
	if err != nil || val != 1 {
		t.Fatalf("Expected initial clamped value 1, got %d (err=%v)", val, err)
	}

	// Tap '-' at minVal stays at minVal; '+' increments; '-' decrements.
	tapPickerKey(t, qs.content, "-")
	if val, err = qs.Value(); err != nil || val != 1 {
		t.Errorf("After - at min, got %d (err=%v)", val, err)
	}
	tapPickerKey(t, qs.content, "+")
	if val, err = qs.Value(); err != nil || val != 2 {
		t.Errorf("After +, got %d (err=%v)", val, err)
	}
	tapPickerKey(t, qs.content, "-")
	if val, err = qs.Value(); err != nil || val != 1 {
		t.Errorf("After -, got %d (err=%v)", val, err)
	}

	// Tapping the entry opens numeric touch keyboard.
	qs.Entry().Tapped(&fyne.PointEvent{})
	if !IsTouchKeyboardOpen() {
		t.Fatal("Expected numeric touch keyboard to open on entry tap")
	}
	activeKeyboardMu.Lock()
	tk := activeKeyboard
	activeKeyboardMu.Unlock()

	tapTouchKey(t, tk, "Clear")
	tapTouchKey(t, tk, "2")
	tapTouchKey(t, tk, "5")
	tapTouchKey(t, tk, "Done")

	if val, err = qs.Value(); err != nil || val != 25 {
		t.Errorf("After numeric keyboard commit, got %d (err=%v)", val, err)
	}
	qs.Step(1)
	if val, err = qs.Value(); err != nil || val != 26 {
		t.Errorf("After Step(1), got %d (err=%v)", val, err)
	}

	// Invalid text returns error on Value() and recovers cleanly on Step().
	qs.Entry().SetText("abc")
	if _, err = qs.Value(); err == nil {
		t.Error("Expected error for non-numeric quantity")
	}
	qs.Step(2)
	if val, err = qs.Value(); err != nil || val != 3 {
		t.Errorf("Expected recovery to minVal+2 (3), got %d (err=%v)", val, err)
	}
}
