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
	"image/color"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/liquidgecka/homehub/activity"
)

// KeyboardMode selects the initial on-screen keyboard layout for an entry.
type KeyboardMode int

const (
	// KeyboardModeText opens the full QWERTY keyboard.
	KeyboardModeText KeyboardMode = iota
	// KeyboardModeNumeric opens a large numeric keypad.
	KeyboardModeNumeric
	// KeyboardModeTime opens a time-entry keypad with colon and :00/:30 keys.
	KeyboardModeTime
)

type keyboardLayer int

const (
	layerAlpha keyboardLayer = iota
	layerSymbols
	layerMoreSymbols
	layerNumeric
	layerTime
)

type shiftState int

const (
	shiftOff shiftState = iota
	shiftOnce
	shiftCaps
)

var (
	kbSheetBgColor   = color.NRGBA{R: 18, G: 20, B: 26, A: 255}
	kbKeyColor       = color.NRGBA{R: 52, G: 56, B: 68, A: 255}
	kbSpecialColor   = color.NRGBA{R: 38, G: 42, B: 52, A: 255}
	kbAccentColor    = color.NRGBA{R: 37, G: 99, B: 235, A: 255}
	kbCancelColor    = color.NRGBA{R: 100, G: 40, B: 45, A: 255}
	kbKeyBorderCol   = color.NRGBA{R: 72, G: 78, B: 94, A: 255}
	kbSheetBorder    = color.NRGBA{R: 60, G: 66, B: 82, A: 255}
	activeKeyboardMu sync.Mutex
	activeKeyboard   *TouchKeyboard
)

// touchKey is a non-focusable touch button so tapping keys never steals focus
// from the preview entry.
type touchKey struct {
	widget.BaseWidget
	label    string
	bgColor  color.Color
	textSize float32
	minSize  fyne.Size
	onTap    func()
	bg       *canvas.Rectangle
	text     *canvas.Text
}

func newTouchKey(
	label string,
	bgColor color.Color,
	textSize float32,
	minSize fyne.Size,
	onTap func(),
) *touchKey {
	k := &touchKey{
		label:    label,
		bgColor:  bgColor,
		textSize: textSize,
		minSize:  minSize,
		onTap:    onTap,
	}
	k.ExtendBaseWidget(k)
	return k
}

func (k *touchKey) CreateRenderer() fyne.WidgetRenderer {
	k.bg = canvas.NewRectangle(k.bgColor)
	k.bg.CornerRadius = 8
	k.bg.StrokeColor = kbKeyBorderCol
	k.bg.StrokeWidth = 1

	k.text = canvas.NewText(k.label, color.White)
	k.text.TextSize = k.textSize
	k.text.TextStyle = fyne.TextStyle{Bold: true}
	k.text.Alignment = fyne.TextAlignCenter

	return &touchKeyRenderer{key: k}
}

func (k *touchKey) MinSize() fyne.Size {
	return k.minSize
}

func (k *touchKey) Tapped(*fyne.PointEvent) {
	if activity.ResetTimer != nil {
		activity.ResetTimer()
	}
	if k.onTap != nil {
		k.onTap()
	}
}

func (k *touchKey) setLabelAndColor(label string, bgColor color.Color) {
	k.label = label
	k.bgColor = bgColor
	if k.text != nil {
		k.text.Text = label
	}
	if k.bg != nil {
		k.bg.FillColor = bgColor
	}
	k.Refresh()
}

type touchKeyRenderer struct {
	key *touchKey
}

func (r *touchKeyRenderer) MinSize() fyne.Size {
	return r.key.minSize
}

func (r *touchKeyRenderer) Layout(size fyne.Size) {
	r.key.bg.Move(fyne.NewPos(0, 0))
	r.key.bg.Resize(size)

	textMin := r.key.text.MinSize()
	y := (size.Height - textMin.Height) / 2
	if y < 0 {
		y = 0
	}
	r.key.text.Move(fyne.NewPos(0, y))
	r.key.text.Resize(fyne.NewSize(size.Width, textMin.Height))
}

func (r *touchKeyRenderer) Refresh() {
	r.key.bg.FillColor = r.key.bgColor
	r.key.bg.Refresh()
	r.key.text.Text = r.key.label
	r.key.text.TextSize = r.key.textSize
	r.key.text.Refresh()
}

