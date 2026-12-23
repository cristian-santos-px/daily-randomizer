export const MIN_VELOCITY = 180;
export const MAX_VELOCITY = 3600;
export const BUTTON_VELOCITY = 1300;
export const TURBO_BRAKE_MS = 800;
export const STRAIN_START_MS = 2500;
export const BLUR_START_SPEED = 1500;
export const BLUR_FULL_SPEED = 3500;
export const BLUR_MAX = 180;
const EXPOSURE_SECONDS = 1 / 60;
export const RESPIN_ROTATION = 540;
export const RESPIN_MS = 3500;
export const REVERSE_MS = 1500;
export const MODE_KEYS = { 1: 'normal', 2: 'turbo', 3: 'respin', 4: 'reverse' };
export const IDLE_SPEED = 10;
export const CONFETTI_MS = 4000;
export const RELEASE_WINDOW_MS = 100;
export const HISTORY_LIMIT = 10;
export const MIN_TRAVEL = 20;
export const HUB_DEAD_ZONE = 0.12;
export const CONFETTI_FADE_MS = 600;
export const INK = '#0b0c18';
export const GRADIENT_INNER_BLACK = 0.06;
export const GRADIENT_OUTER_WHITE = 0.16;
export const PALETTE = ['#ff5d73', '#ff9f43', '#ffd166', '#2ec4b6', '#4cc9f0', '#4895ef', '#8f73ff', '#c77dff', '#ff70a6', '#80ed99'];
export const ARROW_HOLD = 16;
export const ARROW_CONTACT = 5;
export const ARROW_STIFFNESS = 1600;
export const ARROW_DAMPING = 28;
export const ARROW_MAX = 22;
const ARROW_STEP_MS = 4;
const ARROW_MAX_STEP_MS = 2000;

export const MESSAGES = {
  notEnoughPeople: 'Cadastre ao menos 2 pessoas ativas para sortear.',
  participantsChanged: 'A lista mudou. Gire de novo.',
  drawFailed: 'Não foi possível sortear. Tente de novo.',
  historyEmpty: 'Nenhum sorteio ainda.',
  historyFailed: 'Não foi possível carregar o histórico.',
  peopleEmpty: 'Nenhuma pessoa cadastrada.',
  inactive: 'Inativa',
  invalidName: 'Nome inválido: use de 1 a 50 caracteres.',
  nameTaken: 'Esse nome já existe.',
  addFailed: 'Não foi possível cadastrar. Tente de novo.',
  removeFailed: 'Não foi possível remover. Tente de novo.',
  soundSent: 'Som enviado. Escolha-o na lista acima.',
  soundsFailed: 'Não foi possível carregar seus sons.',
  soundInvalidName: 'Nome inválido: use letras, números, espaço, - ou _ (até 50).',
  soundNameTaken: 'Já existe um som com esse nome.',
  soundInvalidFile: 'Arquivo inválido: use mp3, wav ou ogg de verdade.',
  soundTooLarge: 'Arquivo grande demais (máximo 5 MB).',
  soundUploadFailed: 'Não foi possível enviar. Tente de novo.',
};

export const COOLDOWN_MS = 10000;
export const cooldownNotice = (ms) => `Próximo sorteio em ${Math.ceil(ms / 1000)} s`;
export const MAX_SOUND_BYTES = 5 * 1024 * 1024;
export const DEFAULT_RESULT_SOUND = 'preset:fanfarra';

const mod360 = (angle) => ((angle % 360) + 360) % 360;
const shortestDelta = (from, to) => ((((to - from + 540) % 360) + 360) % 360) - 180;
const pad = (value) => String(value).padStart(2, '0');

export function sectors(people) {
  const active = people.filter((p) => p.active).sort((a, b) => a.id - b.id);
  const step = 360 / active.length;
  return active.map((p, i) => ({ id: p.id, name: p.name, start: i * step, end: (i + 1) * step }));
}

export function pinAngles(list) {
  return list.length >= 2 ? list.map((s) => s.start) : [];
}

export function sectorUnderPointer(list, angle) {
  const offset = mod360(360 - mod360(angle));
  const index = Math.min(Math.floor(offset / (360 / list.length)), list.length - 1);
  return list[index].id;
}

export function pointerAngle(cx, cy, x, y) {
  return mod360((Math.atan2(x - cx, -(y - cy)) * 180) / Math.PI);
}

export function releaseVelocity(samples, now) {
  const recent = samples.filter((s) => s.t >= now - RELEASE_WINDOW_MS);
  if (recent.length < 2) return 0;
  let delta = 0;
  for (let i = 1; i < recent.length; i += 1) delta += shortestDelta(recent[i - 1].angle, recent[i].angle);
  const elapsed = recent[recent.length - 1].t - recent[0].t;
  return elapsed > 0 ? (delta * 1000) / elapsed : 0;
}

