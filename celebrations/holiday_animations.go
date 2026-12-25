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
	"context"
	"image/color"
	"math"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

type holidayTheme struct {
	colors         []color.NRGBA
	leadIcon       string
	accentIcons    []string
	riseUp         bool
	roundParticles bool
}

var holidayThemes = map[string]holidayTheme{
	"christmas_eve": {
		colors: []color.NRGBA{
			{R: 255, G: 255, B: 255, A: 230},
			{R: 219, G: 234, B: 254, A: 220},
			{R: 253, G: 224, B: 71, A: 230},
		},
		leadIcon:       "christmas_eve.svg",
		accentIcons:    []string{"sparkle.svg"},
		roundParticles: true,
	},
	"christmas": {
		colors: []color.NRGBA{
			{R: 220, G: 38, B: 38, A: 255},
			{R: 22, G: 163, B: 74, A: 255},
			{R: 251, G: 191, B: 36, A: 255},
			{R: 255, G: 255, B: 255, A: 230},
		},
		leadIcon:       "christmas.svg",
		accentIcons:    []string{"sparkle.svg", "christmas_eve.svg"},
		roundParticles: true,
	},
	"valentines_day": {
		colors: []color.NRGBA{
			{R: 236, G: 72, B: 153, A: 255},
			{R: 244, G: 114, B: 182, A: 255},
			{R: 225, G: 29, B: 72, A: 255},
			{R: 255, G: 228, B: 230, A: 255},
		},
		leadIcon:    "valentines_day.svg",
		accentIcons: []string{"heart.svg", "valentines_day.svg"},
		riseUp:      true,
	},
	"st_patricks_day": {
		colors: []color.NRGBA{
			{R: 34, G: 197, B: 94, A: 255},
			{R: 22, G: 163, B: 74, A: 255},
			{R: 251, G: 191, B: 36, A: 255},
			{R: 134, G: 239, B: 172, A: 255},
		},
		leadIcon:    "st_patricks_day.svg",
		accentIcons: []string{"st_patricks_day.svg", "sparkle.svg"},
	},
	"mothers_day": {
		colors: []color.NRGBA{
			{R: 244, G: 114, B: 182, A: 255},
			{R: 192, G: 132, B: 252, A: 255},
			{R: 253, G: 224, B: 71, A: 255},
			{R: 251, G: 207, B: 232, A: 255},
		},
		leadIcon:    "mothers_day.svg",
		accentIcons: []string{"mothers_day.svg", "sparkle.svg"},
		riseUp:      true,
	},
	"fathers_day": {
		colors: []color.NRGBA{
			{R: 37, G: 99, B: 235, A: 255},
			{R: 251, G: 191, B: 36, A: 255},
			{R: 56, G: 189, B: 248, A: 255},
			{R: 248, G: 250, B: 252, A: 255},
		},
		leadIcon:    "fathers_day.svg",
		accentIcons: []string{"sparkle.svg"},
	},
	"memorial_day": {
		colors: []color.NRGBA{
			{R: 220, G: 38, B: 38, A: 255},
			{R: 255, G: 255, B: 255, A: 255},
			{R: 29, G: 78, B: 216, A: 255},
		},
		leadIcon:    "memorial_day.svg",
		accentIcons: []string{"sparkle.svg"},
	},
	"halloween": {
		colors: []color.NRGBA{
			{R: 249, G: 115, B: 22, A: 255},
			{R: 168, G: 85, B: 247, A: 255},
			{R: 250, G: 204, B: 21, A: 255},
			{R: 30, G: 41, B: 59, A: 255},
		},
		leadIcon:    "halloween.svg",
		accentIcons: []string{"halloween.svg"},
	},
	"thanksgiving": {
		colors: []color.NRGBA{
			{R: 234, G: 88, B: 12, A: 255},
			{R: 245, G: 158, B: 11, A: 255},
			{R: 185, G: 28, B: 28, A: 255},
			{R: 217, G: 119, B: 6, A: 255},
		},
		leadIcon:    "thanksgiving.svg",
		accentIcons: []string{"thanksgiving.svg"},
	},
	"veterans_day": {
		colors: []color.NRGBA{
			{R: 220, G: 38, B: 38, A: 255},
			{R: 255, G: 255, B: 255, A: 255},
			{R: 29, G: 78, B: 216, A: 255},
			{R: 251, G: 191, B: 36, A: 255},
		},
		leadIcon:    "veterans_day.svg",
		accentIcons: []string{"sparkle.svg"},
	},
	"labor_day": {
		colors: []color.NRGBA{
			{R: 37, G: 99, B: 235, A: 255},
			{R: 220, G: 38, B: 38, A: 255},
			{R: 255, G: 255, B: 255, A: 255},
			{R: 251, G: 191, B: 36, A: 255},
		},
		leadIcon:    "labor_day.svg",
		accentIcons: []string{"sparkle.svg"},
	},
	"mlk_day": {
		colors: []color.NRGBA{
			{R: 251, G: 191, B: 36, A: 255},
			{R: 255, G: 255, B: 255, A: 255},
			{R: 56, G: 189, B: 248, A: 255},
		},
		leadIcon:    "mlk_day.svg",
		accentIcons: []string{"sparkle.svg"},
		riseUp:      true,
	},
	"cinco_de_mayo": {
		colors: []color.NRGBA{
			{R: 22, G: 163, B: 74, A: 255},
			{R: 255, G: 255, B: 255, A: 255},
			{R: 220, G: 38, B: 38, A: 255},
			{R: 251, G: 191, B: 36, A: 255},
			{R: 236, G: 72, B: 153, A: 255},
		},
		leadIcon:    "cinco_de_mayo.svg",
		accentIcons: []string{"party.svg", "sparkle.svg"},
	},
	"juneteenth": {
		colors: []color.NRGBA{
			{R: 220, G: 38, B: 38, A: 255},
			{R: 22, G: 163, B: 74, A: 255},
			{R: 251, G: 191, B: 36, A: 255},
			{R: 17, G: 24, B: 39, A: 255},
		},
		leadIcon:    "juneteenth.svg",
		accentIcons: []string{"sparkle.svg"},
		riseUp:      true,
	},
}

