const PUFFS_PER_SECOND = 110;
const MAX_PUFFS = 260;
const LIFE_MS = 1700;
const SPRITE = 64;

function puffSprite() {
  const sprite = document.createElement('canvas');
  sprite.width = SPRITE;
  sprite.height = SPRITE;
  const sctx = sprite.getContext('2d');
  const half = SPRITE / 2;
  const fill = sctx.createRadialGradient(half, half, 0, half, half, half);
  fill.addColorStop(0, 'rgba(214, 216, 228, 0.9)');
  fill.addColorStop(0.5, 'rgba(176, 178, 196, 0.45)');
  fill.addColorStop(1, 'rgba(150, 152, 172, 0)');
  sctx.fillStyle = fill;
  sctx.fillRect(0, 0, SPRITE, SPRITE);
  return sprite;
}

export function createSmoke(canvas) {
  const ctx = canvas.getContext('2d');
  const sprite = puffSprite();
  let puffs = [];
  let pending = 0;

  function spawn({ x, y, radius, direction }) {
    const theta = Math.random() * Math.PI * 2;
    const drift = radius * (0.25 + Math.random() * 0.35);
    puffs.push({
      x: x + Math.cos(theta) * radius,
      y: y + Math.sin(theta) * radius,
      vx: (-Math.sin(theta) * direction + Math.cos(theta) * 0.4) * drift,
      vy: (Math.cos(theta) * direction + Math.sin(theta) * 0.4) * drift,
      rise: radius * (0.35 + Math.random() * 0.35),
      size: radius * (0.12 + Math.random() * 0.12),
      age: 0,
      life: LIFE_MS * (0.6 + Math.random() * 0.4),
    });
  }

  return function step(dtMs, strain, wheel) {
    if (strain <= 0 && puffs.length === 0) return;
    const dt = Math.min(dtMs, 100);
    pending += (PUFFS_PER_SECOND * strain * dt) / 1000;
    while (pending >= 1) {
      pending -= 1;
      if (puffs.length < MAX_PUFFS) spawn(wheel);
    }
    const width = window.innerWidth;
    const height = window.innerHeight;
    if (canvas.width !== width || canvas.height !== height) {
      canvas.width = width;
      canvas.height = height;
    }
    ctx.clearRect(0, 0, width, height);
    const seconds = dt / 1000;
    const drag = 0.25 ** seconds;
    puffs = puffs.filter((puff) => puff.age + dt < puff.life);
    puffs.forEach((puff) => {
      puff.age += dt;
      puff.vx *= drag;
      puff.vy *= drag;
      puff.x += puff.vx * seconds;
      puff.y += (puff.vy - puff.rise) * seconds;
      const s = puff.age / puff.life;
      const size = puff.size * (1 + 2.6 * s);
      ctx.globalAlpha = 0.5 * Math.min(s / 0.12, 1) * (1 - s);
      ctx.drawImage(sprite, puff.x - size, puff.y - size, size * 2, size * 2);
    });
    ctx.globalAlpha = 1;
  };
}
