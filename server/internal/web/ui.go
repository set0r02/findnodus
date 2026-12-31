package web

import (
	"crypto/subtle"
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
	adminUser string
	adminPass string
	startedAt time.Time
}

func NewHandlers(store *devices.Store, hub *tracker.Hub, adminUser, adminPass string) *Handlers {
	return &Handlers{
		store:     store,
		hub:       hub,
		adminUser: adminUser,
		adminPass: adminPass,
		startedAt: time.Now().UTC(),
	}
}

// RequireAdmin protects /admin and /api/admin/* with HTTP Basic Auth.
func (h *Handlers) RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		userOK := subtle.ConstantTimeCompare([]byte(user), []byte(h.adminUser)) == 1
		passOK := subtle.ConstantTimeCompare([]byte(pass), []byte(h.adminPass)) == 1
		if !ok || !userOK || !passOK {
			w.Header().Set("WWW-Authenticate", `Basic realm="FindNodus Admin"`)
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte("Требуется авторизация администратора"))
			return
		}
		next(w, r)
	}
}

func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":     "ok",
		"service":    "findnodus-server",
		"uptime_sec": int(time.Since(h.startedAt).Seconds()),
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

func (h *Handlers) RedirectToFind(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, "/find", http.StatusFound)
}

func (h *Handlers) FindUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(findHTML))
}

func (h *Handlers) AdminUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(adminHTML))
}

