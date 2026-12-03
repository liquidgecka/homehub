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

package reminders

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/liquidgecka/homehub/activity"
	"github.com/liquidgecka/homehub/database"
	"github.com/liquidgecka/homehub/dialogs"
	"github.com/liquidgecka/homehub/ui"
)

func setupTestDB(t *testing.T) func() {
	t.Helper()
	_, cleanup, err := database.NewTestDB()
	if err != nil {
		t.Fatalf("Failed to initialize test db: %v", err)
	}
	ClearListeners()
	return cleanup
}

func TestDayMatches(t *testing.T) {
	monday := time.Date(2026, 7, 27, 10, 0, 0, 0, time.UTC) // Monday
	sunday := time.Date(2026, 7, 26, 10, 0, 0, 0, time.UTC) // Sunday

	tests := []struct {
		daysStr  string
		weekday  time.Weekday
		expected bool
	}{
		{"Everyday", monday.Weekday(), true},
		{"Daily", sunday.Weekday(), true},
		{"Weekdays", monday.Weekday(), true},
		{"Weekdays", sunday.Weekday(), false},
		{"Weekends", monday.Weekday(), false},
		{"Weekends", sunday.Weekday(), true},
		{"Mon,Wed,Fri", monday.Weekday(), true},
		{"Tue,Thu", monday.Weekday(), false},
		{"Monday", monday.Weekday(), true},
	}

	for _, tt := range tests {
		got := DayMatches(tt.daysStr, tt.weekday)
		if got != tt.expected {
			t.Errorf(
				"DayMatches(%q, %v) = %v, want %v",
				tt.daysStr, tt.weekday, got, tt.expected,
			)
		}
	}
}

func TestShouldTrigger(t *testing.T) {
	now := time.Date(2026, 7, 26, 8, 30, 0, 0, time.Local)

	// Disabled reminder
	rDisabled := database.Reminder{
		Enabled: false,
		Time:    "08:00",
		Days:    "Everyday",
	}
	if ShouldTrigger(rDisabled, now) {
		t.Error("Disabled reminder should not trigger")
	}

	// Active reminder before scheduled time
	rFuture := database.Reminder{
		Enabled: true,
		Time:    "09:00",
		Days:    "Everyday",
	}
	if ShouldTrigger(rFuture, now) {
		t.Error("Future reminder should not trigger")
	}

	// Active reminder at/after scheduled time
	rDue := database.Reminder{
		Enabled: true,
		Time:    "08:00",
		Days:    "Everyday",
	}
	if !ShouldTrigger(rDue, now) {
		t.Error("Due reminder should trigger")
	}

	// Already triggered today
	rAlreadyTriggered := database.Reminder{
		Enabled:       true,
		Time:          "08:00",
		Days:          "Everyday",
		LastTriggered: time.Date(2026, 7, 26, 8, 0, 0, 0, time.Local),
	}
	if ShouldTrigger(rAlreadyTriggered, now) {
		t.Error("Already triggered today reminder should not trigger again")
	}

	// Already triggered today (with LastTriggered in UTC, e.g. after local
	// evening conversion)
	locMDT := time.FixedZone("MDT", -6*3600)
	nowEvening := time.Date(2026, 7, 26, 20, 30, 0, 0, locMDT)
	// 20:00 MDT on July 26 = 02:00 UTC July 27
	lastUTC := time.Date(2026, 7, 27, 2, 0, 0, 0, time.UTC)
	rAlreadyTriggeredUTC := database.Reminder{
		Enabled:       true,
		Time:          "20:00",
		Days:          "Everyday",
		LastTriggered: lastUTC,
	}
	if ShouldTrigger(rAlreadyTriggeredUTC, nowEvening) {
		t.Error(
			"Already triggered today reminder with UTC timestamp " +
				"should not trigger again",
		)
	}

	// Triggered yesterday, due today
	rTriggeredYesterday := database.Reminder{
		Enabled:       true,
		Time:          "08:00",
		Days:          "Everyday",
		LastTriggered: time.Date(2026, 7, 25, 8, 0, 0, 0, time.Local),
	}
	if !ShouldTrigger(rTriggeredYesterday, now) {
		t.Error("Triggered yesterday reminder should trigger today")
	}
}

