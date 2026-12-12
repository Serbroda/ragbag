// Package config reads the server configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Serbroda/ragbag/internal/logging"
	"github.com/Serbroda/ragbag/internal/mail"
)

type Config struct {
	Addr string
	// DatabaseURL is "sqlite:<path>" or a "postgres://" URL.
	DatabaseURL string
	// DataDir holds files next to the database: the initial password of the setup admin
	DataDir string

	JWTSecret          []byte
	JWTIssuer          string
	AccessTokenTTL     time.Duration
	RefreshTokenTTL    time.Duration
	ForceSecureCookie  bool
	RegistrationOpen   bool
	AllowPrivateHosts  bool
	AdminUsers         []string
	CORSAllowedOrigins []string
	// RateLimits slow down password guessing, bot sign-ups and floods (per IP, user and account)
	RateLimits bool
	// Quotas apply to everybody, or with Plans.Enabled to the Free plan
	Quotas Quotas
	Plans  Plans
	// Mail is used when Mail.Host is set: confirming new accounts and resetting passwords by email
	Mail mail.Config
	// PublicURL is the address the instance is reached at, for links in emails (never taken from a request)
	PublicURL string
	// LegalURLs point to legal pages elsewhere (IMPRINT_URL, PRIVACY_URL, TERMS_URL), by page; without one
	// the page is DATA_DIR/legal/<page>.md
	LegalURLs map[string]string
	// OIDC is the single sign-on provider, used when OIDC.Issuer is set
	OIDC OIDC
	// AdminTwoFactor makes instance admins use two-factor authentication
	AdminTwoFactor AdminTwoFactor
	// SupportURL is a donation page (Ko-fi & co.) linked in the app; donations unlock nothing
	SupportURL string
	Backups    Backups
	// LinkCheck probes bookmarked URLs in the background to flag dead links
	LinkCheck LinkCheck
	Log       logging.Config
	// AnonymizeIPs logs IPv4 addresses without their last byte and IPv6 ones by their /48 (rate limits still
	// count the full address)
	AnonymizeIPs bool
}

// OIDC signs people in with an OpenID Connect provider (Authentik, Authelia, Keycloak, Pocket ID, Google, …).
type OIDC struct {
	// Issuer is the provider's address; its /.well-known/openid-configuration tells the rest
	Issuer       string
	ClientID     string
	ClientSecret string
	// Name is shown on the button ("Sign in with Authentik")
	Name string
	// AutoRegister lets people the provider knows create an account here, also while REGISTRATION_ENABLED is off
	AutoRegister bool
	// Only hides the password form: passwords then only confirm changes, and only instance admins may still
	// sign in with one (in case the provider is down)
	Only bool
}

// Backups are made by the server itself into Dir every Interval when Keep (the number kept) is above 0.
type Backups struct {
	Dir      string
	Keep     int
	Interval time.Duration
}

// AdminTwoFactor: with Required (ADMIN_2FA_REQUIRED) instance admins need two-factor authentication for
// everything only admins may do. An admin without it gets Grace (ADMIN_2FA_GRACE_DAYS, a week by default, 0 for
// none) from the first time the server sees them to set it up, reminded all along; afterwards the admin page
// stays closed until it is on. Accounts without a password (single sign-on only) are left to their provider.
type AdminTwoFactor struct {
	Required bool
	Grace    time.Duration
}

// LinkCheck probes every bookmarked URL in the background and flags the ones that are gone or unreachable
// (shown on the cards and, for members who may fix them, in the news bell). Enabled unless turned off:
// self-hosters who do not want the instance contacting every bookmarked site set LINK_CHECK_ENABLED=false.
type LinkCheck struct {
	Enabled bool
	// Interval is how often each link is rechecked at most (LINK_CHECK_INTERVAL_MINUTES, a week by default)
	Interval time.Duration
}

// Quotas keep single accounts from filling the disk on public instances; 0 means unlimited.
type Quotas struct {
	// LinksPerUser counts the links a user added, trashed ones included
	LinksPerUser int
	// SpacesPerUser counts the spaces a user owns; the first one of a new account is always created
	SpacesPerUser       int
	CollectionsPerSpace int
	// UploadMBPerUser is the size of the uploaded images (avatar, space icons, preview images)
	UploadMBPerUser int
}

// Plans split accounts into Free (Quotas) and Pro (Plans.Pro): instance admins and accounts an admin made Pro.
// Off, the default for self-hosting, everybody is the same.
type Plans struct {
	Enabled bool
	Pro     Quotas
	// FreeAPITokens lets Free accounts use personal API tokens too; otherwise they are part of Pro
	FreeAPITokens bool
}

