#!/usr/bin/env node
// VoiceStave Vocal Range Kit CLI (zero external dependencies)
// Usage:
//   node bin/cli.mjs range E2 G4
//   node bin/cli.mjs hz 261.63
//   node bin/cli.mjs types

const NOTE_NAMES = ['C', 'C#', 'D', 'D#', 'E', 'F', 'F#', 'G', 'G#', 'A', 'A#', 'B'];
const BASE_MAP = { C: 0, D: 2, E: 4, F: 5, G: 7, A: 9, B: 11 };

export const VOICE_TYPES = [
  { id: 'bass', name: 'Bass', lowMidi: 40, highMidi: 64, lowNote: 'E2', highNote: 'E4', tessitura: 'G2–B3' },
  { id: 'baritone', name: 'Baritone', lowMidi: 43, highMidi: 67, lowNote: 'G2', highNote: 'G4', tessitura: 'B2–D4' },
  { id: 'tenor', name: 'Tenor', lowMidi: 48, highMidi: 72, lowNote: 'C3', highNote: 'C5', tessitura: 'E3–G4' },
  { id: 'countertenor', name: 'Countertenor', lowMidi: 55, highMidi: 76, lowNote: 'G3', highNote: 'E5', tessitura: 'B3–C5' },
  { id: 'alto', name: 'Alto', lowMidi: 53, highMidi: 77, lowNote: 'F3', highNote: 'F5', tessitura: 'A3–C5' },
  { id: 'mezzo-soprano', name: 'Mezzo-Soprano', lowMidi: 57, highMidi: 81, lowNote: 'A3', highNote: 'A5', tessitura: 'C4–E5' },
  { id: 'soprano', name: 'Soprano', lowMidi: 60, highMidi: 84, lowNote: 'C4', highNote: 'C6', tessitura: 'E4–G5' },
];

export function midiToHz(midi, a4 = 440) {
  return Number((a4 * 2 ** ((midi - 69) / 12)).toFixed(2));
}

export function midiToNote(midi) {
  const r = Math.round(midi);
  const idx = ((r % 12) + 12) % 12;
  const oct = Math.floor(r / 12) - 1;
  return `${NOTE_NAMES[idx]}${oct}`;
}

export function parseNote(input) {
  const m = String(input ?? '').trim().match(/^([A-Ga-g])([#b]?)(-?\d+)$/);
  if (!m) throw new Error(`Invalid note: ${input}`);
  let semi = BASE_MAP[m[1].toUpperCase()];
  if (m[2] === '#') semi += 1;
  if (m[2] === 'b') semi -= 1;
  const oct = Number.parseInt(m[3], 10);
  return (oct + 1) * 12 + semi;
}

export function hzToPitch(hz, a4 = 440) {
  if (!Number.isFinite(hz) || hz <= 0) throw new Error('Frequency must be positive');
  const exactMidi = 69 + 12 * Math.log2(hz / a4);
  const midi = Math.round(exactMidi);
  const cents = Math.round((exactMidi - midi) * 100);
  return { hz: Number(hz.toFixed(2)), midi, note: midiToNote(midi), cents };
}

export function analyzeRange(lowNote, highNote) {
  let lo = parseNote(lowNote);
  let hi = parseNote(highNote);
  if (hi < lo) [lo, hi] = [hi, lo];
  const semitones = hi - lo;
  const octaves = Number((semitones / 12).toFixed(2));
  const userMid = (lo + hi) / 2;
  const ranked = VOICE_TYPES.map((vt) => {
    const oLo = Math.max(lo, vt.lowMidi);
    const oHi = Math.min(hi, vt.highMidi);
    const overlapPercent = oHi > oLo ? Math.round(((oHi - oLo) / (vt.highMidi - vt.lowMidi)) * 100) : 0;
    const dist = Math.abs(userMid - (vt.lowMidi + vt.highMidi) / 2);
    const proximity = Math.max(0, 100 - dist * 6.5);
    return {
      voiceType: vt.name,
      range: `${vt.lowNote}–${vt.highNote}`,
      tessitura: vt.tessitura,
      overlapPercent,
      score: Number((overlapPercent * 0.65 + proximity * 0.35).toFixed(1)),
    };
  }).sort((a, b) => b.score - a.score);
  return {
    lowNote: midiToNote(lo),
    highNote: midiToNote(hi),
    lowHz: midiToHz(lo),
    highHz: midiToHz(hi),
    semitones,
    octaves,
    primaryVoiceType: ranked[0],
    ranked,
    interactiveTestUrl: 'https://voicestave.com/',
  };
}

if (import.meta.url === `file://${process.argv[1]}`) {
  const [cmd, arg1, arg2] = process.argv.slice(2);
  if (cmd === 'range' && arg1 && arg2) {
    console.log(JSON.stringify(analyzeRange(arg1, arg2), null, 2));
  } else if (cmd === 'hz' && arg1) {
    console.log(JSON.stringify(hzToPitch(Number(arg1)), null, 2));
  } else if (cmd === 'types') {
    console.log(JSON.stringify(VOICE_TYPES, null, 2));
  } else {
    console.error('Usage: vocal-range-kit <range LOW HIGH | hz FREQ | types>');
    process.exit(1);
  }
}