func TestCheckAndTriggerAndAcknowledge(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	var listenerCalled bool
	RegisterChangeListener(func() {
		listenerCalled = true
	})

	id, err := database.AddReminderDB(database.Reminder{
		Title:        "Feed the dogs",
		Time:         "08:00",
		Days:         "Everyday",
		Enabled:      true,
		Acknowledged: true,
	})
	if err != nil {
		t.Fatalf("AddReminderDB failed: %v", err)
	}

	now := time.Date(2026, 7, 26, 8, 15, 0, 0, time.Local)
	if err := CheckAndTriggerReminders(now); err != nil {
		t.Fatalf("CheckAndTriggerReminders failed: %v", err)
	}

	if !listenerCalled {
		t.Error("Expected change listener to be called when reminder triggers")
	}

	pending, err := GetPendingReminders()
	if err != nil {
		t.Fatalf("GetPendingReminders failed: %v", err)
	}
	if len(pending) != 1 {
		t.Fatalf("Expected 1 pending reminder, got %d", len(pending))
	}
	if pending[0].ID != id || pending[0].Title != "Feed the dogs" {
		t.Errorf("Pending reminder mismatch: %+v", pending[0])
	}

	// Acknowledge reminder
	listenerCalled = false
	if err := AcknowledgeReminder(id); err != nil {
		t.Fatalf("AcknowledgeReminder failed: %v", err)
	}
	if !listenerCalled {
		t.Error(
			"Expected change listener to be called when reminder acknowledged",
		)
	}

	pendingAfter, err := GetPendingReminders()
	if err != nil {
		t.Fatalf("GetPendingReminders failed: %v", err)
	}
	if len(pendingAfter) != 0 {
		t.Errorf(
			"Expected 0 pending reminders after acknowledge, got %d",
			len(pendingAfter),
		)
	}
}

func TestFormatTime12Hr(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"00:00", "12:00 AM"},
		{"08:30", "8:30 AM"},
		{"12:00", "12:00 PM"},
		{"18:45", "6:45 PM"},
		{"invalid", "invalid"},
	}

	for _, tt := range tests {
		got := formatTime12Hr(tt.input)
		if got != tt.expected {
			t.Errorf(
				"formatTime12Hr(%q) = %q, want %q",
				tt.input, got, tt.expected,
			)
		}
	}
}

func TestStartBackgroundChecker(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	checker := StartBackgroundChecker()
	if checker == nil {
		t.Fatal("StartBackgroundChecker returned nil")
	}
	checker(nil)
}

func TestCreateRemindersViewAndOverlay(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	// Pre-populate multiple enabled reminders
	_, _ = database.AddReminderDB(database.Reminder{
		Title:   "Morning Reminder",
		Time:    "07:00",
		Days:    "Everyday",
		Enabled: true,
	})
	_, _ = database.AddReminderDB(database.Reminder{
		Title:   "Afternoon Reminder",
		Time:    "12:00",
		Days:    "Everyday",
		Enabled: true,
	})

	app := test.NewApp()
	_ = app
	win := test.NewWindow(widget.NewLabel("Test Reminders"))
	defer win.Close()

	mainContent := container.NewMax()

	// Ensure creating the view doesn't trigger spurious change notifications
	// or infinite loops
	view, _ := CreateRemindersView(win, mainContent)
	if view == nil {
		t.Error("CreateRemindersView returned nil view")
	}

	v := NewRemindersView(win, mainContent)
	if v == nil || v.Content() == nil {
		t.Error("NewRemindersView returned invalid view")
	}
	v.Refresh()

	overlayObj := CreatePhotoOverlayView()
	if overlayObj == nil {
		t.Error("CreatePhotoOverlayView returned nil container")
	}

	// Test dialogs
	v.showAddReminderDialog()
	dialogs.CloseAll()

	rEdit := database.Reminder{
		ID:      1,
		Title:   "Morning Reminder",
		Time:    "07:00",
		Days:    "Everyday",
		Enabled: true,
	}
	v.showEditReminderDialog(rEdit)
	dialogs.CloseAll()
}

