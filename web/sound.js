const TICK_HZ = 1900;
const TICK_PEAK = 0.25;
const TICK_SECONDS = 0.04;
const TICK_FADE = 0.004;
const SILENCE = 0.0001;
const FILE_GAIN = 0.8;
const SKID_SECONDS = 0.95;
const SKID_SQUEALS = [980, 1045, 1490];

export const RESULT_PRESETS = [
  { id: 'fanfarra', name: 'Fanfarra', type: 'triangle', gain: 0.25, notes: [[523.25, 0, 0.14], [659.25, 0.14, 0.14], [783.99, 0.28, 0.14], [1046.5, 0.42, 0.7]] },
  { id: 'sino', name: 'Sino', type: 'sine', gain: 0.3, notes: [[880, 0, 1.4], [1320, 0, 1], [1760, 0, 0.6]] },
  { id: 'tcharam', name: 'Tcharam', type: 'sawtooth', gain: 0.1, notes: [[392, 0, 0.18], [523.25, 0.18, 0.18], [659.25, 0.36, 0.18], [784, 0.54, 0.9], [1046.5, 0.54, 0.9]] },
];

let context = null;
let bus = null;
let level = 1;
const buffers = new Map();

export function setSoundLevel(value) {
  level = value;
  if (bus) bus.gain.value = value;
}

export function unlockSound() {
  if (!context) {
    const Audio = window.AudioContext || window.webkitAudioContext;
    if (!Audio) return;
    context = new Audio();
    bus = context.createGain();
    bus.gain.value = level;
    bus.connect(context.destination);
  }
  if (context.state === 'suspended') context.resume();
}

export function loadSound(file) {
  if (!context) return Promise.resolve(null);
  if (!buffers.has(file)) {
    const loading = fetch(`/api/sounds/${encodeURIComponent(file)}`)
      .then((response) => {
        if (!response.ok) throw new Error(String(response.status));
        return response.arrayBuffer();
      })
      .then((data) => context.decodeAudioData(data))
      .catch(() => {
        buffers.delete(file);
        return null;
      });
    buffers.set(file, loading);
  }
  return buffers.get(file);
}

function ready() {
  return context !== null && context.state === 'running' && level > 0;
}

export function playResultSound(choice) {
  if (!ready()) return;
  const preset = RESULT_PRESETS.find((item) => `preset:${item.id}` === choice);
  if (preset) {
    const base = context.currentTime;
    preset.notes.forEach(([hz, offset, seconds]) => {
      const start = base + offset;
      const oscillator = context.createOscillator();
      const gain = context.createGain();
      oscillator.type = preset.type;
      oscillator.frequency.setValueAtTime(hz, start);
      gain.gain.setValueAtTime(SILENCE, start);
      gain.gain.exponentialRampToValueAtTime(preset.gain, start + 0.02);
      gain.gain.exponentialRampToValueAtTime(SILENCE, start + seconds);
      oscillator.connect(gain);
      gain.connect(bus);
      oscillator.start(start);
      oscillator.stop(start + seconds);
    });
    return;
  }
  if (!choice.startsWith('file:')) return;
  loadSound(choice.slice(5)).then((buffer) => {
    if (!buffer || !ready()) return;
    const gain = context.createGain();
    const source = context.createBufferSource();
    gain.gain.value = FILE_GAIN;
    source.buffer = buffer;
    source.connect(gain);
    gain.connect(bus);
    source.start();
  });
}

function skidNoise() {
  const buffer = context.createBuffer(1, Math.ceil(context.sampleRate * SKID_SECONDS), context.sampleRate);
  const data = buffer.getChannelData(0);
  for (let i = 0; i < data.length; i += 1) data[i] = Math.random() * 2 - 1;
  const source = context.createBufferSource();
  source.buffer = buffer;
  return source;
}

function skidBand(from, to, q, peak, start) {
  const filter = context.createBiquadFilter();
  const gain = context.createGain();
  const end = start + SKID_SECONDS;
  filter.type = 'bandpass';
  filter.Q.value = q;
  filter.frequency.setValueAtTime(from, start);
  filter.frequency.exponentialRampToValueAtTime(to, end);
  gain.gain.setValueAtTime(SILENCE, start);
  gain.gain.exponentialRampToValueAtTime(peak, start + 0.03);
  gain.gain.setValueAtTime(peak, start + SKID_SECONDS * 0.8);
  gain.gain.exponentialRampToValueAtTime(SILENCE, end);
  filter.connect(gain);
  gain.connect(bus);
  return filter;
}

export function playSkid() {
  if (!ready()) return;
  const start = context.currentTime;
  const end = start + SKID_SECONDS;
  const noise = skidNoise();
  const wobble = context.createGain();
  const rubber = skidBand(2600, 1100, 0.8, 0.35, start);
  const squeal = skidBand(1700, 1000, 2.5, 0.3, start);
  wobble.gain.value = 260;
  noise.connect(rubber);
  noise.connect(wobble);
  SKID_SQUEALS.forEach((hz) => {
    const oscillator = context.createOscillator();
    oscillator.type = 'sawtooth';
    oscillator.frequency.setValueAtTime(hz * 1.15, start);
    oscillator.frequency.exponentialRampToValueAtTime(hz * 0.72, end);
    wobble.connect(oscillator.frequency);
    oscillator.connect(squeal);
    oscillator.start(start);
    oscillator.stop(end);
  });
  noise.start(start);
}

export function playTick() {
  if (!ready()) return;
  const peak = TICK_PEAK * level;
  const start = context.currentTime;
  const oscillator = context.createOscillator();
  const gain = context.createGain();
  oscillator.type = 'triangle';
  oscillator.frequency.setValueAtTime(TICK_HZ, start);
  oscillator.frequency.exponentialRampToValueAtTime(TICK_HZ / 2, start + TICK_SECONDS);
  gain.gain.setValueAtTime(peak, start);
  gain.gain.exponentialRampToValueAtTime(peak * TICK_FADE, start + TICK_SECONDS);
  oscillator.connect(gain);
  gain.connect(context.destination);
  oscillator.start(start);
  oscillator.stop(start + TICK_SECONDS);
}
