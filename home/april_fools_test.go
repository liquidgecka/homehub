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

package home

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/liquidgecka/homehub/celebrations"
)

func TestRotateImage180(t *testing.T) {
	if rotateImage180(nil) != nil {
		t.Fatal("expected nil for nil input")
	}

	src := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	topLeft := color.NRGBA{R: 255, G: 0, B: 0, A: 255}
	topRight := color.NRGBA{R: 0, G: 255, B: 0, A: 255}
	bottomLeft := color.NRGBA{R: 0, G: 0, B: 255, A: 255}
	bottomRight := color.NRGBA{R: 255, G: 255, B: 0, A: 255}

	src.SetNRGBA(0, 0, topLeft)
	src.SetNRGBA(1, 0, topRight)
	src.SetNRGBA(0, 1, bottomLeft)
	src.SetNRGBA(1, 1, bottomRight)

	rotated := rotateImage180(src)
	if rotated.At(0, 0) != bottomRight {
		t.Errorf("expected (0,0) = %v, got %v", bottomRight, rotated.At(0, 0))
	}
	if rotated.At(1, 0) != bottomLeft {
		t.Errorf("expected (1,0) = %v, got %v", bottomLeft, rotated.At(1, 0))
	}
	if rotated.At(0, 1) != topRight {
		t.Errorf("expected (0,1) = %v, got %v", topRight, rotated.At(0, 1))
	}
	if rotated.At(1, 1) != topLeft {
		t.Errorf("expected (1,1) = %v, got %v", topLeft, rotated.At(1, 1))
	}
}

func TestShouldFlipImageForAprilFools(t *testing.T) {
	celebrations.SetAprilFoolsOverrideUntil(time.Time{})
	defer celebrations.SetAprilFoolsOverrideUntil(time.Time{})

	normalDay := time.Date(2026, 8, 15, 12, 0, 0, 0, time.UTC)
	aprilFools := time.Date(2026, 4, 1, 12, 0, 0, 0, time.UTC)

	if shouldFlipImageForAprilFools(normalDay, func() float64 { return 0.1 }) {
		t.Error("expected no flip on normal day")
	}
	if !shouldFlipImageForAprilFools(aprilFools, func() float64 { return 0.2 }) {
		t.Error("expected flip on April 1 when rng < 0.5")
	}
	if shouldFlipImageForAprilFools(aprilFools, func() float64 { return 0.8 }) {
		t.Error("expected no flip on April 1 when rng >= 0.5")
	}
}
