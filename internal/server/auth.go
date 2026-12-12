package server

import (
	"cmp"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/Serbroda/ragbag/internal/api"
	"github.com/Serbroda/ragbag/internal/auth"
	"github.com/Serbroda/ragbag/internal/store"
	"github.com/labstack/echo/v4"
)

const passwordResetValidity = 24 * time.Hour

// FeatureFlags also reports the version, which the frontend shows in the account menu.
func (s *Server) FeatureFlags(c echo.Context) error {
	flags := map[string]string{
		"registration_enabled": strconv.FormatBool(s.cfg.RegistrationOpen),
		// Accounts confirm their address and passwords can be reset by email
		"email":   strconv.FormatBool(s.mailEnabled()),
		"version": s.version,
		// Free and Pro (PLANS_ENABLED)
		"plans": strconv.FormatBool(s.cfg.Plans.Enabled),
	}
	// The newest release with news: the frontend marks "What's new" until the user has seen it
	if latest := latestNews(); latest != "" {
		flags["changelog"] = latest
	}
	// The sender of those mails, to find them in the inbox or the spam folder
	if from := s.mailFrom(); from != "" {
		flags["email_from"] = from
	}
	// Single sign-on: the button's name, whether it is the only way in and whether it creates accounts
	if s.sso != nil {
		flags["sso"] = s.cfg.OIDC.Name
		flags["sso_only"] = strconv.FormatBool(s.cfg.OIDC.Only)
		flags["sso_signup"] = strconv.FormatBool(s.cfg.OIDC.AutoRegister)
	}
	// A donation page linked in the app
	if s.cfg.SupportURL != "" {
		flags["support_url"] = s.cfg.SupportURL
	}
	// legal_imprint, legal_privacy, legal_terms: where the pages are, when there are any
	for page := range legalTitles {
		if link := s.legalLink(page); link != "" {
			flags["legal_"+page] = link
		}
	}
	return c.JSON(http.StatusOK, flags)
}

func (s *Server) Register(c echo.Context) error {
	var req api.RegisterRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	inviteToken := ""
	if req.InviteToken != nil {
		inviteToken = *req.InviteToken
	}
	if s.cfg.OIDC.Only {
		return forbidden("Accounts are created by signing in with %s", s.cfg.OIDC.Name)
	}
	if !s.cfg.RegistrationOpen && inviteToken == "" {
		return forbidden("Registration is disabled")
	}
	if err := auth.ValidatePassword(req.Password); err != nil {
		return badRequest("%s", err.Error())
	}
	terms := s.legalLink("terms") != ""
	if terms && (req.AcceptTerms == nil || !*req.AcceptTerms) {
		return badRequest("Please accept the terms of use")
	}
	name, err := displayName(req.DisplayName)
	if err != nil {
		return err
	}
	user, invite, err := s.createUser(c, req.Username, req.Email, req.Password, name, inviteToken, !s.mailEnabled(), nil)
	if err != nil {
		return err
	}
	if terms {
		if err := s.store.AcceptTerms(ctxOf(c), user.ID); err != nil {
			return err
		}
	}
	c.Set(usernameKey, user.Username)
	if invite != nil {
		audit(c, slog.LevelInfo, "account registered", "confirmed", user.EmailVerifiedAt != nil,
			"invite_by", invite.CreatedByUsername, "space", invite.TargetID, "role", invite.Role)
	} else {
		audit(c, slog.LevelInfo, "account registered", "confirmed", user.EmailVerifiedAt != nil)
	}
	return c.JSON(http.StatusOK, s.userDto(user))
}

