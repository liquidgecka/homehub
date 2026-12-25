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

package celebrations

import (
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"github.com/liquidgecka/homehub/database"
	"github.com/liquidgecka/homehub/dpms"
)

func TestBuiltInHolidaysDateMatching(t *testing.T) {
	tests := []struct {
		name     string
		date     time.Time
		wantType string
	}{
		{"New Years 2026", time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC), "new_years"},
		{"MLK Jr Day 2026", time.Date(2026, 1, 19, 12, 0, 0, 0, time.UTC), "mlk_day"},
		{"MLK Jr Day 2027", time.Date(2027, 1, 18, 12, 0, 0, 0, time.UTC), "mlk_day"},
		{"Valentines Day 2026", time.Date(2026, 2, 14, 12, 0, 0, 0, time.UTC), "valentines_day"},
		{"St Patricks Day 2026", time.Date(2026, 3, 17, 12, 0, 0, 0, time.UTC), "st_patricks_day"},
		{"April Fools Day 2026", time.Date(2026, 4, 1, 12, 0, 0, 0, time.UTC), "april_fools"},
		{"Cinco de Mayo 2026", time.Date(2026, 5, 5, 12, 0, 0, 0, time.UTC), "cinco_de_mayo"},
		{"Mothers Day 2026", time.Date(2026, 5, 10, 12, 0, 0, 0, time.UTC), "mothers_day"},
		{"Mothers Day 2027", time.Date(2027, 5, 9, 12, 0, 0, 0, time.UTC), "mothers_day"},
		{"Memorial Day 2026", time.Date(2026, 5, 25, 12, 0, 0, 0, time.UTC), "memorial_day"},
		{"Memorial Day 2027", time.Date(2027, 5, 31, 12, 0, 0, 0, time.UTC), "memorial_day"},
		{"Juneteenth 2026", time.Date(2026, 6, 19, 12, 0, 0, 0, time.UTC), "juneteenth"},
		{"Fathers Day 2026", time.Date(2026, 6, 21, 12, 0, 0, 0, time.UTC), "fathers_day"},
		{"Fathers Day 2027", time.Date(2027, 6, 20, 12, 0, 0, 0, time.UTC), "fathers_day"},
		{"4th of July 2026", time.Date(2026, 7, 4, 12, 0, 0, 0, time.UTC), "fourth_of_july"},
		{"Labor Day 2026", time.Date(2026, 9, 7, 12, 0, 0, 0, time.UTC), "labor_day"},
		{"Labor Day 2027", time.Date(2027, 9, 6, 12, 0, 0, 0, time.UTC), "labor_day"},
		{"Halloween 2026", time.Date(2026, 10, 31, 12, 0, 0, 0, time.UTC), "halloween"},
		{"Veterans Day 2026", time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC), "veterans_day"},
		{"Thanksgiving 2026", time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC), "thanksgiving"},
		{"Thanksgiving 2027", time.Date(2027, 11, 25, 12, 0, 0, 0, time.UTC), "thanksgiving"},
		{"Christmas Eve 2026", time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC), "christmas_eve"},
		{"Christmas 2026", time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC), "christmas"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := GetBuiltInHolidaysForDate(tc.date)
			if len(got) != 1 {
				t.Fatalf("expected 1 holiday on %v, got %d", tc.date, len(got))
			}
			if got[0].Type != tc.wantType {
				t.Errorf("got type %q, want %q", got[0].Type, tc.wantType)
			}
			if !got[0].Enabled {
				t.Errorf("expected built-in holiday %q to be enabled", tc.wantType)
			}
		})
	}

	nonHoliday := time.Date(2026, 8, 15, 12, 0, 0, 0, time.UTC)
	if got := GetBuiltInHolidaysForDate(nonHoliday); len(got) != 0 {
		t.Errorf("expected 0 holidays on Aug 15, got %d", len(got))
	}
}

func TestGetActiveCelebrationsIncludesAndDeduplicatesHolidays(t *testing.T) {
	_, cleanup, err := database.NewTestDB()
	if err != nil {
		t.Fatalf("Failed to create test DB: %v", err)
	}
	defer cleanup()

	xmas := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	active, err := GetActiveCelebrations(xmas)
	if err != nil {
		t.Fatalf("GetActiveCelebrations failed: %v", err)
	}
	if len(active) != 1 || active[0].Type != "christmas" {
		t.Fatalf("expected built-in christmas holiday, got %+v", active)
	}

	// Custom DB entry with same type should deduplicate
	_, err = database.AddCelebrationDB(database.Celebration{
		Title:   "Family Christmas",
		Type:    "christmas",
		Month:   12,
		Day:     25,
		Message: "Custom Merry Christmas!",
		Enabled: true,
	})
	if err != nil {
		t.Fatalf("AddCelebrationDB failed: %v", err)
	}

	active, err = GetActiveCelebrations(xmas)
	if err != nil {
		t.Fatalf("GetActiveCelebrations failed: %v", err)
	}
	if len(active) != 1 || active[0].Title != "Family Christmas" {
		t.Fatalf("expected deduplicated custom christmas, got %+v", active)
	}
}

