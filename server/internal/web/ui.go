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
		ID           string               `json:"id"`
		Name         string               `json:"name"`
		Platform     string               `json:"platform"`
		Online       bool                 `json:"online"`
		LastLocation *devices.Location    `json:"last_location,omitempty"`
		History      []devices.RoutePoint `json:"history,omitempty"`
		LastSeenAt   time.Time            `json:"last_seen_at"`
	}
	out := make([]item, 0, len(list))
	for _, d := range list {
		out = append(out, item{
			ID:           d.ID,
			Name:         d.Name,
			Platform:     d.Platform,
			Online:       h.hub.IsOnline(d.ID),
			LastLocation: d.LastLocation,
			History:      d.History,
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
		"platform":    dev.Platform,
		"online":      h.hub.IsOnline(dev.ID),
		"lat":         dev.LastLocation.Lat,
		"lng":         dev.LastLocation.Lng,
		"accuracy":    dev.LastLocation.Accuracy,
		"battery":     dev.LastLocation.Battery,
		"is_charging": dev.LastLocation.IsCharging,
		"wifi_ssid":   dev.LastLocation.WifiSSID,
		"speed_kmh":   dev.LastLocation.SpeedKmh,
		"last_gasp":   dev.LastLocation.LastGasp,
		"updated_at":  dev.LastLocation.UpdatedAt,
		"history":     dev.History,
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
	if !h.hub.SendRing(id, "findnodus-web", 500) {
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Телефон сейчас не в сети"})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":      "ok",
		"duration_ms": 500,
	})
}

func (h *Handlers) FlashDevice(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id := devices.NormalizeID(r.URL.Query().Get("id"))
	if len(id) != 9 {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Введите 9-значный ID устройства"})
		return
	}
	if !h.hub.SendFlash(id, "findnodus-web", 500) {
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Телефон сейчас не в сети"})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":      "ok",
		"duration_ms": 500,
	})
}

