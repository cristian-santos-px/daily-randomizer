import { MESSAGES, DEFAULT_RESULT_SOUND, parseSound, soundLevel, setVolume, toggleMute, soundChoices, parseResultSound, uploadSound, Wheel, pointerAngle, sendDraw, confettiAlive, confettiAlpha, pinAngles, backingSize, sectorColors, labelColor, mixColor, PALETTE, GRADIENT_INNER_BLACK, GRADIENT_OUTER_WHITE } from './logic.js';
import { createSmoke } from './smoke.js';
import { unlockSound, playTick, playSkid, setSoundLevel, playResultSound, loadSound, RESULT_PRESETS } from './sound.js';

const wheel = new Wheel();
const canvas = document.getElementById('wheel');
const ctx = canvas.getContext('2d');
const drawButton = document.getElementById('draw');
const notice = document.getElementById('notice');
const historyMessage = document.getElementById('history-message');
const historyList = document.getElementById('history-list');
const overlay = document.getElementById('overlay');
const overlayName = document.getElementById('overlay-name');
const overlayMessage = document.getElementById('overlay-message');
const confettiCanvas = document.getElementById('confetti');
const muteButton = document.getElementById('mute');
const volumeSlider = document.getElementById('volume');
const resultSelect = document.getElementById('result-sound');
const soundFile = document.getElementById('sound-file');
const soundStatus = document.getElementById('sound-status');

const RAD = Math.PI / 180;
const SIZE = 560;
const C = SIZE / 2;
const RIM = 270;
const R = 244;
const BULBS = 28;
const FACE = R + 8;
const BLUR_PASSES = 5;
const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
const faceCopy = document.createElement('canvas');
const smoke = createSmoke(document.getElementById('smoke'));

function fitCanvas() {
  const pixels = backingSize(SIZE, window.devicePixelRatio);
  if (canvas.width !== pixels) {
    canvas.width = pixels;
    canvas.height = pixels;
  }
  const scale = pixels / SIZE;
  ctx.setTransform(scale, 0, 0, scale, 0, 0);
}

function sectorPath(sector, angle) {
  const start = -Math.PI / 2 + (angle + sector.start) * RAD;
  const end = -Math.PI / 2 + (angle + sector.end) * RAD;
  ctx.beginPath();
  ctx.moveTo(0, 0);
  ctx.arc(0, 0, R, start, end);
  ctx.closePath();
}

function drawRim(phase, now) {
  const body = ctx.createLinearGradient(-RIM, -RIM, RIM, RIM);
  body.addColorStop(0, '#4b3a9a');
  body.addColorStop(1, '#14153a');
  ctx.save();
  ctx.shadowColor = 'rgba(0, 0, 0, 0.55)';
  ctx.shadowBlur = 32;
  ctx.shadowOffsetY = 12;
  ctx.beginPath();
  ctx.arc(0, 0, RIM, 0, Math.PI * 2);
  ctx.fillStyle = body;
  ctx.fill();
  ctx.restore();
  const gold = ctx.createLinearGradient(-RIM, -RIM, RIM, RIM);
  gold.addColorStop(0, '#fff1b8');
  gold.addColorStop(0.5, '#ffb703');
  gold.addColorStop(1, '#c77700');
  ctx.beginPath();
  ctx.arc(0, 0, RIM - 2, 0, Math.PI * 2);
  ctx.strokeStyle = gold;
  ctx.lineWidth = 4;
  ctx.stroke();
  ctx.beginPath();
  ctx.arc(0, 0, R + 3, 0, Math.PI * 2);
  ctx.strokeStyle = 'rgba(0, 0, 0, 0.55)';
  ctx.lineWidth = 3;
  ctx.stroke();
  for (let i = 0; i < BULBS; i += 1) {
    const theta = (i / BULBS) * Math.PI * 2 - Math.PI / 2;
    let lit = 0.35 + 0.25 * Math.sin(now / 600 + i * 0.5);
    if (phase === 'girando') lit = 0.5 + 0.5 * Math.sin(now / 70 - i * 0.6);
    if (phase === 'celebrando') lit = 0.6 + 0.4 * Math.sin(now / 120 + (i % 2) * Math.PI);
    if (reduceMotion) lit = 0.5;
    ctx.save();
    ctx.shadowColor = '#ffd166';
    ctx.shadowBlur = 4 + 12 * lit;
    ctx.beginPath();
    ctx.arc(((RIM + R) / 2 + 1) * Math.cos(theta), ((RIM + R) / 2 + 1) * Math.sin(theta), 4.6, 0, Math.PI * 2);
    ctx.fillStyle = `rgba(255, ${190 + Math.round(55 * lit)}, ${90 + Math.round(70 * lit)}, ${0.35 + 0.65 * lit})`;
    ctx.fill();
    ctx.restore();
  }
}

