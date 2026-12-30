# VoiceStave Vocal Range & Acoustic Math Reference

`vocal-range-kit` is the zero-dependency MIT Go library, Node CLI, and stdio MCP server behind **[VoiceStave](https://voicestave.com/)** — a free, browser-local **[Vocal Range Test](https://voicestave.com/)** and musical ear-training suite that runs entirely in local Web Audio RAM with zero microphone uploads.

## Browser-Local Voice & Ear Tools

- **[VoiceStave Vocal Range Test](https://voicestave.com/)**: Live C2–C6 microphone pitch ladder (McLeod Pitch Method + octave-jump guard) with a silent piano fallback for dorms and studios.
- **[Rate My Singing Pitch Grader](https://voicestave.com/rate-my-singing)**: Guided melodic phrase matching scored 0–100 by median cent deviation.
- **[Perfect Pitch Test Online](https://voicestave.com/perfect-pitch-test)**: 10-round isolated harmonic piano note identification without reference anchors.
- **[Tone Deaf Test](https://voicestave.com/tone-deaf-test)**: 12-round micro-interval pitch discrimination down to quarter-tone steps.
- **[Voice Type Classifier](https://voicestave.com/voice-type-test)**: Overlap classification across Bass, Baritone, Tenor, Countertenor, Alto, Mezzo-Soprano, and Soprano.
- **[Vocal Range Calculator](https://voicestave.com/vocal-range-calculator)** & **[Famous Singer Vocal Ranges](https://voicestave.com/famous-singer-vocal-ranges)**: Manual note-to-octave math and 32 documented artist span benchmarks.

## Equal-Temperament Formula (`A4 = 440 Hz`)

```text
MIDI = 69 + 12 * log2(f / 440)
cents = 1200 * log2(f_measured / f_target)
```

```bash
go get github.com/voicestave/vocal-range-kit@v0.1.0
```