type themedAccentItem struct {
	img      *canvas.Image
	size     float32
	baseX    float32
	y        float32
	vy       float32
	swayAmp  float32
	swayFreq float32
	phase    float32
}

func startHolidayThemeAnimation(
	ctx context.Context,
	themeCfg holidayTheme,
	canvasContainer *fyne.Container,
	root fyne.CanvasObject,
) {
	w, h := getScreenBounds(root)

	particleCount := 22
	particles := make([]confettiItem, particleCount)
	for i := 0; i < particleCount; i++ {
		pw := randFloat(8, 14)
		ph := randFloat(8, 15)
		if themeCfg.roundParticles {
			ph = pw
		}
		cColor := themeCfg.colors[i%len(themeCfg.colors)]
		rect := canvas.NewRectangle(cColor)
		if themeCfg.roundParticles {
			rect.CornerRadius = pw / 2
		}
		rect.Resize(fyne.NewSize(pw, ph))

		baseX := randFloat(20, w-pw-20)
		initY := randFloat(-40, h)
		vy := randFloat(55, 115)
		if themeCfg.riseUp {
			vy = -vy
		}

		particles[i] = confettiItem{
			rect:     rect,
			baseX:    baseX,
			y:        initY,
			vy:       vy,
			swayAmp:  randFloat(14, 30),
			swayFreq: randFloat(1.3, 2.6),
			phase:    randFloat(0, float32(2*math.Pi)),
		}
		rect.Move(fyne.NewPos(baseX, initY))
		canvasContainer.Add(rect)
	}

	accentCount := 5
	accents := make([]themedAccentItem, 0, accentCount)
	if len(themeCfg.accentIcons) > 0 {
		for i := 0; i < accentCount; i++ {
			iconName := themeCfg.accentIcons[i%len(themeCfg.accentIcons)]
			sz := randFloat(34, 52)
			aImg := canvas.NewImageFromResource(loadIconResource(iconName))
			aImg.FillMode = canvas.ImageFillContain
			aImg.Resize(fyne.NewSize(sz, sz))

			baseX := randFloat(30, w-sz-30)
			initY := randFloat(20, h-sz-20)
			vy := randFloat(45, 85)
			if themeCfg.riseUp {
				vy = -vy
			}
			accents = append(accents, themedAccentItem{
				img:      aImg,
				size:     sz,
				baseX:    baseX,
				y:        initY,
				vy:       vy,
				swayAmp:  randFloat(12, 26),
				swayFreq: randFloat(1.2, 2.2),
				phase:    randFloat(0, float32(2*math.Pi)),
			})
			aImg.Move(fyne.NewPos(baseX, initY))
			canvasContainer.Add(aImg)
		}
	}

	leadIcon := canvas.NewImageFromResource(
		loadIconResource(themeCfg.leadIcon),
	)
	leadIcon.FillMode = canvas.ImageFillContain
	leadIcon.Resize(fyne.NewSize(115, 115))
	var leadX float32 = -130
	leadY := h * 0.3
	var leadVX float32 = 72
	leadIcon.Move(fyne.NewPos(leadX, leadY))
	canvasContainer.Add(leadIcon)

	go func() {
		ticker := time.NewTicker(33 * time.Millisecond)
		defer ticker.Stop()

		var elapsed float32
		lastTime := time.Now()

		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				dt := float32(now.Sub(lastTime).Seconds())
				if dt > 0.1 {
					dt = 0.033
				}
				lastTime = now
				elapsed += dt

				fyne.Do(func() {
					select {
					case <-ctx.Done():
						return
					default:
					}

					curW, curH := getScreenBounds(root)
					for i := range particles {
						p := &particles[i]
						p.y += p.vy * dt
						sway := p.swayAmp * float32(math.Sin(
							float64(elapsed*p.swayFreq+p.phase),
						))
						x := p.baseX + sway
						if p.vy > 0 && p.y > curH+20 {
							p.y = -20
							p.baseX = randFloat(20, curW-30)
						} else if p.vy < 0 && p.y < -30 {
							p.y = curH + 20
							p.baseX = randFloat(20, curW-30)
						}
						p.rect.Move(fyne.NewPos(x, p.y))
						p.rect.Refresh()
					}

					for i := range accents {
						a := &accents[i]
						a.y += a.vy * dt
						sway := a.swayAmp * float32(math.Sin(
							float64(elapsed*a.swayFreq+a.phase),
						))
						x := a.baseX + sway
						if a.vy > 0 && a.y > curH+a.size {
							a.y = -a.size
							a.baseX = randFloat(30, curW-a.size-30)
						} else if a.vy < 0 && a.y < -a.size {
							a.y = curH + a.size
							a.baseX = randFloat(30, curW-a.size-30)
						}
						a.img.Move(fyne.NewPos(x, a.y))
						a.img.Refresh()
					}

					leadX += leadVX * dt
					leadY = curH*0.30 + 26*float32(
						math.Sin(float64(elapsed*1.9)),
					)
					if leadX > curW+40 {
						leadX = -130
					}
					leadIcon.Move(fyne.NewPos(leadX, leadY))
					leadIcon.Refresh()
				})
			}
		}
	}()
}