const findHTML = `<!DOCTYPE html>
<html lang="ru">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>FindNodus — Поиск устройства</title>
<link rel="stylesheet" href="https://unpkg.com/leaflet@1.9.4/dist/leaflet.css"/>
<style>
  :root {
    --bg: #14121b; --card: #1d1a27; --input: #16131f; --border: #2f2a42;
    --lavender: #b794f4; --rose: #f4a5c4; --mint: #8ce0be; --text: #f5f2fa; --muted: #a69bb8;
  }
  * { box-sizing: border-box; margin: 0; padding: 0; }
  body { font-family: 'Segoe UI', system-ui, sans-serif; background: var(--bg); color: var(--text); min-height: 100vh; padding: 22px; }
  .wrap { max-width: 980px; margin: 0 auto; }
  header { display: flex; align-items: center; justify-content: space-between; padding: 16px 22px; background: var(--card); border: 1px solid var(--border); border-radius: 18px; margin-bottom: 16px; }
  .logo { font-size: 22px; font-weight: 800; background: linear-gradient(90deg, var(--lavender), var(--rose)); -webkit-background-clip: text; -webkit-text-fill-color: transparent; }
  .card { background: var(--card); border: 1px solid var(--border); border-radius: 18px; padding: 18px 20px; margin-bottom: 16px; }
  .row { display: flex; gap: 10px; flex-wrap: wrap; }
  input { flex: 1; min-width: 220px; background: var(--input); border: 1px solid var(--border); color: var(--text); border-radius: 12px; padding: 12px 16px; font-size: 18px; font-family: Consolas, monospace; text-align: center; outline: none; }
  input:focus { border-color: var(--lavender); }
  button { border: none; border-radius: 12px; padding: 12px 18px; font-size: 14px; font-weight: 700; cursor: pointer; transition: 0.15s; }
  .btn-primary { background: linear-gradient(135deg, var(--lavender), var(--rose)); color: #14121b; }
  .btn-primary:hover { filter: brightness(1.07); }
  .btn-sec { background: #262135; color: var(--text); border: 1px solid var(--border); }
  .btn-sec:hover { border-color: var(--lavender); }
  #msg { margin-top: 10px; font-size: 13px; color: var(--rose); min-height: 18px; }
  #meta { margin-top: 10px; font-size: 14px; color: var(--muted); display: flex; gap: 16px; flex-wrap: wrap; align-items: center; }
  .pill { padding: 4px 12px; border-radius: 20px; background: rgba(140,224,190,0.16); color: var(--mint); font-weight: 600; font-size: 12.5px; }
  .pill.off { background: rgba(244,165,196,0.14); color: var(--rose); }
  #map { height: 520px; border-radius: 16px; border: 1px solid var(--border); overflow: hidden; }
  .fn-pin { display: flex; align-items: center; gap: 6px; background: #1d1a27; color: #f5f2fa; border: 2px solid #b794f4; border-radius: 999px; padding: 5px 11px 5px 7px; font-size: 12.5px; font-weight: 700; white-space: nowrap; box-shadow: 0 6px 20px rgba(0,0,0,0.45); }
  .fn-dot { width: 22px; height: 22px; border-radius: 50%; background: linear-gradient(135deg, #b794f4, #f4a5c4); color: #14121b; display: inline-flex; align-items: center; justify-content: center; font-size: 12px; }
</style>
</head>
<body>
<div class="wrap">
  <header>
    <div class="logo">FindNodus</div>
    <span style="font-size:13px;color:var(--muted)">Приватный поиск устройства по ID</span>
  </header>

  <div class="card">
    <div class="row">
      <input id="devId" placeholder="Введите ваш 9-значный ID" autocomplete="off" onkeydown="if(event.key==='Enter')findDevice()"/>
      <button class="btn-primary" onclick="findDevice()">Найти на карте</button>
      <button class="btn-sec" onclick="ringDevice()">Сигнал (0.1 сек)</button>
    </div>
    <div id="msg"></div>
    <div id="meta"></div>
  </div>

  <div id="map"></div>
</div>
<script src="https://unpkg.com/leaflet@1.9.4/dist/leaflet.js"></script>
<script>
const map = L.map('map').setView([53.9, 27.56], 5);
L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
  maxZoom: 19,
  attribution: '&copy; OpenStreetMap contributors'
}).addTo(map);
let marker = null, circle = null;

function fmtId(id) {
  const d = (id || '').replace(/\D/g, '');
  return d.length === 9 ? d.slice(0,3) + ' ' + d.slice(3,6) + ' ' + d.slice(6,9) : id;
}

async function findDevice() {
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

  const icon = L.divIcon({
    className: '',
    html: '<div class="fn-pin"><span class="fn-dot">📱</span><span>' + fmtId(d.target_id) + '</span></div>',
    iconSize: [140, 34],
    iconAnchor: [18, 17]
  });

  marker = L.marker(pos, { icon }).addTo(map)
    .bindPopup('<b>' + (d.device_name || 'FindNodus') + '</b><br>Заряд: ' + batText + '<br>Точность: ' + accText + '<br><a href="' + osmUrl + '" target="_blank">Открыть в OpenStreetMap</a>');
  circle = L.circle(pos, { radius: d.accuracy || 18, color: '#b794f4', fillColor: '#f4a5c4', fillOpacity: 0.22 }).addTo(map);

  map.flyTo(pos, 18, { duration: 0.85 });

  meta.innerHTML =
    '<span class="pill ' + (d.online ? '' : 'off') + '">' + (d.online ? '● В сети' : '● Офлайн') + '</span>' +
    '<span>Заряд: <b>' + batText + '</b></span>' +
    '<span>Точность: <b>' + accText + '</b></span>' +
    '<span>Координаты: <b>' + d.lat.toFixed(6) + ', ' + d.lng.toFixed(6) + '</b></span>' +
    '<a href="' + osmUrl + '" target="_blank" style="color:var(--lavender);font-weight:700;text-decoration:none;border-bottom:1px dashed var(--lavender)">Открыть в OpenStreetMap ↗</a>';
}

async function ringDevice() {
  const id = document.getElementById('devId').value.replace(/[\s-]/g, '');
  const msg = document.getElementById('msg');
  const res = await fetch('/api/find/ring?id=' + encodeURIComponent(id), { method: 'POST' });
  const d = await res.json();
  msg.textContent = res.ok ? 'Звуковой сигнал (0.1 сек) отправлен!' : (d.error || 'Не удалось отправить сигнал');
}
</script>
</body>
</html>`

