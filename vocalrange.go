package vocalrange

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// DefaultA4Hz is standard concert pitch in equal temperament.
const DefaultA4Hz = 440.0

var noteNames = [12]string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}

// PitchReading describes a frequency mapped to equal-temperament MIDI and cents.
type PitchReading struct {
	Hz        float64 `json:"hz"`
	MIDI      int     `json:"midi"`
	ExactMIDI float64 `json:"exactMidi"`
	Note      string  `json:"note"`
	Cents     int     `json:"cents"`
}

// RangeSpan summarizes the acoustic span between a low and high MIDI note.
type RangeSpan struct {
	LowMIDI   int     `json:"lowMidi"`
	HighMIDI  int     `json:"highMidi"`
	LowNote   string  `json:"lowNote"`
	HighNote  string  `json:"highNote"`
	LowHz     float64 `json:"lowHz"`
	HighHz    float64 `json:"highHz"`
	Semitones int     `json:"semitones"`
	Octaves   float64 `json:"octaves"`
}

// VoiceTypeSpec defines standard vocal classification bounds and tessitura.
type VoiceTypeSpec struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	LowMIDI          int    `json:"lowMidi"`
	HighMIDI         int    `json:"highMidi"`
	TessituraLowMIDI int    `json:"tessituraLowMidi"`
	TessituraHighMIDI int   `json:"tessituraHighMidi"`
	LowNote          string `json:"lowNote"`
	HighNote         string `json:"highNote"`
	TessituraLabel   string `json:"tessituraLabel"`
}

// VoiceTypeScore reports overlap coverage against a single voice classification.
type VoiceTypeScore struct {
	Spec           VoiceTypeSpec `json:"spec"`
	OverlapPercent int           `json:"overlapPercent"`
	Score          float64       `json:"score"`
}

// StandardVoiceTypes lists the seven standard voice classifications used by VoiceStave.
func StandardVoiceTypes() []VoiceTypeSpec {
	return []VoiceTypeSpec{
		{ID: "bass", Name: "Bass", LowMIDI: 40, HighMIDI: 64, TessituraLowMIDI: 43, TessituraHighMIDI: 59, LowNote: "E2", HighNote: "E4", TessituraLabel: "G2-B3"},
		{ID: "baritone", Name: "Baritone", LowMIDI: 43, HighMIDI: 67, TessituraLowMIDI: 47, TessituraHighMIDI: 62, LowNote: "G2", HighNote: "G4", TessituraLabel: "B2-D4"},
		{ID: "tenor", Name: "Tenor", LowMIDI: 48, HighMIDI: 72, TessituraLowMIDI: 52, TessituraHighMIDI: 67, LowNote: "C3", HighNote: "C5", TessituraLabel: "E3-G4"},
		{ID: "countertenor", Name: "Countertenor", LowMIDI: 55, HighMIDI: 76, TessituraLowMIDI: 59, TessituraHighMIDI: 72, LowNote: "G3", HighNote: "E5", TessituraLabel: "B3-C5"},
		{ID: "alto", Name: "Alto", LowMIDI: 53, HighMIDI: 77, TessituraLowMIDI: 57, TessituraHighMIDI: 72, LowNote: "F3", HighNote: "F5", TessituraLabel: "A3-C5"},
		{ID: "mezzo-soprano", Name: "Mezzo-Soprano", LowMIDI: 57, HighMIDI: 81, TessituraLowMIDI: 60, TessituraHighMIDI: 76, LowNote: "A3", HighNote: "A5", TessituraLabel: "C4-E5"},
		{ID: "soprano", Name: "Soprano", LowMIDI: 60, HighMIDI: 84, TessituraLowMIDI: 64, TessituraHighMIDI: 79, LowNote: "C4", HighNote: "C6", TessituraLabel: "E4-G5"},
	}
}

// MidiToHz converts an equal-temperament MIDI note number to frequency in Hz.
func MidiToHz(midi float64, a4 float64) float64 {
	if a4 <= 0 {
		a4 = DefaultA4Hz
	}
	return a4 * math.Pow(2, (midi-69.0)/12.0)
}

// MidiToNoteName formats an integer MIDI number in scientific pitch notation (e.g. 60 -> "C4").
func MidiToNoteName(midi int) string {
	idx := ((midi % 12) + 12) % 12
	octave := int(math.Floor(float64(midi)/12.0)) - 1
	return fmt.Sprintf("%s%d", noteNames[idx], octave)
}