func (r *touchKeyRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.key.bg, r.key.text}
}

func (r *touchKeyRenderer) Destroy() {}

type weightedRowLayout struct {
	weights []float32
	spacing float32
}

func (l *weightedRowLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var totalW, maxH float32
	visibleCount := 0
	for _, o := range objects {
		if !o.Visible() {
			continue
		}
		ms := o.MinSize()
		totalW += ms.Width
		if ms.Height > maxH {
			maxH = ms.Height
		}
		visibleCount++
	}
	if visibleCount > 1 {
		totalW += l.spacing * float32(visibleCount-1)
	}
	return fyne.NewSize(totalW, maxH)
}

func (l *weightedRowLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) == 0 {
		return
	}
	var totalWeight float32
	visible := 0
	for i, o := range objects {
		if !o.Visible() {
			continue
		}
		w := float32(1)
		if i < len(l.weights) && l.weights[i] > 0 {
			w = l.weights[i]
		}
		totalWeight += w
		visible++
	}
	if totalWeight <= 0 || visible == 0 {
		return
	}

	availW := size.Width - l.spacing*float32(visible-1)
	if availW < 0 {
		availW = 0
	}
	x := float32(0)
	for i, o := range objects {
		if !o.Visible() {
			continue
		}
		w := float32(1)
		if i < len(l.weights) && l.weights[i] > 0 {
			w = l.weights[i]
		}
		itemW := availW * (w / totalWeight)
		o.Move(fyne.NewPos(x, 0))
		o.Resize(fyne.NewSize(itemW, size.Height))
		x += itemW + l.spacing
	}
}

type keyboardPreviewEntry struct {
	widget.Entry
	onEscape func()
}

func newKeyboardPreviewEntry(onEscape func()) *keyboardPreviewEntry {
	e := &keyboardPreviewEntry{
		Entry: widget.Entry{
			Wrapping: fyne.TextWrap(fyne.TextTruncateClip),
		},
		onEscape: onEscape,
	}
	e.ExtendBaseWidget(e)
	return e
}

func (e *keyboardPreviewEntry) TypedKey(k *fyne.KeyEvent) {
	if activity.ResetTimer != nil {
		activity.ResetTimer()
	}
	if k != nil && k.Name == fyne.KeyEscape && e.onEscape != nil {
		e.onEscape()
		return
	}
	e.Entry.TypedKey(k)
}

func (e *keyboardPreviewEntry) TypedRune(r rune) {
	if activity.ResetTimer != nil {
		activity.ResetTimer()
	}
	e.Entry.TypedRune(r)
}

// TouchKeyboard represents an active built-in on-screen keyboard modal sheet.
type TouchKeyboard struct {
	win       fyne.Window
	target    *KeyboardEntry
	baseLayer keyboardLayer
	layer     keyboardLayer
	shift     shiftState
	preview   *keyboardPreviewEntry
	modeBtn   *touchKey
	keyGrid   *fyne.Container
	popup     *widget.PopUp
	closed    bool
	mu        sync.Mutex
}

