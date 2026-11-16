import { test } from 'node:test';
import assert from 'node:assert/strict';
import { RESULT_PRESETS } from '../web/sound.js';
import { COOLDOWN_MS, DEFAULT_RESULT_SOUND, MAX_SOUND_BYTES, MESSAGES, soundChoices, parseResultSound, soundUploadError, uploadSound, DEFAULT_SOUND, parseSound, soundLevel, setVolume, toggleMute, Wheel, sectorUnderPointer, releaseVelocity, spinAngle, formatDrawTime, peopleRows, addPersonError, sendDraw, removePerson, confettiAlive, pinAngles, backingSize, sectorColors, labelColor, contrastRatio, confettiAlpha, mixColor, PALETTE, INK, GRADIENT_INNER_BLACK, GRADIENT_OUTER_WHITE, CONFETTI_MS } from '../web/logic.js';

const person = (id, name, active = true) => ({ id, name, active });
const twoPeople = () => [person(1, 'Ana'), person(2, 'Bia')];
const fourPeople = () => [person(1, 'Ana'), person(2, 'Bia'), person(3, 'Caio'), person(4, 'Dani')];
const readyWheel = (people = twoPeople()) => {
  const wheel = new Wheel();
  wheel.setPeople(people);
  wheel.setHistory([]);
  return wheel;
};
const response = (over = {}) => ({ id: 7, personId: 1, personName: 'Ana', drawnAt: '2026-10-29T15:04:00.000Z', totalRotation: 1000, spinDurationMs: 2000, ...over });
const celebrating = () => {
  const wheel = readyWheel();
  wheel.press();
  wheel.drawSucceeded(response());
  wheel.tick(2000);
  return wheel;
};
const drag = (wheel, steps) => {
  wheel.pointerDown(steps[0][0], steps[0][1]);
  steps.slice(1).forEach(([angle, t]) => wheel.pointerMove(angle, t));
  return wheel.pointerUp(steps[steps.length - 1][1]);
};
const fakeFetch = (reply) => {
  const calls = [];
  const fn = async (url, init) => {
    calls.push({ url, method: init.method, body: init.body });
    if (reply instanceof Error) throw reply;
    return { status: reply.status, json: async () => reply.body };
  };
  fn.calls = calls;
  return fn;
};

test('setores de 360 sobre n em ordem de id', () => {
  const wheel = readyWheel([person(3, 'Cris'), person(1, 'Ana'), person(2, 'Bia', false), person(4, 'Dan')]);
  assert.deepEqual(wheel.view().sectors, [
    { id: 1, name: 'Ana', start: 0, end: 120 },
    { id: 3, name: 'Cris', start: 120, end: 240 },
    { id: 4, name: 'Dan', start: 240, end: 360 },
  ]);
  assert.deepEqual(readyWheel().view().sectors.map((s) => [s.start, s.end]), [[0, 180], [180, 360]]);
});

test('arrastar acompanha o ângulo do mouse', () => {
  const wheel = readyWheel();
  wheel.pointerDown(90, 0);
  assert.equal(wheel.view().phase, 'arrastando');
  wheel.pointerMove(120, 10);
  assert.equal(wheel.view().angle, 30);
  wheel.pointerMove(80, 20);
  assert.equal(wheel.view().angle, 350);
});

test('soltar com 180 ou mais dispara sorteio', () => {
  const wheel = readyWheel();
  assert.deepEqual(drag(wheel, [[0, 0], [20, 50], [40, 100]]), { releaseVelocity: 400, restAngle: 40, participantIds: [1, 2] });
  assert.equal(wheel.view().phase, 'aguardando');
  const counter = readyWheel();
  assert.deepEqual(drag(counter, [[0, 0], [340, 50], [320, 100]]), { releaseVelocity: -400, restAngle: 320, participantIds: [1, 2] });
  const edge = readyWheel();
  assert.equal(drag(edge, [[0, 0], [10, 300], [28, 400]]).releaseVelocity, 180);
});

test('velocidade de soltura usa os últimos 100 ms', () => {
  const samples = [{ angle: 0, t: 0 }, { angle: 100, t: 100 }, { angle: 101, t: 200 }, { angle: 102, t: 250 }];
  assert.equal(releaseVelocity(samples, 250), 20);
  assert.equal(releaseVelocity([{ angle: 0, t: 0 }], 10), 0);
});

test('soltar abaixo de 180 não envia e volta à espera', () => {
  const wheel = readyWheel();
  assert.equal(drag(wheel, [[0, 0], [5, 50], [10, 100]]), null);
  assert.equal(wheel.view().phase, 'parada');
  wheel.tick(1000);
  assert.equal(wheel.view().angle, 20);
  const slow = readyWheel();
  assert.equal(drag(slow, [[0, 0], [25, 200]]), null);
  assert.equal(slow.view().phase, 'parada');
  assert.equal(slow.requestsMade, 0);
});

test('botão Sortear envia 1300', () => {
  const wheel = readyWheel();
  wheel.tick(1000);
  assert.deepEqual(wheel.press(), { releaseVelocity: 1300, restAngle: 10, participantIds: [1, 2] });
  assert.equal(wheel.view().phase, 'aguardando');
});