function drawSectors(view, now) {
  const colors = sectorColors(view.sectors.length);
  if (view.sectors.length === 0) {
    ctx.beginPath();
    ctx.arc(0, 0, R, 0, Math.PI * 2);
    ctx.fillStyle = '#242850';
    ctx.fill();
  }
  view.sectors.forEach((sector, index) => {
    const color = colors[index];
    const fill = ctx.createRadialGradient(0, 0, R * 0.1, 0, 0, R);
    fill.addColorStop(0, mixColor(color, '#000000', GRADIENT_INNER_BLACK));
    fill.addColorStop(0.55, color);
    fill.addColorStop(1, mixColor(color, '#ffffff', GRADIENT_OUTER_WHITE));
    sectorPath(sector, view.angle);
    ctx.fillStyle = fill;
    ctx.fill();
    ctx.strokeStyle = 'rgba(255, 255, 255, 0.55)';
    ctx.lineWidth = 2;
    ctx.stroke();
    ctx.save();
    ctx.rotate(-Math.PI / 2 + (view.angle + (sector.start + sector.end) / 2) * RAD);
    ctx.fillStyle = labelColor(color);
    ctx.font = '800 22px system-ui, sans-serif';
    ctx.textAlign = 'right';
    ctx.textBaseline = 'middle';
    ctx.fillText(sector.name, R - 26, 0, R * 0.66);
    ctx.restore();
  });
  if (view.winnerId === null) return;
  view.sectors.forEach((sector) => {
    if (sector.id === view.winnerId) return;
    sectorPath(sector, view.angle);
    ctx.fillStyle = 'rgba(8, 9, 24, 0.55)';
    ctx.fill();
  });
  const winner = view.sectors.find((sector) => sector.id === view.winnerId);
  if (!winner) return;
  ctx.save();
  ctx.shadowColor = '#ffd166';
  ctx.shadowBlur = 22 + (reduceMotion ? 0 : 10 * Math.sin(now / 160));
  sectorPath(winner, view.angle);
  ctx.strokeStyle = '#ffe08a';
  ctx.lineWidth = 5;
  ctx.stroke();
  ctx.restore();
}

function drawPins(view) {
  pinAngles(view.sectors).forEach((pin) => {
    const theta = (view.angle + pin) * RAD;
    const onScreen = (((view.angle + pin) % 360) + 360) % 360;
    const glow = Math.max(0, 1 - Math.min(onScreen, 360 - onScreen) / 9);
    const x = R * Math.sin(theta);
    const y = -R * Math.cos(theta);
    const radius = 7 * (1 + 0.35 * glow);
    const body = ctx.createRadialGradient(x - 2, y - 2, 1, x, y, radius);
    body.addColorStop(0, '#ffffff');
    body.addColorStop(0.6, glow > 0.1 ? '#ffe08a' : '#ffd166');
    body.addColorStop(1, '#c77700');
    ctx.save();
    if (glow > 0) {
      ctx.shadowColor = '#fff1b8';
      ctx.shadowBlur = 24 * glow;
    }
    ctx.beginPath();
    ctx.arc(x, y, radius, 0, Math.PI * 2);
    ctx.fillStyle = body;
    ctx.fill();
    ctx.restore();
    ctx.beginPath();
    ctx.arc(x, y, radius, 0, Math.PI * 2);
    ctx.strokeStyle = 'rgba(80, 45, 0, 0.7)';
    ctx.lineWidth = 1.5;
    ctx.stroke();
  });
}

function blurFace(arc) {
  if (arc === 0) return;
  faceCopy.width = canvas.width;
  faceCopy.height = canvas.height;
  const copy = faceCopy.getContext('2d');
  ctx.save();
  ctx.beginPath();
  ctx.arc(0, 0, FACE, 0, Math.PI * 2);
  ctx.clip();
  ctx.globalAlpha = 0.5;
  for (let pass = 1; pass <= BLUR_PASSES; pass += 1) {
    copy.drawImage(canvas, 0, 0);
    ctx.save();
    ctx.rotate((-arc * RAD) / 2 ** pass);
    ctx.drawImage(faceCopy, -C, -C, SIZE, SIZE);
    ctx.restore();
  }
  ctx.restore();
}

