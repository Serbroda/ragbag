package auth

import (
	"testing"
	"time"
)

func TestCheckPasswordAgainstStoredHash(t *testing.T) {
	hash, err := HashPassword("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(hash, "correct horse battery") {
		t.Fatal("the right password should match")
	}
	if CheckPassword(hash, "wrong") {
		t.Fatal("a wrong password must not match")
	}
}

// An empty hash (an unknown user, or a single sign-on account without a password) never matches, but the call
// still spends BCrypt time so a login's response time does not reveal which usernames exist.
func TestCheckPasswordEmptyHashNeverMatchesButSpendsTime(t *testing.T) {
	if CheckPassword("", "") {
		t.Fatal("an empty hash must not match an empty password")
	}
	if CheckPassword("", "anything") {
		t.Fatal("an empty hash must never match")
	}
	start := time.Now()
	CheckPassword("", "anything")
	empty := time.Since(start)

	hash, _ := HashPassword("reference")
	start = time.Now()
	CheckPassword(hash, "anything")
	real := time.Since(start)

	// The unknown-account path must not be an order of magnitude faster than a real comparison, or its response
	// time gives the account away. Generous bound to stay reliable on slow or busy CI.
	if empty*5 < real {
		t.Fatalf("empty-hash check (%s) far faster than a real one (%s): timing reveals unknown accounts", empty, real)
	}
}