const progress = (elapsedMs, durationMs) => (durationMs > 0 ? Math.min(Math.max(elapsedMs / durationMs, 0), 1) : 1);
const slowDown = (s) => 1 - (1 - s) ** 5 * (1 + 2 * s);
const startAndStop = (s) => 1 - (1 - s) ** 4 * (1 + 4 * s);

function twoLegs(first, second, secondMs, spin, elapsedMs) {
  const firstMs = spin.durationMs - secondMs;
  return first * slowDown(progress(elapsedMs, firstMs)) + second * startAndStop(progress(elapsedMs - firstMs, secondMs));
}

function turboTravel(spin, elapsedMs) {
  const accel = (spin.durationMs - TURBO_BRAKE_MS) / 1000;
  const brake = TURBO_BRAKE_MS / 1000;
  const start = spin.velocity;
  const peak = (2 * spin.totalRotation - start * accel) / (accel + brake);
  const t = Math.max(elapsedMs, 0) / 1000;
  if (t < accel) return start * t + ((peak - start) * t * t) / (2 * accel);
  const left = accel + brake - t;
  return spin.totalRotation - (peak * left * left) / (2 * brake);
}

function spinTravel(spin, elapsedMs) {
  const { mode, totalRotation } = spin;
  if (elapsedMs >= spin.durationMs) return totalRotation;
  const direction = Math.sign(totalRotation);
  if (mode === 'turbo') return turboTravel(spin, elapsedMs);
  if (mode === 'respin') {
    const second = direction * RESPIN_ROTATION;
    return twoLegs(totalRotation - second, second, RESPIN_MS, spin, elapsedMs);
  }
  if (mode === 'reverse') {
    const back = direction * spin.sectorSize;
    return twoLegs(totalRotation + back, -back, REVERSE_MS, spin, elapsedMs);
  }
  return totalRotation * slowDown(progress(elapsedMs, spin.durationMs));
}

export const spinAngle = (spin, elapsedMs) => spin.restAngle + spinTravel(spin, elapsedMs);

export function turboStrain(spin, elapsedMs) {
  if (spin.mode !== 'turbo') return 0;
  const brakeAt = spin.durationMs - TURBO_BRAKE_MS;
  if (elapsedMs < brakeAt) return progress(elapsedMs - STRAIN_START_MS, brakeAt - STRAIN_START_MS);
  return 1 - progress(elapsedMs - brakeAt, TURBO_BRAKE_MS);
}

export function blurArc(speed) {
  const amount = Math.min(Math.max((Math.abs(speed) - BLUR_START_SPEED) / (BLUR_FULL_SPEED - BLUR_START_SPEED), 0), 1);
  return Math.sign(speed) * Math.min(Math.abs(speed) * EXPOSURE_SECONDS * amount, BLUR_MAX);
}

export const backingSize = (cssSize, pixelRatio) => Math.round(cssSize * (pixelRatio || 1));

export const DEFAULT_SOUND = { volume: 100, muted: false };

const clampVolume = (value) => Math.min(Math.max(Math.round(value), 0), 100);

export function parseSound(raw) {
  try {
    const data = JSON.parse(raw);
    const volume = Number.isFinite(data.volume) ? clampVolume(data.volume) : DEFAULT_SOUND.volume;
    return { volume, muted: data.muted === true };
  } catch {
    return { ...DEFAULT_SOUND };
  }
}

export const soundLevel = ({ volume, muted }) => (muted || volume <= 0 ? 0 : (volume / 100) ** 2);

export function setVolume(sound, value) {
  const volume = clampVolume(value);
  return { volume, muted: volume > 0 ? false : sound.muted };
}

export function toggleMute(sound) {
  if (soundLevel(sound) === 0) return { volume: sound.volume > 0 ? sound.volume : DEFAULT_SOUND.volume, muted: false };
  return { ...sound, muted: true };
}

export function soundChoices(presets, files) {
  return [
    { id: 'none', name: 'Nenhum', group: null },
    ...presets.map((preset) => ({ id: `preset:${preset.id}`, name: preset.name, group: 'Prontos' })),
    ...files.map((item) => ({ id: `file:${item.file}`, name: item.name, group: 'Seus sons' })),
  ];
}

export function parseResultSound(raw, choices) {
  return choices.some((choice) => choice.id === raw) ? raw : DEFAULT_RESULT_SOUND;
}