test('animação parte da velocidade de soltura', () => {
  const startSpeed = (spin) => (spinAngle(spin, 1) - spinAngle(spin, 0)) * 1000;
  const slow = { restAngle: 0, totalRotation: 1100, durationMs: 3300 };
  const fast = { restAngle: 0, totalRotation: 13060, durationMs: 10883 };
  assert.ok(Math.abs(startSpeed(slow) - 1000) < 2);
  assert.ok(Math.abs(startSpeed(fast) - 3600) < 2);
  assert.ok(startSpeed(fast) > startSpeed(slow));
});

test('animação termina em restAngle mais totalRotation', () => {
  const spin = { restAngle: 40, totalRotation: 1100, durationMs: 3300 };
  assert.equal(spinAngle(spin, 0), 40);
  assert.equal(spinAngle(spin, 3300), 1140);
  assert.equal(spinAngle(spin, 99999), 1140);
  const winnerAfter = (total) => {
    const wheel = readyWheel(fourPeople());
    wheel.press();
    wheel.drawSucceeded(response({ totalRotation: total, spinDurationMs: 2000 }));
    wheel.tick(2000);
    const view = wheel.view();
    return sectorUnderPointer(view.sectors, view.angle);
  };
  assert.equal(winnerAfter(1000), 1);
  assert.equal(winnerAfter(1100), 4);
});

test('limite exato pertence ao setor seguinte', () => {
  const list = readyWheel(fourPeople()).view().sectors;
  assert.equal(sectorUnderPointer(list, 270), 2);
  assert.equal(sectorUnderPointer(list, 0), 1);
  assert.equal(sectorUnderPointer(list, 180), 3);
  assert.equal(sectorUnderPointer(list, 90), 4);
});

test('lista mudou recarrega pessoas e avisa', () => {
  const wheel = readyWheel();
  wheel.press();
  assert.deepEqual(wheel.drawFailed({ code: 'PARTICIPANTS_CHANGED' }), { reloadPeople: true });
  assert.equal(wheel.view().notice, 'A lista mudou. Gire de novo.');
  assert.equal(wheel.view().phase, 'parada');
});

test('menos de 2 ativas desabilita e avisa', () => {
  assert.equal(readyWheel().view().drawDisabled, false);
  assert.equal(readyWheel().view().notice, null);
  for (const people of [[], [person(1, 'Ana')], [person(1, 'Ana'), person(2, 'Bia', false)]]) {
    const wheel = readyWheel(people);
    assert.equal(wheel.view().drawDisabled, true);
    assert.equal(wheel.view().notice, 'Cadastre ao menos 2 pessoas ativas para sortear.');
    assert.equal(wheel.press(), null);
    assert.equal(drag(wheel, [[0, 0], [100, 50], [200, 100]]), null);
  }
});

test('botão e arraste desabilitados durante o giro', () => {
  const wheel = readyWheel();
  assert.equal(wheel.view().drawDisabled, false);
  wheel.press();
  assert.equal(wheel.view().drawDisabled, true);
  assert.equal(wheel.press(), null);
  wheel.drawSucceeded(response());
  assert.equal(wheel.view().phase, 'girando');
  assert.equal(wheel.view().drawDisabled, true);
  assert.equal(drag(wheel, [[0, 0], [90, 10], [180, 20]]), null);
  wheel.tick(2000);
  assert.equal(wheel.view().phase, 'celebrando');
  assert.equal(wheel.view().drawDisabled, true);
  wheel.closeOverlay();
  assert.equal(wheel.view().drawDisabled, true);
  wheel.tick(COOLDOWN_MS);
  assert.equal(wheel.view().drawDisabled, false);
});

test('falha de rede avisa, volta à espera e não repete', () => {
  for (const failure of [{ network: true }, { status: 500 }]) {
    const wheel = readyWheel();
    wheel.tick(1000);
    wheel.press();
    assert.equal(wheel.requestsMade, 1);
    assert.deepEqual(wheel.drawFailed(failure), { reloadPeople: false });
    assert.equal(wheel.view().notice, 'Não foi possível sortear. Tente de novo.');
    assert.equal(wheel.view().phase, 'parada');
    wheel.tick(1000);
    assert.equal(wheel.view().angle, 20);
    wheel.tick(60000);
    assert.equal(wheel.requestsMade, 1);
  }
});

test('sendDraw envia uma única vez em falha de rede e 5xx', async () => {
  const replies = [new Error('offline'), { status: 500, body: null }, { status: 409, body: { error: 'PARTICIPANTS_CHANGED' } }, { status: 422, body: { error: 'NOT_ENOUGH_PEOPLE' } }];
  for (const reply of replies) {
    const wheel = readyWheel();
    const payload = wheel.press();
    const fetchFn = fakeFetch(reply);
    const outcome = await sendDraw(wheel, payload, fetchFn);
    assert.deepEqual(fetchFn.calls, [{ url: '/api/draws', method: 'POST', body: JSON.stringify(payload) }]);
    assert.equal(wheel.view().phase, 'parada');
    assert.equal(outcome.reloadPeople, [409, 422].includes(reply.status));
  }
  const ok = readyWheel();
  const okFetch = fakeFetch({ status: 201, body: response() });
  await sendDraw(ok, ok.press(), okFetch);
  assert.equal(okFetch.calls.length, 1);
  assert.equal(ok.view().phase, 'girando');
  const none = fakeFetch({ status: 201, body: response() });
  assert.deepEqual(await sendDraw(readyWheel(), null, none), { reloadPeople: false });
  assert.equal(none.calls.length, 0);
});

