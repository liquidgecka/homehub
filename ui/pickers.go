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
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

var (
	pickerPillBgColor = color.NRGBA{R: 30, G: 33, B: 42, A: 255}
	pickerHeaderColor = color.NRGBA{R: 180, G: 185, B: 200, A: 255}
)

// TimePicker is a touch-friendly 12-hour time selector with Hour, Minute, and
// AM/PM controls that converts cleanly to and from 24-hour "HH:MM" strings.
type TimePicker struct {
	widget.BaseWidget
	hour12   int
	minute   int
	isPM     bool
	hourText *canvas.Text
	minText  *canvas.Text
	amBtn    *touchKey
	pmBtn    *touchKey
	content  fyne.CanvasObject
}

// NewTimePicker creates a TimePicker initialized from a 24-hour "HH:MM" string.
func NewTimePicker(initial24Hr string) *TimePicker {
	h12, min, isPM := parseTime24(initial24Hr)
	p := &TimePicker{
		hour12: h12,
		minute: min,
		isPM:   isPM,
	}
	p.ExtendBaseWidget(p)

	p.hourText = canvas.NewText("", color.White)
	p.hourText.TextSize = 20
	p.hourText.TextStyle = fyne.TextStyle{Bold: true}
	p.hourText.Alignment = fyne.TextAlignCenter

	p.minText = canvas.NewText("", color.White)
	p.minText.TextSize = 20
	p.minText.TextStyle = fyne.TextStyle{Bold: true}
	p.minText.Alignment = fyne.TextAlignCenter

	hourPlus := newTouchKey(
		"+", kbSpecialColor, 18, fyne.NewSize(76, 36),
		func() { p.StepHour(1) },
	)
	hourMinus := newTouchKey(
		"-", kbSpecialColor, 18, fyne.NewSize(76, 36),
		func() { p.StepHour(-1) },
	)
	hourCol := container.NewVBox(
		makePickerHeader("Hour"),
		hourPlus,
		makeTimePill(p.hourText, 76),
		hourMinus,
	)

	colon := canvas.NewText(":", color.White)
	colon.TextSize = 22
	colon.TextStyle = fyne.TextStyle{Bold: true}
	colon.Alignment = fyne.TextAlignCenter

	minPlus1 := newTouchKey(
		"+1", kbSpecialColor, 14, fyne.NewSize(52, 36),
		func() { p.StepMinute(1) },
	)
	minPlus5 := newTouchKey(
		"+5", kbSpecialColor, 14, fyne.NewSize(52, 36),
		func() { p.StepMinute(5) },
	)
	minMinus1 := newTouchKey(
		"-1", kbSpecialColor, 14, fyne.NewSize(52, 36),
		func() { p.StepMinute(-1) },
	)
	minMinus5 := newTouchKey(
		"-5", kbSpecialColor, 14, fyne.NewSize(52, 36),
		func() { p.StepMinute(-5) },
	)
	minCol := container.NewVBox(
		makePickerHeader("Min"),
		container.NewGridWithColumns(2, minPlus1, minPlus5),
		makeTimePill(p.minText, 110),
		container.NewGridWithColumns(2, minMinus1, minMinus5),
	)

	p.amBtn = newTouchKey(
		"AM", kbSpecialColor, 15, fyne.NewSize(68, 56),
		func() { p.SetPM(false) },
	)
	p.pmBtn = newTouchKey(
		"PM", kbSpecialColor, 15, fyne.NewSize(68, 56),
		func() { p.SetPM(true) },
	)
	periodCol := container.NewVBox(
		makePickerHeader("Period"),
		p.amBtn,
		p.pmBtn,
	)

	p.content = container.NewHBox(
		hourCol,
		container.NewCenter(colon),
		minCol,
		periodCol,
	)
	p.updateDisplay()
	return p
}

// CreateRenderer returns the renderer for the TimePicker widget.
func (p *TimePicker) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(p.content)
}

// Time24 returns the selected time formatted as a 24-hour "HH:MM" string.
func (p *TimePicker) Time24() string {
	h24 := p.hour12 % 12
	if p.isPM {
		h24 += 12
	}
	return fmt.Sprintf("%02d:%02d", h24, p.minute)
}

// SetTime24 updates the TimePicker from a 24-hour "HH:MM" string.
func (p *TimePicker) SetTime24(time24 string) {
	p.hour12, p.minute, p.isPM = parseTime24(time24)
	p.updateDisplay()
}

// StepHour adjusts the 12-hour value by delta, wrapping cleanly across 1..12.
func (p *TimePicker) StepHour(delta int) {
	p.hour12 = ((p.hour12-1+delta)%12+12)%12 + 1
	p.updateDisplay()
}

