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
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/liquidgecka/homehub/database"
)

// HolidayInfo describes a built-in holiday, its date matching logic, and its
// overlay presentation details.
type HolidayInfo struct {
	Type         string
	Title        string
	Message      string
	BannerText   string
	IconFile     string
	DisplayLabel string
	Matcher      func(t time.Time) bool
}

func fixedDate(month time.Month, day int) func(time.Time) bool {
	return func(t time.Time) bool {
		return t.Month() == month && t.Day() == day
	}
}

func nthWeekdayOfMonth(
	year int, month time.Month, weekday time.Weekday, n int,
) int {
	first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	offset := (int(weekday) - int(first.Weekday()) + 7) % 7
	return 1 + offset + (n-1)*7
}

func lastWeekdayOfMonth(
	year int, month time.Month, weekday time.Weekday,
) int {
	firstNext := time.Date(year, month+1, 1, 0, 0, 0, 0, time.UTC)
	last := firstNext.AddDate(0, 0, -1)
	offset := (int(last.Weekday()) - int(weekday) + 7) % 7
	return last.Day() - offset
}

func nthWeekdayMatcher(
	month time.Month, weekday time.Weekday, n int,
) func(time.Time) bool {
	return func(t time.Time) bool {
		if t.Month() != month {
			return false
		}
		return t.Day() == nthWeekdayOfMonth(t.Year(), month, weekday, n)
	}
}

func lastWeekdayMatcher(
	month time.Month, weekday time.Weekday,
) func(time.Time) bool {
	return func(t time.Time) bool {
		if t.Month() != month {
			return false
		}
		return t.Day() == lastWeekdayOfMonth(t.Year(), month, weekday)
	}
}