// Load reads RAGBAG_* and the documented short variables (see .env.example).
func Load() (Config, error) {
	cfg := Config{
		Addr:               env("RAGBAG_ADDR", ":8080"),
		DatabaseURL:        env("DATABASE_URL", "sqlite:data/ragbag.db"),
		JWTIssuer:          "ragbag",
		AccessTokenTTL:     time.Duration(envInt("ACCESS_TOKEN_MINUTES", 15)) * time.Minute,
		RefreshTokenTTL:    time.Duration(envInt("REFRESH_TOKEN_MINUTES", 20160)) * time.Minute,
		ForceSecureCookie:  envBool("SECURE_COOKIE", false),
		RegistrationOpen:   envBool("REGISTRATION_ENABLED", true),
		AllowPrivateHosts:  envBool("ALLOW_PRIVATE_HOSTS", false),
		AdminUsers:         envList("ADMIN_USERS"),
		CORSAllowedOrigins: envList("CORS_ALLOWED_ORIGINS"),
		RateLimits:         envBool("RATE_LIMIT_ENABLED", true),
	}

	cfg.DataDir = DataDir(cfg.DatabaseURL)

	cfg.Quotas = Quotas{
		LinksPerUser:        envInt("QUOTA_LINKS_PER_USER", 0),
		SpacesPerUser:       envInt("QUOTA_SPACES_PER_USER", 0),
		CollectionsPerSpace: envInt("QUOTA_COLLECTIONS_PER_SPACE", 0),
		UploadMBPerUser:     envInt("QUOTA_UPLOAD_MB_PER_USER", 0),
	}

	cfg.Plans = Plans{
		Enabled:       envBool("PLANS_ENABLED", false),
		FreeAPITokens: envBool("PLANS_FREE_API_TOKENS", false),
		Pro: Quotas{
			LinksPerUser:        envInt("QUOTA_PRO_LINKS_PER_USER", 0),
			SpacesPerUser:       envInt("QUOTA_PRO_SPACES_PER_USER", 0),
			CollectionsPerSpace: envInt("QUOTA_PRO_COLLECTIONS_PER_SPACE", 0),
			UploadMBPerUser:     envInt("QUOTA_PRO_UPLOAD_MB_PER_USER", 0),
		},
	}

	cfg.Mail = mail.Config{
		Host:     env("SMTP_HOST", ""),
		Port:     envInt("SMTP_PORT", 587),
		Username: env("SMTP_USERNAME", ""),
		Password: os.Getenv("SMTP_PASSWORD"),
		From:     env("SMTP_FROM", ""),
	}
	cfg.Mail.TLS = mail.TLSStartTLS
	if cfg.Mail.Port == 465 {
		cfg.Mail.TLS = mail.TLSImplicit
	}
	cfg.Mail.TLS = strings.ToLower(env("SMTP_TLS", cfg.Mail.TLS))
	cfg.PublicURL = strings.TrimRight(env("PUBLIC_URL", ""), "/")
	cfg.AnonymizeIPs = envBool("LOG_ANONYMIZE_IP", false)
	cfg.Backups = Backups{
		Dir:      env("BACKUP_DIR", filepath.Join(cfg.DataDir, "backups")),
		Keep:     envInt("BACKUP_KEEP", 0),
		Interval: time.Duration(envInt("BACKUP_INTERVAL_HOURS", 24)) * time.Hour,
	}
	if cfg.Backups.Interval < time.Hour {
		return cfg, errors.New("BACKUP_INTERVAL_HOURS must be at least 1")
	}
	cfg.LinkCheck = LinkCheck{
		Enabled: envBool("LINK_CHECK_ENABLED", true),
		// A week by default (10080 minutes); minutes so it can be set short while trying it out
		Interval: time.Duration(envInt("LINK_CHECK_INTERVAL_MINUTES", 7*24*60)) * time.Minute,
	}
	if cfg.LinkCheck.Interval < time.Minute {
		return cfg, errors.New("LINK_CHECK_INTERVAL_MINUTES must be at least 1")
	}
	graceDays := envInt("ADMIN_2FA_GRACE_DAYS", 7)
	if graceDays < 0 {
		return cfg, errors.New("ADMIN_2FA_GRACE_DAYS must not be negative")
	}
	cfg.AdminTwoFactor = AdminTwoFactor{
		Required: envBool("ADMIN_2FA_REQUIRED", false),
		Grace:    time.Duration(graceDays) * 24 * time.Hour,
	}
	cfg.LegalURLs = map[string]string{}
	for page, key := range map[string]string{"imprint": "IMPRINT_URL", "privacy": "PRIVACY_URL", "terms": "TERMS_URL"} {
		if value := env(key, ""); value != "" {
			if !strings.HasPrefix(value, "https://") && !strings.HasPrefix(value, "http://") {
				return cfg, fmt.Errorf("%s must be an http(s) address, not %q", key, value)
			}
			cfg.LegalURLs[page] = value
		}
	}
	if cfg.Mail.Host != "" {
		if cfg.Mail.From == "" {
			return cfg, errors.New("SMTP_FROM is required with SMTP_HOST, e.g. Ragbag <ragbag@example.com>")
		}
		if !strings.HasPrefix(cfg.PublicURL, "https://") && !strings.HasPrefix(cfg.PublicURL, "http://") {
			return cfg, errors.New("PUBLIC_URL is required with SMTP_HOST, e.g. https://ragbag.example.com (links in emails)")
		}
	}

	cfg.OIDC = OIDC{
		// Exactly as the provider spells it (Authentik ends it with a slash): it has to match the tokens
		Issuer:       env("OIDC_ISSUER", ""),
		ClientID:     env("OIDC_CLIENT_ID", ""),
		ClientSecret: os.Getenv("OIDC_CLIENT_SECRET"),
		Name:         env("OIDC_NAME", "single sign-on"),
		AutoRegister: envBool("OIDC_AUTO_REGISTER", false),
		Only:         envBool("OIDC_ONLY", false),
	}
	if cfg.OIDC.Issuer != "" {
		if !strings.HasPrefix(cfg.OIDC.Issuer, "https://") && !strings.HasPrefix(cfg.OIDC.Issuer, "http://") {
			return cfg, fmt.Errorf("OIDC_ISSUER must be an http(s) address, not %q", cfg.OIDC.Issuer)
		}
		if cfg.OIDC.ClientID == "" {
			return cfg, errors.New("OIDC_CLIENT_ID is required with OIDC_ISSUER")
		}
		// The provider sends people back to an address registered with it, never one taken from a request
		if !strings.HasPrefix(cfg.PublicURL, "https://") && !strings.HasPrefix(cfg.PublicURL, "http://") {
			return cfg, errors.New("PUBLIC_URL is required with OIDC_ISSUER, e.g. https://ragbag.example.com")
		}
	} else if cfg.OIDC.Only {
		return cfg, errors.New("OIDC_ONLY needs OIDC_ISSUER")
	}

	cfg.SupportURL = env("SUPPORT_URL", "")
	if cfg.SupportURL != "" && !strings.HasPrefix(cfg.SupportURL, "https://") {
		return cfg, fmt.Errorf("SUPPORT_URL must be an https address, not %q", cfg.SupportURL)
	}

	level, err := logging.ParseLevel(env("LOG_LEVEL", "info"))
	if err != nil {
		return cfg, err
	}
	format := strings.ToLower(strings.TrimSpace(env("LOG_FORMAT", "text")))
	if format != "text" && format != "json" {
		return cfg, fmt.Errorf("LOG_FORMAT must be text or json, not %q", format)
	}
	cfg.Log = logging.Config{
		Level:      level,
		JSON:       format == "json",
		File:       strings.TrimSpace(env("LOG_FILE", "")),
		MaxSizeMB:  envInt("LOG_MAX_SIZE_MB", 10),
		MaxFiles:   envInt("LOG_MAX_FILES", 5),
		MaxAgeDays: envInt("LOG_MAX_AGE_DAYS", 7),
	}

	secret := os.Getenv("JWT_SECRET")
	switch {
	case secret != "":
		if len(secret) < 32 {
			return cfg, errors.New("JWT_SECRET must be at least 32 characters (openssl rand -base64 32)")
		}
		cfg.JWTSecret = []byte(secret)
	default:
		return cfg, errors.New("JWT_SECRET is required (openssl rand -base64 32)")
	}
	return cfg, nil
}