func (h *Handlers) LostModeDevice(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id := devices.NormalizeID(r.URL.Query().Get("id"))
	if len(id) != 9 {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Введите 9-значный ID устройства"})
		return
	}
	var body struct {
		Message string `json:"message"`
		Phone   string `json:"phone"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	delivered, queued := h.hub.SendLostMode(id, "findnodus-web", body.Message, body.Phone)
	if !delivered && !queued {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Устройство не найдено"})
		return
	}
	if queued {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "queued",
			"info":   "Телефон сейчас офлайн — режим пропажи сработает автоматически, как только он включится!",
		})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status": "ok",
		"info":   "Экран «Режим пропажи» и тревога (3 сек) отправлены на телефон!",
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

const sharedCSS = `
  :root {
    --bg: #14121b;
    --surface: #1e1b29;
    --surface-soft: #272236;
    --input: #171420;
    --border: #332d45;
    --lavender: #b794f4;
    --rose: #f4a5c4;
    --mint: #8ce0be;
    --coral: #f2969e;
    --amber: #f7d08a;
    --text: #f4f1fa;
    --muted: #a9a2be;
    --dim: #7b7394;
  }
  * { box-sizing: border-box; margin: 0; padding: 0; }
  body {
    font-family: 'Segoe UI', -apple-system, BlinkMacSystemFont, Roboto, sans-serif;
    background: radial-gradient(circle at 50% -12%, #251e38 0%, var(--bg) 56%);
    color: var(--text);
    min-height: 100vh;
    padding: 24px 18px 36px;
    -webkit-font-smoothing: antialiased;
  }
  .wrap { max-width: 1040px; margin: 0 auto; }
  header {
    display: flex; align-items: center; justify-content: space-between; gap: 14px; flex-wrap: wrap;
    padding: 15px 22px;
    background: linear-gradient(135deg, #211d2d, #1c1826);
    border: 1px solid var(--border);
    border-radius: 22px;
    margin-bottom: 16px;
    box-shadow: 0 12px 32px rgba(0,0,0,0.28);
  }
  .brand { display: flex; align-items: center; gap: 12px; }
  .brand-badge {
    width: 38px; height: 38px; border-radius: 13px;
    background: linear-gradient(135deg, var(--lavender), var(--rose));
    display: inline-flex; align-items: center; justify-content: center;
    box-shadow: 0 6px 18px rgba(183, 148, 244, 0.28);
  }
  .brand-title {
    font-size: 20px; font-weight: 700; letter-spacing: 0.2px;
    background: linear-gradient(90deg, var(--lavender), var(--rose));
    -webkit-background-clip: text; -webkit-text-fill-color: transparent;
  }
  .brand-sub { font-size: 12.5px; color: var(--muted); }
  .card {
    background: linear-gradient(135deg, #211d2d, #1c1826);
    border: 1px solid var(--border);
    border-radius: 22px;
    padding: 20px 22px;
    margin-bottom: 16px;
    box-shadow: 0 10px 28px rgba(0,0,0,0.22);
  }
  .controls { display: flex; gap: 10px; flex-wrap: wrap; align-items: stretch; }
  input {
    flex: 1; min-width: 220px;
    background: var(--input); border: 1px solid var(--border); color: var(--text);
    border-radius: 15px; padding: 13px 18px;
    font-size: 19px; font-weight: 600; letter-spacing: 2.2px; text-align: center;
    outline: none; transition: border-color 0.18s, box-shadow 0.18s;
  }
  input::placeholder { color: var(--dim); letter-spacing: 0.4px; font-size: 14.5px; font-weight: 400; }
  input:focus { border-color: var(--lavender); box-shadow: 0 0 0 3px rgba(183, 148, 244, 0.16); }
  button {
    border: none; border-radius: 15px; padding: 0 18px; height: 48px;
    font-size: 13.5px; font-weight: 700; cursor: pointer;
    display: inline-flex; align-items: center; justify-content: center; gap: 7px;
    transition: transform 0.12s, filter 0.15s, border-color 0.15s;
  }
  button:active { transform: scale(0.98); }
  .btn-primary { background: linear-gradient(135deg, var(--lavender), var(--rose)); color: #181422; }
  .btn-primary:hover { filter: brightness(1.07); }
  .btn-rose { background: rgba(244, 165, 196, 0.12); color: var(--rose); border: 1px solid rgba(244, 165, 196, 0.42); }
  .btn-rose:hover { background: rgba(244, 165, 196, 0.19); }
  .btn-amber { background: rgba(247, 208, 138, 0.12); color: var(--amber); border: 1px solid rgba(247, 208, 138, 0.42); }
  .btn-amber:hover { background: rgba(247, 208, 138, 0.19); }
  .btn-ghost { background: var(--surface-soft); color: var(--text); border: 1px solid var(--border); }
  .btn-ghost:hover { border-color: var(--lavender); }
  .btn-sm { height: 36px; padding: 0 12px; font-size: 12.5px; border-radius: 11px; }
  #msg { margin-top: 10px; font-size: 13px; color: var(--rose); min-height: 18px; font-weight: 500; }
  .chips { margin-top: 12px; display: flex; gap: 9px; flex-wrap: wrap; align-items: center; }
  .chip {
    display: inline-flex; align-items: center; gap: 6px;
    padding: 6px 12px; border-radius: 999px;
    background: var(--input); border: 1px solid var(--border);
    font-size: 12.5px; font-weight: 600; color: var(--text);
  }
  .chip.online { background: rgba(140, 224, 190, 0.12); border-color: rgba(140, 224, 190, 0.36); color: var(--mint); }
  .chip.offline { background: rgba(242, 150, 158, 0.12); border-color: rgba(242, 150, 158, 0.36); color: var(--coral); }
  .chip.charging { background: rgba(247, 208, 138, 0.12); border-color: rgba(247, 208, 138, 0.38); color: var(--amber); }
  .chip.wifi { background: rgba(183, 148, 244, 0.12); border-color: rgba(183, 148, 244, 0.36); color: var(--lavender); }
  .chip.danger { background: rgba(242, 150, 158, 0.18); border-color: rgba(242, 150, 158, 0.5); color: var(--coral); }
  .chip-link { text-decoration: none; color: var(--lavender); border-color: rgba(183, 148, 244, 0.4); }
  .chip-link:hover { background: rgba(183, 148, 244, 0.16); }
  #map { height: 510px; border-radius: 20px; border: 1px solid var(--border); overflow: hidden; box-shadow: 0 12px 30px rgba(0,0,0,0.28); }
  .fn-marker {
    display: inline-flex; align-items: center; gap: 7px;
    background: rgba(26, 23, 36, 0.94); color: var(--text);
    border: 2px solid var(--lavender); border-radius: 999px;
    padding: 5px 12px 5px 6px; font-size: 12.5px; font-weight: 700; white-space: nowrap;
    box-shadow: 0 8px 22px rgba(0,0,0,0.45);
  }
  .fn-marker.online { border-color: var(--mint); }
  .fn-marker.offline { border-color: var(--rose); opacity: 0.9; }
  .fn-dot {
    width: 24px; height: 24px; border-radius: 50%;
    background: linear-gradient(135deg, var(--lavender), var(--rose));
    color: #181422; display: inline-flex; align-items: center; justify-content: center;
  }
  .leaflet-popup-content-wrapper {
    background: #1e1b29 !important; color: #f4f1fa !important;
    border: 1px solid #332d45; border-radius: 16px !important;
    box-shadow: 0 12px 28px rgba(0,0,0,0.45) !important;
  }
  .leaflet-popup-tip { background: #1e1b29 !important; }
  .leaflet-popup-content { margin: 12px 14px !important; font-size: 13px; line-height: 1.55; }
  .leaflet-popup-content a { color: #b794f4; font-weight: 600; text-decoration: none; }
  .dev-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(310px, 1fr)); gap: 12px; margin-top: 14px; }
  .dev-card {
    background: var(--input); border: 1px solid var(--border); border-radius: 16px;
    padding: 14px 16px; display: flex; flex-direction: column; gap: 10px;
  }
  .dev-top { display: flex; justify-content: space-between; align-items: center; gap: 8px; }
  .dev-id { font-size: 16.5px; font-weight: 700; letter-spacing: 1px; }
  .dev-actions { display: flex; gap: 6px; }
`

const sharedSVGs = `
const ICONS = {
  pin: '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M12 22s7-6.2 7-12a7 7 0 1 0-14 0c0 5.8 7 12 7 12z"/><circle cx="12" cy="10" r="2.5"/></svg>',
  bolt: '<svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor"><path d="M13 2L4.5 13.5h6L9.5 22 19.5 10.5h-6L13 2z"/></svg>',
  battery: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="7" width="17" height="10" rx="2.5"/><path d="M22 10v4"/></svg>',
  wifi: '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12.55a11 11 0 0 1 14.08 0"/><path d="M8.53 16.11a6 6 0 0 1 6.95 0"/><circle cx="12" cy="19.5" r="1" fill="currentColor"/></svg>',
  speed: '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 14l4-4"/><path d="M3.34 19a10 10 0 1 1 17.32 0"/></svg>',
  route: '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><circle cx="6" cy="19" r="3"/><path d="M9 19h8.5a3.5 3.5 0 0 0 0-7h-11a3.5 3.5 0 0 1 0-7H15"/><circle cx="18" cy="5" r="3"/></svg>',
  bell: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"/><path d="M13.73 21a2 2 0 0 1-3.46 0"/></svg>',
  flash: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M13 2L3 14h9l-1 8 10-12h-9l1-8z"/></svg>'
};

function fmtId(id) {
  const d = (id || '').replace(/\D/g, '');
  return d.length === 9 ? d.slice(0,3) + ' ' + d.slice(3,6) + ' ' + d.slice(6,9) : id;
}

function escapeHtml(s) {
  return String(s || '').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
}

function buildStatusChips(d, osmUrl, historyCount) {
  const chips = [];
  if (!d.online && (d.last_gasp || (typeof d.battery === 'number' && d.battery > 0 && d.battery <= 5))) {
    chips.push('<span class="chip danger">' + ICONS.battery + ' Разряжен — последняя точка</span>');
  } else {
    chips.push('<span class="chip ' + (d.online ? 'online' : 'offline') + '">● ' + (d.online ? 'В сети' : 'Офлайн') + '</span>');
  }

  if (typeof d.battery === 'number' && d.battery > 0) {
    if (d.is_charging) {
      chips.push('<span class="chip charging">' + ICONS.bolt + ' Заряжается • ' + d.battery + '%</span>');
    } else {
      chips.push('<span class="chip">' + ICONS.battery + ' ' + d.battery + '%</span>');
    }
  }

  if (d.wifi_ssid) {
    chips.push('<span class="chip wifi">' + ICONS.wifi + ' Wi-Fi: ' + escapeHtml(d.wifi_ssid) + '</span>');
  }

  if (typeof d.speed_kmh === 'number' && d.speed_kmh >= 1.5) {
    chips.push('<span class="chip offline">' + ICONS.speed + ' В движении • ' + d.speed_kmh.toFixed(1) + ' км/ч</span>');
  } else {
    chips.push('<span class="chip">' + ICONS.speed + ' На месте</span>');
  }

  if (typeof d.accuracy === 'number' && d.accuracy > 0) {
    chips.push('<span class="chip">±' + Math.round(d.accuracy) + ' м</span>');
  }

  if (historyCount > 1) {
    chips.push('<span class="chip wifi">' + ICONS.route + ' Маршрут 6ч (' + historyCount + ' т.)</span>');
  }

  if (osmUrl) {
    chips.push('<a class="chip chip-link" href="' + osmUrl + '" target="_blank">OpenStreetMap ↗</a>');
  }
  return chips.join('');
}
`

const findHTML = `<!DOCTYPE html>
<html lang="ru">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>FindNodus — Поиск устройства</title>
<link rel="stylesheet" href="https://unpkg.com/leaflet@1.9.4/dist/leaflet.css"/>
<style>` + sharedCSS + `</style>
</head>
<body>
<div class="wrap">
  <header>
    <div class="brand">
      <div class="brand-badge">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="#181422" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M12 22s7-6.2 7-12a7 7 0 1 0-14 0c0 5.8 7 12 7 12z"/><circle cx="12" cy="10" r="2.5"/></svg>
      </div>
      <div>
        <div class="brand-title">FindNodus</div>
        <div class="brand-sub">Спокойный и точный поиск устройства</div>
      </div>
    </div>
    <span class="chip wifi">Приватный доступ по ID</span>
  </header>

  <div class="card">
    <div class="controls">
      <input id="devId" placeholder="Введите ваш 9-значный ID" autocomplete="off" onkeydown="if(event.key==='Enter')findDevice()"/>
      <button class="btn-primary" onclick="findDevice()">Найти на карте</button>
      <button class="btn-rose" onclick="ringDevice()">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"/><path d="M13.73 21a2 2 0 0 1-3.46 0"/></svg>
        Сигнал 0.5с
      </button>
      <button class="btn-amber" onclick="flashDevice()">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><path d="M13 2L3 14h9l-1 8 10-12h-9l1-8z"/></svg>
        Вспышка 0.5с
      </button>
      <button class="btn-ghost" onclick="toggleLostPanel()">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/></svg>
        Режим пропажи
      </button>
    </div>
    <div id="lostPanel" style="display:none;margin-top:12px;padding:14px;border-radius:16px;background:var(--input);border:1px solid var(--border);">
      <div style="font-size:13px;color:var(--muted);margin-bottom:10px;">Показать сообщение и номер телефона поверх экрана (даже если телефон заблокирован):</div>
      <div class="controls">
        <input id="lostMsg" value="Телефон потерян! Пожалуйста, свяжитесь с владельцем." style="font-size:14px;letter-spacing:0.2px;text-align:left;"/>
        <input id="lostPhone" placeholder="+375 29 000-00-00" style="max-width:230px;font-size:15px;letter-spacing:0.6px;"/>
        <button class="btn-primary" onclick="sendLostMode()">Отправить на экран</button>
      </div>
    </div>
    <div id="msg"></div>
    <div id="meta" class="chips"></div>
  </div>

  <div id="map"></div>
</div>
<script src="https://unpkg.com/leaflet@1.9.4/dist/leaflet.js"></script>
<script>
` + sharedSVGs + `
const map = L.map('map').setView([53.9, 27.56], 5);
L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
  maxZoom: 19,
  attribution: '&copy; OpenStreetMap contributors'
}).addTo(map);
let marker = null, circle = null, routeLine = null, routeDots = [];

function clearRoute() {
  if (routeLine) { map.removeLayer(routeLine); routeLine = null; }
  routeDots.forEach(d => map.removeLayer(d));
  routeDots = [];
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

  if (marker) map.removeLayer(marker);
  if (circle) map.removeLayer(circle);
  clearRoute();

  const hist = Array.isArray(d.history) ? d.history : [];
  if (hist.length > 1) {
    const pts = hist.map(p => [p.lat, p.lng]);
    routeLine = L.polyline(pts, {
      color: '#b794f4', weight: 4, opacity: 0.85, dashArray: '8 6'
    }).addTo(map);
    hist.forEach((p, idx) => {
      if (idx === hist.length - 1) return;
      const dot = L.circleMarker([p.lat, p.lng], {
        radius: 4, color: '#f4a5c4', fillColor: '#1e1b29', fillOpacity: 1, weight: 2
      }).addTo(map);
      routeDots.push(dot);
    });
  }

  const batPart = (typeof d.battery === 'number' && d.battery > 0) ? (' • ' + (d.is_charging ? '⚡' : '') + d.battery + '%') : '';
  const icon = L.divIcon({
    className: '',
    html: '<div class="fn-marker ' + (d.online ? 'online' : 'offline') + '"><span class="fn-dot">' + ICONS.pin + '</span><span>' + fmtId(d.target_id) + batPart + '</span></div>',
    iconSize: [165, 36],
    iconAnchor: [18, 18]
  });

  const wifiLine = d.wifi_ssid ? ('<br>Wi-Fi: <b>' + escapeHtml(d.wifi_ssid) + '</b>') : '';
  const speedLine = (typeof d.speed_kmh === 'number' && d.speed_kmh >= 1.5)
    ? ('<br>Скорость: <b>' + d.speed_kmh.toFixed(1) + ' км/ч</b>')
    : '<br>Статус движения: <b>На месте</b>';

  marker = L.marker(pos, { icon }).addTo(map)
    .bindPopup('<b>' + escapeHtml(d.device_name || 'FindNodus') + '</b>' + wifiLine + speedLine + '<br><a href="' + osmUrl + '" target="_blank">Открыть в OpenStreetMap ↗</a>');
  circle = L.circle(pos, { radius: d.accuracy || 18, color: '#b794f4', fillColor: '#f4a5c4', fillOpacity: 0.18, weight: 1.5 }).addTo(map);

  map.flyTo(pos, 18, { duration: 0.85 });
  meta.innerHTML = buildStatusChips(d, osmUrl, hist.length);
}

async function ringDevice() {
  const id = document.getElementById('devId').value.replace(/[\s-]/g, '');
  const msg = document.getElementById('msg');
  const res = await fetch('/api/find/ring?id=' + encodeURIComponent(id), { method: 'POST' });
  const d = await res.json();
  msg.textContent = res.ok ? 'Звуковой сигнал (0.5 сек) отправлен!' : (d.error || 'Не удалось отправить сигнал');
}

async function flashDevice() {
  const id = document.getElementById('devId').value.replace(/[\s-]/g, '');
  const msg = document.getElementById('msg');
  const res = await fetch('/api/find/flash?id=' + encodeURIComponent(id), { method: 'POST' });
  const d = await res.json();
  msg.textContent = res.ok ? 'Вспышка фонарика (0.5 сек) отправлена!' : (d.error || 'Не удалось включить вспышку');
}

function toggleLostPanel() {
  const p = document.getElementById('lostPanel');
  p.style.display = (p.style.display === 'none') ? 'block' : 'none';
}

async function sendLostMode() {
  const id = document.getElementById('devId').value.replace(/[\s-]/g, '');
  const message = document.getElementById('lostMsg').value.trim();
  const phone = document.getElementById('lostPhone').value.trim();
  const msg = document.getElementById('msg');
  const res = await fetch('/api/find/lost?id=' + encodeURIComponent(id), {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ message, phone })
  });
  const d = await res.json();
  msg.textContent = res.ok ? (d.info || 'Экран «Режим пропажи» отправлен на телефон!') : (d.error || 'Не удалось отправить');
}
</script>
</body>
</html>`

const adminHTML = `<!DOCTYPE html>
<html lang="ru">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>FindNodus Admin — Карта всех устройств</title>
<link rel="stylesheet" href="https://unpkg.com/leaflet@1.9.4/dist/leaflet.css"/>
<style>` + sharedCSS + `</style>
</head>
<body>
<div class="wrap">
  <header>
    <div class="brand">
      <div class="brand-badge">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="#181422" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M12 22s7-6.2 7-12a7 7 0 1 0-14 0c0 5.8 7 12 7 12z"/><circle cx="12" cy="10" r="2.5"/></svg>
      </div>
      <div>
        <div class="brand-title">FindNodus Admin</div>
        <div class="brand-sub">Все устройства и маршруты за 6 часов</div>
      </div>
    </div>
    <div style="display:flex;gap:8px;align-items:center;flex-wrap:wrap;">
      <span id="onlineBadge" class="chip online">Онлайн: 0 / 0</span>
      <button class="btn-primary btn-sm" onclick="fitAllMarkers()">Показать всех</button>
      <button class="btn-ghost btn-sm" onclick="loadDevices(true)">Обновить</button>
    </div>
  </header>

  <div id="msg"></div>
  <div id="map"></div>

  <div class="card" style="margin-top:16px;">
    <div style="font-size:15px;font-weight:700;">Подключённые устройства</div>
    <div id="devList" class="dev-grid"></div>
  </div>

  <div class="card">
    <div style="display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:8px;margin-bottom:12px;">
      <div style="font-size:15px;font-weight:700;">Обновления приложения (Android APK)</div>
      <span id="curVerBadge" class="chip wifi">Версия на сервере: не загружена</span>
    </div>
    <div class="controls">
      <input id="apkVer" placeholder="Версия, например 1.0.2" style="max-width:220px;font-size:15px;letter-spacing:0.6px;"/>
      <input id="apkNotes" placeholder="Что нового (необязательно)" style="font-size:14px;letter-spacing:0.2px;text-align:left;"/>
      <input id="apkFile" type="file" accept=".apk" style="max-width:260px;font-size:13px;letter-spacing:0;padding:11px;"/>
      <button class="btn-primary" onclick="uploadApk()">Опубликовать</button>
    </div>
    <div id="apkMsg" style="margin-top:10px;font-size:13px;color:var(--mint);min-height:18px;"></div>
  </div>

  <div class="card">
    <div style="display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:8px;margin-bottom:12px;">
      <div style="font-size:15px;font-weight:700;">Перенос на другой сервер (перенаправление приложений)</div>
      <span id="redirectBadge" class="chip">Текущий сервер активен</span>
    </div>
    <div style="font-size:12.5px;color:var(--muted);margin-bottom:10px;">Если вы переезжаете на новый домен или IP — укажите его здесь, и все телефоны автоматически переключатся на новый сервер.</div>
    <div class="controls">
      <input id="redirectUrl" placeholder="https://new-domain.com или 1.2.3.4:8090" style="font-size:14.5px;letter-spacing:0.3px;text-align:left;"/>
      <button class="btn-primary" onclick="saveRedirect()">Перенаправить</button>
      <button class="btn-ghost" onclick="clearRedirect()">Сбросить</button>
    </div>
    <div id="redirectMsg" style="margin-top:10px;font-size:13px;color:var(--mint);min-height:18px;"></div>
  </div>
</div>
<script src="https://unpkg.com/leaflet@1.9.4/dist/leaflet.js"></script>
<script>
` + sharedSVGs + `
const map = L.map('map').setView([53.9, 27.56], 6);
L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
  maxZoom: 19,
  attribution: '&copy; OpenStreetMap contributors'
}).addTo(map);

