const API_BASE = window.HOLOGEO_API_URL || (window.location.protocol === 'file:' ? 'http://127.0.0.1:8080' : '');
const SOURCE_LABELS = { COASTAL_SDR: 'Costeira', BR_SGDC: 'BR / SGDC', GLOBAL_SAIS: 'S-AIS global', INPE_CBERS: 'INPE / CBERS' };
const SOURCE_CLASSES = { COASTAL_SDR: 'source-coastal', BR_SGDC: 'source-br', GLOBAL_SAIS: 'source-global', INPE_CBERS: 'source-inpe' };
const SOURCE_COLORS = { COASTAL_SDR: '#20c997', BR_SGDC: '#b7f34a', GLOBAL_SAIS: '#55a7ff', INPE_CBERS: '#f2b84b' };
const state = { vessels: [], satellites: [], selected: null, source: '', query: '', linkDown: false, safety: null, events: null };

const fallbackVessels = [
  { mmsi: '710000001', name: 'Albatroz [SIM]', latitude: -23.9608, longitude: -46.3336, timestamp_utc: new Date().toISOString(), sog: 12.4, cog: 84, heading: 84, source: 'COASTAL_SDR', confidence: .96, latency_ms: 28, simulated: true },
  { mmsi: '710000002', name: 'Santa Teresa [SIM]', latitude: -13.0105, longitude: -38.5, timestamp_utc: new Date().toISOString(), sog: 9.8, cog: 112, heading: 112, source: 'BR_SGDC', confidence: .96, latency_ms: 37, simulated: true },
  { mmsi: '710000003', name: 'Atlântico Sul [SIM]', latitude: -34.6068, longitude: -58.3816, timestamp_utc: new Date().toISOString(), sog: 14.1, cog: 68, heading: 68, source: 'GLOBAL_SAIS', confidence: .82, latency_ms: 214, simulated: true },
  { mmsi: '710000004', name: 'Pacífico Norte [SIM]', latitude: 24.7136, longitude: -70.6506, timestamp_utc: new Date().toISOString(), sog: 11.2, cog: 201, heading: 201, source: 'GLOBAL_SAIS', confidence: .82, latency_ms: 231, simulated: true },
  { mmsi: '710000005', name: 'Índico Leste [SIM]', latitude: -12.9749, longitude: 40.5888, timestamp_utc: new Date().toISOString(), sog: 10.7, cog: 295, heading: 295, source: 'GLOBAL_SAIS', confidence: .82, latency_ms: 248, simulated: true }
];
const fallbackSatellites = [
  { name: 'S-AIS Global [MOCK]', norad_id: 70001, source: 'GLOBAL_SAIS', position: { latitude: 18, longitude: -30, altitude_km: 550 }, footprint: { radius_km: 2500 } },
  { name: 'SCD-1 [MOCK]', norad_id: 70002, source: 'INPE_CBERS', position: { latitude: 62, longitude: 75, altitude_km: 750 }, footprint: { radius_km: 2900 } },
  { name: 'CBERS-4 [MOCK]', norad_id: 70004, source: 'INPE_CBERS', position: { latitude: -28, longitude: 125, altitude_km: 750 }, footprint: { radius_km: 2900 } },
  { name: 'SGDC-1 GEO [MOCK]', norad_id: 70007, source: 'BR_SGDC', position: { latitude: 0, longitude: -45, altitude_km: 35786 }, footprint: { radius_km: 8150 } }
];

function escapeHTML(value) {
  return String(value ?? '').replace(/[&<>'"]/g, character => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', "'": '&#39;', '"': '&#39;' })[character]);
}

