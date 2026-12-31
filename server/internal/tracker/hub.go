package tracker

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"findnodus/server/internal/devices"
	"findnodus/server/internal/protocol"
)

const (
	writeWait  = 10 * time.Second
	pongWait   = 65 * time.Second
	pingPeriod = 25 * time.Second
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

type client struct {
	hub      *Hub
	conn     *websocket.Conn
	send     chan []byte
	deviceID string
	remoteIP string
	once     sync.Once
}

func (c *client) close() {
	c.once.Do(func() {
		close(c.send)
		_ = c.conn.Close()
	})
}

func (c *client) sendMsg(msgType string, payload any) {
	b, err := protocol.Encode(msgType, payload)
	if err != nil {
		return
	}
	select {
	case c.send <- b:
	default:
	}
}

func (c *client) sendError(code, msg string) {
	c.sendMsg(protocol.TypeError, protocol.ErrorMessage{
		Code:    code,
		Message: msg,
	})
}

type Hub struct {
	store   *devices.Store
	mu      sync.RWMutex
	clients map[string]*client
}

func NewHub(store *devices.Store) *Hub {
	return &Hub{
		store:   store,
		clients: make(map[string]*client),
	}
}

func (h *Hub) IsOnline(deviceID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, ok := h.clients[devices.NormalizeID(deviceID)]
	return ok
}

func (h *Hub) OnlineCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

func (h *Hub) SendRing(targetID, fromID string, durationMs int) bool {
	if durationMs <= 0 {
		durationMs = 500
	}
	norm := devices.NormalizeID(targetID)
	h.mu.RLock()
	target := h.clients[norm]
	h.mu.RUnlock()
	if target == nil {
		return false
	}
	target.sendMsg(protocol.TypeRingPhone, protocol.RingPhone{
		FromID:     fromID,
		DurationMs: durationMs,
	})
	return true
}

func (h *Hub) SendFlash(targetID, fromID string, durationMs int) bool {
	if durationMs <= 0 {
		durationMs = 500
	}
	norm := devices.NormalizeID(targetID)
	h.mu.RLock()
	target := h.clients[norm]
	h.mu.RUnlock()
	if target == nil {
		return false
	}
	target.sendMsg(protocol.TypeFlashPhone, protocol.FlashPhone{
		FromID:     fromID,
		DurationMs: durationMs,
	})
	return true
}

func (h *Hub) SendLostMode(targetID, fromID, message, phone string) (delivered bool, queued bool) {
	norm := devices.NormalizeID(targetID)
	if message == "" {
		message = "Телефон потерян! Пожалуйста, свяжитесь с владельцем."
	}
	h.mu.RLock()
	target := h.clients[norm]
	h.mu.RUnlock()
	if target == nil {
		if err := h.store.SetPendingLostMode(norm, message, phone); err == nil {
			return false, true
		}
		return false, false
	}
	target.sendMsg(protocol.TypeLostModeAlert, protocol.LostModeAlert{
		FromID:  fromID,
		Message: message,
		Phone:   phone,
	})
	return true, false
}

func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	c := &client{
		hub:      h,
		conn:     conn,
		send:     make(chan []byte, 32),
		remoteIP: r.RemoteAddr,
	}
	go c.writePump()
	c.readPump()
}

func (c *client) readPump() {
	defer func() {
		if c.deviceID != "" {
			c.hub.unregister(c)
		}
		c.close()
	}()

	c.conn.SetReadLimit(64 * 1024)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			break
		}
		var env protocol.Envelope
		if err := json.Unmarshal(data, &env); err != nil {
			c.sendError("invalid_message", "invalid json envelope")
			continue
		}
		c.hub.handleMessage(c, env)
	}
}

