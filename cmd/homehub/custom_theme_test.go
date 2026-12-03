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

package main

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

func TestMyThemeColorForcesDarkPalette(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	base := theme.DefaultTheme()
	mt := &myTheme{Theme: base}

	if got := mt.Size(theme.SizeNameText); got != 12.0 {
		t.Errorf("Size(SizeNameText) = %v, want 12.0", got)
	}
	if got := mt.Color(theme.ColorNameForeground, theme.VariantLight); got != color.White {
		t.Errorf("ColorNameForeground = %v, want white", got)
	}
	if got := mt.Color(
		theme.ColorNameForegroundOnPrimary, theme.VariantLight,
	); got != color.White {
		t.Errorf("ColorNameForegroundOnPrimary = %v, want white", got)
	}
	if got := mt.Color(theme.ColorNameBackground, theme.VariantLight); got != color.Black {
		t.Errorf("ColorNameBackground = %v, want black", got)
	}

	darkNames := []fyne.ThemeColorName{
		theme.ColorNameOverlayBackground,
		theme.ColorNameInputBackground,
		theme.ColorNameInputBorder,
		theme.ColorNameMenuBackground,
		theme.ColorNamePlaceHolder,
	}
	for _, name := range darkNames {
		got := mt.Color(name, theme.VariantLight)
		wantDark := base.Color(name, theme.VariantDark)
		wantLight := base.Color(name, theme.VariantLight)
		if got != wantDark {
			t.Errorf(
				"Color(%q, VariantLight) = %v, want dark palette %v",
				name, got, wantDark,
			)
		}
		if got == wantLight {
			t.Errorf(
				"Color(%q, VariantLight) matched light palette %v",
				name, wantLight,
			)
		}
	}

	// Even if the underlying base theme is explicitly light, dialog and input
	// surfaces must remain dark so white foreground labels and values stay
	// readable.
	mtOverLight := &myTheme{Theme: theme.LightTheme()}
	for _, name := range darkNames {
		got := mtOverLight.Color(name, theme.VariantLight)
		wantDark := base.Color(name, theme.VariantDark)
		if got != wantDark {
			t.Errorf(
				"myTheme(LightTheme).Color(%q) = %v, want %v",
				name, got, wantDark,
			)
		}
	}
}