export function soundUploadError(code) {
  if (code === 'INVALID_NAME') return MESSAGES.soundInvalidName;
  if (code === 'NAME_TAKEN') return MESSAGES.soundNameTaken;
  if (code === 'INVALID_SOUND') return MESSAGES.soundInvalidFile;
  if (code === 'SOUND_TOO_LARGE') return MESSAGES.soundTooLarge;
  return MESSAGES.soundUploadFailed;
}

export async function uploadSound(file, fetchFn) {
  if (file.size > MAX_SOUND_BYTES) return { ok: false, message: MESSAGES.soundTooLarge };
  const form = new FormData();
  form.append('file', file);
  try {
    const response = await fetchFn('/api/sounds', { method: 'POST', body: form });
    const data = await response.json().catch(() => null);
    if (response.status === 201) return { ok: true, message: MESSAGES.soundSent };
    return { ok: false, message: soundUploadError(data && data.error) };
  } catch {
    return { ok: false, message: MESSAGES.soundUploadFailed };
  }
}

export function formatDrawTime(iso) {
  const date = new Date(iso);
  return `${pad(date.getDate())}/${pad(date.getMonth() + 1)}/${date.getFullYear()} ${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

export function peopleRows(people) {
  const rows = [...people]
    .sort((a, b) => a.name.localeCompare(b.name, 'pt-BR', { sensitivity: 'base' }) || a.id - b.id)
    .map((p) => ({ id: p.id, name: p.name, active: p.active, label: p.active ? null : MESSAGES.inactive }));
  return { rows, empty: rows.length === 0 ? MESSAGES.peopleEmpty : null };
}

export function addPersonError(code) {
  if (code === 'INVALID_NAME') return MESSAGES.invalidName;
  if (code === 'NAME_TAKEN') return MESSAGES.nameTaken;
  return MESSAGES.addFailed;
}

export const confettiAlive = (elapsedMs, durationMs) => elapsedMs < durationMs;

export function confettiAlpha(elapsedMs, durationMs) {
  if (elapsedMs <= durationMs - CONFETTI_FADE_MS) return 1;
  if (elapsedMs >= durationMs) return 0;
  return (durationMs - elapsedMs) / CONFETTI_FADE_MS;
}

export function mixColor(hex, other, amount) {
  const a = parseInt(hex.slice(1), 16);
  const b = parseInt(other.slice(1), 16);
  const channel = (shift) => Math.round(((a >> shift) & 255) * (1 - amount) + ((b >> shift) & 255) * amount);
  return `#${[16, 8, 0].map((shift) => channel(shift).toString(16).padStart(2, '0')).join('')}`;
}

export function sectorColors(count) {
  const colors = Array.from({ length: count }, (_, i) => PALETTE[i % PALETTE.length]);
  if (count > 1 && colors[count - 1] === colors[0]) {
    colors[count - 1] = PALETTE.find((color) => color !== colors[count - 2] && color !== colors[0]);
  }
  return colors;
}

function luminance(hex) {
  const value = parseInt(hex.slice(1), 16);
  const channel = (c) => {
    const x = c / 255;
    return x <= 0.03928 ? x / 12.92 : ((x + 0.055) / 1.055) ** 2.4;
  };
  return 0.2126 * channel(value >> 16) + 0.7152 * channel((value >> 8) & 255) + 0.0722 * channel(value & 255);
}

export function contrastRatio(a, b) {
  const [lighter, darker] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (lighter + 0.05) / (darker + 0.05);
}

export const labelColor = (background) => (contrastRatio(background, '#ffffff') >= contrastRatio(background, INK) ? '#ffffff' : INK);

export async function sendDraw(wheel, payload, fetchFn) {
  if (!payload) return { reloadPeople: false };
  try {
    const response = await fetchFn('/api/draws', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(payload) });
    const data = await response.json().catch(() => null);
    if (response.status === 201) {
      wheel.drawSucceeded(data);
      return { reloadPeople: false };
    }
    const failure = response.status >= 500 ? { status: response.status } : { code: data && data.error, status: response.status, retryAfterMs: data && data.retryAfterMs };
    const outcome = wheel.drawFailed(failure);
    return { reloadPeople: outcome.reloadPeople || response.status === 422 };
  } catch {
    wheel.drawFailed({ network: true });
    return { reloadPeople: false };
  }
}

export async function removePerson(person, confirmFn, fetchFn) {
  if (!confirmFn(`Remover ${person.name}?`)) return 'cancelled';
  try {
    const response = await fetchFn(`/api/people/${person.id}`, { method: 'DELETE' });
    return response.status === 204 ? 'removed' : 'failed';
  } catch {
    return 'failed';
  }
}