var builtInHolidays = []HolidayInfo{
	{
		Type:         "new_years",
		Title:        "New Year's Day",
		Message:      "Happy New Year!",
		BannerText:   "🎆 HAPPY NEW YEAR! 🎆",
		IconFile:     "new_years.svg",
		DisplayLabel: "🎆 New Year's Day",
		Matcher:      fixedDate(time.January, 1),
	},
	{
		Type:         "mlk_day",
		Title:        "MLK Jr. Day",
		Message:      "Honoring Dr. Martin Luther King Jr.",
		BannerText:   "🕊️ MARTIN LUTHER KING JR. DAY 🕊️",
		IconFile:     "mlk_day.svg",
		DisplayLabel: "🕊️ MLK Jr. Day",
		Matcher:      nthWeekdayMatcher(time.January, time.Monday, 3),
	},
	{
		Type:         "valentines_day",
		Title:        "Valentine's Day",
		Message:      "Happy Valentine's Day!",
		BannerText:   "💘 HAPPY VALENTINE'S DAY! 💘",
		IconFile:     "valentines_day.svg",
		DisplayLabel: "💘 Valentine's Day",
		Matcher:      fixedDate(time.February, 14),
	},
	{
		Type:         "st_patricks_day",
		Title:        "St. Patrick's Day",
		Message:      "Happy St. Patrick's Day!",
		BannerText:   "☘️ HAPPY ST. PATRICK'S DAY! ☘️",
		IconFile:     "st_patricks_day.svg",
		DisplayLabel: "☘️ St. Patrick's Day",
		Matcher:      fixedDate(time.March, 17),
	},
	{
		Type:         "april_fools",
		Title:        "April Fools' Day",
		Message:      "Gotcha! Happy April Fools' Day!",
		BannerText:   "🤡 APRIL FOOLS' DAY! HAHAHA! 🤡",
		IconFile:     "april_fools.svg",
		DisplayLabel: "🤡 April Fools' Day",
		Matcher:      fixedDate(time.April, 1),
	},
	{
		Type:         "cinco_de_mayo",
		Title:        "Cinco de Mayo",
		Message:      "¡Feliz Cinco de Mayo!",
		BannerText:   "🪅 ¡FELIZ CINCO DE MAYO! 🪅",
		IconFile:     "cinco_de_mayo.svg",
		DisplayLabel: "🪅 Cinco de Mayo",
		Matcher:      fixedDate(time.May, 5),
	},
	{
		Type:         "mothers_day",
		Title:        "Mother's Day",
		Message:      "Happy Mother's Day!",
		BannerText:   "💐 HAPPY MOTHER'S DAY! 💐",
		IconFile:     "mothers_day.svg",
		DisplayLabel: "💐 Mother's Day",
		Matcher:      nthWeekdayMatcher(time.May, time.Sunday, 2),
	},
	{
		Type:         "memorial_day",
		Title:        "Memorial Day",
		Message:      "Remember and Honor on Memorial Day",
		BannerText:   "🇺🇸 MEMORIAL DAY 🇺🇸",
		IconFile:     "memorial_day.svg",
		DisplayLabel: "🇺🇸 Memorial Day",
		Matcher:      lastWeekdayMatcher(time.May, time.Monday),
	},
	{
		Type:         "juneteenth",
		Title:        "Juneteenth",
		Message:      "Happy Juneteenth!",
		BannerText:   "✊🏾 HAPPY JUNETEENTH! ✊🏾",
		IconFile:     "juneteenth.svg",
		DisplayLabel: "🌟 Juneteenth",
		Matcher:      fixedDate(time.June, 19),
	},
	{
		Type:         "fathers_day",
		Title:        "Father's Day",
		Message:      "Happy Father's Day!",
		BannerText:   "👔 HAPPY FATHER'S DAY! 👔",
		IconFile:     "fathers_day.svg",
		DisplayLabel: "👔 Father's Day",
		Matcher:      nthWeekdayMatcher(time.June, time.Sunday, 3),
	},
	{
		Type:         "fourth_of_july",
		Title:        "4th of July",
		Message:      "Happy Independence Day!",
		BannerText:   "🎇 HAPPY 4TH OF JULY! 🎇",
		IconFile:     "fourth_of_july.svg",
		DisplayLabel: "🎇 4th of July",
		Matcher:      fixedDate(time.July, 4),
	},
	{
		Type:         "labor_day",
		Title:        "Labor Day",
		Message:      "Happy Labor Day!",
		BannerText:   "🛠️ HAPPY LABOR DAY! 🛠️",
		IconFile:     "labor_day.svg",
		DisplayLabel: "🛠️ Labor Day",
		Matcher:      nthWeekdayMatcher(time.September, time.Monday, 1),
	},
	{
		Type:         "halloween",
		Title:        "Halloween",
		Message:      "Happy Halloween! Trick or Treat!",
		BannerText:   "🎃 HAPPY HALLOWEEN! 🎃",
		IconFile:     "halloween.svg",
		DisplayLabel: "🎃 Halloween",
		Matcher:      fixedDate(time.October, 31),
	},
	{
		Type:         "veterans_day",
		Title:        "Veterans Day",
		Message:      "Thank You to All Who Served!",
		BannerText:   "🎖️ HAPPY VETERANS DAY! 🎖️",
		IconFile:     "veterans_day.svg",
		DisplayLabel: "🎖️ Veterans Day",
		Matcher:      fixedDate(time.November, 11),
	},
	{
		Type:         "thanksgiving",
		Title:        "Thanksgiving",
		Message:      "Happy Thanksgiving!",
		BannerText:   "🍂 HAPPY THANKSGIVING! 🍂",
		IconFile:     "thanksgiving.svg",
		DisplayLabel: "🍂 Thanksgiving",
		Matcher:      nthWeekdayMatcher(time.November, time.Thursday, 4),
	},
	{
		Type:         "christmas_eve",
		Title:        "Christmas Eve",
		Message:      "Merry Christmas Eve!",
		BannerText:   "🎄 MERRY CHRISTMAS EVE! 🎄",
		IconFile:     "christmas_eve.svg",
		DisplayLabel: "🎄 Christmas Eve",
		Matcher:      fixedDate(time.December, 24),
	},
	{
		Type:         "christmas",
		Title:        "Christmas",
		Message:      "Merry Christmas!",
		BannerText:   "🎁 MERRY CHRISTMAS! 🎁",
		IconFile:     "christmas.svg",
		DisplayLabel: "🎁 Christmas",
		Matcher:      fixedDate(time.December, 25),
	},
}