function drawHub() {
  const ring = ctx.createLinearGradient(-30, -30, 30, 30);
  ring.addColorStop(0, '#fff1b8');
  ring.addColorStop(1, '#c77700');
  ctx.beginPath();
  ctx.arc(0, 0, 30, 0, Math.PI * 2);
  ctx.fillStyle = ring;
  ctx.fill();
  ctx.beginPath();
  ctx.arc(0, 0, 23, 0, Math.PI * 2);
  ctx.fillStyle = '#14153a';
  ctx.fill();
  ctx.beginPath();
  ctx.arc(0, 0, 7, 0, Math.PI * 2);
  ctx.fillStyle = '#ffd166';
  ctx.fill();
}

function drawArrow(arrow) {
  ctx.save();
  ctx.translate(C, 6);
  ctx.rotate(-arrow * RAD);
  ctx.shadowColor = 'rgba(0, 0, 0, 0.55)';
  ctx.shadowBlur = 10;
  ctx.shadowOffsetY = 4;
  const body = ctx.createLinearGradient(0, 0, 0, 38);
  body.addColorStop(0, '#fff6d6');
  body.addColorStop(0.5, '#ffd166');
  body.addColorStop(1, '#ff9f1c');
  ctx.beginPath();
  ctx.moveTo(-17, 0);
  ctx.lineTo(17, 0);
  ctx.lineTo(0, 38);
  ctx.closePath();
  ctx.fillStyle = body;
  ctx.fill();
  ctx.shadowColor = 'transparent';
  ctx.strokeStyle = '#6b3f00';
  ctx.lineWidth = 2;
  ctx.stroke();
  ctx.beginPath();
  ctx.arc(0, 0, 7, 0, Math.PI * 2);
  ctx.fillStyle = '#ffd166';
  ctx.fill();
  ctx.stroke();
  ctx.restore();
}

function drawWheel(view, now) {
  fitCanvas();
  ctx.clearRect(0, 0, SIZE, SIZE);
  ctx.save();
  ctx.translate(C, C);
  drawRim(view.phase, now);
  drawSectors(view, now);
  drawPins(view);
  blurFace(view.blur);
  drawHub();
  ctx.restore();
  drawArrow(view.arrow);
}

let lastHistory = '';
let lastFirstId = null;

function renderHistory(history) {
  const key = JSON.stringify(history);
  if (key === lastHistory) return;
  lastHistory = key;
  historyMessage.textContent = history.message || '';
  const firstId = history.rows.length > 0 ? history.rows[0].id : null;
  const isNew = lastFirstId !== null && firstId !== null && firstId !== lastFirstId;
  lastFirstId = firstId === null ? lastFirstId : firstId;
  historyList.replaceChildren(
    ...history.rows.map((row, index) => {
      const item = document.createElement('li');
      if (index === 0 && isNew) item.className = 'fresh';
      const when = document.createElement('span');
      when.className = 'when';
      when.textContent = row.when;
      item.append(row.name, when);
      return item;
    }),
  );
}

function renderPanels(view) {
  drawButton.disabled = view.drawDisabled;
  notice.textContent = view.notice || '';
  renderHistory(view.history);
  overlay.hidden = view.overlay === null;
  if (view.overlay) {
    overlayName.textContent = view.overlay.name;
    overlayMessage.textContent = view.overlay.message;
  }
}

let confettiRun = 0;

