package devices

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const historyWindow = 6 * time.Hour
const maxHistoryPoints = 360

var (
	ErrNotFound   = errors.New("device not found")
	ErrNoLocation = errors.New("no location recorded for device")
)

type Location struct {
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

type RoutePoint struct {
	Lat       float64   `json:"lat"`
	Lng       float64   `json:"lng"`
	SpeedKmh  float64   `json:"speed_kmh,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

type LostModePending struct {
	Message string `json:"message"`
	Phone   string `json:"phone,omitempty"`
}

type Device struct {
	ID              string           `json:"id"`
	HardwareID      string           `json:"hardware_id,omitempty"`
	Name            string           `json:"name"`
	Platform        string           `json:"platform"`
	LastLocation    *Location        `json:"last_location,omitempty"`
	History         []RoutePoint     `json:"history,omitempty"`
	PendingLostMode *LostModePending `json:"pending_lost_mode,omitempty"`
	CreatedAt       time.Time        `json:"created_at"`
	LastSeenAt      time.Time        `json:"last_seen_at"`
}

type Store struct {
	mu      sync.RWMutex
	path    string
	devices map[string]*Device
}

func NewStore(path string) (*Store, error) {
	s := &Store{
		path:    path,
		devices: make(map[string]*Device),
	}
	if path != "" {
		_ = s.load()
	}
	return s, nil
}

func NormalizeID(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (s *Store) Register(preferredID, hardwareID, name, platform string) (*Device, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	hw := strings.TrimSpace(hardwareID)
	if name == "" {
		name = "FindNodus Phone"
	}
	if platform == "" {
		platform = "mobile"
	}

	if hw != "" {
		for _, d := range s.devices {
			if d.HardwareID == hw {
				d.Name = name
				d.Platform = platform
				d.LastSeenAt = now
				_ = s.saveLocked()
				return cloneDevice(d, now), nil
			}
		}
	}

	norm := NormalizeID(preferredID)
	if len(norm) == 9 {
		if existing, ok := s.devices[norm]; ok {
			if existing.HardwareID == "" || hw == "" || existing.HardwareID == hw {
				if existing.HardwareID == "" && hw != "" {
					existing.HardwareID = hw
				}
				existing.Name = name
				existing.Platform = platform
				existing.LastSeenAt = now
				_ = s.saveLocked()
				return cloneDevice(existing, now), nil
			}
		}
	}

	var id string
	var err error
	if hw != "" {
		cand := DeriveIDFromHardware(hw)
		if _, exists := s.devices[cand]; !exists {
			id = cand
		}
	}
	if id == "" {
		id, err = s.generateUniqueIDLocked()
		if err != nil {
			return nil, err
		}
	}
	dev := &Device{
		ID:         id,
		HardwareID: hw,
		Name:       name,
		Platform:   platform,
		CreatedAt:  now,
		LastSeenAt: now,
	}
	s.devices[id] = dev
	_ = s.saveLocked()
	return cloneDevice(dev, now), nil
}

func (s *Store) UpdateLocation(id string, loc Location) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	dev, ok := s.devices[NormalizeID(id)]
	if !ok {
		return ErrNotFound
	}
	now := time.Now().UTC()
	if loc.UpdatedAt.IsZero() {
		loc.UpdatedAt = now
	}
	if loc.Battery > 0 && loc.Battery <= 5 {
		loc.LastGasp = true
	}
	dev.LastLocation = &loc
	dev.LastSeenAt = now

	// Prune route points older than 6 hours.
	cutoff := now.Add(-historyWindow)
	pruned := dev.History[:0]
	for _, pt := range dev.History {
		if !pt.UpdatedAt.Before(cutoff) {
			pruned = append(pruned, pt)
		}
	}
	dev.History = pruned

	// Append new route point if moved >= 5m or >= 5 minutes elapsed or list is empty.
	shouldAppend := len(dev.History) == 0
	if !shouldAppend {
		last := dev.History[len(dev.History)-1]
		if haversineMeters(last.Lat, last.Lng, loc.Lat, loc.Lng) >= 5.0 || loc.UpdatedAt.Sub(last.UpdatedAt) >= 5*time.Minute {
			shouldAppend = true
		}
	}
	if shouldAppend {
		dev.History = append(dev.History, RoutePoint{
			Lat:       loc.Lat,
			Lng:       loc.Lng,
			SpeedKmh:  loc.SpeedKmh,
			UpdatedAt: loc.UpdatedAt,
		})
		if len(dev.History) > maxHistoryPoints {
			dev.History = dev.History[len(dev.History)-maxHistoryPoints:]
		}
	}

	return s.saveLocked()
}

func (s *Store) SetPendingLostMode(id, message, phone string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	dev, ok := s.devices[NormalizeID(id)]
	if !ok {
		return ErrNotFound
	}
	dev.PendingLostMode = &LostModePending{Message: message, Phone: phone}
	return s.saveLocked()
}

func (s *Store) PopPendingLostMode(id string) *LostModePending {
	s.mu.Lock()
	defer s.mu.Unlock()
	dev, ok := s.devices[NormalizeID(id)]
	if !ok || dev.PendingLostMode == nil {
		return nil
	}
	pending := *dev.PendingLostMode
	dev.PendingLostMode = nil
	_ = s.saveLocked()
	return &pending
}

func (s *Store) Get(id string) (*Device, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	dev, ok := s.devices[NormalizeID(id)]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneDevice(dev, time.Now().UTC()), nil
}

func (s *Store) List() []Device {
	s.mu.RLock()
	defer s.mu.RUnlock()

	now := time.Now().UTC()
	out := make([]Device, 0, len(s.devices))
	for _, dev := range s.devices {
		out = append(out, *cloneDevice(dev, now))
	}
	return out
}

func cloneDevice(dev *Device, now time.Time) *Device {
	cp := *dev
	if dev.LastLocation != nil {
		loc := *dev.LastLocation
		cp.LastLocation = &loc
	}
	if len(dev.History) > 0 {
		cutoff := now.Add(-historyWindow)
		hist := make([]RoutePoint, 0, len(dev.History))
		for _, pt := range dev.History {
			if !pt.UpdatedAt.Before(cutoff) {
				hist = append(hist, pt)
			}
		}
		cp.History = hist
	}
	return &cp
}

func haversineMeters(lat1, lon1, lat2, lon2 float64) float64 {
	const r = 6371000.0
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLon := (lon2 - lon1) * math.Pi / 180.0
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	return r * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

// DeriveIDFromHardware computes the exact same deterministic 9-digit ID as NetNodus.
func DeriveIDFromHardware(hardwareID string) string {
	sum := sha256.Sum256([]byte("nodus-id-v1:" + strings.TrimSpace(hardwareID)))
	val := binary.BigEndian.Uint64(sum[:8])
	return fmt.Sprintf("%09d", (val%900_000_000)+100_000_000)
}

func (s *Store) generateUniqueIDLocked() (string, error) {
	max := big.NewInt(900000000)
	for i := 0; i < 64; i++ {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		id := fmt.Sprintf("%09d", n.Int64()+100000000)
		if _, exists := s.devices[id]; !exists {
			return id, nil
		}
	}
	return "", errors.New("could not allocate unique device id")
}

func (s *Store) load() error {
	b, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, &s.devices)
}

func (s *Store) saveLocked() error {
	if s.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s.devices, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, b, 0o644)
}