const markers = {};
const circles = {};
const routes = {};
let firstFitDone = false;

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
  msg.textContent = res.ok ? ('Звуковой сигнал (0.5 сек) отправлен на ' + fmtId(id)) : (d.error || 'Не удалось отправить сигнал');
}

async function flashDevice(id) {
  const msg = document.getElementById('msg');
  const res = await fetch('/api/find/flash?id=' + encodeURIComponent(id), { method: 'POST' });
  const d = await res.json();
  msg.textContent = res.ok ? ('Вспышка (0.5 сек) отправлена на ' + fmtId(id)) : (d.error || 'Не удалось включить вспышку');
}

async function sendLostPrompt(id) {
  const message = prompt('Текст сообщения для экрана телефона:', 'Телефон потерян! Пожалуйста, свяжитесь с владельцем.');
  if (message === null) return;
  const phone = prompt('Ваш номер телефона для связи (необязательно):', '+375 ') || '';
  const msg = document.getElementById('msg');
  const res = await fetch('/api/find/lost?id=' + encodeURIComponent(id), {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ message, phone })
  });
  const d = await res.json();
  msg.textContent = res.ok ? (d.info || ('Режим пропажи отправлен на ' + fmtId(id))) : (d.error || 'Не удалось отправить');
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
      const hist = Array.isArray(d.history) ? d.history : [];
      const flat = loc ? {
        online: d.online,
        battery: loc.battery,
        is_charging: loc.is_charging,
        wifi_ssid: loc.wifi_ssid,
        speed_kmh: loc.speed_kmh,
        accuracy: loc.accuracy,
        last_gasp: loc.last_gasp
      } : { online: d.online };

      if (loc && typeof loc.lat === 'number' && typeof loc.lng === 'number') {
        const pos = [loc.lat, loc.lng];
        const osmUrl = 'https://www.openstreetmap.org/?mlat=' + loc.lat.toFixed(6) + '&mlon=' + loc.lng.toFixed(6) + '#map=18/' + loc.lat.toFixed(6) + '/' + loc.lng.toFixed(6);
        const batPart = (loc.battery > 0) ? (' • ' + (loc.is_charging ? '⚡' : '') + loc.battery + '%') : '';
        const icon = L.divIcon({
          className: '',
          html: '<div class="fn-marker ' + (d.online ? 'online' : 'offline') + '"><span class="fn-dot">' + ICONS.pin + '</span><span>' + fmtId(d.id) + batPart + '</span></div>',
          iconSize: [172, 36],
          iconAnchor: [18, 18]
        });
        const wifiLine = loc.wifi_ssid ? ('<br>Wi-Fi: <b>' + escapeHtml(loc.wifi_ssid) + '</b>') : '';
        const speedLine = (loc.speed_kmh >= 1.5) ? ('<br>Движение: <b>' + loc.speed_kmh.toFixed(1) + ' км/ч</b>') : '<br>На месте';
        const popup = '<b>' + escapeHtml(d.name || 'FindNodus') + '</b> (' + fmtId(d.id) + ')' + wifiLine + speedLine + '<br><a href="' + osmUrl + '" target="_blank">Открыть в OpenStreetMap ↗</a>';

        if (markers[d.id]) {
          markers[d.id].setLatLng(pos).setIcon(icon).setPopupContent(popup);
          circles[d.id].setLatLng(pos).setRadius(loc.accuracy || 18);
        } else {
          markers[d.id] = L.marker(pos, { icon }).addTo(map).bindPopup(popup);
          circles[d.id] = L.circle(pos, { radius: loc.accuracy || 18, color: d.online ? '#8ce0be' : '#f4a5c4', fillColor: '#b794f4', fillOpacity: 0.16, weight: 1.5 }).addTo(map);
        }

        if (routes[d.id]) { map.removeLayer(routes[d.id]); delete routes[d.id]; }
        if (hist.length > 1) {
          routes[d.id] = L.polyline(hist.map(p => [p.lat, p.lng]), {
            color: '#b794f4', weight: 3.5, opacity: 0.8, dashArray: '7 6'
          }).addTo(map);
        }
      }

      const focusBtn = (loc && typeof loc.lat === 'number')
        ? '<button class="btn-primary btn-sm" onclick="focusDevice(\'' + d.id + '\',' + loc.lat + ',' + loc.lng + ')">Найти</button>'
        : '';

      return '<div class="dev-card">' +
        '<div class="dev-top">' +
          '<div><div class="dev-id">' + fmtId(d.id) + '</div><div style="font-size:12px;color:var(--muted);">' + escapeHtml(d.name || 'FindNodus') + '</div></div>' +
          '<div class="dev-actions">' +
            focusBtn +
            '<button class="btn-rose btn-sm" title="Сигнал 0.5с" onclick="ringDevice(\'' + d.id + '\')">' + ICONS.bell + '</button>' +
            '<button class="btn-amber btn-sm" title="Вспышка 0.5с" onclick="flashDevice(\'' + d.id + '\')">' + ICONS.flash + '</button>' +
            '<button class="btn-ghost btn-sm" title="Режим пропажи" onclick="sendLostPrompt(\'' + d.id + '\')">🔒</button>' +
          '</div>' +
        '</div>' +
        '<div class="chips" style="margin-top:0;">' + buildStatusChips(flat, '', hist.length) + '</div>' +
      '</div>';
    }).join('');

    for (const id of Object.keys(markers)) {
      if (!seen.has(id)) {
        map.removeLayer(markers[id]);
        map.removeLayer(circles[id]);
        if (routes[id]) map.removeLayer(routes[id]);
        delete markers[id]; delete circles[id]; delete routes[id];
      }
    }

    if (!firstFitDone || shouldFit) {
      firstFitDone = true;
      fitAllMarkers();
    }
  } catch (_) {}
}