test('painel mostra nome e parabéns por 4000 ms', () => {
  assert.equal(CONFETTI_MS, 4000);
  const wheel = readyWheel();
  wheel.press();
  wheel.drawSucceeded(response());
  wheel.tick(1999);
  assert.equal(wheel.view().overlay, null);
  wheel.tick(1);
  assert.deepEqual(wheel.view().overlay, { name: 'Ana', message: 'Parabéns, Ana! Sua vez de apresentar a daily!', confettiMs: 4000 });
});

test('confete termina em 4000 ms', () => {
  assert.equal(confettiAlive(0, 4000), true);
  assert.equal(confettiAlive(3999, 4000), true);
  assert.equal(confettiAlive(4000, 4000), false);
  assert.equal(confettiAlive(9000, 4000), false);
});

test('painel fecha com Fechar e Esc e não fecha sozinho', () => {
  const byButton = celebrating();
  byButton.tick(60000);
  assert.notEqual(byButton.view().overlay, null);
  byButton.key('Enter');
  assert.notEqual(byButton.view().overlay, null);
  byButton.closeOverlay();
  assert.equal(byButton.view().overlay, null);
  assert.equal(byButton.view().phase, 'parada');
  const byKey = celebrating();
  byKey.key('Escape');
  assert.equal(byKey.view().overlay, null);
  assert.equal(byKey.view().phase, 'parada');
});

test('histórico ganha o sorteio no topo ao parar', () => {
  const wheel = readyWheel();
  wheel.setHistory([{ id: 1, personName: 'Bia', drawnAt: '2026-10-28T12:00:00.000Z' }]);
  wheel.press();
  wheel.drawSucceeded(response());
  assert.deepEqual(wheel.view().history.rows.map((r) => r.name), ['Bia']);
  wheel.tick(2000);
  assert.deepEqual(wheel.view().history.rows.map((r) => r.name), ['Ana', 'Bia']);
  assert.equal(wheel.view().history.rows[0].when, '29/10/2026 12:04');
  assert.equal(wheel.view().phase, 'celebrando');
  const full = readyWheel();
  full.setHistory(Array.from({ length: 10 }, (_, i) => ({ id: i + 1, personName: `P${i}`, drawnAt: '2026-10-01T12:00:00.000Z' })));
  full.press();
  full.drawSucceeded(response());
  full.tick(2000);
  assert.equal(full.view().history.rows.length, 10);
  assert.equal(full.view().history.rows[0].name, 'Ana');
});

test('data do histórico no formato dd/MM/yyyy HH:mm', () => {
  assert.equal(formatDrawTime('2026-10-29T15:04:00.000Z'), '29/10/2026 12:04');
  assert.equal(formatDrawTime('2026-01-05T03:07:00.000Z'), '05/01/2026 00:07');
});

test('histórico vazio mostra mensagem', () => {
  const wheel = readyWheel();
  assert.deepEqual(wheel.view().history, { state: 'empty', message: 'Nenhum sorteio ainda.', rows: [] });
});

test('falha no histórico avisa e roleta segue utilizável', () => {
  const wheel = readyWheel();
  wheel.historyFailed();
  assert.equal(wheel.view().history.state, 'error');
  assert.equal(wheel.view().history.message, 'Não foi possível carregar o histórico.');
  assert.notEqual(wheel.press(), null);
});

test('em espera gira 10 graus por segundo sem sortear', () => {
  const wheel = readyWheel();
  wheel.tick(1000);
  assert.equal(wheel.view().angle, 10);
  wheel.tick(35000);
  assert.equal(wheel.view().angle, 0);
  assert.equal(wheel.requestsMade, 0);
  const alone = readyWheel([person(1, 'Ana')]);
  alone.tick(1000);
  assert.equal(alone.view().angle, 0);
});

test('arrastar interrompe a espera', () => {
  const wheel = readyWheel();
  wheel.tick(1000);
  wheel.pointerDown(50, 0);
  wheel.tick(5000);
  assert.equal(wheel.view().angle, 10);
  wheel.pointerMove(60, 10);
  assert.equal(wheel.view().angle, 20);
});

test('espera retoma após soltura fraca, falha e Fechar', () => {
  const weak = readyWheel();
  drag(weak, [[0, 0], [5, 50], [10, 100]]);
  weak.tick(1000);
  assert.equal(weak.view().angle, 20);
  const failed = readyWheel();
  failed.tick(1000);
  failed.press();
  failed.tick(1000);
  assert.equal(failed.view().angle, 10);
  failed.drawFailed({ network: true });
  failed.tick(1000);
  assert.equal(failed.view().angle, 20);
  const closed = celebrating();
  assert.equal(closed.view().angle, 280);
  closed.closeOverlay();
  closed.tick(1000);
  assert.equal(closed.view().angle, 290);
});