func startFireworksAnimation(
	ctx context.Context,
	cType string,
	canvasContainer *fyne.Container,
	root fyne.CanvasObject,
) {
	w, h := getScreenBounds(root)

	colors := []color.NRGBA{
		{R: 239, G: 68, B: 68, A: 255},
		{R: 255, G: 255, B: 255, A: 255},
		{R: 59, G: 130, B: 246, A: 255},
		{R: 251, G: 191, B: 36, A: 255},
	}
	leadFile := "fourth_of_july.svg"
	if strings.ToLower(strings.TrimSpace(cType)) == "new_years" {
		colors = []color.NRGBA{
			{R: 251, G: 191, B: 36, A: 255},
			{R: 168, G: 85, B: 247, A: 255},
			{R: 236, G: 72, B: 153, A: 255},
			{R: 56, G: 189, B: 248, A: 255},
		}
		leadFile = "new_years.svg"
	}

	type fireworkSpark struct {
		img   *canvas.Image
		cx    float32
		cy    float32
		phase float32
		speed float32
	}

	sparkCount := 10
	sparks := make([]fireworkSpark, sparkCount)
	for i := 0; i < sparkCount; i++ {
		img := canvas.NewImageFromResource(loadIconResource("sparkle.svg"))
		img.FillMode = canvas.ImageFillContain
		cx := randFloat(60, w-80)
		cy := randFloat(50, h*0.65)
		img.Resize(fyne.NewSize(32, 32))
		img.Move(fyne.NewPos(cx, cy))
		sparks[i] = fireworkSpark{
			img:   img,
			cx:    cx,
			cy:    cy,
			phase: randFloat(0, float32(2*math.Pi)),
			speed: randFloat(2.5, 5.0),
		}
		canvasContainer.Add(img)
	}

	emberCount := 20
	embers := make([]confettiItem, emberCount)
	for i := 0; i < emberCount; i++ {
		sz := randFloat(7, 12)
		rect := canvas.NewRectangle(colors[i%len(colors)])
		rect.CornerRadius = sz / 2
		rect.Resize(fyne.NewSize(sz, sz))
		bx := randFloat(20, w-30)
		iy := randFloat(-20, h)
		embers[i] = confettiItem{
			rect:     rect,
			baseX:    bx,
			y:        iy,
			vy:       randFloat(60, 120),
			swayAmp:  randFloat(15, 35),
			swayFreq: randFloat(1.5, 3.0),
			phase:    randFloat(0, float32(2*math.Pi)),
		}
		rect.Move(fyne.NewPos(bx, iy))
		canvasContainer.Add(rect)
	}

	leadIcon := canvas.NewImageFromResource(loadIconResource(leadFile))
	leadIcon.FillMode = canvas.ImageFillContain
	leadIcon.Resize(fyne.NewSize(120, 120))
	var leadX float32 = -130
	leadIcon.Move(fyne.NewPos(leadX, h*0.28))
	canvasContainer.Add(leadIcon)

	go func() {
		ticker := time.NewTicker(33 * time.Millisecond)
		defer ticker.Stop()

		var elapsed float32
		lastTime := time.Now()

		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				dt := float32(now.Sub(lastTime).Seconds())
				if dt > 0.1 {
					dt = 0.033
				}
				lastTime = now
				elapsed += dt

				fyne.Do(func() {
					select {
					case <-ctx.Done():
						return
					default:
					}

					curW, curH := getScreenBounds(root)
					for i := range sparks {
						sp := &sparks[i]
						pulse := 26 + 22*float32(
							math.Abs(math.Sin(float64(elapsed*sp.speed+sp.phase))),
						)
						sp.img.Resize(fyne.NewSize(pulse, pulse))
						sp.img.Move(fyne.NewPos(
							sp.cx-pulse/2,
							sp.cy-pulse/2,
						))
						sp.img.Refresh()
					}

					for i := range embers {
						p := &embers[i]
						p.y += p.vy * dt
						sway := p.swayAmp * float32(math.Sin(
							float64(elapsed*p.swayFreq+p.phase),
						))
						if p.y > curH+20 {
							p.y = -20
							p.baseX = randFloat(20, curW-30)
						}
						p.rect.Move(fyne.NewPos(p.baseX+sway, p.y))
						p.rect.Refresh()
					}

					leadX += 75 * dt
					leadY := curH*0.28 + 25*float32(
						math.Sin(float64(elapsed*2.0)),
					)
					if leadX > curW+40 {
						leadX = -130
					}
					leadIcon.Move(fyne.NewPos(leadX, leadY))
					leadIcon.Refresh()
				})
			}
		}
	}()
}

