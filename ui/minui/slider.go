package minui

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/mechanical-lich/mlge/event"
	"github.com/mechanical-lich/mlge/text"
)

// SliderChangeEvent is fired when a slider's value is committed.
//
// By default that means on release, not on every frame of a drag: a slider
// dragged across its range would otherwise queue a few hundred events in a
// second. Set LiveEvents to opt into per-frame events, or use OnChange/Bind
// for continuous response, which is what live tuning usually wants.
type SliderChangeEvent struct {
	SliderID string
	Slider   *Slider
	Value    float64
}

func (e SliderChangeEvent) GetType() event.EventType {
	return EventTypeSliderChange
}

// Slider is a horizontal draggable value control.
//
// It renders as an optional label, a track with a filled portion and a thumb,
// and an optional numeric readout:
//
//	quad perp   ------o--------   612.4
type Slider struct {
	*ElementBase

	Min   float64
	Max   float64
	Value float64

	// Step quantises the value. Zero is continuous.
	Step float64

	// Label is drawn in the left gutter. Empty for no label.
	Label string
	// ShowValue draws the current value in the right gutter.
	ShowValue bool
	// ValueFormat is the fmt verb for the readout. Defaults to "%.4g", which
	// keeps both 0.0015 and 2400 readable without per-slider configuration.
	ValueFormat string

	// LabelWidth and ValueWidth size the gutters, in pixels. The track gets
	// whatever is left.
	LabelWidth int
	ValueWidth int

	// LiveEvents queues a SliderChangeEvent on every change during a drag
	// rather than only on release.
	LiveEvents bool

	// OnChange fires on every value change, including each frame of a drag and
	// on SetValue.
	OnChange func(v float64)

	bound    *float64
	dragging bool
}

// NewSlider creates a slider over the given range.
func NewSlider(id string, min, max float64) *Slider {
	s := &Slider{
		ElementBase: NewElementBase(id),
		Min:         min,
		Max:         max,
		Value:       min,
		ShowValue:   true,
		ValueFormat: "%.4g",
		LabelWidth:  0,
		ValueWidth:  48,
	}
	s.SetSize(240, 22)
	return s
}

// NewLabeledSlider creates a slider with a label gutter.
func NewLabeledSlider(id, label string, min, max float64) *Slider {
	s := NewSlider(id, min, max)
	s.Label = label
	s.LabelWidth = 96
	return s
}

// GetType returns the element type.
func (s *Slider) GetType() string { return "Slider" }

// Bind ties the slider to a float that it reads and writes directly.
//
// This exists because the archetypal use of a slider is tuning a live value —
// a physics coefficient, a volume, a gait frequency — and routing that through
// an event handler per slider is a lot of ceremony for "make this number
// follow the handle". The binding is two-way: dragging writes through
// immediately, and a value changed elsewhere shows up on the next Update.
//
// Pass nil to unbind.
func (s *Slider) Bind(v *float64) *Slider {
	s.bound = v
	if v != nil {
		s.Value = s.clamp(*v)
	}
	return s
}

// SetValue sets the value programmatically, clamped and quantised. It calls
// OnChange and writes through any binding, but does not queue an event —
// events mean "the user moved this".
func (s *Slider) SetValue(v float64) {
	v = s.clamp(v)
	if v == s.Value {
		return
	}
	s.Value = v
	s.writeBinding()
	if s.OnChange != nil {
		s.OnChange(v)
	}
}

// GetValue returns the current value.
func (s *Slider) GetValue() float64 { return s.Value }

// Fraction returns the value's position in the range, in [0,1].
func (s *Slider) Fraction() float64 {
	if s.Max <= s.Min {
		return 0
	}
	return (s.Value - s.Min) / (s.Max - s.Min)
}

// IsDragging reports whether the user is currently dragging the thumb.
func (s *Slider) IsDragging() bool { return s.dragging }