func TestBuildReminderCard_StatusesAndActions(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	win := test.NewWindow(widget.NewLabel("Test"))
	defer win.Close()
	v := NewRemindersView(win, container.NewMax())

	// 1. Disabled reminder
	rDisabled := database.Reminder{
		ID:      1,
		Title:   "Disabled Reminder",
		Time:    "10:00",
		Days:    "Weekdays",
		Enabled: false,
	}
	cardDisabled := v.buildReminderCard(rDisabled)
	if cardDisabled == nil {
		t.Fatal("expected non-nil card for disabled reminder")
	}

	// 2. Pending reminder (Enabled, unacknowledged, triggered)
	rPending := database.Reminder{
		ID:            2,
		Title:         "Pending Reminder",
		Time:          "08:00",
		Days:          "Everyday",
		Enabled:       true,
		Acknowledged:  false,
		LastTriggered: time.Now(),
	}
	cardPending := v.buildReminderCard(rPending)
	if cardPending == nil {
		t.Fatal("expected non-nil card for pending reminder")
	}

	// 3. Acknowledged today
	rDone := database.Reminder{
		ID:             3,
		Title:          "Done Reminder",
		Time:           "06:00",
		Days:           "Everyday",
		Enabled:        true,
		Acknowledged:   true,
		AcknowledgedAt: time.Now(),
	}
	cardDone := v.buildReminderCard(rDone)
	if cardDone == nil {
		t.Fatal("expected non-nil card for done reminder")
	}

	// 4. Test button actions on pending card
	// card is container.NewMaxLayout(bg, padded(cardContent))
	if maxCont, ok := cardPending.(*fyne.Container); ok && len(maxCont.Objects) >= 2 {
		if padded, ok := maxCont.Objects[1].(*fyne.Container); ok && len(padded.Objects) > 0 {
			if border, ok := padded.Objects[0].(*fyne.Container); ok {
				for _, obj := range border.Objects {
					if hbox, ok := obj.(*fyne.Container); ok {
						for _, child := range hbox.Objects {
							switch w := child.(type) {
							case *widget.Button:
								// Ack, Edit, or Delete button
								if w.Text == "Acknowledge" {
									w.OnTapped()
								}
							case *widget.Check:
								w.OnChanged(false)
							}
						}
					}
				}
			}
		}
	}
}

func findButtonByText(obj fyne.CanvasObject, text string) *widget.Button {
	if btn, ok := obj.(*widget.Button); ok && btn.Text == text {
		return btn
	}
	if cont, ok := obj.(*fyne.Container); ok {
		for _, child := range cont.Objects {
			if found := findButtonByText(child, text); found != nil {
				return found
			}
		}
	}
	return nil
}

func findCanvasText(obj fyne.CanvasObject, text string) *canvas.Text {
	if txt, ok := obj.(*canvas.Text); ok && txt.Text == text {
		return txt
	}
	if cont, ok := obj.(*fyne.Container); ok {
		for _, child := range cont.Objects {
			if found := findCanvasText(child, text); found != nil {
				return found
			}
		}
	}
	return nil
}

func TestSubtitleRenderingInCardAndOverlay(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()
	defer ClearListeners()

	win := test.NewWindow(widget.NewLabel("Test Subtitle"))
	defer win.Close()
	v := NewRemindersView(win, container.NewMax())

	// Card with subtitle renders smaller second line under title.
	withSub := database.Reminder{
		ID:       1,
		Title:    "Feed dogs lunch",
		Subtitle: "daisy: 3 3/4 cups, Gordo 3/4 cup",
		Time:     "12:00",
		Days:     "Everyday",
		Enabled:  true,
	}
	cardWithSub := v.buildReminderCard(withSub)
	titleObj := findCanvasText(cardWithSub, "Feed dogs lunch")
	subObj := findCanvasText(
		cardWithSub, "daisy: 3 3/4 cups, Gordo 3/4 cup",
	)
	if titleObj == nil || subObj == nil {
		t.Fatalf(
			"expected title and subtitle in card, got %v / %v",
			titleObj, subObj,
		)
	}
	if subObj.TextSize >= titleObj.TextSize {
		t.Errorf(
			"expected subtitle size (%v) < title size (%v)",
			subObj.TextSize, titleObj.TextSize,
		)
	}

	// Card without subtitle omits empty text lines.
	withoutSub := database.Reminder{
		ID:      2,
		Title:   "Walk dogs",
		Time:    "17:00",
		Days:    "Everyday",
		Enabled: true,
	}
	cardWithoutSub := v.buildReminderCard(withoutSub)
	if findCanvasText(cardWithoutSub, "") != nil {
		t.Error("expected no empty canvas.Text when subtitle is unset")
	}

	// Photo overlay renders subtitle and refreshes when subtitle changes.
	id, err := database.AddReminderDB(database.Reminder{
		Title:         "Feed dogs lunch",
		Subtitle:      "daisy: 3 3/4 cups, Gordo 3/4 cup",
		Time:          "12:00",
		Days:          "Everyday",
		Enabled:       true,
		Acknowledged:  false,
		LastTriggered: time.Now(),
	})
	if err != nil {
		t.Fatalf("AddReminderDB failed: %v", err)
	}

	overlay := CreatePhotoOverlayView()
	ovTitle := findCanvasText(overlay, "Feed dogs lunch")
	ovSub := findCanvasText(overlay, "daisy: 3 3/4 cups, Gordo 3/4 cup")
	if ovTitle == nil || ovSub == nil {
		t.Fatalf(
			"expected overlay title and subtitle, got %v / %v",
			ovTitle, ovSub,
		)
	}
	if ovSub.TextSize >= ovTitle.TextSize {
		t.Errorf(
			"expected overlay subtitle size (%v) < title size (%v)",
			ovSub.TextSize, ovTitle.TextSize,
		)
	}

	// Updating subtitle on pending reminder updates the visible overlay.
	rem, _ := database.GetReminderByIDDB(id)
	rem.Subtitle = "Daisy: 3.5 cups, Gordo: 0.75 cup"
	if err := database.UpdateReminderDB(rem); err != nil {
		t.Fatalf("UpdateReminderDB failed: %v", err)
	}
	NotifyListeners()
	if findCanvasText(overlay, "Daisy: 3.5 cups, Gordo: 0.75 cup") == nil {
		t.Error("expected overlay to update after subtitle edit")
	}
}