function startConfetti(durationMs) {
  if (reduceMotion) return;
  confettiRun += 1;
  const run = confettiRun;
  const cctx = confettiCanvas.getContext('2d');
  const w = window.innerWidth;
  const h = window.innerHeight;
  confettiCanvas.width = backingSize(w, window.devicePixelRatio);
  confettiCanvas.height = backingSize(h, window.devicePixelRatio);
  const scale = confettiCanvas.width / w;
  const colors = [...PALETTE, '#ffffff', '#ffd166'];
  const shapes = ['rect', 'circle', 'ribbon'];
  const pieces = [];
  const spawn = (x, y, vx, vy) => {
    pieces.push({ x, y, vx, vy, size: 7 + Math.random() * 9, spin: Math.random() * 6, spinSpeed: (Math.random() - 0.5) * 0.4, wobble: Math.random() * 6, shape: shapes[Math.floor(Math.random() * shapes.length)], color: colors[Math.floor(Math.random() * colors.length)] });
  };
  for (let i = 0; i < 90; i += 1) {
    spawn(0, h, 5 + Math.random() * 10, -(14 + Math.random() * 12));
    spawn(w, h, -(5 + Math.random() * 10), -(14 + Math.random() * 12));
  }
  const startedAt = performance.now();
  let last = startedAt;
  function step(now) {
    if (run !== confettiRun) return;
    const elapsed = now - startedAt;
    if (!confettiAlive(elapsed, durationMs)) {
      cctx.setTransform(1, 0, 0, 1, 0, 0);
      cctx.clearRect(0, 0, confettiCanvas.width, confettiCanvas.height);
      return;
    }
    const dt = Math.min((now - last) / 16.67, 3);
    last = now;
    if (elapsed < 1800) {
      for (let i = 0; i < 3; i += 1) spawn(Math.random() * w, -10, (Math.random() - 0.5) * 3, 2 + Math.random() * 3);
    }
    cctx.setTransform(scale, 0, 0, scale, 0, 0);
    cctx.clearRect(0, 0, w, h);
    cctx.globalAlpha = confettiAlpha(elapsed, durationMs);
    pieces.forEach((p) => {
      p.vy += 0.32 * dt;
      p.vx *= 0.995 ** dt;
      p.x += p.vx * dt + Math.sin(p.wobble) * 0.6;
      p.y += p.vy * dt;
      p.spin += p.spinSpeed * dt;
      p.wobble += 0.1 * dt;
      cctx.save();
      cctx.translate(p.x, p.y);
      cctx.rotate(p.spin);
      cctx.fillStyle = p.color;
      cctx.strokeStyle = p.color;
      if (p.shape === 'rect') {
        cctx.fillRect(-p.size / 2, -p.size / 4, p.size, p.size / 2);
      } else if (p.shape === 'circle') {
        cctx.beginPath();
        cctx.arc(0, 0, p.size / 3, 0, Math.PI * 2);
        cctx.fill();
      } else {
        cctx.lineWidth = 3;
        cctx.beginPath();
        cctx.moveTo(-p.size, 0);
        cctx.quadraticCurveTo(0, Math.sin(p.spin * 2) * p.size * 0.9, p.size, 0);
        cctx.stroke();
      }
      cctx.restore();
    });
    const alive = pieces.filter((p) => p.y < h + 30);
    pieces.splice(0, pieces.length, ...alive);
    requestAnimationFrame(step);
  }
  requestAnimationFrame(step);
}

const SOUND_KEY = 'sound';

function readSound() {
  try {
    return parseSound(localStorage.getItem(SOUND_KEY));
  } catch {
    return parseSound(null);
  }
}

function saveSound(sound) {
  try {
    localStorage.setItem(SOUND_KEY, JSON.stringify(sound));
  } catch {
    return;
  }
}

let soundSettings = readSound();

function applySound() {
  const silent = soundLevel(soundSettings) === 0;
  setSoundLevel(soundLevel(soundSettings));
  volumeSlider.value = String(soundSettings.volume);
  muteButton.textContent = silent ? '🔇' : '🔊';
  muteButton.setAttribute('aria-pressed', String(silent));
  const label = silent ? 'Ativar som' : 'Silenciar';
  muteButton.setAttribute('aria-label', label);
  muteButton.title = label;
}

function changeSound(next) {
  soundSettings = next;
  saveSound(next);
  applySound();
}

muteButton.addEventListener('click', () => {
  unlock();
  changeSound(toggleMute(soundSettings));
  playTick();
});
volumeSlider.addEventListener('input', () => {
  unlock();
  changeSound(setVolume(soundSettings, Number(volumeSlider.value)));
});
volumeSlider.addEventListener('change', playTick);
applySound();

const RESULT_SOUND_KEY = 'resultSound';
let library = [];
let resultSound = DEFAULT_RESULT_SOUND;

function readResultSound() {
  try {
    return localStorage.getItem(RESULT_SOUND_KEY);
  } catch {
    return null;
  }
}

function saveResultSound() {
  try {
    localStorage.setItem(RESULT_SOUND_KEY, resultSound);
  } catch {
    return;
  }
}

function unlock() {
  unlockSound();
  if (resultSound.startsWith('file:')) loadSound(resultSound.slice(5));
}

function fillSelect(select, list, selected) {
  const groups = new Map();
  const nodes = [];
  list.forEach((choice) => {
    const option = document.createElement('option');
    option.value = choice.id;
    option.textContent = choice.name;
    if (choice.group === null) {
      nodes.push(option);
      return;
    }
    if (!groups.has(choice.group)) {
      const group = document.createElement('optgroup');
      group.label = choice.group;
      groups.set(choice.group, group);
      nodes.push(group);
    }
    groups.get(choice.group).append(option);
  });
  select.replaceChildren(...nodes);
  select.value = selected;
}