// ShowTouchKeyboard displays the built-in touch keyboard modal sheet for the
// given KeyboardEntry.
func ShowTouchKeyboard(win fyne.Window, target *KeyboardEntry) *TouchKeyboard {
	if win == nil || target == nil || win.Canvas() == nil {
		return nil
	}

	activeKeyboardMu.Lock()
	existing := activeKeyboard
	if existing != nil && existing.target == target && !existing.isClosed() {
		activeKeyboardMu.Unlock()
		return existing
	}
	activeKeyboard = nil
	activeKeyboardMu.Unlock()

	if existing != nil {
		existing.close()
	}

	baseLayer := layerForMode(target.keyboardMode)
	tk := &TouchKeyboard{
		win:       win,
		target:    target,
		baseLayer: baseLayer,
		layer:     baseLayer,
	}

	title := strings.TrimSpace(target.keyboardTitle)
	if title == "" {
		title = strings.TrimSpace(target.PlaceHolder)
	}
	if title == "" {
		title = "Enter Text"
	}

	titleLabel := canvas.NewText(title, color.White)
	titleLabel.TextSize = 18
	titleLabel.TextStyle = fyne.TextStyle{Bold: true}

	tk.preview = newKeyboardPreviewEntry(tk.Cancel)
	tk.preview.PlaceHolder = target.PlaceHolder
	tk.preview.OnSubmitted = func(string) {
		tk.Commit()
	}
	tk.preview.SetText(target.Text)
	tk.preview.CursorColumn = len([]rune(target.Text))
	tk.preview.Refresh()

	topActions := container.NewHBox()
	if baseLayer == layerNumeric || baseLayer == layerTime {
		tk.modeBtn = newTouchKey(
			"ABC", kbSpecialColor, 15, fyne.NewSize(74, 40),
			func() {
				if tk.layer == layerAlpha {
					tk.layer = tk.baseLayer
				} else {
					tk.layer = layerAlpha
				}
				tk.updateModeToggleLabel()
				tk.rebuildKeys()
			},
		)
		topActions.Add(tk.modeBtn)
	}

	clearBtn := newTouchKey(
		"Clear", kbSpecialColor, 15, fyne.NewSize(78, 40),
		func() {
			tk.preview.SetText("")
			tk.focusPreview()
		},
	)
	cancelBtn := newTouchKey(
		"Cancel", kbCancelColor, 15, fyne.NewSize(88, 40),
		tk.Cancel,
	)
	doneBtn := newTouchKey(
		"Done", kbAccentColor, 15, fyne.NewSize(88, 40),
		tk.Commit,
	)
	topActions.Add(clearBtn)
	topActions.Add(cancelBtn)
	topActions.Add(doneBtn)

	topBar := container.NewBorder(
		nil, nil,
		container.NewCenter(titleLabel),
		topActions,
		layout.NewSpacer(),
	)

	leftBtn := newTouchKey(
		"◀", kbSpecialColor, 18, fyne.NewSize(52, 44),
		func() {
			tk.sendKey(fyne.KeyLeft)
		},
	)
	rightBtn := newTouchKey(
		"▶", kbSpecialColor, 18, fyne.NewSize(52, 44),
		func() {
			tk.sendKey(fyne.KeyRight)
		},
	)
	cursorBtns := container.NewHBox(leftBtn, rightBtn)
	previewBar := container.NewBorder(
		nil, nil, nil, cursorBtns, tk.preview,
	)

	tk.keyGrid = container.New(layout.NewGridLayoutWithRows(4))
	tk.rebuildKeys()

	body := container.NewBorder(
		container.NewVBox(topBar, previewBar),
		nil, nil, nil,
		tk.keyGrid,
	)

	sheetBg := canvas.NewRectangle(kbSheetBgColor)
	sheetBg.CornerRadius = 12
	sheetBg.StrokeColor = kbSheetBorder
	sheetBg.StrokeWidth = 2

	sheet := container.NewMax(
		sheetBg,
		container.NewPadded(body),
	)

	popup := widget.NewModalPopUp(sheet, win.Canvas())
	tk.popup = popup

	activeKeyboardMu.Lock()
	activeKeyboard = tk
	activeKeyboardMu.Unlock()

	canvasSize := win.Canvas().Size()
	sheetW := clampFloat32(canvasSize.Width*0.94, 320, 960)
	sheetH := clampFloat32(canvasSize.Height*0.85, 340, 520)
	popup.Resize(fyne.NewSize(sheetW, sheetH))
	popup.Show()
	tk.focusPreview()

	return tk
}

// CloseTouchKeyboard dismisses any currently open built-in touch keyboard.
func CloseTouchKeyboard() {
	activeKeyboardMu.Lock()
	tk := activeKeyboard
	activeKeyboard = nil
	activeKeyboardMu.Unlock()

	if tk != nil {
		tk.close()
	}
}

// IsTouchKeyboardOpen reports whether a built-in touch keyboard is open.
func IsTouchKeyboardOpen() bool {
	activeKeyboardMu.Lock()
	tk := activeKeyboard
	activeKeyboardMu.Unlock()
	return tk != nil && !tk.isClosed()
}

// Commit writes the preview text back to the target KeyboardEntry and closes
// the keyboard sheet.
func (tk *TouchKeyboard) Commit() {
	if tk == nil {
		return
	}
	text := tk.preview.Text
	tk.close()
	if tk.target != nil {
		tk.target.SetText(text)
	}
}

