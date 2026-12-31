package web

import (
	"encoding/json"
	"net/http"
	"sort"
	"time"

	"findnodus/server/internal/devices"
	"findnodus/server/internal/tracker"
)

type Handlers struct {
	store     *devices.Store
	hub       *tracker.Hub
	startedAt time.Time
}

func NewHandlers(store *devices.Store, hub *tracker.Hub) *Handlers {
	return &Handlers{
		store:     store,
		hub:       hub,
		startedAt: time.Now().UTC(),
	}
}

func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":         "ok",
		"service":        "findnodus-server",
		"online_devices": h.hub.OnlineCount(),
		"uptime_sec":     int(time.Since(h.startedAt).Seconds()),
	})
}

func (h *Handlers) ListDevices(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	list := h.store.List()
	type item struct {
		ID           string            `json:"id"`
		Name         string            `json:"name"`
		Platform     string            `json:"platform"`
		Online       bool              `json:"online"`
		LastLocation *devices.Location `json:"last_location,omitempty"`
		LastSeenAt   time.Time         `json:"last_seen_at"`
	}
	out := make([]item, 0, len(list))
	for _, d := range list {
		out = append(out, item{
			ID:           d.ID,
			Name:         d.Name,
			Platform:     d.Platform,
			Online:       h.hub.IsOnline(d.ID),
			LastLocation: d.LastLocation,
			LastSeenAt:   d.LastSeenAt,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Online != out[j].Online {
			return out[i].Online
		}
		return out[i].LastSeenAt.After(out[j].LastSeenAt)
	})
	_ = json.NewEncoder(w).Encode(map[string]any{
		"online":  h.hub.OnlineCount(),
		"total":   len(out),
		"devices": out,
	})
}

func (h *Handlers) FindLocation(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id := devices.NormalizeID(r.URL.Query().Get("id"))
	if len(id) != 9 {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Введите 9-значный ID устройства"})
		return
	}
	dev, err := h.store.Get(id)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Устройство не найдено"})
		return
	}
	if dev.LastLocation == nil {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Устройство ещё не передало координаты"})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"target_id":   dev.ID,
		"device_name": dev.Name,
		"online":      h.hub.IsOnline(dev.ID),
		"lat":         dev.LastLocation.Lat,
		"lng":         dev.LastLocation.Lng,
		"accuracy":    dev.LastLocation.Accuracy,
		"battery":     dev.LastLocation.Battery,
		"updated_at":  dev.LastLocation.UpdatedAt,
	})
}

func (h *Handlers) RingDevice(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id := devices.NormalizeID(r.URL.Query().Get("id"))
	if len(id) != 9 {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Введите 9-значный ID устройства"})
		return
	}
	if !h.hub.SendRing(id, "findnodus-web", 100) {
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Телефон сейчас не в сети"})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":      "ok",
		"duration_ms": 100,
	})
}

func (h *Handlers) IndexUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(indexHTML))
}