func startAprilFoolsAnimation(
	ctx context.Context,
	canvasContainer *fyne.Container,
	root fyne.CanvasObject,
) {
	w, h := getScreenBounds(root)

	jesterColors := []color.NRGBA{
		{R: 168, G: 85, B: 247, A: 255},
		{R: 251, G: 191, B: 36, A: 255},
		{R: 16, G: 185, B: 129, A: 255},
		{R: 239, G: 68, B: 68, A: 255},
	}

	confettiCount := 18
	particles := make([]confettiItem, confettiCount)
	for i := 0; i < confettiCount; i++ {
		pw := randFloat(9, 15)
		ph := randFloat(9, 15)
		rect := canvas.NewRectangle(jesterColors[i%len(jesterColors)])
		rect.Resize(fyne.NewSize(pw, ph))
		bx := randFloat(20, w-30)
		iy := randFloat(-40, h)
		particles[i] = confettiItem{
			rect:     rect,
			baseX:    bx,
			y:        iy,
			vy:       randFloat(75, 130),
			swayAmp:  randFloat(18, 36),
			swayFreq: randFloat(1.8, 3.2),
			phase:    randFloat(0, float32(2*math.Pi)),
		}
		rect.Move(fyne.NewPos(bx, iy))
		canvasContainer.Add(rect)
	}

	// Laughing fool critter bouncing across the screen
	foolImg := canvas.NewImageFromResource(loadIconResource("april_fools.svg"))
	foolImg.FillMode = canvas.ImageFillContain
	foolImg.Resize(fyne.NewSize(120, 120))
	var foolX float32 = -130
	foolImg.Move(fyne.NewPos(foolX, h*0.35))
	canvasContainer.Add(foolImg)

	// Laughing text bubbles that bounce/jiggle alongside the fool
	laughPhrases := []string{"HAHAHA!", "HEHE!", "APRIL FOOLS!", "GOTCHA!"}
	type laughBubble struct {
		txt     *canvas.Text
		offsetX float32
		offsetY float32
		phase   float32
	}
	bubbles := make([]laughBubble, len(laughPhrases))
	for i, phrase := range laughPhrases {
		txt := canvas.NewText(phrase, jesterColors[i%len(jesterColors)])
		txt.TextSize = 24
		txt.TextStyle.Bold = true
		ox := float32(-30 + i*55)
		oy := float32(-45 - (i%2)*35)
		bubbles[i] = laughBubble{
			txt:     txt,
			offsetX: ox,
			offsetY: oy,
			phase:   float32(i) * 1.4,
		}
		txt.Move(fyne.NewPos(foolX+ox, h*0.35+oy))
		canvasContainer.Add(txt)
	}

	go func() {
		ticker := time.NewTicker(33 * time.Millisecond)
		defer ticker.Stop()

		var elapsed float32
		lastTime := time.Now()

		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				dt := float32(now.Sub(lastTime).Seconds())
				if dt > 0.1 {
					dt = 0.033
				}
				lastTime = now
				elapsed += dt

				fyne.Do(func() {
					select {
					case <-ctx.Done():
						return
					default:
					}

					curW, curH := getScreenBounds(root)
					for i := range particles {
						p := &particles[i]
						p.y += p.vy * dt
						sway := p.swayAmp * float32(math.Sin(
							float64(elapsed*p.swayFreq+p.phase),
						))
						if p.y > curH+20 {
							p.y = -20
							p.baseX = randFloat(20, curW-30)
						}
						p.rect.Move(fyne.NewPos(p.baseX+sway, p.y))
						p.rect.Refresh()
					}

					// Hopping + laughing wiggle for the fool critter
					foolX += 90 * dt
					if foolX > curW+60 {
						foolX = -140
					}
					hop := float32(math.Abs(math.Sin(float64(elapsed * 4.5))))
					laughShake := 6 * float32(math.Sin(float64(elapsed*22.0)))
					foolY := curH*0.38 - hop*48 + laughShake
					foolImg.Move(fyne.NewPos(foolX, foolY))
					foolImg.Refresh()

					for i := range bubbles {
						b := &bubbles[i]
						jiggleY := 14 * float32(
							math.Sin(float64(elapsed*7.0+b.phase)),
						)
						jiggleX := 8 * float32(
							math.Cos(float64(elapsed*5.0+b.phase)),
						)
						b.txt.Move(fyne.NewPos(
							foolX+b.offsetX+jiggleX,
							foolY+b.offsetY+jiggleY,
						))
						b.txt.Refresh()
					}
				})
			}
		}
	}()
}