export class Wheel {
  constructor() {
    this.people = [];
    this.raw = 0;
    this.phase = 'parada';
    this.notice = null;
    this.overlay = null;
    this.historyRows = [];
    this.historyError = false;
    this.spin = null;
    this.elapsed = 0;
    this.result = null;
    this.samples = [];
    this.lastPointer = 0;
    this.travel = 0;
    this.sentRest = 0;
    this.sentVelocity = 0;
    this.chosenMode = null;
    this.requestsMade = 0;
    this.arrow = 0;
    this.arrowSpeed = 0;
    this.direction = 1;
    this.winnerId = null;
    this.pinsPassed = 0;
    this.speed = 0;
    this.brakeStarted = false;
    this.cooldown = 0;
  }

  setPeople(people) {
    this.people = people;
  }

  setHistory(rows) {
    this.historyRows = rows;
    this.historyError = false;
  }

  historyFailed() {
    this.historyError = true;
  }

  activeCount() {
    return this.people.filter((p) => p.active).length;
  }

  enabled() {
    return this.activeCount() >= 2;
  }

  moveTo(newRaw) {
    if (newRaw !== this.raw) this.direction = Math.sign(newRaw - this.raw);
    this.countPins(this.raw, newRaw);
    this.raw = newRaw;
  }

  countPins(from, to) {
    const pins = this.activeCount();
    if (pins < 2 || (this.phase !== 'arrastando' && this.phase !== 'girando')) return;
    const step = 360 / pins;
    this.pinsPassed += Math.abs(Math.floor(to / step) - Math.floor(from / step));
  }

  takePinsPassed() {
    const passed = this.pinsPassed;
    this.pinsPassed = 0;
    return passed;
  }

  takeBrake() {
    const started = this.brakeStarted;
    this.brakeStarted = false;
    return started;
  }

  turboSpinning() {
    return this.phase === 'girando' && this.spin.mode === 'turbo';
  }

  arrowTarget() {
    const pins = this.activeCount();
    if (pins < 2 || this.phase === 'celebrando') return 0;
    const step = 360 / pins;
    const offset = ((this.raw % step) + step) % step;
    const touch = this.direction > 0 ? offset - (step - ARROW_CONTACT) : ARROW_CONTACT - offset;
    return this.direction * ARROW_HOLD * Math.min(Math.max(touch / ARROW_CONTACT, 0), 1);
  }

  stepArrow(dtMs) {
    const target = this.arrowTarget();
    let remaining = Math.min(dtMs, ARROW_MAX_STEP_MS);
    while (remaining > 0) {
      const h = Math.min(remaining, ARROW_STEP_MS) / 1000;
      this.arrowSpeed += (-ARROW_STIFFNESS * (this.arrow - target) - ARROW_DAMPING * this.arrowSpeed) * h;
      this.arrow += this.arrowSpeed * h;
      if (Math.abs(this.arrow) > ARROW_MAX) {
        this.arrow = Math.sign(this.arrow) * ARROW_MAX;
        this.arrowSpeed = 0;
      }
      remaining -= ARROW_STEP_MS;
    }
  }

  tick(dtMs) {
    if (this.cooldown > 0) this.cooldown = Math.max(0, this.cooldown - dtMs);
    if (this.phase === 'parada' && this.enabled()) {
      this.moveTo(this.raw + (IDLE_SPEED * dtMs) / 1000);
    } else if (this.phase === 'girando') {
      const before = this.raw;
      const brakeAt = this.spin.durationMs - TURBO_BRAKE_MS;
      const wasAccelerating = this.elapsed < brakeAt;
      this.elapsed += dtMs;
      this.moveTo(this.spin.baseRaw + spinAngle(this.spin, this.elapsed) - this.spin.restAngle);
      if (dtMs > 0) this.speed = ((this.raw - before) * 1000) / dtMs;
      if (this.turboSpinning() && wasAccelerating && this.elapsed >= brakeAt && this.elapsed < this.spin.durationMs) this.brakeStarted = true;
      if (this.elapsed >= this.spin.durationMs) this.finishSpin();
    }
    this.stepArrow(dtMs);
  }

  pointerDown(angle, t, button = 0, distance = 1) {
    if (button !== 0 || distance < HUB_DEAD_ZONE || this.phase !== 'parada' || !this.enabled() || this.cooldown > 0) return;
    this.phase = 'arrastando';
    this.notice = null;
    this.travel = 0;
    this.lastPointer = angle;
    this.samples = [{ angle, t }];
  }