test('arraste curto não sorteia', () => {
  const click = readyWheel();
  assert.equal(drag(click, [[0, 0], [11, 8], [11, 60]]), null);
  assert.equal(click.view().phase, 'parada');
  assert.equal(click.requestsMade, 0);
  const short = readyWheel();
  assert.equal(drag(short, [[0, 0], [19, 50]]), null);
  const enough = readyWheel();
  assert.deepEqual(drag(enough, [[0, 0], [20, 50]]), { releaseVelocity: 400, restAngle: 20, participantIds: [1, 2] });
});

test('só o botão principal arrasta e cancelar não sorteia', () => {
  const secondary = readyWheel();
  secondary.pointerDown(0, 0, 2);
  assert.equal(secondary.view().phase, 'parada');
  secondary.pointerMove(100, 10);
  assert.equal(secondary.view().angle, 0);
  assert.equal(secondary.pointerUp(20), null);
  const cancelled = readyWheel();
  cancelled.pointerDown(0, 0, 0);
  cancelled.pointerMove(100, 50);
  cancelled.pointerMove(200, 100);
  cancelled.cancelDrag();
  assert.equal(cancelled.view().phase, 'parada');
  assert.equal(cancelled.pointerUp(100), null);
  assert.equal(cancelled.requestsMade, 0);
  cancelled.tick(1000);
  assert.equal(cancelled.view().angle, 210);
});

test('remover pede confirmação e só apaga se confirmado', async () => {
  const asked = [];
  const cancelFetch = fakeFetch({ status: 204, body: null });
  assert.equal(await removePerson(person(1, 'Ana'), (text) => { asked.push(text); return false; }, cancelFetch), 'cancelled');
  assert.deepEqual(asked, ['Remover Ana?']);
  assert.equal(cancelFetch.calls.length, 0);
  const doneFetch = fakeFetch({ status: 204, body: null });
  assert.equal(await removePerson(person(1, 'Ana'), () => true, doneFetch), 'removed');
  assert.deepEqual(doneFetch.calls, [{ url: '/api/people/1', method: 'DELETE', body: undefined }]);
  assert.equal(await removePerson(person(1, 'Ana'), () => true, fakeFetch({ status: 500, body: null })), 'failed');
  assert.equal(await removePerson(person(1, 'Ana'), () => true, fakeFetch(new Error('offline'))), 'failed');
});

test('pessoas em ordem alfabética com rótulo Inativa', () => {
  const view = peopleRows([person(1, 'zé'), person(2, 'Ana', false), person(3, 'bia'), person(4, 'Álvaro')]);
  assert.deepEqual(view.rows.map((r) => r.name), ['Álvaro', 'Ana', 'bia', 'zé']);
  assert.deepEqual(view.rows.map((r) => r.label), [null, 'Inativa', null, null]);
  assert.equal(view.empty, null);
});

test('pessoas vazia mostra mensagem', () => {
  assert.deepEqual(peopleRows([]), { rows: [], empty: 'Nenhuma pessoa cadastrada.' });
});

test('mensagem de nome inválido', () => {
  assert.equal(addPersonError('INVALID_NAME'), 'Nome inválido: use de 1 a 50 caracteres.');
});

test('mensagem de nome duplicado', () => {
  assert.equal(addPersonError('NAME_TAKEN'), 'Esse nome já existe.');
});

test('giro suave: velocidade contínua e repouso sem tranco', () => {
  const spin = { restAngle: 0, totalRotation: 1100, durationMs: 3300 };
  const speed = (ms) => (spinAngle(spin, ms + 0.5) - spinAngle(spin, ms - 0.5)) * 1000;
  const acceleration = (ms) => (spinAngle(spin, ms + 1) - 2 * spinAngle(spin, ms) + spinAngle(spin, ms - 1)) * 1e6;
  assert.ok(Math.abs(speed(1) - 1000) < 1);
  assert.ok(Math.abs(speed(10) - 1000) < 0.5);
  assert.ok(speed(100) > 985);
  assert.ok(Math.abs(acceleration(2)) < 5);
  assert.ok(Math.abs(acceleration(3298)) < 0.001);
  assert.ok(speed(3200) < 0.01);
  assert.ok(speed(3299) < 0.001);
  assert.equal(spinAngle(spin, 3300), 1100);
  assert.ok((spinAngle(spin, 3300) - spinAngle(spin, 2640)) / 1100 < 0.001);
  let previous = -Infinity;
  for (let ms = 0; ms <= 3300; ms += 10) {
    const angle = spinAngle(spin, ms);
    assert.ok(angle >= previous);
    previous = angle;
  }
});

test('pinos nos limites entre setores', () => {
  assert.deepEqual(pinAngles(readyWheel(fourPeople()).view().sectors), [0, 90, 180, 270]);
  assert.deepEqual(pinAngles(readyWheel().view().sectors), [0, 180]);
  assert.deepEqual(pinAngles(readyWheel([person(1, 'Ana')]).view().sectors), []);
  assert.deepEqual(pinAngles(readyWheel([]).view().sectors), []);
});