// ParseNote parses scientific pitch notation (such as "E2", "F#3", "Bb4") into a MIDI note number.
func ParseNote(input string) (int, error) {
	s := strings.TrimSpace(input)
	if len(s) < 2 {
		return 0, fmt.Errorf("invalid note %q", input)
	}
	letter := strings.ToUpper(s[:1])
	baseMap := map[string]int{"C": 0, "D": 2, "E": 4, "F": 5, "G": 7, "A": 9, "B": 11}
	semi, ok := baseMap[letter]
	if !ok {
		return 0, fmt.Errorf("invalid pitch class in %q", input)
	}
	rest := s[1:]
	if strings.HasPrefix(rest, "#") {
		semi++
		rest = rest[1:]
	} else if strings.HasPrefix(rest, "b") || strings.HasPrefix(rest, "B") {
		semi--
		rest = rest[1:]
	}
	octave, err := strconv.Atoi(rest)
	if err != nil {
		return 0, fmt.Errorf("invalid octave in %q: %w", input, err)
	}
	return (octave+1)*12 + semi, nil
}

// HzToPitch maps a positive fundamental frequency in Hz to the nearest note and cent offset.
func HzToPitch(hz float64, a4 float64) (PitchReading, error) {
	if hz <= 0 || math.IsNaN(hz) || math.IsInf(hz, 0) {
		return PitchReading{}, errors.New("frequency must be a positive finite number")
	}
	if a4 <= 0 {
		a4 = DefaultA4Hz
	}
	exact := 69.0 + 12.0*math.Log2(hz/a4)
	midi := int(math.Round(exact))
	cents := int(math.Round((exact - float64(midi)) * 100.0))
	return PitchReading{
		Hz:        math.Round(hz*100) / 100,
		MIDI:      midi,
		ExactMIDI: math.Round(exact*1000) / 1000,
		Note:      MidiToNoteName(midi),
		Cents:     cents,
	}, nil
}

// ComputeSpan returns semitones, octave span, and boundary frequencies for two MIDI notes.
func ComputeSpan(lowMIDI, highMIDI int) RangeSpan {
	if highMIDI < lowMIDI {
		lowMIDI, highMIDI = highMIDI, lowMIDI
	}
	semitones := highMIDI - lowMIDI
	octaves := math.Round((float64(semitones)/12.0)*100) / 100
	return RangeSpan{
		LowMIDI:   lowMIDI,
		HighMIDI:  highMIDI,
		LowNote:   MidiToNoteName(lowMIDI),
		HighNote:  MidiToNoteName(highMIDI),
		LowHz:     math.Round(MidiToHz(float64(lowMIDI), DefaultA4Hz)*100) / 100,
		HighHz:    math.Round(MidiToHz(float64(highMIDI), DefaultA4Hz)*100) / 100,
		Semitones: semitones,
		Octaves:   octaves,
	}
}

// RangeOverlapPercent computes the percentage of target [targetLow, targetHigh] covered by [userLow, userHigh].
func RangeOverlapPercent(userLow, userHigh, targetLow, targetHigh int) int {
	if userHigh < userLow {
		userLow, userHigh = userHigh, userLow
	}
	if targetHigh <= targetLow {
		return 0
	}
	lo := userLow
	if targetLow > lo {
		lo = targetLow
	}
	hi := userHigh
	if targetHigh < hi {
		hi = targetHigh
	}
	if hi <= lo {
		return 0
	}
	return int(math.Round(float64(hi-lo) / float64(targetHigh-targetLow) * 100.0))
}

// ClassifyVoiceType ranks standard voice types by range overlap and midpoint proximity.
func ClassifyVoiceType(lowMIDI, highMIDI int) []VoiceTypeScore {
	if highMIDI < lowMIDI {
		lowMIDI, highMIDI = highMIDI, lowMIDI
	}
	userMid := float64(lowMIDI+highMIDI) / 2.0
	specs := StandardVoiceTypes()
	results := make([]VoiceTypeScore, 0, len(specs))
	for _, spec := range specs {
		overlap := RangeOverlapPercent(lowMIDI, highMIDI, spec.LowMIDI, spec.HighMIDI)
		specMid := float64(spec.LowMIDI+spec.HighMIDI) / 2.0
		dist := math.Abs(userMid - specMid)
		proximity := math.Max(0, 100.0-dist*6.5)
		score := math.Round((float64(overlap)*0.65+proximity*0.35)*10) / 10
		results = append(results, VoiceTypeScore{
			Spec:           spec,
			OverlapPercent: overlap,
			Score:          score,
		})
	}
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})
	return results
}

// IntonationScore converts mean absolute cent error into a 0-100 vocal pitch accuracy score.
// Error <= 15 cents scores 90-100; error >= 100 cents floors at 0.
func IntonationScore(meanAbsCents float64) int {
	if meanAbsCents <= 0 {
		return 100
	}
	if meanAbsCents >= 100 {
		return 0
	}
	if meanAbsCents <= 15 {
		return int(math.Round(100.0 - (meanAbsCents/15.0)*10.0))
	}
	return int(math.Round(90.0 * (1.0 - (meanAbsCents-15.0)/85.0)))
}