// createUser registers an account with its own first space, like Discord gives you a server, and joins the
// space of the invite (if any). Unconfirmed ones get a confirmation link instead and both with the confirmation.
// Accounts made by single sign-on have no password and come with their identity at the provider.
func (s *Server) createUser(c echo.Context, username, email, password string, name *string, inviteToken string,
	confirmed bool, identity *store.Identity) (*store.User, *store.Invite, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	email = strings.ToLower(strings.TrimSpace(email))
	if username == "" || len(username) > 80 || strings.ContainsFunc(username, unicode.IsSpace) {
		return nil, nil, badRequest("Usernames must have 1 to 80 characters without spaces")
	}
	// The names deleted accounts leave behind
	if strings.HasPrefix(username, "deleted-") {
		return nil, nil, badRequest("Usernames cannot start with \"deleted-\"")
	}
	if !strings.Contains(email, "@") || len(email) > 250 {
		return nil, nil, badRequest("Invalid email address")
	}
	hash := ""
	var err error
	if password != "" {
		if hash, err = auth.HashPassword(password); err != nil {
			return nil, nil, err
		}
	}
	var user *store.User
	var invite *store.Invite
	err = s.store.InTx(ctxOf(c), func(tx *store.Store) error {
		if inviteToken != "" {
			if invite, err = s.registrationInvite(c, tx, inviteToken); err != nil {
				return err
			}
		}
		taken, err := tx.UsernameOrEmailTaken(ctxOf(c), username, email)
		if err != nil {
			return err
		}
		if taken {
			return conflict("User with same username or email already exists")
		}
		if user, err = tx.CreateUser(ctxOf(c), username, email, hash, name, confirmed); err != nil {
			return err
		}
		if identity != nil {
			if _, err := tx.IdentityBySubject(ctxOf(c), identity.Issuer, identity.Subject); err == nil {
				return conflict("This login is connected to another account already")
			}
			identity.UserID = user.ID
			if err := tx.AddIdentity(ctxOf(c), *identity); err != nil {
				return err
			}
		}
		if invite != nil {
			// Counted now, so a single use invite cannot create several accounts waiting for their confirmation
			if used, err := tx.UseInvite(ctxOf(c), invite.ID); err != nil || !used {
				return cmp.Or(err, conflict("Invite is expired"))
			}
		}
		if !confirmed {
			if err := s.sendVerification(c, tx, user); err != nil || invite == nil {
				return err
			}
			return tx.SetVerificationInvite(ctxOf(c), user.ID, invite.ID)
		}
		if err := createFirstSpace(c, tx, user); err != nil || invite == nil {
			return err
		}
		return joinSpace(ctxOf(c), tx, invite.TargetID, user.ID, Role(invite.Role))
	})
	return user, invite, err
}

// registrationInvite checks an invite used to register: while registration is disabled, only invites of
// instance admins let new people in (anybody may invite to their own spaces).
func (s *Server) registrationInvite(c echo.Context, tx *store.Store, token string) (*store.Invite, error) {
	invite, err := tx.InviteByToken(ctxOf(c), token)
	if err != nil {
		return nil, orNotFound(err, "Invite not found")
	}
	if !invite.Usable() {
		return nil, conflict("Invite is expired")
	}
	if !s.inviteRegisters(c, tx, invite) {
		return nil, forbidden("Registration is disabled")
	}
	return invite, nil
}

func (s *Server) inviteRegisters(c echo.Context, tx *store.Store, invite *store.Invite) bool {
	if s.cfg.RegistrationOpen {
		return true
	}
	// Whoever the provider knows may have an account anyway
	if signup, _ := c.Get(ssoSignupKey).(bool); signup && s.cfg.OIDC.AutoRegister {
		return true
	}
	creator, err := tx.UserByID(ctxOf(c), invite.CreatedBy)
	return err == nil && creator.BlockedAt == nil && creator.DeletedAt == nil && s.isAdmin(creator)
}

// GetRegistrationInvite previews an invite for signed-out visitors: whether it can create their account.
func (s *Server) GetRegistrationInvite(c echo.Context, token string) error {
	invite, err := s.store.InviteByToken(ctxOf(c), token)
	if err != nil {
		return orNotFound(err, "Invite not found")
	}
	preview := api.InvitePreviewDto{
		TargetType: api.InvitePreviewDtoTargetType(invite.TargetType), TargetId: invite.TargetID,
		Role: ptr(api.InviteRoleEnum(invite.Role)), InvitedBy: &invite.CreatedByName, Valid: invite.Usable(),
		Registration: ptr(invite.Usable() && s.inviteRegisters(c, s.store, invite)),
	}
	if space, err := s.store.SpaceByID(ctxOf(c), invite.TargetID); err == nil {
		preview.TargetName = &space.Name
	}
	return c.JSON(http.StatusOK, preview)
}

func createFirstSpace(c echo.Context, tx *store.Store, user *store.User) error {
	space, err := tx.CreateSpace(ctxOf(c), capitalize(user.Name())+"'s Space", nil, user.ID)
	if err != nil {
		return err
	}
	return tx.AddMember(ctxOf(c), space.ID, user.ID, string(RoleOwner))
}

func capitalize(value string) string {
	runes := []rune(value)
	if len(runes) > 0 {
		runes[0] = unicode.ToUpper(runes[0])
	}
	return string(runes)
}

