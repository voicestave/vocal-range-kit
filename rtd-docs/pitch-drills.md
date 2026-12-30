# Browser-Local Web Audio Conditioning & Ear Drills

VoiceStave disables browser call-processing flags (`echoCancellation`, `noiseSuppression`, `autoGainControl`) so sustained vowels are not suppressed as background noise, applies a `55–2400 Hz` bandpass filter, and uses a 5-frame median + 3-frame octave-jump gate over McLeod Pitch Method (`pitchy`) frames.

## Related Acoustic & Timing Instruments

- **[Singing Pitch Accuracy Drill](https://voicestave.com/singing-pitch-accuracy-test)**: Hold steady pitch inside a ±15-cent corridor.
- **[Voice Frequency Analyzer](https://voicestave.com/voice-frequency-analyzer)**: Real-time fundamental Hz, nearest note, cent offset, and H1–H4 overtones.
- **[Rhythm Test Online](https://voicestave.com/rhythm-test)**: Lookahead-scheduled `AudioContext.currentTime` metronome and hidden-beat drift test.