const adminHTML = `<!DOCTYPE html>
<html lang="ru">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>FindNodus Admin — Все устройства</title>
<link rel="stylesheet" href="https://unpkg.com/leaflet@1.9.4/dist/leaflet.css"/>
<style>
  :root {
    --bg: #14121b; --card: #1d1a27; --input: #16131f; --border: #2f2a42;
    --lavender: #b794f4; --rose: #f4a5c4; --mint: #8ce0be; --text: #f5f2fa; --muted: #a69bb8;
  }
  * { box-sizing: border-box; margin: 0; padding: 0; }
  body { font-family: 'Segoe UI', system-ui, sans-serif; background: var(--bg); color: var(--text); min-height: 100vh; padding: 22px; }
  .wrap { max-width: 1120px; margin: 0 auto; }
  header { display: flex; align-items: center; justify-content: space-between; padding: 16px 22px; background: var(--card); border: 1px solid var(--border); border-radius: 18px; margin-bottom: 16px; gap: 12px; flex-wrap: wrap; }
  .logo { font-size: 22px; font-weight: 800; background: linear-gradient(90deg, var(--lavender), var(--rose)); -webkit-background-clip: text; -webkit-text-fill-color: transparent; }
  .card { background: var(--card); border: 1px solid var(--border); border-radius: 18px; padding: 18px 20px; margin-bottom: 16px; }
  button { border: none; border-radius: 12px; padding: 10px 16px; font-size: 13.5px; font-weight: 700; cursor: pointer; transition: 0.15s; }
  .btn-primary { background: linear-gradient(135deg, var(--lavender), var(--rose)); color: #14121b; }
  .btn-primary:hover { filter: brightness(1.07); }
  .btn-sec { background: #262135; color: var(--text); border: 1px solid var(--border); }
  .btn-sec:hover { border-color: var(--lavender); }
  .btn-sm { padding: 7px 12px; font-size: 12.5px; border-radius: 10px; }
  .pill { padding: 4px 12px; border-radius: 20px; background: rgba(140,224,190,0.16); color: var(--mint); font-weight: 600; font-size: 12.5px; }
  #msg { margin-bottom: 10px; font-size: 13px; color: var(--rose); min-height: 18px; }
  #map { height: 500px; border-radius: 16px; border: 1px solid var(--border); overflow: hidden; margin-bottom: 16px; }
  .dev-list { display: grid; grid-template-columns: repeat(auto-fill, minmax(300px, 1fr)); gap: 10px; margin-top: 12px; }
  .dev-item { background: var(--input); border: 1px solid var(--border); border-radius: 14px; padding: 12px 14px; display: flex; justify-content: space-between; align-items: center; gap: 10px; }
  .dev-id { font-family: Consolas, monospace; font-size: 16px; font-weight: 700; }
  .dev-sub { font-size: 12px; color: var(--muted); margin-top: 3px; }
  .fn-badge { display: flex; align-items: center; gap: 6px; background: #1d1a27; color: #f5f2fa; border: 2px solid #8ce0be; border-radius: 999px; padding: 4px 10px 4px 6px; font-size: 12px; font-weight: 700; white-space: nowrap; box-shadow: 0 5px 16px rgba(0,0,0,0.45); }
  .fn-badge.offline { border-color: #f4a5c4; opacity: 0.85; }
  .fn-icon { width: 22px; height: 22px; border-radius: 50%; background: linear-gradient(135deg, #b794f4, #f4a5c4); color: #14121b; display: inline-flex; align-items: center; justify-content: center; font-size: 12px; }
</style>
</head>
<body>
<div class="wrap">
  <header>
    <div style="display:flex;align-items:center;gap:12px;">
      <div class="logo">FindNodus Admin</div>
      <span id="onlineBadge" class="pill">Онлайн: 0 / 0</span>
    </div>
    <div style="display:flex;gap:8px;">
      <button class="btn-primary btn-sm" onclick="fitAllMarkers()">Показать всех</button>
      <button class="btn-sec btn-sm" onclick="loadDevices(true)">Обновить</button>
    </div>
  </header>

  <div id="msg"></div>
  <div id="map"></div>

  <div class="card">
    <strong style="font-size:15px;">Все подключённые устройства</strong>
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

const markers = {};
const circles = {};
let firstFitDone = false;

function fmtId(id) {
  const d = (id || '').replace(/\D/g, '');
  return d.length === 9 ? d.slice(0,3) + ' ' + d.slice(3,6) + ' ' + d.slice(6,9) : id;
}

function focusDevice(id, lat, lng) {
  map.flyTo([lat, lng], 18, { duration: 0.85 });
  if (markers[id]) markers[id].openPopup();
}

function fitAllMarkers() {
  const pts = Object.values(markers).map(m => m.getLatLng());
  if (pts.length === 1) {
    map.flyTo(pts[0], 17, { duration: 0.8 });
  } else if (pts.length > 1) {
    map.flyToBounds(L.latLngBounds(pts).pad(0.25), { duration: 0.8 });
  }
}

async function ringDevice(id) {
  const msg = document.getElementById('msg');
  const res = await fetch('/api/find/ring?id=' + encodeURIComponent(id), { method: 'POST' });
  const d = await res.json();
  msg.textContent = res.ok ? ('Сигнал (0.1 сек) отправлен на ' + fmtId(id)) : (d.error || 'Не удалось отправить сигнал');
}

async function loadDevices(shouldFit) {
  try {
    const res = await fetch('/api/admin/devices');
    if (!res.ok) return;
    const data = await res.json();
    document.getElementById('onlineBadge').textContent = 'Онлайн: ' + data.online + ' / ' + data.total;
    const box = document.getElementById('devList');

    if (!data.devices || !data.devices.length) {
      box.innerHTML = '<div style="color:var(--muted);font-size:13px;">Пока нет устройств на сервере.</div>';
      return;
    }

    const seen = new Set();
    box.innerHTML = data.devices.map(d => {
      seen.add(d.id);
      const loc = d.last_location;
      const bat = (loc && loc.battery > 0) ? (loc.battery + '%') : '—';
      const acc = (loc && loc.accuracy > 0) ? ('±' + Math.round(loc.accuracy) + ' м') : '—';
      const emoji = (d.platform === 'ios') ? '🍏' : '📱';

      if (loc && typeof loc.lat === 'number' && typeof loc.lng === 'number') {
        const pos = [loc.lat, loc.lng];
        const osmUrl = 'https://www.openstreetmap.org/?mlat=' + loc.lat.toFixed(6) + '&mlon=' + loc.lng.toFixed(6) + '#map=18/' + loc.lat.toFixed(6) + '/' + loc.lng.toFixed(6);
        const icon = L.divIcon({
          className: '',
          html: '<div class="fn-badge ' + (d.online ? '' : 'offline') + '"><span class="fn-icon">' + emoji + '</span><span>' + fmtId(d.id) + ' • ' + bat + '</span></div>',
          iconSize: [168, 34],
          iconAnchor: [18, 17]
        });
        const popup = '<b>' + emoji + ' ' + (d.name || 'FindNodus') + '</b><br>ID: ' + fmtId(d.id) + '<br>Статус: ' + (d.online ? 'В сети' : 'Офлайн') + '<br>Заряд: ' + bat + ' • Точность: ' + acc + '<br><a href="' + osmUrl + '" target="_blank">Открыть в OpenStreetMap</a>';

        if (markers[d.id]) {
          markers[d.id].setLatLng(pos).setIcon(icon).setPopupContent(popup);
          circles[d.id].setLatLng(pos).setRadius(loc.accuracy || 18);
        } else {
          markers[d.id] = L.marker(pos, { icon }).addTo(map).bindPopup(popup);
          circles[d.id] = L.circle(pos, { radius: loc.accuracy || 18, color: d.online ? '#8ce0be' : '#f4a5c4', fillColor: '#b794f4', fillOpacity: 0.16 }).addTo(map);
        }
      }

      const focusBtn = (loc && typeof loc.lat === 'number')
        ? '<button class="btn-primary btn-sm" onclick="focusDevice(\'' + d.id + '\',' + loc.lat + ',' + loc.lng + ')">Найти</button>'
        : '';

      return '<div class="dev-item">' +
        '<div>' +
          '<div class="dev-id">' + emoji + ' ' + fmtId(d.id) + '</div>' +
          '<div class="dev-sub">' + (d.online ? '● В сети' : '○ Офлайн') + ' • ' + (d.name || 'Телефон') + ' • Заряд: ' + bat + '</div>' +
        '</div>' +
        '<div style="display:flex;gap:6px;">' +
          focusBtn +
          '<button class="btn-sec btn-sm" onclick="ringDevice(\'' + d.id + '\')">🔔</button>' +
        '</div>' +
      '</div>';
    }).join('');

    for (const id of Object.keys(markers)) {
      if (!seen.has(id)) {
        map.removeLayer(markers[id]);
        map.removeLayer(circles[id]);
        delete markers[id];
        delete circles[id];
      }
    }

    if (!firstFitDone || shouldFit) {
      firstFitDone = true;
      fitAllMarkers();
    }
  } catch (_) {}
}

loadDevices(true);
setInterval(() => loadDevices(false), 6000);
</script>
</body>
</html>`
