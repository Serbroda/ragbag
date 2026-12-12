package server_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/Serbroda/ragbag/internal/config"
	"github.com/stretchr/testify/require"
)

func withAdminTwoFactor(graceDays int) func(*config.Config) {
	return func(cfg *config.Config) {
		cfg.AdminTwoFactor = config.AdminTwoFactor{Required: true, Grace: time.Duration(graceDays) * 24 * time.Hour}
	}
}

// requiredAgo moves the end of the admin's time to set up two-factor authentication into the past.
func (e *env) requiredAgo(username string, ago time.Duration) {
	e.t.Helper()
	_, err := e.db.Exec(e.db.Rebind(`UPDATE users SET totp_required_at = ? WHERE username = ?`), time.Now().UTC().Add(-ago), username)
	require.NoError(e.t, err)
}

func TestAdminsNeedNoSecondFactorUnlessConfigured(t *testing.T) {
	e := newEnv(t)
	admin := e.login("admin", "test123")
	me := e.req("GET", "/api/v1/users/me").as(admin).expect(200)
	require.False(t, me.get("twoFactorDueAt").Exists())
	e.req("GET", "/api/v1/admin/overview").as(admin).expect(200).has("settings.adminTwoFactor", false)
}

func TestAdminsGetTimeToSetUpTheSecondFactorThenTheAdminPageCloses(t *testing.T) {
	e := newEnv(t, withAdminTwoFactor(7))
	user := e.register()
	require.False(t, e.req("GET", "/api/v1/users/me").as(user).expect(200).get("twoFactorDueAt").Exists())

	admin := e.login("admin", "test123")
	due := e.req("GET", "/api/v1/users/me").as(admin).expect(200).get("twoFactorDueAt").Time()
	require.WithinDuration(t, time.Now().Add(7*24*time.Hour), due, time.Minute)
	e.req("GET", "/api/v1/admin/users").as(admin).expect(200)
	e.req("GET", "/api/v1/admin/overview").as(admin).expect(200).
		has("settings.adminTwoFactor", true).has("settings.adminTwoFactorGraceDays", 7)
	// The time runs from the first look, not from each one
	again := e.req("GET", "/api/v1/users/me").as(admin).expect(200).get("twoFactorDueAt").Time()
	require.Equal(t, due, again)

	e.requiredAgo("admin", time.Minute)
	me := e.req("GET", "/api/v1/users/me").as(admin).expect(200).has("instanceAdmin", true)
	require.True(t, me.get("twoFactorDueAt").Time().Before(time.Now()))
	require.False(t, me.get("openReports").Exists())
	require.Contains(t, e.req("GET", "/api/v1/admin/users").as(admin).expect(403).str("detail"), "two-factor")
	e.req("GET", "/api/v1/admin/overview").as(admin).expect(403)
	e.req("DELETE", "/api/v1/admin/users/%s/two-factor", user.UserID).as(admin).expect(403)
	// Everything else of the account goes on
	e.req("GET", "/api/v1/spaces").as(admin).expect(200)

	secret := e.req("POST", "/api/v1/users/me/two-factor/setup").as(admin).json(`{"currentPassword":"test123"}`).expect(200).str("secret")
	e.req("POST", "/api/v1/users/me/two-factor/enable").as(admin).
		json(fmt.Sprintf(`{"code":%q}`, codeAt(t, secret, 0))).expect(200)
	me = e.req("GET", "/api/v1/users/me").as(admin).expect(200).has("twoFactor", true)
	require.False(t, me.get("twoFactorDueAt").Exists())
	e.req("GET", "/api/v1/admin/users").as(admin).expect(200)

	// Turning it off again starts no new time: closed until it is back on
	e.req("POST", "/api/v1/users/me/two-factor/disable").as(admin).
		json(fmt.Sprintf(`{"currentPassword":"test123","code":%q}`, codeAt(t, secret, 1))).expect(204)
	e.req("GET", "/api/v1/admin/users").as(admin).expect(403)
}

func TestAdminsWithTheSecondFactorLoseTheirPowersWhenItIsReset(t *testing.T) {
	e := newEnv(t, withAdminTwoFactor(7))
	admin := e.login("admin", "test123")
	secret := e.req("POST", "/api/v1/users/me/two-factor/setup").as(admin).json(`{"currentPassword":"test123"}`).expect(200).str("secret")
	e.req("POST", "/api/v1/users/me/two-factor/enable").as(admin).
		json(fmt.Sprintf(`{"code":%q}`, codeAt(t, secret, 0))).expect(200)

	// The server first sees the admin with it already on: nothing to do, and no time to hand out later
	require.False(t, e.req("GET", "/api/v1/users/me").as(admin).expect(200).get("twoFactorDueAt").Exists())
	e.req("GET", "/api/v1/admin/users").as(admin).expect(200)

	// Like `ragbag reset-2fa admin` on the server
	found, err := e.store.ClearTwoFactorOf(t.Context(), "admin")
	require.NoError(t, err)
	require.True(t, found)
	e.req("GET", "/api/v1/admin/users").as(admin).expect(403)
	require.True(t, e.req("GET", "/api/v1/users/me").as(admin).expect(200).get("twoFactorDueAt").Time().Before(time.Now()))
}

func TestWithoutTimeTheAdminPageIsClosedAtOnce(t *testing.T) {
	e := newEnv(t, withAdminTwoFactor(0))
	admin := e.login("admin", "test123")
	e.req("GET", "/api/v1/admin/users").as(admin).expect(403)
	require.True(t, e.req("GET", "/api/v1/users/me").as(admin).expect(200).get("twoFactorDueAt").Exists())
}

func TestAdminsWithoutAPasswordAreLeftToTheirProvider(t *testing.T) {
	e := newEnv(t, withAdminTwoFactor(0))
	admin := e.login("admin", "test123")
	_, err := e.db.Exec(`UPDATE users SET password_hash = '' WHERE username = 'admin'`)
	require.NoError(t, err)
	require.False(t, e.req("GET", "/api/v1/users/me").as(admin).expect(200).get("twoFactorDueAt").Exists())
	e.req("GET", "/api/v1/admin/users").as(admin).expect(200)
}