// DataDir: DATA_DIR, else systemd's StateDirectory, else the SQLite database's directory, else ./data.
func DataDir(databaseURL string) string {
	if dir := env("DATA_DIR", ""); dir != "" {
		return dir
	}
	if dir, _, _ := strings.Cut(os.Getenv("STATE_DIRECTORY"), ":"); dir != "" {
		return dir
	}
	if path, ok := strings.CutPrefix(databaseURL, "sqlite:"); ok {
		return filepath.Dir(path)
	}
	return "data"
}

func env(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	// Some podman-compose versions pass an empty ${VAR:-} default through literally
	if strings.HasPrefix(value, "${") {
		slog.Warn(fmt.Sprintf("%s=%q was not interpolated by compose, ignoring it", key, value))
		return fallback
	}
	if value == "" {
		return fallback
	}
	return value
}

func envBool(key string, fallback bool) bool {
	value := env(key, "")
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		slog.Warn(fmt.Sprintf("%s=%q is not a boolean, using %v", key, value, fallback))
		return fallback
	}
	return parsed
}

func envInt(key string, fallback int) int {
	value := env(key, "")
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		slog.Warn(fmt.Sprintf("%s=%q is not a positive number, using %d", key, value, fallback))
		return fallback
	}
	return parsed
}

// AdminUsers reads ADMIN_USERS alone (the restore command needs no full configuration).
func AdminUsers() []string { return envList("ADMIN_USERS") }

func envList(key string) []string {
	var values []string
	for _, part := range strings.Split(env(key, ""), ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			values = append(values, trimmed)
		}
	}
	return values
}