const indexHTML = `<!DOCTYPE html>
<html lang="ru">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>FindNodus — Поиск устройств</title>
<link rel="stylesheet" href="https://unpkg.com/leaflet@1.9.4/dist/leaflet.css"/>
<style>
  :root {
    --bg: #14121b; --card: #1d1a27; --input: #16131f; --border: #2f2a42;
    --lavender: #b794f4; --rose: #f4a5c4; --mint: #8ce0be; --text: #f5f2fa; --muted: #a69bb8;
  }
  * { box-sizing: border-box; margin: 0; padding: 0; }
  body { font-family: 'Segoe UI', system-ui, sans-serif; background: var(--bg); color: var(--text); min-height: 100vh; padding: 22px; }
  .wrap { max-width: 1020px; margin: 0 auto; }
  header { display: flex; align-items: center; justify-content: space-between; padding: 16px 22px; background: var(--card); border: 1px solid var(--border); border-radius: 18px; margin-bottom: 16px; }
  .logo { font-size: 22px; font-weight: 800; background: linear-gradient(90deg, var(--lavender), var(--rose)); -webkit-background-clip: text; -webkit-text-fill-color: transparent; }
  .card { background: var(--card); border: 1px solid var(--border); border-radius: 18px; padding: 18px 20px; margin-bottom: 16px; }
  .row { display: flex; gap: 10px; flex-wrap: wrap; }
  input { flex: 1; min-width: 210px; background: var(--input); border: 1px solid var(--border); color: var(--text); border-radius: 12px; padding: 12px 16px; font-size: 18px; font-family: Consolas, monospace; text-align: center; outline: none; }
  input:focus { border-color: var(--lavender); }
  button { border: none; border-radius: 12px; padding: 12px 18px; font-size: 14px; font-weight: 700; cursor: pointer; transition: 0.15s; }
  .btn-primary { background: linear-gradient(135deg, var(--lavender), var(--rose)); color: #14121b; }
  .btn-primary:hover { filter: brightness(1.07); }
  .btn-sec { background: #262135; color: var(--text); border: 1px solid var(--border); }
  .btn-sec:hover { border-color: var(--lavender); }
  .btn-sm { padding: 7px 12px; font-size: 12.5px; border-radius: 10px; }
  #msg { margin-top: 10px; font-size: 13px; color: var(--rose); min-height: 18px; }
  #meta { margin-top: 10px; font-size: 14px; color: var(--muted); display: flex; gap: 16px; flex-wrap: wrap; align-items: center; }
  .pill { padding: 4px 12px; border-radius: 20px; background: rgba(140,224,190,0.16); color: var(--mint); font-weight: 600; font-size: 12.5px; }
  .pill.off { background: rgba(244,165,196,0.14); color: var(--rose); }
  #map { height: 470px; border-radius: 16px; border: 1px solid var(--border); overflow: hidden; margin-bottom: 16px; }
  .dev-list { display: grid; grid-template-columns: repeat(auto-fill, minmax(280px, 1fr)); gap: 10px; margin-top: 12px; }
  .dev-item { background: var(--input); border: 1px solid var(--border); border-radius: 14px; padding: 12px 14px; display: flex; justify-content: space-between; align-items: center; gap: 10px; }
  .dev-id { font-family: Consolas, monospace; font-size: 16px; font-weight: 700; }
  .dev-sub { font-size: 12px; color: var(--muted); margin-top: 3px; }
</style>
</head>
<body>
<div class="wrap">
  <header>
    <div class="logo">FindNodus</div>
    <span id="onlineBadge" class="pill">Онлайн: 0</span>
  </header>

  <div class="card">
    <div class="row">
      <input id="devId" placeholder="Введите 9-значный ID телефона" autocomplete="off"/>
      <button class="btn-primary" onclick="findDevice()">Найти на карте</button>
      <button class="btn-sec" onclick="ringDevice()">Сигнал (0.1 сек)</button>
    </div>
    <div id="msg"></div>
    <div id="meta"></div>
  </div>

  <div id="map"></div>

  <div class="card">
    <div style="display:flex;justify-content:space-between;align-items:center;">
      <strong style="font-size:15px;">Устройства на сервере</strong>
      <button class="btn-sec btn-sm" onclick="loadDevices()">Обновить список</button>
    </div>
    <div id="devList" class="dev-list"></div>
  </div>
</div>
<script src="https://unpkg.com/leaflet@1.9.4/dist/leaflet.js"></script>
<script>
const map = L.map('map').setView([53.9, 27.56], 6);
L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
  maxZoom: 19,
  attribution: '&copy; OpenStreetMap contributors'
}).addTo(map);
let marker = null, circle = null;

function fmtId(id) {
  const d = (id || '').replace(/\D/g, '');
  return d.length === 9 ? d.slice(0,3) + ' ' + d.slice(3,6) + ' ' + d.slice(6,9) : id;
}

async function findDevice(overrideId) {
  if (overrideId) document.getElementById('devId').value = fmtId(overrideId);
  const id = document.getElementById('devId').value.replace(/[\s-]/g, '');
  const msg = document.getElementById('msg');
  const meta = document.getElementById('meta');
  msg.textContent = '';
  const res = await fetch('/api/find?id=' + encodeURIComponent(id));
  const d = await res.json();
  if (!res.ok) { msg.textContent = d.error || 'Ошибка поиска'; return; }

  const pos = [d.lat, d.lng];
  const osmUrl = 'https://www.openstreetmap.org/?mlat=' + d.lat.toFixed(6) + '&mlon=' + d.lng.toFixed(6) + '#map=18/' + d.lat.toFixed(6) + '/' + d.lng.toFixed(6);
  const batText = (typeof d.battery === 'number' && d.battery > 0) ? (d.battery + '%') : '—';
  const accText = (typeof d.accuracy === 'number' && d.accuracy > 0) ? ('±' + Math.round(d.accuracy) + ' м') : '—';

  if (marker) map.removeLayer(marker);
  if (circle) map.removeLayer(circle);
  marker = L.marker(pos).addTo(map)
    .bindPopup('<b>' + (d.device_name || 'FindNodus') + '</b><br>Заряд: ' + batText + '<br>Точность: ' + accText + '<br><a href="' + osmUrl + '" target="_blank">Открыть в OpenStreetMap</a>')
    .openPopup();
  circle = L.circle(pos, { radius: d.accuracy || 18, color: '#b794f4', fillColor: '#f4a5c4', fillOpacity: 0.22 }).addTo(map);
  map.setView(pos, 18);

  meta.innerHTML =
    '<span class="pill ' + (d.online ? '' : 'off') + '">' + (d.online ? '● В сети' : '● Офлайн') + '</span>' +
    '<span>Заряд: <b>' + batText + '</b></span>' +
    '<span>Точность: <b>' + accText + '</b></span>' +
    '<span>Координаты: <b>' + d.lat.toFixed(6) + ', ' + d.lng.toFixed(6) + '</b></span>' +
    '<a href="' + osmUrl + '" target="_blank" style="color:var(--lavender);font-weight:700;text-decoration:none;border-bottom:1px dashed var(--lavender)">Открыть в OpenStreetMap ↗</a>';
}

async function ringDevice(overrideId) {
  const id = (overrideId || document.getElementById('devId').value).replace(/[\s-]/g, '');
  const msg = document.getElementById('msg');
  const res = await fetch('/api/find/ring?id=' + encodeURIComponent(id), { method: 'POST' });
  const d = await res.json();
  msg.textContent = res.ok ? 'Звуковой сигнал (0.1 сек) отправлен!' : (d.error || 'Не удалось отправить сигнал');
}

async function loadDevices() {
  try {
    const res = await fetch('/api/devices');
    const data = await res.json();
    document.getElementById('onlineBadge').textContent = 'Онлайн: ' + data.online + ' / ' + data.total;
    const box = document.getElementById('devList');
    if (!data.devices || !data.devices.length) {
      box.innerHTML = '<div style="color:var(--muted);font-size:13px;">Пока нет подключённых устройств. Откройте FindNodus на телефоне.</div>';
      return;
    }
    box.innerHTML = data.devices.map(d => {
      const bat = (d.last_location && d.last_location.battery > 0) ? (d.last_location.battery + '%') : '—';
      return '<div class="dev-item">' +
        '<div>' +
          '<div class="dev-id">' + fmtId(d.id) + '</div>' +
          '<div class="dev-sub">' + (d.online ? '● В сети' : '○ Офлайн') + ' • ' + (d.name || 'Телефон') + ' • Заряд: ' + bat + '</div>' +
        '</div>' +
        '<div style="display:flex;gap:6px;">' +
          '<button class="btn-primary btn-sm" onclick="findDevice(\'' + d.id + '\')">Найти</button>' +
          '<button class="btn-sec btn-sm" onclick="ringDevice(\'' + d.id + '\')">🔔</button>' +
        '</div>' +
      '</div>';
    }).join('');
  } catch (_) {}
}

loadDevices();
setInterval(loadDevices, 8000);
</script>
</body>
</html>`