test('seta só encosta nos 5 graus antes do pino', () => {
  const wheel = readyWheel(fourPeople());
  wheel.tick(8400);
  assert.ok(Math.abs(wheel.view().arrow) < 0.01);
  wheel.tick(400);
  assert.ok(Math.abs(wheel.view().arrow - 9.6) < 0.5);
});

test('seta se dobra contra o pino, solta ao passar e volta', () => {
  const wheel = readyWheel(fourPeople());
  wheel.tick(8000);
  assert.ok(Math.abs(wheel.view().arrow) < 0.01);
  let peak = 0;
  for (let i = 0; i < 50; i += 1) {
    wheel.tick(20);
    peak = Math.max(peak, wheel.view().arrow);
  }
  assert.ok(peak > 12 && peak <= 22);
  let trough = 0;
  for (let i = 0; i < 30; i += 1) {
    wheel.tick(20);
    trough = Math.min(trough, wheel.view().arrow);
  }
  assert.ok(trough < -2);
  wheel.tick(5000);
  assert.ok(Math.abs(wheel.view().arrow) < 0.01);
});

test('seta se dobra para o lado oposto no sentido anti-horário', () => {
  const wheel = readyWheel(fourPeople());
  wheel.pointerDown(0, 0);
  wheel.pointerMove(2, 10);
  wheel.pointerMove(0, 20);
  let trough = 0;
  for (let i = 0; i < 15; i += 1) {
    wheel.tick(20);
    trough = Math.min(trough, wheel.view().arrow);
  }
  assert.ok(trough < -12 && trough >= -22);
  wheel.pointerMove(358, 30);
  let peak = 0;
  for (let i = 0; i < 15; i += 1) {
    wheel.tick(20);
    peak = Math.max(peak, wheel.view().arrow);
  }
  assert.ok(peak > 2);
});

test('seta segura o pino quando a roleta para antes dele e relaxa no resultado', () => {
  const wheel = readyWheel(fourPeople());
  wheel.press();
  wheel.drawSucceeded(response({ totalRotation: 89, spinDurationMs: 3000 }));
  let held = 0;
  while (wheel.view().phase === 'girando') {
    wheel.tick(16);
    held = Math.max(held, wheel.view().arrow);
  }
  assert.ok(held > 11 && held <= 22);
  const view = wheel.view();
  assert.equal(sectorUnderPointer(view.sectors, view.angle), 4);
  wheel.tick(3000);
  assert.ok(Math.abs(wheel.view().arrow) < 0.01);
});

test('seta nunca passa de 22 graus durante o giro e sem pinos não se move', () => {
  const wheel = readyWheel(fourPeople());
  wheel.press();
  wheel.drawSucceeded(response({ totalRotation: 100000, spinDurationMs: 2000 }));
  let largest = 0;
  for (let i = 0; i < 130; i += 1) {
    wheel.tick(16);
    largest = Math.max(largest, Math.abs(wheel.view().arrow));
  }
  assert.equal(wheel.view().phase, 'celebrando');
  assert.ok(largest > 1 && largest <= 22);
  wheel.tick(3000);
  assert.ok(Math.abs(wheel.view().arrow) < 0.01);
  const alone = readyWheel();
  alone.press();
  alone.drawSucceeded(response({ totalRotation: 3000, spinDurationMs: 3000 }));
  alone.setPeople([person(1, 'Ana')]);
  for (let i = 0; i < 200; i += 1) {
    alone.tick(16);
    assert.equal(Math.abs(alone.view().arrow), 0);
  }
  assert.equal(alone.view().phase, 'celebrando');
});

test('arraste começa só fora do centro', () => {
  const hub = readyWheel();
  hub.pointerDown(0, 0, 0, 0.05);
  assert.equal(hub.view().phase, 'parada');
  assert.equal(hub.pointerUp(10), null);
  const edge = readyWheel();
  edge.pointerDown(0, 0, 0, 0.12);
  assert.equal(edge.view().phase, 'arrastando');
});

test('tamanho do canvas acompanha o devicePixelRatio', () => {
  assert.equal(backingSize(560, 1), 560);
  assert.equal(backingSize(560, 2), 1120);
  assert.equal(backingSize(560, 1.25), 700);
  assert.equal(backingSize(560, 1.333), 746);
  assert.equal(backingSize(560, undefined), 560);
});

test('cores dos setores sem vizinhos iguais', () => {
  assert.deepEqual(PALETTE, ['#ff5d73', '#ff9f43', '#ffd166', '#2ec4b6', '#4cc9f0', '#4895ef', '#8f73ff', '#c77dff', '#ff70a6', '#80ed99']);
  assert.equal(new Set(PALETTE).size, 10);
  for (let n = 2; n <= 50; n += 1) {
    const colors = sectorColors(n);
    assert.equal(colors.length, n);
    colors.forEach((color, i) => {
      assert.ok(PALETTE.includes(color));
      assert.notEqual(color, colors[(i + 1) % n]);
    });
    assert.deepEqual(sectorColors(n), colors);
  }
});