// StepMinute adjusts the minute value by delta, wrapping cleanly across 0..59.
func (p *TimePicker) StepMinute(delta int) {
	p.minute = ((p.minute+delta)%60 + 60) % 60
	p.updateDisplay()
}

// SetPM sets whether the selected time is PM (true) or AM (false).
func (p *TimePicker) SetPM(pm bool) {
	p.isPM = pm
	p.updateDisplay()
}

func (p *TimePicker) updateDisplay() {
	if p.hourText != nil {
		p.hourText.Text = fmt.Sprintf("%02d", p.hour12)
		p.hourText.Refresh()
	}
	if p.minText != nil {
		p.minText.Text = fmt.Sprintf("%02d", p.minute)
		p.minText.Refresh()
	}
	if p.amBtn != nil && p.pmBtn != nil {
		if p.isPM {
			p.amBtn.setLabelAndColor("AM", kbSpecialColor)
			p.pmBtn.setLabelAndColor("PM", kbAccentColor)
		} else {
			p.amBtn.setLabelAndColor("AM", kbAccentColor)
			p.pmBtn.setLabelAndColor("PM", kbSpecialColor)
		}
	}
}

func parseTime24(s string) (hour12 int, minute int, isPM bool) {
	var h, m int
	if _, err := fmt.Sscanf(strings.TrimSpace(s), "%d:%d", &h, &m); err != nil ||
		h < 0 || h > 23 || m < 0 || m > 59 {
		return 8, 0, false
	}
	isPM = h >= 12
	hour12 = h % 12
	if hour12 == 0 {
		hour12 = 12
	}
	return hour12, m, isPM
}

func makePickerHeader(text string) *canvas.Text {
	hdr := canvas.NewText(text, pickerHeaderColor)
	hdr.TextSize = 12
	hdr.Alignment = fyne.TextAlignCenter
	return hdr
}

func makeTimePill(txt *canvas.Text, width float32) fyne.CanvasObject {
	bg := canvas.NewRectangle(pickerPillBgColor)
	bg.CornerRadius = 8
	bg.StrokeColor = kbKeyBorderCol
	bg.StrokeWidth = 1
	bg.SetMinSize(fyne.NewSize(width, 40))
	return container.NewMax(bg, container.NewCenter(txt))
}

// QuantityStepper is a touch-friendly integer stepper with '-' and '+'
// buttons flanking a numeric KeyboardEntry.
type QuantityStepper struct {
	widget.BaseWidget
	entry   *KeyboardEntry
	minVal  int
	content fyne.CanvasObject
}

// NewQuantityStepper creates a QuantityStepper initialized to initial
// (clamped to minVal).
func NewQuantityStepper(
	win fyne.Window, initial int, minVal int,
) *QuantityStepper {
	if initial < minVal {
		initial = minVal
	}
	entry := NewKeyboardEntry(win)
	entry.SetKeyboardTitle("Quantity")
	entry.SetKeyboardMode(KeyboardModeNumeric)
	entry.SetPlaceHolder("Quantity")
	entry.SetText(strconv.Itoa(initial))

	q := &QuantityStepper{
		entry:  entry,
		minVal: minVal,
	}
	q.ExtendBaseWidget(q)

	minusBtn := newTouchKey(
		"-", kbSpecialColor, 20, fyne.NewSize(52, 40),
		func() { q.Step(-1) },
	)
	plusBtn := newTouchKey(
		"+", kbAccentColor, 20, fyne.NewSize(52, 40),
		func() { q.Step(1) },
	)
	q.content = container.NewBorder(nil, nil, minusBtn, plusBtn, entry)
	return q
}

// CreateRenderer returns the renderer for the QuantityStepper widget.
func (q *QuantityStepper) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(q.content)
}

// Value parses and validates the current quantity, returning an error if
// non-numeric or below minVal.
func (q *QuantityStepper) Value() (int, error) {
	v, err := strconv.Atoi(strings.TrimSpace(q.entry.Text))
	if err != nil {
		return 0, err
	}
	if v < q.minVal {
		return 0, fmt.Errorf("quantity %d is less than minimum %d", v, q.minVal)
	}
	return v, nil
}

// SetValue sets the quantity clamped to minVal.
func (q *QuantityStepper) SetValue(v int) {
	if v < q.minVal {
		v = q.minVal
	}
	q.entry.SetText(strconv.Itoa(v))
}

// Step adjusts the current quantity by delta, clamping to minVal.
func (q *QuantityStepper) Step(delta int) {
	cur, err := strconv.Atoi(strings.TrimSpace(q.entry.Text))
	if err != nil {
		cur = q.minVal
	}
	q.SetValue(cur + delta)
}

// Entry returns the underlying KeyboardEntry for direct numeric input.
func (q *QuantityStepper) Entry() *KeyboardEntry {
	return q.entry
}