func TestPhotoOverlayView_WithPendingReminders(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()
	defer ClearListeners()

	// Add a pending reminder
	id, err := database.AddReminderDB(database.Reminder{
		Title:         "Take Medication",
		Time:          "08:00",
		Days:          "Everyday",
		Enabled:       true,
		Acknowledged:  false,
		LastTriggered: time.Now(),
	})
	if err != nil {
		t.Fatalf("AddReminderDB failed: %v", err)
	}

	overlay := CreatePhotoOverlayView()
	if overlay == nil {
		t.Fatal("CreatePhotoOverlayView returned nil")
	}

	if !overlay.Visible() {
		t.Error("Expected overlay to be visible when pending reminder exists")
	}

	// Trigger change notification to force updateOverlay()
	NotifyListeners()

	// Acknowledge reminder and verify overlay updates
	if err := AcknowledgeReminder(id); err != nil {
		t.Fatalf("AcknowledgeReminder failed: %v", err)
	}
	NotifyListeners()

	if overlay.Visible() {
		t.Error("Expected overlay to be hidden after acknowledging reminder")
	}
}

func TestPhotoOverlayView_AcknowledgeImmediateHidingAndRefresh(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()
	defer ClearListeners()

	origReset := activity.ResetTimer
	resetCalled := false
	activity.ResetTimer = func() {
		resetCalled = true
	}
	defer func() { activity.ResetTimer = origReset }()

	// 1. Overlay starts hidden when no pending reminders exist
	overlay := CreatePhotoOverlayView()
	if overlay == nil {
		t.Fatal("CreatePhotoOverlayView returned nil")
	}
	if overlay.Visible() {
		t.Error("Expected overlay to be hidden initially with no pending reminders")
	}

	// 2. Add and trigger a reminder
	id, err := database.AddReminderDB(database.Reminder{
		Title:         "Feed the cat",
		Time:          "09:00",
		Days:          "Everyday",
		Enabled:       true,
		Acknowledged:  false,
		LastTriggered: time.Now(),
	})
	if err != nil {
		t.Fatalf("AddReminderDB failed: %v", err)
	}

	NotifyListeners()

	if !overlay.Visible() {
		t.Fatal("Expected overlay to become visible when reminder triggers")
	}

	// 3. Find the Acknowledge button on the overlay
	ackBtn := findButtonByText(overlay, "Acknowledge")
	if ackBtn == nil {
		t.Fatal("Expected to find Acknowledge button in overlay")
	}

	// 4. Tap the Acknowledge button
	ackBtn.OnTapped()

	// 5. Verify immediate hiding and state update
	if !ackBtn.Disabled() {
		t.Error("Expected Acknowledge button to be disabled after being tapped")
	}
	if overlay.Visible() {
		t.Error("Expected overlay to be hidden immediately after tapping Acknowledge")
	}
	if !resetCalled {
		t.Error("Expected activity.ResetTimer to be called when Acknowledge tapped")
	}

	rem, err := database.GetReminderByIDDB(id)
	if err != nil {
		t.Fatalf("GetReminderByIDDB failed: %v", err)
	}
	if !rem.Acknowledged {
		t.Error("Expected reminder to be marked acknowledged in database")
	}
}