test('texto dos setores tem contraste de 4,5 ou mais', () => {
  assert.equal(Math.round(contrastRatio('#ffffff', '#000000')), 21);
  assert.equal(contrastRatio('#ffffff', '#ffffff'), 1);
  assert.ok(Math.abs(contrastRatio('#777777', '#ffffff') - 4.48) < 0.01);
  assert.ok(Math.abs(contrastRatio('#767676', '#ffffff') - 4.54) < 0.01);
  assert.ok(Math.abs(contrastRatio('#8f73ff', '#0b0c18') - 5.61) < 0.01);
  assert.ok(Math.abs(contrastRatio('#ff5d73', '#0b0c18') - 6.54) < 0.01);
  assert.equal(INK, '#0b0c18');
  assert.equal(contrastRatio('#ff5d73', '#0b0c18'), contrastRatio('#0b0c18', '#ff5d73'));
  for (const color of PALETTE) {
    assert.ok(['#ffffff', '#0b0c18'].includes(labelColor(color)));
    assert.ok(contrastRatio(color, labelColor(color)) >= 4.5);
  }
  assert.equal(labelColor('#000000'), '#ffffff');
  assert.equal(labelColor('#ffffff'), '#0b0c18');
});

test('confete some gradualmente até 4000 ms', () => {
  assert.equal(confettiAlpha(0, 4000), 1);
  assert.equal(confettiAlpha(3400, 4000), 1);
  assert.ok(Math.abs(confettiAlpha(3700, 4000) - 0.5) < 1e-9);
  assert.equal(confettiAlpha(4000, 4000), 0);
  assert.equal(confettiAlpha(9000, 4000), 0);
});

test('setor do sorteado fica destacado com o painel aberto', () => {
  const wheel = readyWheel();
  assert.equal(wheel.view().winnerId, null);
  wheel.press();
  wheel.drawSucceeded(response({ personId: 2 }));
  assert.equal(wheel.view().winnerId, null);
  wheel.tick(2000);
  assert.equal(wheel.view().winnerId, 2);
  wheel.closeOverlay();
  assert.equal(wheel.view().winnerId, null);
});

test('gradiente dos setores mantém o contraste do texto', () => {
  assert.equal(GRADIENT_INNER_BLACK, 0.06);
  assert.equal(GRADIENT_OUTER_WHITE, 0.16);
  assert.equal(mixColor('#000000', '#ffffff', 0.5), '#808080');
  assert.equal(mixColor('#ff0000', '#000000', 0), '#ff0000');
  assert.equal(mixColor('#ff5d73', '#ffffff', 1), '#ffffff');
  for (const color of PALETTE) {
    const inner = mixColor(color, '#000000', GRADIENT_INNER_BLACK);
    const outer = mixColor(color, '#ffffff', GRADIENT_OUTER_WHITE);
    assert.equal(labelColor(color), INK);
    assert.ok(contrastRatio(inner, INK) >= 4.5);
    assert.ok(contrastRatio(outer, INK) >= contrastRatio(color, INK));
  }
});

test('cada pino que passa pela seta conta uma vez, nos dois sentidos', () => {
  const wheel = readyWheel(fourPeople());
  wheel.pointerDown(0, 0);
  wheel.pointerMove(80, 10);
  assert.equal(wheel.takePinsPassed(), 0);
  wheel.pointerMove(100, 20);
  assert.equal(wheel.takePinsPassed(), 1);
  assert.equal(wheel.takePinsPassed(), 0);
  wheel.pointerMove(190, 30);
  assert.equal(wheel.takePinsPassed(), 1);
  wheel.pointerMove(350, 40);
  assert.equal(wheel.takePinsPassed(), 1);
  wheel.pointerMove(170, 50);
  assert.equal(wheel.takePinsPassed(), 2);
  wheel.pointerMove(80, 60);
  assert.equal(wheel.takePinsPassed(), 1);
});

test('giro conta todos os pinos até parar', () => {
  const wheel = readyWheel(fourPeople());
  wheel.press();
  wheel.drawSucceeded(response({ totalRotation: 1000, spinDurationMs: 2000 }));
  let total = 0;
  while (wheel.view().phase === 'girando') {
    wheel.tick(16);
    total += wheel.takePinsPassed();
  }
  assert.equal(wheel.view().phase, 'celebrando');
  assert.equal(total, 11);
  assert.equal(wheel.takePinsPassed(), 0);
});

test('roleta parada ou com menos de 2 ativas não conta pinos', () => {
  const idle = readyWheel(fourPeople());
  idle.tick(20000);
  assert.equal(idle.takePinsPassed(), 0);
  const alone = readyWheel([person(1, 'Ana'), person(2, 'Bia', false)]);
  alone.pointerDown(0, 0);
  alone.pointerMove(90, 10);
  assert.equal(alone.takePinsPassed(), 0);
  const done = celebrating();
  done.takePinsPassed();
  done.tick(5000);
  assert.equal(done.takePinsPassed(), 0);
});