function renderChoices() {
  const list = soundChoices(RESULT_PRESETS, library);
  resultSound = parseResultSound(readResultSound(), list);
  fillSelect(resultSelect, list, resultSound);
}

async function loadLibrary() {
  try {
    const response = await fetch('/api/sounds');
    if (!response.ok) throw new Error(String(response.status));
    library = await response.json();
    soundStatus.textContent = '';
  } catch {
    library = [];
    soundStatus.textContent = MESSAGES.soundsFailed;
  }
  renderChoices();
}

resultSelect.addEventListener('change', () => {
  resultSound = resultSelect.value;
  saveResultSound();
  unlock();
});
document.getElementById('result-test').addEventListener('click', () => {
  unlock();
  playResultSound(resultSound);
});
soundFile.addEventListener('change', async () => {
  const file = soundFile.files[0];
  if (!file) return;
  const outcome = await uploadSound(file, fetch);
  soundFile.value = '';
  if (outcome.ok) await loadLibrary();
  soundStatus.textContent = outcome.message;
});

function localAngle(event) {
  const rect = canvas.getBoundingClientRect();
  return pointerAngle(rect.left + rect.width / 2, rect.top + rect.height / 2, event.clientX, event.clientY);
}

function centerDistance(event) {
  const rect = canvas.getBoundingClientRect();
  return Math.hypot(event.clientX - (rect.left + rect.width / 2), event.clientY - (rect.top + rect.height / 2)) / rect.width;
}

async function loadPeople() {
  try {
    const response = await fetch('/api/people');
    if (!response.ok) throw new Error(String(response.status));
    wheel.setPeople(await response.json());
  } catch {
    wheel.setPeople([]);
  }
}

async function loadHistory() {
  try {
    const response = await fetch('/api/draws?limit=10');
    if (!response.ok) throw new Error(String(response.status));
    wheel.setHistory(await response.json());
  } catch {
    wheel.historyFailed();
  }
}

async function submit(payload) {
  const outcome = await sendDraw(wheel, payload, fetch);
  if (outcome.reloadPeople) await loadPeople();
}

canvas.addEventListener('pointerdown', (event) => {
  if (!event.isPrimary || event.button !== 0) return;
  unlock();
  canvas.setPointerCapture(event.pointerId);
  wheel.pointerDown(localAngle(event), event.timeStamp, event.button, centerDistance(event));
});
canvas.addEventListener('pointermove', (event) => wheel.pointerMove(localAngle(event), event.timeStamp));
canvas.addEventListener('pointerup', (event) => {
  if (!event.isPrimary || event.button !== 0) return;
  submit(wheel.pointerUp(event.timeStamp));
});
canvas.addEventListener('pointercancel', () => wheel.cancelDrag());
window.addEventListener('blur', () => wheel.cancelDrag());
drawButton.addEventListener('click', () => {
  unlock();
  submit(wheel.press());
});
document.getElementById('overlay-close').addEventListener('click', () => wheel.closeOverlay());
document.addEventListener('keydown', (event) => {
  if (event.ctrlKey || event.altKey || event.metaKey || event.target === resultSelect) return;
  wheel.key(event.key);
});

function stepSmoke(dtMs, strain) {
  if (reduceMotion) return;
  const rect = canvas.getBoundingClientRect();
  smoke(dtMs, strain, {
    x: rect.left + rect.width / 2,
    y: rect.top + rect.height / 2,
    radius: (rect.width * R) / SIZE,
    direction: wheel.direction,
  });
}

let lastFrame = performance.now();
let lastPanels = '';
let overlayWasOpen = false;
function frame(now) {
  const dtMs = now - lastFrame;
  wheel.tick(dtMs);
  lastFrame = now;
  if (wheel.takePinsPassed() > 0) playTick();
  if (wheel.takeBrake()) playSkid();
  const view = wheel.view();
  drawWheel(view, now);
  stepSmoke(dtMs, view.strain);
  const panels = JSON.stringify([view.drawDisabled, view.notice, view.history, view.overlay]);
  if (panels !== lastPanels) {
    lastPanels = panels;
    renderPanels(view);
  }
  if (view.overlay && !overlayWasOpen) {
    startConfetti(view.overlay.confettiMs);
    playResultSound(resultSound);
  }
  overlayWasOpen = view.overlay !== null;
  requestAnimationFrame(frame);
}

await Promise.all([loadPeople(), loadHistory(), loadLibrary()]);
requestAnimationFrame(frame);