func (s *Slider) clamp(v float64) float64 {
	if s.Step > 0 {
		v = s.Min + math.Round((v-s.Min)/s.Step)*s.Step
	}
	return math.Max(s.Min, math.Min(s.Max, v))
}

func (s *Slider) writeBinding() {
	if s.bound != nil {
		*s.bound = s.Value
	}
}

// Update handles dragging.
func (s *Slider) Update() {
	if !s.visible || !s.enabled {
		s.dragging = false
		return
	}
	// A drag in progress outranks a claim raised this frame; otherwise a
	// dropdown opening mid-drag would strand the thumb.
	if !s.dragging && IsInputClaimed() {
		return
	}

	// Pick up external changes to a bound value, but never while dragging —
	// the user's hand wins.
	if s.bound != nil && !s.dragging {
		s.Value = s.clamp(*s.bound)
	}

	s.UpdateHoverState()

	mx, my := ebiten.CursorPosition()

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if s.trackHitBounds().Contains(mx, my) {
			s.dragging = true
			playInteraction(EventTypeSliderChange, s.GetID())
		}
	}

	if !s.dragging {
		return
	}

	// Deliberately keep tracking once grabbed, even when the cursor leaves the
	// widget. Releasing the value the moment the pointer strays a few pixels
	// vertically makes fine adjustment miserable.
	if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		s.dragging = false
		s.queueChange()
		return
	}

	if v := s.valueAtX(mx); v != s.Value {
		s.Value = v
		s.writeBinding()
		if s.OnChange != nil {
			s.OnChange(v)
		}
		if s.LiveEvents {
			s.queueChange()
		}
	}
}

func (s *Slider) queueChange() {
	event.GetQueuedInstance().QueueEvent(SliderChangeEvent{
		SliderID: s.GetID(),
		Slider:   s,
		Value:    s.Value,
	})
}

// Layout calculates slider dimensions.
func (s *Slider) Layout() {
	style := s.GetComputedStyle()

	w, h := 240, 22
	if style != nil {
		if style.Width != nil {
			w = *style.Width
		}
		if style.Height != nil {
			h = *style.Height
		}
	}
	w, h = ApplySizeConstraints(w, h, style)

	s.bounds.Width = w
	s.bounds.Height = h
}