func (s *Server) Login(c echo.Context) error {
	var req api.LoginRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	user, err := s.store.UserByLogin(ctxOf(c), req.Username)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	// Failures count per account (username and email are the same one), unknown names by themselves
	account := strings.ToLower(strings.TrimSpace(req.Username))
	if err == nil {
		account = user.ID
	}
	if err := s.loginBlocked(c, account); err != nil {
		audit(c, slog.LevelWarn, "login refused after too many failures", "login", req.Username)
		return err
	}
	// Always run the password check, even for an unknown account (user.PasswordHash is then empty): CheckPassword
	// spends the same time either way, so the response does not reveal by its timing which usernames exist.
	passwordOK := auth.CheckPassword(user.PasswordHash, req.Password)
	if err != nil || !passwordOK {
		s.loginFailed(account)
		// WARN with the IP: what fail2ban and the like look for
		audit(c, slog.LevelWarn, "login failed", "login", req.Username)
		return unauthorized("Invalid credentials")
	}
	c.Set(usernameKey, user.Username)
	if user.BlockedAt != nil {
		audit(c, slog.LevelWarn, "login of a blocked account refused")
		return blockedMessage(user)
	}
	// Passwords only confirm changes then; admins keep them as a way in should the provider be down
	if s.cfg.OIDC.Only && !s.isAdmin(user) {
		return forbidden("Sign in with %s", s.cfg.OIDC.Name)
	}
	if err := s.loginSecondFactor(c, user, req.Code, account); err != nil {
		return err
	}
	if user.EmailVerifiedAt == nil {
		if s.mailEnabled() {
			// The password was right, so the login page may offer to send the link again (ResendVerification)
			audit(c, slog.LevelInfo, "login refused until the email address is confirmed")
			c.Response().Header().Set(verifyHeader, "required")
			return forbidden("Please confirm your email address first: open the link we sent to %s", user.Email)
		}
		// Email was turned off since the registration: nothing left to wait for
		if err := s.store.InTx(ctxOf(c), func(tx *store.Store) error { return s.confirmUser(c, tx, user) }); err != nil {
			return err
		}
	}
	audit(c, slog.LevelInfo, "login")
	return s.issueTokens(c, user)
}

func (s *Server) Refresh(c echo.Context, params api.RefreshParams) error {
	if params.RefreshToken == nil || *params.RefreshToken == "" {
		return unauthorized("No refresh token")
	}
	claims, err := s.tokens.Parse(*params.RefreshToken, auth.TypeRefresh)
	if err != nil {
		return unauthorized("Invalid refresh token")
	}
	user, err := s.store.UserByID(ctxOf(c), claims.Subject)
	if err != nil || claims.TokenVersion < user.TokenVersion || user.BlockedAt != nil || user.DeletedAt != nil {
		return unauthorized("Invalid refresh token")
	}
	access, err := s.tokens.Access(user.ID, user.Username, user.TokenVersion)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, api.LoginResponse{AccessToken: access})
}

func (s *Server) Logout(c echo.Context) error {
	c.SetCookie(s.cookie(c, "", 0))
	return c.NoContent(http.StatusNoContent)
}

// LogoutAll revokes every token of the user on every device.
func (s *Server) LogoutAll(c echo.Context) error {
	if err := s.store.BumpTokenVersion(ctxOf(c), currentUser(c)); err != nil {
		return err
	}
	audit(c, slog.LevelInfo, "logged out on all devices")
	c.SetCookie(s.cookie(c, "", 0))
	return c.NoContent(http.StatusNoContent)
}

// ChangePassword signs out all other devices and hands this one new tokens.
func (s *Server) ChangePassword(c echo.Context) error {
	if err := s.limitPasswordChange(c); err != nil {
		return err
	}
	var req api.ChangePasswordRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	user, err := s.store.UserByID(ctxOf(c), currentUser(c))
	if err != nil {
		return err
	}
	// 400, not 401: the client would treat a 401 as an expired session. Accounts made by single sign-on set
	// their first password without one
	if user.PasswordHash != "" && !auth.CheckPassword(user.PasswordHash, req.CurrentPassword) {
		return badRequest("The current password is wrong")
	}
	if err := auth.ValidatePassword(req.NewPassword); err != nil {
		return badRequest("%s", err.Error())
	}
	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}
	if err := s.store.SetPassword(ctxOf(c), user.ID, hash); err != nil {
		return err
	}
	if user.MustChangePassword {
		s.removeInitialPassword()
	}
	if user, err = s.store.UserByID(ctxOf(c), user.ID); err != nil {
		return err
	}
	audit(c, slog.LevelInfo, "password changed")
	return s.issueTokens(c, user)
}

// --- Password reset links (no email needed: instance admins hand them over) ---

func (s *Server) GetPasswordReset(c echo.Context, token string) error {
	user, err := s.userForReset(c, token)
	if err != nil {
		return c.JSON(http.StatusOK, api.PasswordResetPreviewDto{Valid: false})
	}
	return c.JSON(http.StatusOK, api.PasswordResetPreviewDto{Valid: true, Username: &user.Username})
}

