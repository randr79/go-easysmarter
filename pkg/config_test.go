package pkg

import (
	"encoding/json"
	"testing"
)

func TestUserPassUnmarshal(t *testing.T) {
	var credentials UserPass
	if err := json.Unmarshal([]byte(`{"Username":"admin","Password":"secret"}`), &credentials); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if credentials.Username != "admin" {
		t.Errorf("Username = %q, want admin", credentials.Username)
	}
	if credentials.Password != "secret" {
		t.Errorf("Password = %q, want secret", credentials.Password)
	}
}

func TestUserPassDoesNotUnmarshalLegacyNames(t *testing.T) {
	var credentials UserPass
	if err := json.Unmarshal([]byte(`{"User":"admin","Pass":"secret"}`), &credentials); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if credentials.Username != "" {
		t.Errorf("Username = %q, want empty", credentials.Username)
	}
	if credentials.Password != "" {
		t.Errorf("Password = %q, want empty", credentials.Password)
	}
}

func TestCredentialsMissingDefault(t *testing.T) {
	if got := (Credentials{}).Default(); got != nil {
		t.Fatalf("Default() = %#v, want nil", got)
	}
}
