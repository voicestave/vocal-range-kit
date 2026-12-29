package vocalrange

import (
	"math"
	"testing"
)

func TestHzAndNoteRoundTrip(t *testing.T) {
	c4, err := ParseNote("C4")
	if err != nil || c4 != 60 {
		t.Fatalf("expected C4=60, got %d (err=%v)", c4, err)
	}
	hz := MidiToHz(60, DefaultA4Hz)
	if math.Abs(hz-261.6256) > 0.01 {
		t.Fatalf("expected C4 ~261.63 Hz, got %.4f", hz)
	}
	reading, err := HzToPitch(440.0, DefaultA4Hz)
	if err != nil || reading.Note != "A4" || reading.Cents != 0 {
		t.Fatalf("unexpected A4 reading: %+v (err=%v)", reading, err)
	}
}

func TestSpanAndClassification(t *testing.T) {
	low, _ := ParseNote("G2")
	high, _ := ParseNote("G4")
	span := ComputeSpan(low, high)
	if span.Semitones != 24 || span.Octaves != 2.0 {
		t.Fatalf("expected 24 semitones / 2.0 octaves, got %+v", span)
	}
	ranked := ClassifyVoiceType(low, high)
	if len(ranked) == 0 || ranked[0].Spec.ID != "baritone" {
		t.Fatalf("expected baritone top match for G2-G4, got %+v", ranked[0])
	}
}

func TestIntonationScore(t *testing.T) {
	if got := IntonationScore(0); got != 100 {
		t.Fatalf("expected 100 for 0 cents, got %d", got)
	}
	if got := IntonationScore(15); got != 90 {
		t.Fatalf("expected 90 for 15 cents, got %d", got)
	}
}