var holidayByType map[string]HolidayInfo

func init() {
	holidayByType = make(map[string]HolidayInfo, len(builtInHolidays))
	for _, h := range builtInHolidays {
		holidayByType[h.Type] = h
	}
}

// AllHolidays returns all built-in holiday definitions.
func AllHolidays() []HolidayInfo {
	out := make([]HolidayInfo, len(builtInHolidays))
	copy(out, builtInHolidays)
	return out
}

// GetHolidayByType looks up a built-in holiday by its type key.
func GetHolidayByType(cType string) (HolidayInfo, bool) {
	key := strings.ToLower(strings.TrimSpace(cType))
	h, ok := holidayByType[key]
	return h, ok
}

const holidayEnabledKeyPrefix = "holiday_enabled_"

// IsHolidayEnabled returns whether a built-in holiday overlay is enabled.
// Built-in holidays default to enabled when no preference is stored.
func IsHolidayEnabled(cType string) bool {
	key := strings.ToLower(strings.TrimSpace(cType))
	val, err := database.GetStorageValue(holidayEnabledKeyPrefix + key)
	if err != nil {
		return true
	}
	return val != "false"
}

// SetHolidayEnabled persists whether a built-in holiday overlay is enabled.
func SetHolidayEnabled(cType string, enabled bool) error {
	h, ok := GetHolidayByType(cType)
	if !ok {
		return fmt.Errorf("unknown holiday type: %s", cType)
	}
	val := "false"
	if enabled {
		val = "true"
	}
	if err := database.SetStorageValue(
		holidayEnabledKeyPrefix+h.Type, val,
	); err != nil {
		return err
	}
	NotifyListeners()
	return nil
}

// GetBuiltInHolidaysForDate returns Celebration entries for all enabled
// built-in holidays that occur on the given date.
func GetBuiltInHolidaysForDate(now time.Time) []database.Celebration {
	var out []database.Celebration
	for _, h := range builtInHolidays {
		if h.Matcher != nil && h.Matcher(now) && IsHolidayEnabled(h.Type) {
			out = append(out, database.Celebration{
				Title:   h.Title,
				Type:    h.Type,
				Month:   int(now.Month()),
				Day:     now.Day(),
				Message: h.Message,
				Enabled: true,
			})
		}
	}
	return out
}

// IsAprilFools returns true if the given date is April 1st.
func IsAprilFools(now time.Time) bool {
	return now.Month() == time.April && now.Day() == 1
}

var (
	aprilFoolsOverrideMu    sync.RWMutex
	aprilFoolsOverrideUntil time.Time
)

// SetAprilFoolsOverrideUntil sets an override expiration time during which
// April Fools' prank behavior (e.g., upside-down photos) is active.
func SetAprilFoolsOverrideUntil(until time.Time) {
	aprilFoolsOverrideMu.Lock()
	defer aprilFoolsOverrideMu.Unlock()
	aprilFoolsOverrideUntil = until
}

// IsAprilFoolsActive returns true if now is an enabled April 1st or an
// April Fools' overlay preview override is currently active.
func IsAprilFoolsActive(now time.Time) bool {
	if IsAprilFools(now) && IsHolidayEnabled("april_fools") {
		return true
	}
	aprilFoolsOverrideMu.RLock()
	defer aprilFoolsOverrideMu.RUnlock()
	return !aprilFoolsOverrideUntil.IsZero() && now.Before(aprilFoolsOverrideUntil)
}