// Draw renders the slider.
func (s *Slider) Draw(screen *ebiten.Image) {
	if !s.visible {
		return
	}

	style := s.GetComputedStyle()
	theme := s.GetTheme()
	absX, absY := s.GetAbsolutePosition()
	absBounds := Rect{X: absX, Y: absY, Width: s.bounds.Width, Height: s.bounds.Height}

	DrawBackgroundWithTheme(screen, absBounds, style, theme)
	content := GetContentBounds(absBounds, style)

	fontSize := 12
	if style != nil && style.FontSize != nil {
		fontSize = *style.FontSize
	}

	textColor := color.RGBA{230, 230, 230, 255}
	if style != nil && style.ForegroundColor != nil {
		textColor = colorToRGBA(*style.ForegroundColor)
	} else if theme != nil {
		textColor = colorToRGBA(theme.Colors.Text)
	}
	if !s.enabled {
		textColor = dimColor(textColor)
	}

	if s.Label != "" && s.LabelWidth > 0 {
		ty := content.Y + (content.Height-fontSize)/2
		DrawClippedWithTooltip(screen, s, s.Label, float64(fontSize),
			content.X, ty, s.LabelWidth-6, textColor)
	}

	track := s.trackBounds()
	x0, x1 := s.trackSpan()
	thumbX := x0 + int(math.Round(s.Fraction()*float64(x1-x0)))
	radius := s.thumbRadius()

	if theme != nil && theme.HasSliderSprites() {
		DrawSprite(screen, theme.SpriteSheet, theme.Slider.Track, track)
		thumb := Rect{
			X:      thumbX - radius,
			Y:      track.Y + track.Height/2 - radius,
			Width:  radius * 2,
			Height: radius * 2,
		}
		DrawSprite(screen, theme.SpriteSheet, theme.Slider.Thumb, thumb)
	} else {
		trackColor := color.RGBA{70, 70, 80, 255}
		fillColor := color.RGBA{80, 140, 200, 255}
		thumbColor := color.RGBA{255, 255, 255, 255}
		if theme != nil {
			trackColor = colorToRGBA(theme.Colors.Surface)
			fillColor = colorToRGBA(theme.Colors.Primary)
			thumbColor = colorToRGBA(theme.Colors.Text)
		}
		if !s.enabled {
			trackColor = dimColor(trackColor)
			fillColor = dimColor(fillColor)
			thumbColor = dimColor(thumbColor)
		} else if s.hovered || s.dragging {
			fillColor.R = min(fillColor.R+25, 255)
			fillColor.G = min(fillColor.G+25, 255)
			fillColor.B = min(fillColor.B+25, 255)
		}

		DrawRoundedRect(screen, track, track.Height/2, trackColor)
		if filled := thumbX - track.X; filled > 0 {
			DrawRoundedRect(screen,
				Rect{X: track.X, Y: track.Y, Width: filled, Height: track.Height},
				track.Height/2, fillColor)
		}
		cy := float32(track.Y + track.Height/2)
		vector.DrawFilledCircle(screen, float32(thumbX), cy, float32(radius), thumbColor, true)
	}

	DrawBorderWithTheme(screen, absBounds, style, theme)

	if s.ShowValue && s.ValueWidth > 0 {
		format := s.ValueFormat
		if format == "" {
			format = "%.4g"
		}
		ty := content.Y + (content.Height-fontSize)/2
		tx := content.X + content.Width - s.ValueWidth + 4
		text.DrawClipped(screen, fmt.Sprintf(format, s.Value), float64(fontSize),
			tx, ty, s.ValueWidth-4, textColor)
	}
}

// trackBounds is the drawn track: the space between the two gutters.
func (s *Slider) trackBounds() Rect {
	style := s.GetComputedStyle()
	absX, absY := s.GetAbsolutePosition()
	content := GetContentBounds(
		Rect{X: absX, Y: absY, Width: s.bounds.Width, Height: s.bounds.Height}, style)

	x := content.X + s.LabelWidth
	w := content.Width - s.LabelWidth - s.ValueWidth
	if w < 8 {
		w = 8
	}
	h := 6
	if h > content.Height {
		h = content.Height
	}
	return Rect{X: x, Y: content.Y + (content.Height-h)/2, Width: w, Height: h}
}

// trackHitBounds is the grabbable area: the track, but full widget height so
// the user does not have to hit a six pixel bar.
func (s *Slider) trackHitBounds() Rect {
	_, absY := s.GetAbsolutePosition()
	t := s.trackBounds()
	r := s.thumbRadius()
	return Rect{
		X:      t.X - r,
		Y:      absY,
		Width:  t.Width + r*2,
		Height: s.bounds.Height,
	}
}

// trackSpan is the pixel range the thumb centre travels over, inset by the
// thumb radius so it never overhangs the track ends.
func (s *Slider) trackSpan() (int, int) {
	t := s.trackBounds()
	r := s.thumbRadius()
	x0 := t.X + r
	x1 := t.X + t.Width - r
	if x1 < x0 {
		x1 = x0
	}
	return x0, x1
}

func (s *Slider) thumbRadius() int {
	r := s.bounds.Height / 3
	if r < 4 {
		r = 4
	}
	if r > 9 {
		r = 9
	}
	return r
}

func (s *Slider) valueAtX(mx int) float64 {
	x0, x1 := s.trackSpan()
	if x1 == x0 {
		return s.Value
	}
	t := float64(mx-x0) / float64(x1-x0)
	return s.clamp(s.Min + t*(s.Max-s.Min))
}