  pointerMove(angle, t) {
    if (this.phase !== 'arrastando') return;
    const delta = shortestDelta(this.lastPointer, angle);
    this.lastPointer = angle;
    this.travel += Math.abs(delta);
    this.moveTo(this.raw + delta);
    this.samples.push({ angle, t });
  }

  pointerUp(t) {
    if (this.phase !== 'arrastando') return null;
    const velocity = releaseVelocity(this.samples, t);
    this.samples = [];
    if (this.travel < MIN_TRAVEL || Math.abs(velocity) < MIN_VELOCITY) {
      this.phase = 'parada';
      return null;
    }
    return this.request(velocity);
  }

  cancelDrag() {
    if (this.phase !== 'arrastando') return;
    this.samples = [];
    this.phase = 'parada';
  }

  press() {
    if (this.phase !== 'parada' || !this.enabled() || this.cooldown > 0) return null;
    return this.request(BUTTON_VELOCITY);
  }

  request(velocity) {
    this.phase = 'aguardando';
    this.notice = null;
    this.requestsMade += 1;
    this.sentRest = mod360(this.raw);
    this.sentVelocity = Math.sign(velocity) * Math.min(Math.abs(velocity), MAX_VELOCITY);
    const payload = { releaseVelocity: velocity, restAngle: this.sentRest, participantIds: sectors(this.people).map((s) => s.id) };
    return this.chosenMode ? { ...payload, spinMode: this.chosenMode } : payload;
  }

  drawSucceeded(response) {
    if (this.phase !== 'aguardando') return;
    this.phase = 'girando';
    this.chosenMode = null;
    this.result = response;
    this.elapsed = 0;
    this.speed = 0;
    this.spin = {
      baseRaw: this.raw,
      restAngle: this.sentRest,
      totalRotation: response.totalRotation,
      durationMs: response.spinDurationMs,
      mode: response.spinMode,
      velocity: this.sentVelocity,
      sectorSize: 360 / this.activeCount(),
    };
  }

  drawFailed(failure) {
    this.phase = 'parada';
    const code = failure && failure.code;
    if (code === 'DRAW_COOLDOWN' && failure.retryAfterMs > 0) {
      this.cooldown = failure.retryAfterMs;
      return { reloadPeople: false };
    }
    if (code === 'PARTICIPANTS_CHANGED') {
      this.notice = MESSAGES.participantsChanged;
      return { reloadPeople: true };
    }
    this.notice = MESSAGES.drawFailed;
    return { reloadPeople: false };
  }

  finishSpin() {
    this.moveTo(this.spin.baseRaw + this.spin.totalRotation);
    this.phase = 'celebrando';
    this.cooldown = COOLDOWN_MS;
    this.winnerId = this.result.personId;
    const { id, personName, drawnAt } = this.result;
    this.overlay = { name: personName, message: `Parabéns, ${personName}! Sua vez de apresentar a daily!`, confettiMs: CONFETTI_MS };
    this.historyRows = [{ id, personName, drawnAt }, ...this.historyRows].slice(0, HISTORY_LIMIT);
    this.historyError = false;
  }

  closeOverlay() {
    if (this.phase !== 'celebrando') return;
    this.overlay = null;
    this.winnerId = null;
    this.phase = 'parada';
  }

  key(name) {
    if (name === 'Escape') this.closeOverlay();
    if (Object.hasOwn(MODE_KEYS, name)) this.chosenMode = MODE_KEYS[name];
  }

  view() {
    const enabled = this.enabled();
    return {
      angle: mod360(this.raw),
      arrow: this.arrow,
      winnerId: this.winnerId,
      phase: this.phase,
      blur: this.turboSpinning() ? blurArc(this.speed) : 0,
      strain: this.turboSpinning() ? turboStrain(this.spin, this.elapsed) : 0,
      sectors: sectors(this.people),
      drawDisabled: !(this.phase === 'parada' && enabled) || this.cooldown > 0,
      notice: this.noticeText(enabled),
      overlay: this.overlay,
      history: this.historyView(),
    };
  }

  noticeText(enabled) {
    if (!enabled) return MESSAGES.notEnoughPeople;
    if (this.cooldown > 0) return cooldownNotice(this.cooldown);
    return this.notice;
  }

  historyView() {
    if (this.historyError) return { state: 'error', message: MESSAGES.historyFailed, rows: [] };
    if (this.historyRows.length === 0) return { state: 'empty', message: MESSAGES.historyEmpty, rows: [] };
    const rows = this.historyRows.map((r) => ({ id: r.id, name: r.personName, when: formatDrawTime(r.drawnAt) }));
    return { state: 'list', message: null, rows };
  }
}
