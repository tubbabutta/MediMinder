package config

import "testing"

func TestIsWeakSecret(t *testing.T) {
	if !isWeakSecret("") || !isWeakSecret("change-me-to-a-long-random-string") {
		t.Fatal("expected weak defaults")
	}
	if isWeakSecret("a-sufficiently-long-random-session-secret") {
		t.Fatal("expected strong secret to pass")
	}
}

func TestIsWeakBootstrapPassword(t *testing.T) {
	if !isWeakBootstrapPassword("change-me-now") {
		t.Fatal("expected default bootstrap password weak")
	}
	if isWeakBootstrapPassword("a-strong-local-password") {
		t.Fatal("expected strong bootstrap password")
	}
}