test('configuração de som salva é lida, e o que for inválido volta ao padrão', () => {
  assert.deepEqual(DEFAULT_SOUND, { volume: 100, muted: false });
  assert.deepEqual(parseSound(JSON.stringify({ volume: 40, muted: true })), { volume: 40, muted: true });
  assert.deepEqual(parseSound(null), DEFAULT_SOUND);
  assert.deepEqual(parseSound('não é json'), DEFAULT_SOUND);
  assert.deepEqual(parseSound('5'), DEFAULT_SOUND);
  assert.deepEqual(parseSound(JSON.stringify({ volume: 'alto', muted: 'sim' })), DEFAULT_SOUND);
  assert.deepEqual(parseSound(JSON.stringify({ volume: 250, muted: false })), { volume: 100, muted: false });
  assert.deepEqual(parseSound(JSON.stringify({ volume: -5 })), { volume: 0, muted: false });
  assert.deepEqual(parseSound(JSON.stringify({ volume: 33.6 })), { volume: 34, muted: false });
});

test('volume efetivo é zero no mudo ou com volume zero e cresce com o quadrado', () => {
  assert.equal(soundLevel({ volume: 100, muted: false }), 1);
  assert.equal(soundLevel({ volume: 50, muted: false }), 0.25);
  assert.equal(soundLevel({ volume: 100, muted: true }), 0);
  assert.equal(soundLevel({ volume: 0, muted: false }), 0);
});

test('mexer no volume limita de 0 a 100 e tira do mudo quando sobe de zero', () => {
  assert.deepEqual(setVolume({ volume: 80, muted: true }, 30), { volume: 30, muted: false });
  assert.deepEqual(setVolume({ volume: 80, muted: false }, 0), { volume: 0, muted: false });
  assert.deepEqual(setVolume({ volume: 80, muted: true }, 0), { volume: 0, muted: true });
  assert.deepEqual(setVolume({ volume: 80, muted: false }, 999), { volume: 100, muted: false });
  assert.deepEqual(setVolume({ volume: 80, muted: false }, -3), { volume: 0, muted: false });
});

test('botão de mudo silencia, e em silêncio sempre volta a tocar', () => {
  assert.deepEqual(toggleMute({ volume: 60, muted: false }), { volume: 60, muted: true });
  assert.deepEqual(toggleMute({ volume: 60, muted: true }), { volume: 60, muted: false });
  assert.deepEqual(toggleMute({ volume: 0, muted: false }), { volume: 100, muted: false });
  assert.deepEqual(toggleMute({ volume: 0, muted: true }), { volume: 100, muted: false });
});

test('opções do seletor: Nenhum, sons prontos e os enviados', () => {
  const presets = [{ id: 'a', name: 'Alfa' }, { id: 'b', name: 'Beta' }];
  const files = [{ file: 'meu som.mp3', name: 'meu som' }];
  assert.deepEqual(soundChoices(presets, files), [
    { id: 'none', name: 'Nenhum', group: null },
    { id: 'preset:a', name: 'Alfa', group: 'Prontos' },
    { id: 'preset:b', name: 'Beta', group: 'Prontos' },
    { id: 'file:meu som.mp3', name: 'meu som', group: 'Seus sons' },
  ]);
  assert.equal(soundChoices(presets, []).length, 3);
});

test('sons prontos do sorteio têm id único, nome e notas usáveis, e o padrão existe', () => {
  assert.ok(RESULT_PRESETS.length >= 3);
  assert.equal(new Set(RESULT_PRESETS.map((p) => p.id)).size, RESULT_PRESETS.length);
  for (const preset of RESULT_PRESETS) {
    assert.ok(preset.name.length > 0);
    assert.ok(preset.gain > 0 && preset.gain <= 0.5);
    assert.ok(['sine', 'square', 'sawtooth', 'triangle'].includes(preset.type));
    assert.ok(preset.notes.length > 0);
    for (const [hz, offset, seconds] of preset.notes) assert.ok(hz > 0 && offset >= 0 && seconds > 0);
  }
  assert.ok(RESULT_PRESETS.some((p) => `preset:${p.id}` === DEFAULT_RESULT_SOUND));
});

test('som do sorteio salvo vale só se ainda existe, senão volta ao padrão', () => {
  const list = soundChoices(RESULT_PRESETS, [{ file: 'a.mp3', name: 'a' }]);
  assert.equal(parseResultSound('file:a.mp3', list), 'file:a.mp3');
  assert.equal(parseResultSound('none', list), 'none');
  assert.equal(parseResultSound('preset:sino', list), 'preset:sino');
  assert.equal(parseResultSound('file:sumiu.mp3', list), DEFAULT_RESULT_SOUND);
  assert.equal(parseResultSound('preset:inexistente', list), DEFAULT_RESULT_SOUND);
  assert.equal(parseResultSound(null, list), DEFAULT_RESULT_SOUND);
  assert.equal(parseResultSound('', list), DEFAULT_RESULT_SOUND);
});

test('erros de envio de som viram mensagem em português', () => {
  assert.equal(soundUploadError('INVALID_NAME'), MESSAGES.soundInvalidName);
  assert.equal(soundUploadError('NAME_TAKEN'), MESSAGES.soundNameTaken);
  assert.equal(soundUploadError('INVALID_SOUND'), MESSAGES.soundInvalidFile);
  assert.equal(soundUploadError('SOUND_TOO_LARGE'), MESSAGES.soundTooLarge);
  assert.equal(soundUploadError('OUTRO'), MESSAGES.soundUploadFailed);
  assert.equal(soundUploadError(undefined), MESSAGES.soundUploadFailed);
});

