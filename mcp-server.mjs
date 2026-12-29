#!/usr/bin/env node
// Minimal zero-dependency stdio JSON-RPC 2.0 MCP server for VoiceStave vocal-range-kit.
import readline from 'node:readline';
import { analyzeRange, hzToPitch, VOICE_TYPES } from './bin/cli.mjs';

const TOOLS = [
  {
    name: 'analyze_vocal_range',
    description: 'Calculate vocal span (semitones, octaves, Hz) and classify standard voice type from low and high notes.',
    inputSchema: {
      type: 'object',
      properties: {
        lowNote: { type: 'string', description: 'Lowest comfortable singing note (e.g. E2, G2, C4)' },
        highNote: { type: 'string', description: 'Highest comfortable singing note (e.g. G4, C5, A5)' },
      },
      required: ['lowNote', 'highNote'],
    },
  },
  {
    name: 'hz_to_note',
    description: 'Convert a fundamental frequency in Hz to scientific pitch notation (A4 = 440 Hz) and cent deviation.',
    inputSchema: {
      type: 'object',
      properties: {
        hz: { type: 'number', description: 'Fundamental frequency in Hz (e.g. 261.63)' },
        a4: { type: 'number', description: 'Optional concert A4 reference in Hz (default 440)' },
      },
      required: ['hz'],
    },
  },
  {
    name: 'list_voice_types',
    description: 'Return standard vocal classification boundaries and tessitura ranges (Bass through Soprano).',
    inputSchema: { type: 'object', properties: {} },
  },
];

function respond(id, result) {
  process.stdout.write(`${JSON.stringify({ jsonrpc: '2.0', id, result })}\n`);
}

function respondError(id, code, message) {
  process.stdout.write(`${JSON.stringify({ jsonrpc: '2.0', id, error: { code, message } })}\n`);
}

const rl = readline.createInterface({ input: process.stdin, crlfDelay: Number.POSITIVE_INFINITY });
rl.on('line', (line) => {
  if (!line.trim()) return;
  let req;
  try {
    req = JSON.parse(line);
  } catch {
    return;
  }
  const { id, method, params } = req;
  if (method === 'initialize') {
    respond(id, {
      protocolVersion: '2024-11-05',
      capabilities: { tools: {} },
      serverInfo: { name: 'voicestave-vocal-range-kit', version: '0.1.0' },
    });
  } else if (method === 'tools/list') {
    respond(id, { tools: TOOLS });
  } else if (method === 'tools/call') {
    try {
      const name = params?.name;
      const args = params?.arguments ?? {};
      let data;
      if (name === 'analyze_vocal_range') data = analyzeRange(args.lowNote, args.highNote);
      else if (name === 'hz_to_note') data = hzToPitch(Number(args.hz), args.a4 ? Number(args.a4) : 440);
      else if (name === 'list_voice_types') data = { voiceTypes: VOICE_TYPES, referenceUrl: 'https://voicestave.com/voice-type-test' };
      else return respondError(id, -32601, `Unknown tool: ${name}`);
      respond(id, { content: [{ type: 'text', text: JSON.stringify(data, null, 2) }] });
    } catch (err) {
      respondError(id, -32602, err?.message || String(err));
    }
  } else if (id !== undefined) {
    respondError(id, -32601, `Method not found: ${method}`);
  }
});
