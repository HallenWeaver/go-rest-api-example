package auth

import "testing"

func TestRoundTrip(t *testing.T) {
	svc := testService(t)
	token, err := svc.Generate("user-1")
	if err != nil {
		t.Fatal(err)
	}

	userID, err := svc.UserIDFromHeader("Bearer " + token)
	if err != nil {
		t.Fatal(err)
	}
	if userID != "user-1" {
		t.Fatalf("user id = %q", userID)
	}
}

func TestRejectsWrongSecretAndBadHeader(t *testing.T) {
	svc := testService(t)
	token, err := svc.Generate("user-1")
	if err != nil {
		t.Fatal(err)
	}

	other, err := NewService("another-secret-value")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.Parse(token); err == nil {
		t.Fatal("expected reject for a token signed by a different secret")
	}
	if _, err := svc.UserIDFromHeader("Token " + token); err == nil {
		t.Fatal("expected reject for a non-bearer header")
	}
}

func TestRejectsShortSecret(t *testing.T) {
	if _, err := NewService("too-short"); err == nil {
		t.Fatal("expected reject for a short secret")
	}
}

func testService(t *testing.T) *Service {
	t.Helper()
	svc, err := NewService("test-secret-please-change")
	if err != nil {
		t.Fatal(err)
	}
	return svc
}