func TestPhotoOverlayView_MultipleRemindersAcknowledge(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()
	defer ClearListeners()

	overlay := CreatePhotoOverlayView()
	if overlay == nil {
		t.Fatal("CreatePhotoOverlayView returned nil")
	}

	id1, err := database.AddReminderDB(database.Reminder{
		Title:         "Feed cat",
		Time:          "09:00",
		Days:          "Everyday",
		Enabled:       true,
		Acknowledged:  false,
		LastTriggered: time.Now(),
	})
	if err != nil {
		t.Fatalf("AddReminderDB 1 failed: %v", err)
	}

	id2, err := database.AddReminderDB(database.Reminder{
		Title:         "Feed dog",
		Time:          "09:00",
		Days:          "Everyday",
		Enabled:       true,
		Acknowledged:  false,
		LastTriggered: time.Now(),
	})
	if err != nil {
		t.Fatalf("AddReminderDB 2 failed: %v", err)
	}

	NotifyListeners()

	if !overlay.Visible() {
		t.Fatal("Expected overlay to be visible with multiple pending")
	}

	btn1 := findButtonByText(overlay, "Acknowledge")
	if btn1 == nil {
		t.Fatal("Expected to find Acknowledge button")
	}
	btn1.OnTapped()

	// Since 1 reminder remains, overlay should still be visible
	if !overlay.Visible() {
		t.Error("Expected overlay to still be visible since 1 reminder remains")
	}

	rem1, err := database.GetReminderByIDDB(id1)
	if err != nil || !rem1.Acknowledged {
		t.Errorf("Expected reminder 1 acknowledged, err: %v", err)
	}

	// Now acknowledge second reminder
	btn2 := findButtonByText(overlay, "Acknowledge")
	if btn2 == nil {
		t.Fatal("Expected to find second Acknowledge button")
	}
	btn2.OnTapped()

	if overlay.Visible() {
		t.Error("Expected overlay to be hidden after acknowledging all reminders")
	}

	rem2, err := database.GetReminderByIDDB(id2)
	if err != nil || !rem2.Acknowledged {
		t.Errorf("Expected reminder 2 acknowledged, err: %v", err)
	}
}

func findFormInObject(obj fyne.CanvasObject) *widget.Form {
	if f, ok := obj.(*widget.Form); ok {
		return f
	}
	if popup, ok := obj.(*widget.PopUp); ok && popup.Content != nil {
		return findFormInObject(popup.Content)
	}
	if cont, ok := obj.(*fyne.Container); ok {
		for _, child := range cont.Objects {
			if found := findFormInObject(child); found != nil {
				return found
			}
		}
	}
	return nil
}

func TestEditReminderDialogLabelsAndValues(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()
	defer dialogs.CloseAll()

	win := test.NewWindow(container.NewMax())
	win.Resize(fyne.NewSize(800, 600))
	defer win.Close()

	v := NewRemindersView(win, container.NewMax())
	rem := database.Reminder{
		ID:       7,
		Title:    "Feed dogs lunch",
		Subtitle: "Daisy: 3 3/4 cups",
		Time:     "12:30",
		Days:     "Mon,Tue,Thu",
		Enabled:  true,
	}
	v.showEditReminderDialog(rem)

	overlays := win.Canvas().Overlays().List()
	if len(overlays) == 0 {
		t.Fatal("expected edit reminder dialog overlay to be shown")
	}

	form := findFormInObject(overlays[len(overlays)-1])
	if form == nil {
		t.Fatal("expected widget.Form inside edit reminder dialog")
	}

	wantLabels := []string{"Title", "Subtitle", "Time", "Days", "Active"}
	if len(form.Items) != len(wantLabels) {
		t.Fatalf(
			"got %d form items, want %d", len(form.Items), len(wantLabels),
		)
	}
	for i, want := range wantLabels {
		if form.Items[i].Text != want {
			t.Errorf(
				"form.Items[%d].Text = %q, want %q",
				i, form.Items[i].Text, want,
			)
		}
	}

	titleEntry, ok := form.Items[0].Widget.(*ui.KeyboardEntry)
	if !ok || titleEntry.Text != "Feed dogs lunch" ||
		titleEntry.PlaceHolder == "" {
		t.Errorf("unexpected title entry: %+v", form.Items[0].Widget)
	}

	subEntry, ok := form.Items[1].Widget.(*ui.KeyboardEntry)
	if !ok || subEntry.Text != "Daisy: 3 3/4 cups" ||
		subEntry.PlaceHolder == "" {
		t.Errorf("unexpected subtitle entry: %+v", form.Items[1].Widget)
	}

	tp, ok := form.Items[2].Widget.(*ui.TimePicker)
	if !ok || tp.Time24() != "12:30" {
		t.Errorf("unexpected time picker: %+v", form.Items[2].Widget)
	}

	daysSel, ok := form.Items[3].Widget.(*widget.Select)
	if !ok || daysSel.Selected != "Mon,Tue,Thu" {
		t.Errorf("unexpected days select: %+v", form.Items[3].Widget)
	}
}
