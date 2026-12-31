package devices

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var (
	ErrNotFound   = errors.New("device not found")
	ErrNoLocation = errors.New("no location recorded for device")
)

type Location struct {
	Lat       float64   `json:"lat"`
	Lng       float64   `json:"lng"`
	Accuracy  float64   `json:"accuracy,omitempty"`
	Battery   int       `json:"battery,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Device struct {
	ID           string    `json:"id"`
	HardwareID   string    `json:"hardware_id,omitempty"`
	Name         string    `json:"name"`
	Platform     string    `json:"platform"`
	LastLocation *Location `json:"last_location,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	LastSeenAt   time.Time `json:"last_seen_at"`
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

	// 1. Hardware-bound permanent ID always wins.
	if hw != "" {
		for _, d := range s.devices {
			if d.HardwareID == hw {
				d.Name = name
				d.Platform = platform
				d.LastSeenAt = now
				_ = s.saveLocked()
				cp := *d
				return &cp, nil
			}
		}
	}

	// 2. Existing preferred 9-digit ID (when no conflicting hardware binding).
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
				cp := *existing
				return &cp, nil
			}
		}
	}

	// 3. Allocate a new unique 9-digit ID.
	id, err := s.generateUniqueIDLocked()
	if err != nil {
		return nil, err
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
	cp := *dev
	return &cp, nil
}

func (s *Store) UpdateLocation(id string, lat, lng, accuracy float64, battery int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	dev, ok := s.devices[NormalizeID(id)]
	if !ok {
		return ErrNotFound
	}
	now := time.Now().UTC()
	dev.LastLocation = &Location{
		Lat:       lat,
		Lng:       lng,
		Accuracy:  accuracy,
		Battery:   battery,
		UpdatedAt: now,
	}
	dev.LastSeenAt = now
	return s.saveLocked()
}

func (s *Store) Get(id string) (*Device, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	dev, ok := s.devices[NormalizeID(id)]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *dev
	if dev.LastLocation != nil {
		loc := *dev.LastLocation
		cp.LastLocation = &loc
	}
	return &cp, nil
}

func (s *Store) List() []Device {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Device, 0, len(s.devices))
	for _, dev := range s.devices {
		cp := *dev
		if dev.LastLocation != nil {
			loc := *dev.LastLocation
			cp.LastLocation = &loc
		}
		out = append(out, cp)
	}
	return out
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