// ResetPassword sets the new password, uses up the link and signs the user out everywhere.
func (s *Server) ResetPassword(c echo.Context, token string) error {
	var req api.ResetPasswordRequest
	if err := bind(c, &req); err != nil {
		return err
	}
	user, err := s.userForReset(c, token)
	if err != nil {
		return badRequest("This reset link is invalid, expired or already used")
	}
	if err := auth.ValidatePassword(req.NewPassword); err != nil {
		return badRequest("%s", err.Error())
	}
	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}
	err = s.store.InTx(ctxOf(c), func(tx *store.Store) error {
		if err := tx.SetPassword(ctxOf(c), user.ID, hash); err != nil {
			return err
		}
		return tx.DeletePasswordReset(ctxOf(c), hashToken(token))
	})
	if err != nil {
		return err
	}
	audit(c, slog.LevelInfo, "password reset with a reset link")
	return c.NoContent(http.StatusNoContent)
}

func (s *Server) userForReset(c echo.Context, token string) (*store.User, error) {
	reset, err := s.store.PasswordResetByHash(ctxOf(c), hashToken(token))
	if err != nil {
		return nil, err
	}
	if reset.ExpiresAt.Before(time.Now()) {
		return nil, store.ErrNotFound
	}
	return s.store.UserByID(ctxOf(c), reset.UserID)
}

func (s *Server) CreatePasswordReset(c echo.Context, userID api.ID) error {
	if err := s.requireInstanceAdmin(c); err != nil {
		return err
	}
	if user, err := s.store.UserByID(ctxOf(c), userID); err != nil || user.DeletedAt != nil {
		return orNotFound(err, "User not found: %s", userID)
	}
	token := randomToken()
	adminID := currentUser(c)
	expiresAt := time.Now().UTC().Add(passwordResetValidity)
	if err := s.store.ReplacePasswordReset(ctxOf(c), store.PasswordReset{
		TokenHash: hashToken(token), UserID: userID, CreatedBy: &adminID, ExpiresAt: expiresAt,
	}); err != nil {
		return err
	}
	audit(c, slog.LevelInfo, "password reset link created", "for_user", userID)
	return c.JSON(http.StatusOK, api.PasswordResetDto{Token: token, ExpiresAt: expiresAt})
}

// GetAllUsers is for instance admins (ADMIN_USERS), e.g. to create reset links.
func (s *Server) GetAllUsers(c echo.Context) error {
	if err := s.requireInstanceAdmin(c); err != nil {
		return err
	}
	users, err := s.store.AllUsers(ctxOf(c))
	if err != nil {
		return err
	}
	result := make([]api.AdminUserDto, 0, len(users))
	for _, user := range users {
		result = append(result, s.adminUserDto(user))
	}
	return c.JSON(http.StatusOK, result)
}

func (s *Server) requireInstanceAdmin(c echo.Context) error {
	user, err := s.store.UserByID(ctxOf(c), currentUser(c))
	if err != nil {
		return err
	}
	if !s.isAdmin(user) {
		return forbidden("Only instance admins (ADMIN_USERS) may do this")
	}
	state, err := s.store.TwoFactorState(ctxOf(c), user.ID)
	if err != nil {
		return err
	}
	due, err := s.adminTwoFactorDue(c, user, state)
	if err != nil {
		return err
	}
	if adminLocked(due) {
		return forbidden("Instance admins need two-factor authentication: turn it on in your settings (Security)")
	}
	return nil
}

// adminTwoFactorDue is when the admin has to have two-factor authentication at the latest (ADMIN_2FA_REQUIRED):
// nil when nothing is asked of this account (no admin, already on, single sign-on only, still in the setup).
// The first call for an admin starts their time to set it up; for one who already has it on that time is over
// at once, so turning it off or having it reset closes the admin page until it is on again.
func (s *Server) adminTwoFactorDue(c echo.Context, user *store.User, state *store.TwoFactor) (*time.Time, error) {
	if !s.cfg.AdminTwoFactor.Required || !s.isAdmin(user) || user.PasswordHash == "" || user.MustChangePassword {
		return nil, nil
	}
	due := state.RequiredAt
	if due == nil {
		from := time.Now()
		if state.EnabledAt == nil {
			from = from.Add(s.cfg.AdminTwoFactor.Grace)
		}
		stored, err := s.store.RequireTwoFactorFrom(ctxOf(c), user.ID, from)
		if err != nil {
			return nil, err
		}
		due = &stored
	}
	if state.EnabledAt != nil {
		return nil, nil
	}
	return due, nil
}

// adminLocked: the time to set up two-factor authentication is over, the powers of an admin are closed.
func adminLocked(due *time.Time) bool {
	return due != nil && !time.Now().Before(*due)
}

func randomToken() string {
	bytes := make([]byte, 32)
	_, _ = rand.Read(bytes)
	return base64.RawURLEncoding.EncodeToString(bytes)
}

// hashToken: reset links are stored as hashes, so a leaked database contains no usable links.
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