func (c *client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (h *Hub) unregister(c *client) {
	h.mu.Lock()
	if cur, ok := h.clients[c.deviceID]; ok && cur == c {
		delete(h.clients, c.deviceID)
	}
	h.mu.Unlock()
	log.Printf("DISCONNECTED: %s (%s)", c.deviceID, c.remoteIP)
}

func (h *Hub) handleMessage(c *client, env protocol.Envelope) {
	switch env.Type {
	case protocol.TypePing:
		c.sendMsg(protocol.TypePong, nil)
		return
	case protocol.TypeRegister:
		h.onRegister(c, env.Payload)
		return
	}

	if c.deviceID == "" {
		c.sendError("not_registered", "register first")
		return
	}

	switch env.Type {
	case protocol.TypeLocationUpdate:
		h.onLocationUpdate(c, env.Payload)
	case protocol.TypeLocationRequest:
		h.onLocationRequest(c, env.Payload)
	case protocol.TypeRingRequest:
		h.onRingRequest(c, env.Payload)
	case protocol.TypeFlashRequest:
		h.onFlashRequest(c, env.Payload)
	case protocol.TypeLostModeRequest:
		h.onLostModeRequest(c, env.Payload)
	}
}

func (h *Hub) onRegister(c *client, payload json.RawMessage) {
	var req protocol.RegisterRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		c.sendError("invalid_message", "invalid register payload")
		return
	}
	name := req.DeviceName
	if name == "" {
		name = req.Name
	}
	platform := req.Platform
	if platform == "" {
		platform = req.OS
	}
	dev, err := h.store.Register(req.DeviceID, req.HardwareID, name, platform)
	if err != nil {
		c.sendError("register_failed", err.Error())
		return
	}

	c.deviceID = dev.ID
	h.mu.Lock()
	if old, ok := h.clients[dev.ID]; ok && old != c {
		old.close()
	}
	h.clients[dev.ID] = c
	h.mu.Unlock()

	log.Printf("CONNECTED: %s (%s/%s) from %s", dev.ID, dev.Name, dev.Platform, c.remoteIP)
	c.sendMsg(protocol.TypeRegistered, protocol.RegisteredResponse{
		DeviceID:   dev.ID,
		ServerTime: time.Now().UTC(),
	})

	// Deliver queued Lost Mode alert immediately if phone was offline when triggered.
	if pending := h.store.PopPendingLostMode(dev.ID); pending != nil {
		c.sendMsg(protocol.TypeLostModeAlert, protocol.LostModeAlert{
			FromID:  "findnodus-pending",
			Message: pending.Message,
			Phone:   pending.Phone,
		})
	}
}

func (h *Hub) onLocationUpdate(c *client, payload json.RawMessage) {
	var upd protocol.LocationUpdate
	if err := json.Unmarshal(payload, &upd); err != nil {
		c.sendError("invalid_message", "invalid location_update payload")
		return
	}
	lng := upd.Lng
	if lng == 0 && upd.Lon != 0 {
		lng = upd.Lon
	}
	acc := upd.Accuracy
	if acc == 0 && upd.AccuracyM != 0 {
		acc = upd.AccuracyM
	}
	bat := upd.Battery
	if bat == 0 && upd.BatteryPct != 0 {
		bat = upd.BatteryPct
	}
	loc := devices.Location{
		Lat:        upd.Lat,
		Lng:        lng,
		Accuracy:   acc,
		Battery:    bat,
		IsCharging: upd.IsCharging,
		WifiSSID:   upd.WifiSSID,
		SpeedKmh:   upd.SpeedKmh,
		LastGasp:   upd.LastGasp,
	}
	if err := h.store.UpdateLocation(c.deviceID, loc); err != nil {
		c.sendError("location_error", err.Error())
	}
}

func (h *Hub) onLocationRequest(c *client, payload json.RawMessage) {
	var req protocol.LocationRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		c.sendError("invalid_message", "invalid location_request payload")
		return
	}
	dev, err := h.store.Get(req.TargetID)
	if err != nil {
		c.sendError("device_not_found", "Устройство не найдено")
		return
	}
	if dev.LastLocation == nil {
		c.sendError("no_location", "Устройство ещё не передало координаты")
		return
	}
	c.sendMsg(protocol.TypeLocationResponse, protocol.LocationResponse{
		TargetID:   dev.ID,
		DeviceName: dev.Name,
		Online:     h.IsOnline(dev.ID),
		Lat:        dev.LastLocation.Lat,
		Lng:        dev.LastLocation.Lng,
		Accuracy:   dev.LastLocation.Accuracy,
		Battery:    dev.LastLocation.Battery,
		IsCharging: dev.LastLocation.IsCharging,
		WifiSSID:   dev.LastLocation.WifiSSID,
		SpeedKmh:   dev.LastLocation.SpeedKmh,
		LastGasp:   dev.LastLocation.LastGasp,
		UpdatedAt:  dev.LastLocation.UpdatedAt,
	})
}

func (h *Hub) onRingRequest(c *client, payload json.RawMessage) {
	var req protocol.RingRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		c.sendError("invalid_message", "invalid ring_request payload")
		return
	}
	if !h.SendRing(req.TargetID, c.deviceID, req.DurationMs) {
		c.sendError("device_offline", "Телефон сейчас не в сети")
	}
}

func (h *Hub) onFlashRequest(c *client, payload json.RawMessage) {
	var req protocol.FlashRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		c.sendError("invalid_message", "invalid flash_request payload")
		return
	}
	if !h.SendFlash(req.TargetID, c.deviceID, req.DurationMs) {
		c.sendError("device_offline", "Телефон сейчас не в сети")
	}
}

func (h *Hub) onLostModeRequest(c *client, payload json.RawMessage) {
	var req protocol.LostModeRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		c.sendError("invalid_message", "invalid lost_mode_request payload")
		return
	}
	delivered, queued := h.SendLostMode(req.TargetID, c.deviceID, req.Message, req.Phone)
	if !delivered && !queued {
		c.sendError("device_not_found", "Устройство не найдено")
	}
}