async function loadCurrentRelease() {
  try {
    const res = await fetch('/api/version');
    const d = await res.json();
    const badge = document.getElementById('curVerBadge');
    if (d && d.has_apk && d.version) {
      const mb = d.file_size ? (' • ' + (d.file_size / (1024*1024)).toFixed(1) + ' МБ') : '';
      badge.textContent = 'На сервере: v' + d.version + mb;
    } else {
      badge.textContent = 'APK на сервере не загружен';
    }
    const rBadge = document.getElementById('redirectBadge');
    const rInput = document.getElementById('redirectUrl');
    if (d && d.redirect_server_url) {
      rBadge.textContent = 'Перенаправление → ' + d.redirect_server_url;
      rBadge.className = 'chip charging';
      if (!rInput.value) rInput.value = d.redirect_server_url;
    } else {
      rBadge.textContent = 'Текущий сервер активен';
      rBadge.className = 'chip online';
    }
  } catch (_) {}
}

async function saveRedirect() {
  const url = document.getElementById('redirectUrl').value.trim();
  const msg = document.getElementById('redirectMsg');
  const res = await fetch('/api/admin/redirect-server', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ redirect_server_url: url })
  });
  const d = await res.json();
  msg.style.color = res.ok ? 'var(--mint)' : 'var(--rose)';
  msg.textContent = res.ok ? (url ? ('Готово! Приложения переедут на ' + url) : 'Перенаправление отключено.') : (d.error || 'Ошибка');
  loadCurrentRelease();
}

