package protocol

import (
	"encoding/json"
	"time"
)

const (
	TypeRegister         = "register"
	TypeRegistered       = "registered"
	TypePing             = "ping"
	TypePong             = "pong"
	TypeLocationUpdate   = "location_update"
	TypeLocationRequest  = "location_request"
	TypeLocationResponse = "location_response"
	TypeRingRequest      = "ring_request"
	TypeRingPhone        = "ring_phone"
	TypeFlashRequest     = "flash_request"
	TypeFlashPhone       = "flash_phone"
	TypeLostModeRequest  = "lost_mode_request"
	TypeLostModeAlert    = "lost_mode_alert"
	TypeError            = "error"
)

type Envelope struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

func Encode(msgType string, payload any) ([]byte, error) {
	var raw json.RawMessage
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		raw = b
	}
	return json.Marshal(Envelope{Type: msgType, Payload: raw})
}

type RegisterRequest struct {
	DeviceID   string `json:"device_id,omitempty"`
	HardwareID string `json:"hardware_id,omitempty"`
	DeviceName string `json:"device_name,omitempty"`
	Name       string `json:"name,omitempty"`
	Platform   string `json:"platform,omitempty"`
	OS         string `json:"os,omitempty"`
}

type RegisteredResponse struct {
	DeviceID   string    `json:"device_id"`
	ServerTime time.Time `json:"server_time"`
}

type LocationUpdate struct {
	Lat        float64 `json:"lat"`
	Lng        float64 `json:"lng"`
	Lon        float64 `json:"lon,omitempty"`
	Accuracy   float64 `json:"accuracy,omitempty"`
	AccuracyM  float64 `json:"accuracy_m,omitempty"`
	Battery    int     `json:"battery,omitempty"`
	BatteryPct int     `json:"battery_pct,omitempty"`
	IsCharging bool    `json:"is_charging,omitempty"`
	WifiSSID   string  `json:"wifi_ssid,omitempty"`
	SpeedKmh   float64 `json:"speed_kmh,omitempty"`
	LastGasp   bool    `json:"last_gasp,omitempty"`
}

type LocationRequest struct {
	TargetID string `json:"target_id"`
}

type LocationResponse struct {
	TargetID   string    `json:"target_id"`
	DeviceName string    `json:"device_name,omitempty"`
	Online     bool      `json:"online"`
	Lat        float64   `json:"lat"`
	Lng        float64   `json:"lng"`
	Accuracy   float64   `json:"accuracy,omitempty"`
	Battery    int       `json:"battery,omitempty"`
	IsCharging bool      `json:"is_charging,omitempty"`
	WifiSSID   string    `json:"wifi_ssid,omitempty"`
	SpeedKmh   float64   `json:"speed_kmh,omitempty"`
	LastGasp   bool      `json:"last_gasp,omitempty"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type RingRequest struct {
	TargetID   string `json:"target_id"`
	DurationMs int    `json:"duration_ms,omitempty"`
}

type RingPhone struct {
	FromID     string `json:"from_id"`
	DurationMs int    `json:"duration_ms"`
}

type FlashRequest struct {
	TargetID   string `json:"target_id"`
	DurationMs int    `json:"duration_ms,omitempty"`
}

type FlashPhone struct {
	FromID     string `json:"from_id"`
	DurationMs int    `json:"duration_ms"`
}

type LostModeRequest struct {
	TargetID string `json:"target_id"`
	Message  string `json:"message"`
	Phone    string `json:"phone,omitempty"`
}

type LostModeAlert struct {
	FromID  string `json:"from_id"`
	Message string `json:"message"`
	Phone   string `json:"phone,omitempty"`
}

type ErrorMessage struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
