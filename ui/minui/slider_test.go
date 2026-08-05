package minui

import (
	"testing"

	"github.com/mechanical-lich/mlge/event"
	"github.com/stretchr/testify/assert"
)

func TestSlider_SetValueClampsAndQuantises(t *testing.T) {
	s := NewSlider("s", 0, 10)

	s.SetValue(4.2)
	assert.InDelta(t, 4.2, s.GetValue(), 1e-9)

	s.SetValue(-5)
	assert.Equal(t, 0.0, s.GetValue(), "below Min should clamp to Min")

	s.SetValue(99)
	assert.Equal(t, 10.0, s.GetValue(), "above Max should clamp to Max")

	s.Step = 0.5
	s.SetValue(3.3)
	assert.InDelta(t, 3.5, s.GetValue(), 1e-9, "Step should quantise")
}

func TestSlider_Fraction(t *testing.T) {
	s := NewSlider("s", 100, 200)
	s.SetValue(150)
	assert.InDelta(t, 0.5, s.Fraction(), 1e-9)

	// A degenerate range must not divide by zero.
	degenerate := NewSlider("d", 5, 5)
	assert.Equal(t, 0.0, degenerate.Fraction())
}

// TestSlider_BindIsTwoWay covers the affordance that makes a slider useful for
// live tuning: it writes through to the bound float, and picks up changes made
// elsewhere.
func TestSlider_BindIsTwoWay(t *testing.T) {
	v := 2.0
	s := NewSlider("s", 0, 10).Bind(&v)
	assert.Equal(t, 2.0, s.GetValue(), "Bind should adopt the current value")

	s.SetValue(7)
	assert.Equal(t, 7.0, v, "SetValue should write through the binding")

	v = 3
	s.Update() // not dragging, so the external change is adopted
	assert.Equal(t, 3.0, s.GetValue(), "Update should pick up external changes")

	s.Bind(nil)
	s.SetValue(9)
	assert.Equal(t, 3.0, v, "unbinding should stop write-through")
}

// TestSlider_SetValueIsQuiet mirrors the convention in quiet_setters_test.go:
// programmatic changes fire the callback but not the event, because an event
// means "the user moved this".
func TestSlider_SetValueIsQuiet(t *testing.T) {
	s := NewSlider("s", 0, 10)

	var cbFires int
	s.OnChange = func(float64) { cbFires++ }

	listener := &countingListener{}
	q := event.GetQueuedInstance()
	q.RegisterListener(listener, EventTypeSliderChange)
	defer q.UnregisterListener(listener, EventTypeSliderChange)

	s.SetValue(4)
	q.HandleQueue()
	assert.Equal(t, 4.0, s.GetValue())
	assert.Equal(t, 1, cbFires, "OnChange should fire for a programmatic set")
	assert.Equal(t, 0, listener.count, "SetValue must not emit a SliderChangeEvent")

	// Setting the same value again is a no-op.
	s.SetValue(4)
	assert.Equal(t, 1, cbFires, "an unchanged value should not fire OnChange")
}

func TestSlider_TrackSpanStaysInsideTrack(t *testing.T) {
	s := NewSlider("s", 0, 1)
	s.SetPosition(10, 20)
	s.Layout()

	track := s.trackBounds()
	x0, x1 := s.trackSpan()
	r := s.thumbRadius()

	assert.GreaterOrEqual(t, x0, track.X, "thumb at Min must not overhang the track start")
	assert.LessOrEqual(t, x1, track.X+track.Width, "thumb at Max must not overhang the track end")
	assert.Equal(t, track.X+r, x0)

	// The grab area is taller than the 6px track so the thumb is easy to hit.
	assert.Equal(t, s.bounds.Height, s.trackHitBounds().Height)
}

func TestSlider_ValueAtXMapsAcrossTheTrack(t *testing.T) {
	s := NewLabeledSlider("s", "gain", 0, 100)
	s.SetPosition(0, 0)
	s.Layout()

	x0, x1 := s.trackSpan()
	assert.Equal(t, 0.0, s.valueAtX(x0))
	assert.Equal(t, 100.0, s.valueAtX(x1))
	assert.InDelta(t, 50.0, s.valueAtX((x0+x1)/2), 1.0)

	// Dragging past the ends clamps rather than running away.
	assert.Equal(t, 0.0, s.valueAtX(x0-500))
	assert.Equal(t, 100.0, s.valueAtX(x1+500))
}
