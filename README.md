# vocal-range-kit

Zero-dependency, MIT-licensed **Go library, Node CLI, and stdio MCP server** for concert-pitch math (`A4 = 440 Hz`), vocal-range octave/semitone calculation, standard voice-type classification (Bass through Soprano with tessitura), and cent-deviation intonation scoring.

Built as the open-source acoustic math companion to **[VoiceStave](https://voicestave.com/)** — a free browser-native vocal range and ear-training suite powered by the Web Audio API with zero microphone uploads.

## Live Browser Tools on VoiceStave

- **[Vocal Range Test (Mic & Piano)](https://voicestave.com/)** — Find your lowest and highest comfortable notes from C2 to C6.
- **[Rate My Singing](https://voicestave.com/rate-my-singing)** — Guided melodic phrases with 0–100 cent-accuracy scoring.
- **[Perfect Pitch Test](https://voicestave.com/perfect-pitch-test)** — 10-round isolated piano note identification.
- **[Tone Deaf Test](https://voicestave.com/tone-deaf-test)** — 12 micro-interval pitch discrimination pairs down to a quarter-tone.
- **[Voice Type Test](https://voicestave.com/voice-type-test)** — Classify Bass, Baritone, Tenor, Countertenor, Alto, Mezzo-Soprano, or Soprano with tessitura.
- **[Speaking Voice Pitch Test](https://voicestave.com/voice-pitch-test)** — Measure habitual speaking Hz (mean, min, max).
- **[Rhythm Test](https://voicestave.com/rhythm-test)** — Metronome tap & hidden-beat timing accuracy in milliseconds.
- **[Singing Pitch Accuracy Drill](https://voicestave.com/singing-pitch-accuracy-test)** — Hold steady vowels inside a ±15-cent corridor.
- **[Voice Age & Resonance Profile](https://voicestave.com/voice-age-test)** — Explore speaking pitch and harmonic brightness references.
- **[Voice Frequency Analyzer](https://voicestave.com/voice-frequency-analyzer)** — Inspect live fundamental Hz, note, cents, and H1–H4 overtones.
- **[Vocal Range Calculator](https://voicestave.com/vocal-range-calculator)** — Mic-free note range, semitone, and octave calculator.
- **[Famous Singer Vocal Ranges](https://voicestave.com/famous-singer-vocal-ranges)** — Compare your span against 32 documented singers.

## Go Usage

```bash
go get github.com/voicestave/vocal-range-kit@v0.1.0
```

```go
package main

import (
	"fmt"
	vocalrange "github.com/voicestave/vocal-range-kit"
)

func main() {
	low, _ := vocalrange.ParseNote("G2")
	high, _ := vocalrange.ParseNote("G4")
	span := vocalrange.ComputeSpan(low, high)
	ranked := vocalrange.ClassifyVoiceType(low, high)
	fmt.Printf("%s–%s (%d semitones / %.2f octaves) -> %s (%d%% overlap)\n",
		span.LowNote, span.HighNote, span.Semitones, span.Octaves,
		ranked[0].Spec.Name, ranked[0].OverlapPercent)
}
```

## Node CLI & MCP Server

```bash
# Analyze a vocal span
node bin/cli.mjs range E2 G4

# Convert Hz to nearest note and cent offset
node bin/cli.mjs hz 261.63

# List all 7 voice-type boundaries
node bin/cli.mjs types

# Run stdio MCP server (analyze_vocal_range, hz_to_note, list_voice_types)
node mcp-server.mjs
```

## Documentation & Package Mirrors

- Static Reference Docs: [voicestave.github.io/vocal-range-kit](https://voicestave.github.io/vocal-range-kit/)
- Go Package Documentation: [pkg.go.dev/github.com/voicestave/vocal-range-kit](https://pkg.go.dev/github.com/voicestave/vocal-range-kit)
- Package Security Mirror: [socket.dev/go/package/github.com/voicestave/vocal-range-kit](https://socket.dev/go/package/github.com/voicestave/vocal-range-kit)

- Technical Reference Note: [Vocal Range & Concert Pitch Reference (Telegraph)](https://telegra.ph/Vocal-Range-Classification-Concert-Pitch-Math--Voice-Type-Tessitura-Reference-12-29)

## License

MIT © 2026 [VoiceStave](https://voicestave.com/) (`support@voicestave.com`)

## Documentation & Live Mirrors

- **Read the Docs**: https://vocal-range-kit.readthedocs.io/en/latest/
- **Vocal Acoustics Notes (Blogger)**: https://voicestave-notes.blogspot.com/2026/12/tessitura-vs-extreme-vocal-range-how.html
- **Web Audio Autocorrelation Notes (Mataroa)**: https://voicestave.mataroa.blog/blog/measuring-vocal-range-accurately-in-the-browser-with-web-audio-autocorrelation/
- **Glama MCP Directory**: https://glama.ai/mcp/servers/voicestave/vocal-range-kit
- **WebsiteLaunches Profile**: https://websitelaunches.com/site/voicestave.com
