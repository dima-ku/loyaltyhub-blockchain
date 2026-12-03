package auth

import (
	"testing"

	"github.com/google/uuid"
)

func TestIssueAndParse(t *testing.T) {
	manager := New("01234567890123456789012345678901")
	partnerID := uuid.New()
	want := Identity{UserID: uuid.New(), Role: "partner", PartnerID: &partnerID}
	token, err := manager.Issue(want)
	if err != nil {
		t.Fatal(err)
	}
	got, err := manager.Parse(token)
	if err != nil {
		t.Fatal(err)
	}
	if got.UserID != want.UserID || got.Role != want.Role || got.PartnerID == nil || *got.PartnerID != partnerID {
		t.Fatalf("parsed identity = %+v, want %+v", got, want)
	}
}

func TestRejectsDifferentSecret(t *testing.T) {
	token, err := New("01234567890123456789012345678901").Issue(Identity{UserID: uuid.New(), Role: "client"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New("different-secret-0123456789012345").Parse(token); err == nil {
		t.Fatal("expected invalid signature")
	}
}