test('uploadSound envia o arquivo uma vez e traduz a resposta', async () => {
  const file = new File(['abc'], 'meu som.mp3');
  const created = fakeFetch({ status: 201, body: { file: 'meu som.mp3', name: 'meu som' } });
  assert.deepEqual(await uploadSound(file, created), { ok: true, message: MESSAGES.soundSent });
  assert.equal(created.calls.length, 1);
  assert.equal(created.calls[0].url, '/api/sounds');
  assert.equal(created.calls[0].method, 'POST');
  assert.ok(created.calls[0].body instanceof FormData);
  assert.equal(created.calls[0].body.get('file').name, 'meu som.mp3');
  const cases = [[409, 'NAME_TAKEN', MESSAGES.soundNameTaken], [415, 'INVALID_SOUND', MESSAGES.soundInvalidFile], [413, 'SOUND_TOO_LARGE', MESSAGES.soundTooLarge], [400, 'INVALID_NAME', MESSAGES.soundInvalidName], [500, 'INTERNAL_ERROR', MESSAGES.soundUploadFailed]];
  for (const [status, code, message] of cases) {
    const failing = fakeFetch({ status, body: { error: code } });
    assert.deepEqual(await uploadSound(file, failing), { ok: false, message });
    assert.equal(failing.calls.length, 1);
  }
  const down = fakeFetch(new Error('offline'));
  assert.deepEqual(await uploadSound(file, down), { ok: false, message: MESSAGES.soundUploadFailed });
  assert.equal(down.calls.length, 1);
});

test('uploadSound recusa acima de 5 MB sem enviar e aceita exatamente 5 MB', async () => {
  const big = fakeFetch({ status: 201, body: {} });
  assert.deepEqual(await uploadSound({ size: MAX_SOUND_BYTES + 1 }, big), { ok: false, message: MESSAGES.soundTooLarge });
  assert.equal(big.calls.length, 0);
  const exact = fakeFetch({ status: 201, body: {} });
  const file = new File([new Uint8Array(MAX_SOUND_BYTES)], 'exato.mp3');
  assert.equal(file.size, MAX_SOUND_BYTES);
  assert.deepEqual(await uploadSound(file, exact), { ok: true, message: MESSAGES.soundSent });
  assert.equal(exact.calls.length, 1);
});

test('depois de cada giro há 10 s sem sortear, com contagem regressiva', () => {
  const wheel = celebrating();
  wheel.closeOverlay();
  assert.equal(COOLDOWN_MS, 10000);
  assert.equal(wheel.view().drawDisabled, true);
  assert.equal(wheel.view().notice, 'Próximo sorteio em 10 s');
  assert.equal(wheel.press(), null);
  assert.equal(drag(wheel, [[0, 0], [90, 10], [180, 20]]), null);
  assert.equal(wheel.view().phase, 'parada');
  wheel.tick(2500);
  assert.equal(wheel.view().notice, 'Próximo sorteio em 8 s');
  wheel.tick(7499);
  assert.equal(wheel.view().notice, 'Próximo sorteio em 1 s');
  assert.equal(wheel.view().drawDisabled, true);
  assert.equal(wheel.press(), null);
  wheel.tick(1);
  assert.equal(wheel.view().notice, null);
  assert.equal(wheel.view().drawDisabled, false);
  assert.equal(wheel.press().releaseVelocity, 1300);
});

test('o intervalo conta mesmo com o painel de parabéns aberto', () => {
  const wheel = celebrating();
  assert.equal(wheel.view().phase, 'celebrando');
  wheel.tick(6000);
  wheel.closeOverlay();
  assert.equal(wheel.view().notice, 'Próximo sorteio em 4 s');
  wheel.tick(4000);
  assert.equal(wheel.view().drawDisabled, false);
});

test('com menos de 2 pessoas o aviso de cadastro vence a contagem', () => {
  const wheel = celebrating();
  wheel.closeOverlay();
  wheel.setPeople([person(1, 'Ana')]);
  assert.equal(wheel.view().notice, MESSAGES.notEnoughPeople);
});

test('recusa por intervalo do servidor liga a contagem e não repete o pedido', async () => {
  const wheel = readyWheel();
  const payload = wheel.press();
  const refused = fakeFetch({ status: 429, body: { error: 'DRAW_COOLDOWN', retryAfterMs: 6200 } });
  assert.deepEqual(await sendDraw(wheel, payload, refused), { reloadPeople: false });
  assert.equal(refused.calls.length, 1);
  assert.equal(wheel.view().phase, 'parada');
  assert.equal(wheel.view().drawDisabled, true);
  assert.equal(wheel.view().notice, 'Próximo sorteio em 7 s');
  wheel.tick(6200);
  assert.equal(wheel.view().drawDisabled, false);
  assert.equal(wheel.view().notice, null);
});

test('recusa por intervalo sem o tempo restante cai no aviso genérico', async () => {
  const wheel = readyWheel();
  const payload = wheel.press();
  const refused = fakeFetch({ status: 429, body: { error: 'DRAW_COOLDOWN' } });
  await sendDraw(wheel, payload, refused);
  assert.equal(wheel.view().notice, MESSAGES.drawFailed);
  assert.equal(wheel.view().drawDisabled, false);
});
