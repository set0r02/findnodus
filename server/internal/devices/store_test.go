package devices

import (
	"path/filepath"
	"testing"
	"time"
)

func TestStorePermanentHardwareIDTelemetryAndHistory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "devices.json")
	store, err := NewStore(path)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	d1, err := store.Register("", "hw-abc-123", "Phone A", "android")
	if err != nil {
		t.Fatalf("Register 1: %v", err)
	}
	d2, err := store.Register("", "hw-abc-123", "Phone A Updated", "android")
	if err != nil {
		t.Fatalf("Register 2: %v", err)
	}
	if d2.ID != d1.ID {
		t.Fatalf("expected permanent id %s, got %s", d1.ID, d2.ID)
	}

	now := time.Now().UTC()
	if err := store.UpdateLocation(d1.ID, Location{
		Lat: 53.1697, Lng: 24.3896, Accuracy: 12, Battery: 82,
		IsCharging: true, WifiSSID: "Home_5G", SpeedKmh: 0, UpdatedAt: now.Add(-10 * time.Minute),
	}); err != nil {
		t.Fatalf("UpdateLocation 1: %v", err)
	}
	if err := store.UpdateLocation(d1.ID, Location{
		Lat: 53.1702, Lng: 24.3905, Accuracy: 8, Battery: 80,
		IsCharging: false, WifiSSID: "", SpeedKmh: 5.4, UpdatedAt: now,
	}); err != nil {
		t.Fatalf("UpdateLocation 2: %v", err)
	}

	got, err := store.Get(d1.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.LastLocation == nil || got.LastLocation.SpeedKmh != 5.4 || len(got.History) != 2 {
		t.Fatalf("unexpected device state: loc=%+v history=%d", got.LastLocation, len(got.History))
	}
}
