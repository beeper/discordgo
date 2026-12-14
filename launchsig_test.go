package discordgo

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/google/uuid"
)

// TestLaunchSignatureValidUUID ensures that launch signatures double as valid
// version 4 UUIDs.
func TestLaunchSignatureValidUUID(t *testing.T) {
	sig, err := NewVanillaSignature()
	if err != nil {
		t.Error(err)
	}
	uuid.MustParse(sig.String())
}

func TestLaunchSignatureMarshal(t *testing.T) {
	sig, err := NewVanillaSignature()
	if err != nil {
		t.Error(err)
	}
	j, err := json.Marshal(sig)
	if err != nil {
		t.Error(err)
	}

	if string(j) != fmt.Sprintf("\"%s\"", sig.String()) {
		t.Errorf("launch signature didn't serialize as UUID; got %v", string(j))
	}
}