func TestAllHolidayIconsBannersAndOverlays(t *testing.T) {
	dpms.ResetState()
	dpms.SetDisplayOn(true)
	defer dpms.ResetState()

	test.NewApp()
	ClearDisplayHandlers()
	defer ClearDisplayHandlers()

	overlay := CreatePhotoOverlayView()
	if overlay == nil {
		t.Fatal("CreatePhotoOverlayView returned nil")
	}

	holidays := AllHolidays()
	if len(holidays) != 17 {
		t.Fatalf("expected 17 built-in holidays, got %d", len(holidays))
	}

	for _, h := range holidays {
		res := loadIconResource(h.IconFile)
		if res == nil || len(res.Content()) == 0 {
			t.Errorf("missing icon resource for %s (%s)", h.Type, h.IconFile)
		}

		icon := GetIconForType(h.Type)
		if icon == nil || icon.Name() != h.IconFile {
			t.Errorf("GetIconForType(%q) = %v, want %s", h.Type, icon, h.IconFile)
		}

		banner := GetBannerText(database.Celebration{Type: h.Type})
		if banner != h.BannerText {
			t.Errorf("GetBannerText(%q) = %q, want %q", h.Type, banner, h.BannerText)
		}

		TriggerCelebration(database.Celebration{
			Title:   h.Title,
			Type:    h.Type,
			Message: h.Message,
			Enabled: true,
		})
	}
	time.Sleep(40 * time.Millisecond)
}

func TestIsAprilFoolsAndOverride(t *testing.T) {
	SetAprilFoolsOverrideUntil(time.Time{})
	defer SetAprilFoolsOverrideUntil(time.Time{})

	apr1 := time.Date(2026, 4, 1, 9, 0, 0, 0, time.UTC)
	apr2 := time.Date(2026, 4, 2, 9, 0, 0, 0, time.UTC)

	if !IsAprilFools(apr1) {
		t.Error("expected IsAprilFools(Apr 1) to be true")
	}
	if IsAprilFools(apr2) {
		t.Error("expected IsAprilFools(Apr 2) to be false")
	}
	if IsAprilFoolsActive(apr2) {
		t.Error("expected IsAprilFoolsActive(Apr 2) to be false without override")
	}

	SetAprilFoolsOverrideUntil(apr2.Add(time.Minute))
	if !IsAprilFoolsActive(apr2) {
		t.Error("expected IsAprilFoolsActive(Apr 2) to be true with override")
	}
}

func TestHolidayEnableDisablePersistence(t *testing.T) {
	_, cleanup, err := database.NewTestDB()
	if err != nil {
		t.Fatalf("Failed to create test DB: %v", err)
	}
	defer cleanup()

	if !IsHolidayEnabled("april_fools") {
		t.Fatal("expected april_fools to be enabled by default")
	}

	if err := SetHolidayEnabled("april_fools", false); err != nil {
		t.Fatalf("SetHolidayEnabled failed: %v", err)
	}
	if IsHolidayEnabled("april_fools") {
		t.Error("expected april_fools to be disabled")
	}

	apr1 := time.Date(2026, 4, 1, 12, 0, 0, 0, time.UTC)
	if got := GetBuiltInHolidaysForDate(apr1); len(got) != 0 {
		t.Errorf("expected 0 built-in holidays when disabled, got %d", len(got))
	}
	SetAprilFoolsOverrideUntil(time.Time{})
	if IsAprilFoolsActive(apr1) {
		t.Error("expected IsAprilFoolsActive(Apr 1) to be false when disabled")
	}

	if err := SetHolidayEnabled("april_fools", true); err != nil {
		t.Fatalf("SetHolidayEnabled(true) failed: %v", err)
	}
	if !IsHolidayEnabled("april_fools") {
		t.Error("expected april_fools to be re-enabled")
	}
	if got := GetBuiltInHolidaysForDate(apr1); len(got) != 1 {
		t.Errorf("expected 1 built-in holiday when re-enabled, got %d", len(got))
	}

	if err := SetHolidayEnabled("not_a_holiday", false); err == nil {
		t.Error("expected error for unknown holiday type")
	}
}