// Cancel closes the keyboard sheet without modifying the target KeyboardEntry.
func (tk *TouchKeyboard) Cancel() {
	if tk == nil {
		return
	}
	tk.close()
}

func (tk *TouchKeyboard) isClosed() bool {
	tk.mu.Lock()
	defer tk.mu.Unlock()
	return tk.closed
}

func (tk *TouchKeyboard) close() {
	tk.mu.Lock()
	if tk.closed {
		tk.mu.Unlock()
		return
	}
	tk.closed = true
	popup := tk.popup
	tk.mu.Unlock()

	activeKeyboardMu.Lock()
	if activeKeyboard == tk {
		activeKeyboard = nil
	}
	activeKeyboardMu.Unlock()

	if popup != nil {
		popup.Hide()
	}
}

func (tk *TouchKeyboard) focusPreview() {
	if tk.win != nil && tk.win.Canvas() != nil && tk.preview != nil {
		tk.win.Canvas().Focus(tk.preview)
	}
}

func (tk *TouchKeyboard) insertText(s string) {
	if tk.preview == nil {
		return
	}
	for _, r := range s {
		tk.preview.TypedRune(r)
	}
	if tk.layer == layerAlpha && tk.shift == shiftOnce && s != " " {
		tk.shift = shiftOff
		tk.rebuildKeys()
	}
	tk.focusPreview()
}

func (tk *TouchKeyboard) sendKey(name fyne.KeyName) {
	if tk.preview == nil {
		return
	}
	tk.preview.TypedKey(&fyne.KeyEvent{Name: name})
	tk.focusPreview()
}

func (tk *TouchKeyboard) updateModeToggleLabel() {
	if tk.modeBtn == nil {
		return
	}
	if tk.layer == layerAlpha {
		tk.modeBtn.setLabelAndColor("123", kbSpecialColor)
	} else {
		tk.modeBtn.setLabelAndColor("ABC", kbSpecialColor)
	}
}

func (tk *TouchKeyboard) rebuildKeys() {
	if tk.keyGrid == nil {
		return
	}
	tk.updateModeToggleLabel()

	var rows []fyne.CanvasObject
	switch tk.layer {
	case layerAlpha:
		rows = tk.buildAlphaRows()
	case layerSymbols:
		rows = tk.buildSymbolsRows()
	case layerMoreSymbols:
		rows = tk.buildMoreSymbolsRows()
	case layerNumeric:
		rows = tk.buildNumericRows()
	case layerTime:
		rows = tk.buildTimeRows()
	default:
		rows = tk.buildAlphaRows()
	}

	tk.keyGrid.Objects = rows
	tk.keyGrid.Refresh()
}

func (tk *TouchKeyboard) makeCharKey(ch string) *touchKey {
	return newTouchKey(
		ch, kbKeyColor, 20, fyne.NewSize(32, 48),
		func() {
			tk.insertText(ch)
		},
	)
}

func (tk *TouchKeyboard) makeActionKey(
	label string, bgColor color.Color, onTap func(),
) *touchKey {
	return newTouchKey(
		label, bgColor, 16, fyne.NewSize(40, 48), onTap,
	)
}

func (tk *TouchKeyboard) makeWeightedRow(
	objs []fyne.CanvasObject, weights []float32,
) fyne.CanvasObject {
	return container.New(
		&weightedRowLayout{weights: weights, spacing: 6},
		objs...,
	)
}