async function clearRedirect() {
  document.getElementById('redirectUrl').value = '';
  await saveRedirect();
}

async function uploadApk() {
  const ver = document.getElementById('apkVer').value.trim();
  const notes = document.getElementById('apkNotes').value.trim();
  const fileInput = document.getElementById('apkFile');
  const msg = document.getElementById('apkMsg');
  if (!ver) { msg.style.color = 'var(--rose)'; msg.textContent = 'Введите номер версии (например, 1.0.2)'; return; }
  if (!fileInput.files || !fileInput.files.length) { msg.style.color = 'var(--rose)'; msg.textContent = 'Выберите .apk файл'; return; }

  msg.style.color = 'var(--lavender)';
  msg.textContent = 'Загрузка APK на сервер...';
  const fd = new FormData();
  fd.append('version', ver);
  fd.append('notes', notes);
  fd.append('apk', fileInput.files[0]);

  try {
    const res = await fetch('/api/admin/upload-apk', { method: 'POST', body: fd });
    const d = await res.json();
    if (!res.ok) {
      msg.style.color = 'var(--rose)';
      msg.textContent = d.error || 'Ошибка загрузки';
      return;
    }
    msg.style.color = 'var(--mint)';
    msg.textContent = 'Опубликовано обновление v' + d.version + '! Телефоны увидят кнопку «Обновить».';
    fileInput.value = '';
    loadCurrentRelease();
  } catch (_) {
    msg.style.color = 'var(--rose)';
    msg.textContent = 'Ошибка сети при загрузке APK';
  }
}

loadCurrentRelease();
loadDevices(true);
setInterval(() => loadDevices(false), 6000);
</script>
</body>
</html>`