function sourceClass(source) { return SOURCE_CLASSES[source] || 'source-global'; }
function sourceLabel(source) { return SOURCE_LABELS[source] || source || 'Desconhecida'; }
function formatNumber(value, digits = 2) { return Number(value || 0).toFixed(digits); }
function formatTime(value) { const date = new Date(value); return Number.isNaN(date.getTime()) ? '—' : date.toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit', second: '2-digit', timeZone: 'UTC' }) + ' UTC'; }

async function api(path, options = {}) {
  const response = await fetch(API_BASE + path, { ...options, headers: { 'Content-Type': 'application/json', ...(options.headers || {}) } });
  if (!response.ok) { const body = await response.json().catch(() => ({})); throw new Error(body.error || `HTTP ${response.status}`); }
  return response.json();
}

function setConnection(online, label) {
  const dot = document.getElementById('header-dot');
  const text = document.getElementById('connection-label');
  dot.classList.toggle('offline', !online);
  text.textContent = label || (online ? 'API ONLINE / MOCK' : 'MODO LOCAL');
}

function setLinkUI(down) {
  state.linkDown = down;
  const dot = document.getElementById('link-dot');
  dot.classList.toggle('warning', down);
  document.getElementById('link-status').textContent = down ? 'Enlace degradado' : 'Enlace nominal';
  document.getElementById('link-description').textContent = down ? 'Mantendo último quadro local; ingestão pausada.' : 'Últimos dados mantidos localmente durante interrupções.';
  document.getElementById('simulate-link').textContent = down ? 'Restaurar enlace' : 'Simular queda do enlace';
  document.getElementById('mode-badge').textContent = down ? 'CONTINGÊNCIA / MOCK' : 'DADOS SINTÉTICOS';
}

function setSafetyUI(interlock) {
  state.safety = interlock;
  const fault = interlock.emergency_stop || !interlock.dome_closed || !interlock.rotation_ok || !interlock.homing;
  const dot = document.getElementById('safety-dot');
  dot.classList.toggle('offline', fault);
  document.getElementById('safety-status').textContent = fault ? 'INTERLOCK ACTIVE' : 'INTERLOCK OK';
  document.getElementById('safety-title').textContent = fault ? 'Circuito interrompido' : 'Circuito seguro';
  document.getElementById('safety-description').textContent = fault ? 'Emergência ativada. O laser permanece cortado até reset seguro.' : 'Dome fechada, rotação válida, homing concluído e emergência liberada.';
  document.getElementById('laser-status').textContent = interlock.laser_enabled ? 'LASER HABILITADO' : 'LASER DESABILITADO NO MOCK';
  document.getElementById('reset-safety').hidden = !fault;
}

function renderVessels() {
  const query = state.query.toLowerCase();
  const vessels = state.vessels.filter(vessel => (!state.source || vessel.source === state.source) && (!query || `${vessel.name} ${vessel.mmsi}`.toLowerCase().includes(query)));
  document.getElementById('vessel-count').textContent = vessels.length;
  document.getElementById('globe-count').textContent = `${vessels.length} CONTATOS`;
  const list = document.getElementById('vessel-list');
  if (!vessels.length) { list.innerHTML = '<p class="empty-state">Nenhum contato para este filtro.</p>'; return; }
  list.innerHTML = vessels.map(vessel => `<button class="vessel-item ${state.selected === vessel.mmsi ? 'selected' : ''}" type="button" data-mmsi="${escapeHTML(vessel.mmsi)}"><i class="vessel-dot ${sourceClass(vessel.source)}"></i><span><strong>${escapeHTML(vessel.name)}</strong><small>${escapeHTML(vessel.mmsi)} · ${escapeHTML(sourceLabel(vessel.source))}</small></span><span>${formatNumber(vessel.sog, 1)} kn<br>${formatNumber(vessel.latitude, 1)}°</span></button>`).join('');
  list.querySelectorAll('.vessel-item').forEach(button => button.addEventListener('click', () => selectVessel(button.dataset.mmsi)));
}

function selectVessel(mmsi) {
  const vessel = state.vessels.find(item => item.mmsi === mmsi);
  if (!vessel) return;
  state.selected = mmsi;
  globe.selected = mmsi;
  renderVessels();
  const detail = document.getElementById('vessel-detail');
  detail.innerHTML = `<span class="panel-kicker">CONTACT / ${escapeHTML(vessel.mmsi)}</span><h4>${escapeHTML(vessel.name)}</h4><p><i class="legend-dot ${sourceClass(vessel.source)}"></i> ${escapeHTML(sourceLabel(vessel.source))} · ${vessel.simulated ? 'SIMULADO' : 'AO VIVO'}</p><div class="detail-grid"><div><span>Latitude</span><strong>${formatNumber(vessel.latitude, 4)}°</strong></div><div><span>Longitude</span><strong>${formatNumber(vessel.longitude, 4)}°</strong></div><div><span>Velocidade</span><strong>${formatNumber(vessel.sog, 1)} kn</strong></div><div><span>Rumo / COG</span><strong>${formatNumber(vessel.cog, 0)}°</strong></div><div><span>Latência</span><strong>${escapeHTML(vessel.latency_ms)} ms</strong></div><div><span>Confiança</span><strong>${formatNumber(vessel.confidence * 100, 0)}%</strong></div></div><p style="margin-top:12px">Última atualização: ${escapeHTML(formatTime(vessel.timestamp_utc))}</p>`;
}

function updateData(vessels, satellites) {
  if (Array.isArray(vessels)) state.vessels = vessels;
  if (Array.isArray(satellites)) state.satellites = satellites;
  globe.setData(state.vessels, state.satellites);
  if (state.selected && !state.vessels.some(vessel => vessel.mmsi === state.selected)) state.selected = null;
  renderVessels();
  if (state.selected) selectVessel(state.selected);
}

async function refreshData() {
  try {
    const [vesselData, satelliteData] = await Promise.all([api('/api/vessels'), api('/api/satellites')]);
    updateData(vesselData.vessels, satelliteData.satellites);
    setConnection(true);
  } catch (error) {
    setConnection(false, 'FALLBACK / SIMULADO');
  }
}

function connectEvents() {
  if (!('EventSource' in window)) { refreshData(); return; }
  try {
    const events = new EventSource(API_BASE + '/api/events');
    state.events = events;
    events.onopen = () => setConnection(true, 'STREAM ONLINE / MOCK');
    events.onmessage = event => {
      try {
        const snapshot = JSON.parse(event.data);
        updateData(snapshot.vessels, snapshot.satellites);
        setLinkUI(snapshot.link_status === 'DEGRADED');
        if (snapshot.interlock) setSafetyUI(snapshot.interlock);
        setConnection(true, 'STREAM ONLINE / MOCK');
      } catch (error) { }
    };
    events.onerror = () => { setConnection(false, 'POLLING / MOCK'); };
  } catch (error) { refreshData(); }
}

const continents = [
  [[-168, 65], [-150, 70], [-135, 58], [-125, 49], [-124, 40], [-117, 32], [-105, 23], [-97, 18], [-86, 21], [-82, 25], [-80, 32], [-75, 35], [-67, 45], [-55, 50], [-62, 60], [-80, 62], [-95, 70], [-120, 72]],
  [[-81, 12], [-70, 10], [-60, 5], [-50, -5], [-35, -8], [-39, -20], [-48, -28], [-54, -35], [-62, -40], [-68, -52], [-73, -45], [-72, -30], [-78, -15], [-81, 0]],
  [[-10, 36], [0, 37], [10, 33], [25, 32], [34, 28], [43, 12], [51, 10], [42, -12], [35, -25], [25, -34], [17, -35], [10, -25], [0, -5], [-17, 15], [-10, 36]],
  [[-10, 36], [-5, 45], [10, 55], [30, 70], [60, 72], [100, 76], [140, 65], [178, 62], [170, 50], [145, 45], [130, 35], [122, 25], [110, 20], [105, 5], [95, 10], [80, 8], [72, 20], [60, 25], [50, 30], [40, 40], [28, 42], [15, 40], [0, 43]],
  [[112, -11], [130, -12], [145, -18], [153, -28], [146, -39], [132, -43], [116, -35], [112, -22]],
  [[-52, 60], [-42, 62], [-20, 72], [-25, 82], [-45, 84], [-60, 76]]
];

class Globe {
  constructor(canvas) {
    this.canvas = canvas;
    this.ctx = canvas.getContext('2d');
    this.rotation = 0;
    this.tilt = .35;
    this.autoRotate = true;
    this.dragging = false;
    this.moved = 0;
    this.selected = null;
    this.vessels = [];
    this.satellites = [];
    this.routes = new Map();
    this.width = 600;
    this.height = 480;
    this.radius = 190;
    this.cx = 300;
    this.cy = 240;
    this.stars = Array.from({ length: 75 }, (_, index) => ({ x: ((index * 47) % 101) / 101, y: ((index * 71) % 97) / 97, a: .15 + (index % 5) * .08 }));
    this.bind();
    this.resize();
    if ('ResizeObserver' in window) this.observer = new ResizeObserver(() => this.resize());
    if (this.observer) this.observer.observe(canvas.parentElement);
    this.animate();
  }

  setData(vessels, satellites) {
    this.vessels = vessels || [];
    this.satellites = satellites || [];
    const seen = new Set();
    this.vessels.forEach(vessel => {
      seen.add(vessel.mmsi);
      const route = this.routes.get(vessel.mmsi) || [];
      const last = route[route.length - 1];
      if (!last || Math.abs(last.latitude - vessel.latitude) > .0001 || Math.abs(last.longitude - vessel.longitude) > .0001) {
        route.push({ latitude: vessel.latitude, longitude: vessel.longitude });
        this.routes.set(vessel.mmsi, route.slice(-18));
      }
    });
    for (const mmsi of this.routes.keys()) if (!seen.has(mmsi)) this.routes.delete(mmsi);
  }

  resize() {
    const rect = this.canvas.getBoundingClientRect();
    this.width = Math.max(rect.width, 280);
    this.height = Math.max(rect.height, 300);
    const ratio = Math.min(window.devicePixelRatio || 1, 2);
    this.canvas.width = Math.round(this.width * ratio);
    this.canvas.height = Math.round(this.height * ratio);
    this.ctx.setTransform(ratio, 0, 0, ratio, 0, 0);
    this.cx = this.width / 2;
    this.cy = this.height / 2;
    this.radius = Math.min(this.width, this.height) * .405;
  }

  project(longitude, latitude) {
    const lon = longitude * Math.PI / 180 + this.rotation;
    const lat = latitude * Math.PI / 180;
    const cosLat = Math.cos(lat);
    const x = cosLat * Math.sin(lon);
    const y = Math.sin(lat);
    const z = cosLat * Math.cos(lon);
    const cosT = Math.cos(this.tilt);
    const sinT = Math.sin(this.tilt);
    const y2 = y * cosT - z * sinT;
    const z2 = y * sinT + z * cosT;
    return { x: this.cx + this.radius * x, y: this.cy - this.radius * y2, visible: z2 > 0 };
  }

  geoLine(points, color, width = 1) {
    const ctx = this.ctx;
    ctx.strokeStyle = color;
    ctx.lineWidth = width;
    let drawing = false;
    ctx.beginPath();
    for (let index = 1; index < points.length; index++) {
      const a = this.project(points[index - 1][0], points[index - 1][1]);
      const b = this.project(points[index][0], points[index][1]);
      if (a.visible && b.visible) {
        if (!drawing) { ctx.moveTo(a.x, a.y); drawing = true; }
        ctx.lineTo(b.x, b.y);
      } else drawing = false;
    }
    ctx.stroke();
  }

  geoCircle(center, radiusKM) {
    const points = [];
    const angular = radiusKM / 6378.137;
    const lat = center.latitude * Math.PI / 180;
    const lon = center.longitude * Math.PI / 180;
    for (let bearing = 0; bearing <= 360; bearing += 5) {
      const angle = bearing * Math.PI / 180;
      const lat2 = Math.asin(Math.sin(lat) * Math.cos(angular) + Math.cos(lat) * Math.sin(angular) * Math.cos(angle));
      const lon2 = lon + Math.atan2(Math.sin(angle) * Math.sin(angular) * Math.cos(lat), Math.cos(angular) - Math.sin(lat) * Math.sin(lat2));
      points.push([lon2 * 180 / Math.PI, lat2 * 180 / Math.PI]);
    }
    return points;
  }

  drawGrid() {
    for (let lat = -60; lat <= 60; lat += 30) {
      const points = [];
      for (let lon = -180; lon <= 180; lon += 5) points.push([lon, lat]);
      this.geoLine(points, lat === 0 ? 'rgba(117,196,156,.28)' : 'rgba(117,196,156,.12)', lat === 0 ? 1.1 : .7);
    }
    for (let lon = -180; lon < 180; lon += 30) {
      const points = [];
      for (let lat = -90; lat <= 90; lat += 5) points.push([lon, lat]);
      this.geoLine(points, 'rgba(117,196,156,.12)', .7);
    }
  }

  drawContinents() {
    const ctx = this.ctx;
    continents.forEach(polygon => {
      const projected = polygon.map(point => this.project(point[0], point[1]));
      if (projected.every(point => point.visible)) {
        ctx.beginPath();
        projected.forEach((point, index) => index ? ctx.lineTo(point.x, point.y) : ctx.moveTo(point.x, point.y));
        ctx.closePath();
        ctx.fillStyle = 'rgba(50,130,99,.16)';
        ctx.fill();
      }
      this.geoLine([...polygon, polygon[0]], 'rgba(132,205,165,.52)', 1);
    });
  }

  drawFootprints() {
    if (!document.getElementById('layer-footprints').checked) return;
    this.satellites.forEach(satellite => {
      if (!satellite.footprint) return;
      const center = satellite.position || satellite.footprint.center;
      this.geoLine(this.geoCircle(center, satellite.footprint.radius_km || 1000), 'rgba(199,164,255,.35)', .8);
    });
  }

  drawRoutes() {
    if (!document.getElementById('layer-routes').checked) return;
    this.routes.forEach((route, mmsi) => {
      const vessel = this.vessels.find(item => item.mmsi === mmsi);
      if (!vessel || route.length < 2) return;
      this.geoLine(route.map(point => [point.longitude, point.latitude]), (SOURCE_COLORS[vessel.source] || '#55a7ff') + '66', 1.2);
    });
  }

  drawSatellites() {
    if (!document.getElementById('layer-satellites').checked) return;
    const ctx = this.ctx;
    ctx.save();
    ctx.translate(this.cx, this.cy);
    ctx.rotate(-.22);
    ctx.scale(1, .36);
    ctx.beginPath();
    ctx.arc(0, 0, this.radius * 1.18, 0, Math.PI * 2);
    ctx.strokeStyle = 'rgba(199,164,255,.22)';
    ctx.lineWidth = 1;
    ctx.stroke();
    ctx.restore();
    this.satellites.forEach(satellite => {
      const point = this.project(satellite.position.longitude, satellite.position.latitude);
      if (!point.visible) return;
      ctx.save();
      ctx.translate(point.x, point.y);
      ctx.rotate(Math.PI / 4);
      ctx.fillStyle = '#d7b5ff';
      ctx.fillRect(-3, -3, 6, 6);
      ctx.restore();
      if (this.selected === String(satellite.norad_id)) { ctx.beginPath(); ctx.arc(point.x, point.y, 9, 0, Math.PI * 2); ctx.strokeStyle = '#d7b5ff'; ctx.stroke(); }
    });
  }

  drawVessels() {
    if (!document.getElementById('layer-vessels').checked) return;
    const ctx = this.ctx;
    this.vessels.forEach(vessel => {
      const point = this.project(vessel.longitude, vessel.latitude);
      if (!point.visible) return;
      const color = SOURCE_COLORS[vessel.source] || '#55a7ff';
      const angle = (Number(vessel.cog) || 0) * Math.PI / 180;
      ctx.beginPath();
      ctx.moveTo(point.x, point.y);
      ctx.lineTo(point.x + Math.sin(angle) * 13, point.y - Math.cos(angle) * 13);
      ctx.strokeStyle = color + '99';
      ctx.lineWidth = 1;
      ctx.stroke();
      ctx.beginPath();
      ctx.arc(point.x, point.y, this.selected === vessel.mmsi ? 7 : 4, 0, Math.PI * 2);
      ctx.fillStyle = color;
      ctx.fill();
      if (this.selected === vessel.mmsi) { ctx.beginPath(); ctx.arc(point.x, point.y, 12, 0, Math.PI * 2); ctx.strokeStyle = color; ctx.lineWidth = 1; ctx.stroke(); }
    });
  }

  draw() {
    if (!this.ctx) return;
    const ctx = this.ctx;
    ctx.clearRect(0, 0, this.width, this.height);
    ctx.fillStyle = '#0b1918';
    ctx.fillRect(0, 0, this.width, this.height);
    this.stars.forEach(star => { ctx.beginPath(); ctx.arc(star.x * this.width, star.y * this.height, .7, 0, Math.PI * 2); ctx.fillStyle = `rgba(207,239,218,${star.a})`; ctx.fill(); });
    const gradient = ctx.createRadialGradient(this.cx - this.radius * .35, this.cy - this.radius * .4, this.radius * .1, this.cx, this.cy, this.radius);
    gradient.addColorStop(0, '#1d4b3b');
    gradient.addColorStop(.55, '#102e27');
    gradient.addColorStop(1, '#071310');
    ctx.beginPath(); ctx.arc(this.cx, this.cy, this.radius, 0, Math.PI * 2); ctx.fillStyle = gradient; ctx.fill();
    ctx.save(); ctx.beginPath(); ctx.arc(this.cx, this.cy, this.radius, 0, Math.PI * 2); ctx.clip();
    this.drawGrid();
    this.drawContinents();
    this.drawFootprints();
    this.drawRoutes();
    ctx.restore();
    ctx.beginPath(); ctx.arc(this.cx, this.cy, this.radius, 0, Math.PI * 2); ctx.strokeStyle = 'rgba(183,243,74,.48)'; ctx.lineWidth = 1.2; ctx.stroke();
    this.drawSatellites();
    this.drawVessels();
  }

  animate() {
    if (this.autoRotate && !this.dragging) this.rotation += .0012;
    this.draw();
    requestAnimationFrame(() => this.animate());
  }

  nearestVessel(x, y) {
    let nearest = null;
    let distance = 18;
    this.vessels.forEach(vessel => {
      const point = this.project(vessel.longitude, vessel.latitude);
      if (!point.visible) return;
      const current = Math.hypot(point.x - x, point.y - y);
      if (current < distance) { nearest = vessel; distance = current; }
    });
    return nearest;
  }

  updateCoordinates(event) {
    const rect = this.canvas.getBoundingClientRect();
    const x = (event.clientX - rect.left - this.cx) / this.radius;
    const y = -(event.clientY - rect.top - this.cy) / this.radius;
    const radiusSquared = x * x + y * y;
    const label = document.getElementById('globe-coordinates');
    if (radiusSquared > 1) { label.textContent = 'LAT — LON —'; return; }
    const z2 = Math.sqrt(1 - radiusSquared);
    const cosT = Math.cos(this.tilt);
    const sinT = Math.sin(this.tilt);
    const y0 = y * cosT + z2 * sinT;
    const z0 = -y * sinT + z2 * cosT;
    const latitude = Math.asin(Math.max(-1, Math.min(1, y0))) * 180 / Math.PI;
    const longitude = (Math.atan2(x, z0) - this.rotation) * 180 / Math.PI;
    label.textContent = `LAT ${latitude.toFixed(1)}° LON ${longitude.toFixed(1)}°`;
  }

  bind() {
    let startX = 0;
    let startY = 0;
    let lastX = 0;
    this.canvas.addEventListener('pointerdown', event => {
      this.dragging = true;
      this.moved = 0;
      startX = lastX = event.clientX;
      startY = event.clientY;
      this.canvas.setPointerCapture(event.pointerId);
    });
    this.canvas.addEventListener('pointermove', event => {
      this.updateCoordinates(event);
      if (!this.dragging) return;
      const dx = event.clientX - lastX;
      const dy = event.clientY - startY;
      this.moved += Math.abs(dx) + Math.abs(event.clientY - startY);
      this.rotation += dx * .008;
      this.tilt = Math.max(-1.1, Math.min(1.1, this.tilt + dy * .004));
      startY = event.clientY;
      lastX = event.clientX;
    });
    this.canvas.addEventListener('pointerup', event => {
      this.dragging = false;
      if (this.moved < 6) {
        const rect = this.canvas.getBoundingClientRect();
        const vessel = this.nearestVessel(event.clientX - rect.left, event.clientY - rect.top);
        if (vessel && this.onSelect) this.onSelect(vessel.mmsi);
      }
    });
    this.canvas.addEventListener('pointerleave', () => { this.dragging = false; document.getElementById('globe-coordinates').textContent = 'LAT — LON —'; });
  }
}

const globe = new Globe(document.getElementById('globe'));
globe.onSelect = selectVessel;

document.querySelectorAll('.layer-toggles input').forEach(input => input.addEventListener('change', () => globe.draw()));
document.getElementById('rotate-globe').addEventListener('click', event => {
  globe.autoRotate = !globe.autoRotate;
  event.currentTarget.textContent = globe.autoRotate ? 'Pausar rotação' : 'Retomar rotação';
  event.currentTarget.setAttribute('aria-pressed', String(globe.autoRotate));
  document.getElementById('globe-mode').textContent = globe.autoRotate ? 'ORTHO / AUTO' : 'ORTHO / MANUAL';
});
document.getElementById('vessel-search').addEventListener('input', event => { state.query = event.target.value; renderVessels(); });
document.querySelectorAll('.filter-button').forEach(button => button.addEventListener('click', () => {
  document.querySelectorAll('.filter-button').forEach(item => item.classList.remove('active'));
  button.classList.add('active');
  state.source = button.dataset.source;
  renderVessels();
}));
document.getElementById('simulate-link').addEventListener('click', async () => {
  const next = !state.linkDown;
  try { await api('/api/simulation/link', { method: 'POST', body: JSON.stringify({ down: next }) }); } catch (error) { }
  setLinkUI(next);
});
document.getElementById('emergency-stop').addEventListener('click', async () => {
  try {
    const result = await api('/api/safety/emergency-stop', { method: 'POST', body: '{}' });
    setSafetyUI(result.interlock);
  } catch (error) {
    setSafetyUI({ ...(state.safety || {}), emergency_stop: true, laser_enabled: false });
  }
});
document.getElementById('reset-safety').addEventListener('click', async () => {
  try {
    const result = await api('/api/safety/reset', { method: 'POST', body: '{}' });
    setSafetyUI(result.interlock);
  } catch (error) {
    setSafetyUI({ ...(state.safety || {}), emergency_stop: false, laser_enabled: false });
  }
});

updateData(fallbackVessels, fallbackSatellites);
document.getElementById('globe-loading').classList.add('hidden');
setLinkUI(false);
setSafetyUI({ dome_closed: true, rotation_ok: true, homing: true, emergency_stop: false, laser_enabled: false });
refreshData();
connectEvents();
window.setInterval(refreshData, 10000);
window.HOLOGEO = { state, globe, refreshData };