func (tk *TouchKeyboard) buildAlphaRows() []fyne.CanvasObject {
	row1Chars := []string{"q", "w", "e", "r", "t", "y", "u", "i", "o", "p"}
	row2Chars := []string{"a", "s", "d", "f", "g", "h", "j", "k", "l"}
	row3Chars := []string{"z", "x", "c", "v", "b", "n", "m"}

	applyCase := func(s string) string {
		if tk.shift != shiftOff {
			return strings.ToUpper(s)
		}
		return s
	}

	r1Objs := make([]fyne.CanvasObject, 0, len(row1Chars))
	r1Weights := make([]float32, 0, len(row1Chars))
	for _, ch := range row1Chars {
		r1Objs = append(r1Objs, tk.makeCharKey(applyCase(ch)))
		r1Weights = append(r1Weights, 1)
	}

	r2Objs := make([]fyne.CanvasObject, 0, len(row2Chars)+2)
	r2Weights := make([]float32, 0, len(row2Chars)+2)
	r2Objs = append(r2Objs, layout.NewSpacer())
	r2Weights = append(r2Weights, 0.4)
	for _, ch := range row2Chars {
		r2Objs = append(r2Objs, tk.makeCharKey(applyCase(ch)))
		r2Weights = append(r2Weights, 1)
	}
	r2Objs = append(r2Objs, layout.NewSpacer())
	r2Weights = append(r2Weights, 0.4)

	shiftLabel := "⇧"
	shiftBg := kbSpecialColor
	if tk.shift == shiftOnce {
		shiftBg = kbAccentColor
	} else if tk.shift == shiftCaps {
		shiftLabel = "⇪"
		shiftBg = kbAccentColor
	}
	shiftBtn := tk.makeActionKey(shiftLabel, shiftBg, func() {
		switch tk.shift {
		case shiftOff:
			tk.shift = shiftOnce
		case shiftOnce:
			tk.shift = shiftCaps
		default:
			tk.shift = shiftOff
		}
		tk.rebuildKeys()
		tk.focusPreview()
	})
	bkspBtn := tk.makeActionKey("⌫", kbSpecialColor, func() {
		tk.sendKey(fyne.KeyBackspace)
	})

	r3Objs := make([]fyne.CanvasObject, 0, len(row3Chars)+2)
	r3Weights := make([]float32, 0, len(row3Chars)+2)
	r3Objs = append(r3Objs, shiftBtn)
	r3Weights = append(r3Weights, 1.5)
	for _, ch := range row3Chars {
		r3Objs = append(r3Objs, tk.makeCharKey(applyCase(ch)))
		r3Weights = append(r3Weights, 1)
	}
	r3Objs = append(r3Objs, bkspBtn)
	r3Weights = append(r3Weights, 1.5)

	r4Objs := []fyne.CanvasObject{
		tk.makeActionKey("?123", kbSpecialColor, func() {
			tk.layer = layerSymbols
			tk.rebuildKeys()
			tk.focusPreview()
		}),
		tk.makeCharKey(","),
		tk.makeActionKey("Space", kbKeyColor, func() {
			tk.insertText(" ")
		}),
		tk.makeCharKey("."),
		tk.makeActionKey("Done", kbAccentColor, tk.Commit),
	}
	r4Weights := []float32{1.6, 1.0, 4.6, 1.0, 1.8}

	return []fyne.CanvasObject{
		tk.makeWeightedRow(r1Objs, r1Weights),
		tk.makeWeightedRow(r2Objs, r2Weights),
		tk.makeWeightedRow(r3Objs, r3Weights),
		tk.makeWeightedRow(r4Objs, r4Weights),
	}
}

func (tk *TouchKeyboard) buildSymbolsRows() []fyne.CanvasObject {
	return tk.buildSymbolLayerRows(
		[]string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "0"},
		[]string{"-", "/", ":", ";", "(", ")", "$", "&", "@", "\""},
		[]string{".", ",", "?", "!", "'", "_", "+"},
		"#+=",
		layerMoreSymbols,
	)
}

func (tk *TouchKeyboard) buildMoreSymbolsRows() []fyne.CanvasObject {
	return tk.buildSymbolLayerRows(
		[]string{"[", "]", "{", "}", "#", "%", "^", "*", "+", "="},
		[]string{"_", "\\", "|", "~", "<", ">", "€", "£", "¥", "•"},
		[]string{".", ",", "?", "!", "'", "/", "@"},
		"123",
		layerSymbols,
	)
}

