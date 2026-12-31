package devices

import (
	"path/filepath"
	"testing"
)

func TestStorePermanentHardwareIDAndLocation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "devices.json")
	store, err := NewStore(path)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	d1, err := store.Register("", "hw-abc-123", "Phone A", "android")
	if err != nil {
		t.Fatalf("Register 1: %v", err)
	}
	if len(d1.ID) != 9 {
		t.Fatalf("expected 9-digit id, got %q", d1.ID)
	}

	// Re-registering with the same hardware_id must return the exact same permanent ID.
	d2, err := store.Register("", "hw-abc-123", "Phone A Updated", "android")
	if err != nil {
		t.Fatalf("Register 2: %v", err)
	}
	if d2.ID != d1.ID {
		t.Fatalf("expected permanent id %s, got %s", d1.ID, d2.ID)
	}

	if err := store.UpdateLocation(d1.ID, 53.1697, 24.3896, 15.0, 82); err != nil {
		t.Fatalf("UpdateLocation: %v", err)
	}

	got, err := store.Get(d1.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.LastLocation == nil || got.LastLocation.Battery != 82 || got.LastLocation.Lng != 24.3896 {
		t.Fatalf("unexpected location: %+v", got.LastLocation)
	}
}