func (tk *TouchKeyboard) buildSymbolLayerRows(
	row1, row2, row3 []string,
	toggleLabel string,
	toggleTarget keyboardLayer,
) []fyne.CanvasObject {
	r1Objs := make([]fyne.CanvasObject, 0, len(row1))
	r1Weights := make([]float32, 0, len(row1))
	for _, ch := range row1 {
		r1Objs = append(r1Objs, tk.makeCharKey(ch))
		r1Weights = append(r1Weights, 1)
	}

	r2Objs := make([]fyne.CanvasObject, 0, len(row2))
	r2Weights := make([]float32, 0, len(row2))
	for _, ch := range row2 {
		r2Objs = append(r2Objs, tk.makeCharKey(ch))
		r2Weights = append(r2Weights, 1)
	}

	r3Objs := make([]fyne.CanvasObject, 0, len(row3)+2)
	r3Weights := make([]float32, 0, len(row3)+2)
	r3Objs = append(r3Objs, tk.makeActionKey(
		strings.TrimSpace(toggleLabel), kbSpecialColor, func() {
			tk.layer = toggleTarget
			tk.rebuildKeys()
			tk.focusPreview()
		},
	))
	r3Weights = append(r3Weights, 1.5)
	for _, ch := range row3 {
		r3Objs = append(r3Objs, tk.makeCharKey(ch))
		r3Weights = append(r3Weights, 1)
	}
	r3Objs = append(r3Objs, tk.makeActionKey("⌫", kbSpecialColor, func() {
		tk.sendKey(fyne.KeyBackspace)
	}))
	r3Weights = append(r3Weights, 1.5)

	r4Objs := []fyne.CanvasObject{
		tk.makeActionKey("ABC", kbSpecialColor, func() {
			tk.layer = layerAlpha
			tk.rebuildKeys()
			tk.focusPreview()
		}),
		tk.makeCharKey(":"),
		tk.makeActionKey("Space", kbKeyColor, func() {
			tk.insertText(" ")
		}),
		tk.makeCharKey("-"),
		tk.makeActionKey("Done", kbAccentColor, tk.Commit),
	}
	r4Weights := []float32{1.6, 1.0, 4.6, 1.0, 1.8}

	return []fyne.CanvasObject{
		tk.makeWeightedRow(r1Objs, r1Weights),
		tk.makeWeightedRow(r2Objs, r2Weights),
		tk.makeWeightedRow(r3Objs, r3Weights),
		tk.makeWeightedRow(r4Objs, r4Weights),
	}
}

func (tk *TouchKeyboard) buildNumericRows() []fyne.CanvasObject {
	return tk.buildKeypadRows("-", ".", "00")
}

func (tk *TouchKeyboard) buildTimeRows() []fyne.CanvasObject {
	return tk.buildKeypadRows(":", ":00", ":30")
}

func (tk *TouchKeyboard) buildKeypadRows(
	row3Col4, row4Col1, row4Col3 string,
) []fyne.CanvasObject {
	weights := []float32{1, 1, 1, 1}
	clearKey := tk.makeActionKey("Clear", kbSpecialColor, func() {
		tk.preview.SetText("")
		tk.focusPreview()
	})
	bkspKey := tk.makeActionKey("⌫", kbSpecialColor, func() {
		tk.sendKey(fyne.KeyBackspace)
	})
	doneKey := tk.makeActionKey("Done", kbAccentColor, tk.Commit)

	return []fyne.CanvasObject{
		tk.makeWeightedRow([]fyne.CanvasObject{
			tk.makeCharKey("1"), tk.makeCharKey("2"),
			tk.makeCharKey("3"), bkspKey,
		}, weights),
		tk.makeWeightedRow([]fyne.CanvasObject{
			tk.makeCharKey("4"), tk.makeCharKey("5"),
			tk.makeCharKey("6"), clearKey,
		}, weights),
		tk.makeWeightedRow([]fyne.CanvasObject{
			tk.makeCharKey("7"), tk.makeCharKey("8"),
			tk.makeCharKey("9"), tk.makeCharKey(row3Col4),
		}, weights),
		tk.makeWeightedRow([]fyne.CanvasObject{
			tk.makeCharKey(row4Col1), tk.makeCharKey("0"),
			tk.makeCharKey(row4Col3), doneKey,
		}, weights),
	}
}

func layerForMode(mode KeyboardMode) keyboardLayer {
	switch mode {
	case KeyboardModeNumeric:
		return layerNumeric
	case KeyboardModeTime:
		return layerTime
	default:
		return layerAlpha
	}
}

func clampFloat32(val, minVal, maxVal float32) float32 {
	if val < minVal {
		return minVal
	}
	if val > maxVal {
		return maxVal
	}
	return val
}
