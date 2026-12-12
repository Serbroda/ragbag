package server

import (
	"io"
	"net/http"
	"strings"
	"unicode"

	"github.com/Serbroda/ragbag/internal/api"
	"github.com/Serbroda/ragbag/internal/fetch"
	"github.com/Serbroda/ragbag/internal/images"
	"github.com/Serbroda/ragbag/internal/store"
	"github.com/labstack/echo/v4"
)

func (s *Server) userDto(user *store.User) api.UserDto {
	admin := s.isAdmin(user)
	dto := api.UserDto{Id: user.ID, Username: user.Username, DisplayName: user.DisplayName, Email: user.Email,
		AvatarId: user.AvatarImageID, InstanceAdmin: &admin}
	if user.MustChangePassword {
		dto.MustChangePassword = &user.MustChangePassword
	}
	return dto
}

func (s *Server) Me(c echo.Context) error {
	user, err := s.store.UserByID(ctxOf(c), currentUser(c))
	if err != nil {
		return err
	}
	pin, err := s.store.PinState(ctxOf(c), user.ID)
	if err != nil {
		return err
	}
	return s.meView(c, user, pin.Hash != nil)
}

// meView is the current user with their personal settings.
func (s *Server) meView(c echo.Context, user *store.User, hasPin bool) error {
	dto := s.userDto(user)
	dto.HasPin = &hasPin
	twoFactor, err := s.store.TwoFactorState(ctxOf(c), user.ID)
	if err != nil {
		return err
	}
	dto.TwoFactor = ptr(twoFactor.EnabledAt != nil)
	dto.ApiTokens = ptr(s.apiTokensFor(user))
	dto.HasPassword = ptr(user.PasswordHash != "")
	if dto.Sso, err = s.ssoOf(c, user.ID); err != nil {
		return err
	}
	start, err := s.store.StartSpace(ctxOf(c), user.ID)
	if err != nil {
		return err
	}
	dto.StartSpaceId = start
	if err := s.termsOfMe(c, user, &dto); err != nil {
		return err
	}
	if dto.TwoFactorDueAt, err = s.adminTwoFactorDue(c, user, twoFactor); err != nil {
		return err
	}
	if *dto.InstanceAdmin && !adminLocked(dto.TwoFactorDueAt) {
		open, err := s.store.CountOpenReports(ctxOf(c))
		if err != nil {
			return err
		}
		dto.OpenReports = &open
	}
	return c.JSON(http.StatusOK, dto)
}

// SetStartSpace chooses the space opened on start (only one the user is a member of), or the last visited one.
func (s *Server) SetStartSpace(c echo.Context) error {
	var req api.StartSpaceDto
	if err := bind(c, &req); err != nil {
		return err
	}
	if req.SpaceId != nil {
		if _, err := s.store.MemberRole(ctxOf(c), *req.SpaceId, currentUser(c)); err != nil {
			return orBadRequest(err, "You are not a member of this space")
		}
	}
	if err := s.store.SetStartSpace(ctxOf(c), currentUser(c), req.SpaceId); err != nil {
		return err
	}
	user, err := s.store.UserByID(ctxOf(c), currentUser(c))
	if err != nil {
		return err
	}
	pin, err := s.store.PinState(ctxOf(c), user.ID)
	if err != nil {
		return err
	}
	return s.meView(c, user, pin.Hash != nil)
}

// maxDisplayName limits display names (characters).
const maxDisplayName = 50

// displayName checks a display name: trimmed, 1 to 50 characters without control characters; empty is none.
func displayName(value *string) (*string, error) {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil, nil
	}
	name := strings.TrimSpace(*value)
	if len([]rune(name)) > maxDisplayName {
		return nil, badRequest("Display names must be at most %d characters", maxDisplayName)
	}
	if strings.ContainsFunc(name, unicode.IsControl) {
		return nil, badRequest("Display names cannot contain line breaks or control characters")
	}
	return &name, nil
}

// SetDisplayName sets the name shown instead of the username, or removes it.
func (s *Server) SetDisplayName(c echo.Context) error {
	var req api.DisplayNameDto
	if err := bind(c, &req); err != nil {
		return err
	}
	name, err := displayName(req.DisplayName)
	if err != nil {
		return err
	}
	if err := s.store.SetDisplayName(ctxOf(c), currentUser(c), name); err != nil {
		return err
	}
	user, err := s.store.UserByID(ctxOf(c), currentUser(c))
	if err != nil {
		return err
	}
	pin, err := s.store.PinState(ctxOf(c), user.ID)
	if err != nil {
		return err
	}
	return s.meView(c, user, pin.Hash != nil)
}

func (s *Server) SetAvatar(c echo.Context) error {
	contentType, data, err := s.readImage(c, images.Normalize)
	if err != nil {
		return err
	}
	var user *store.User
	err = s.store.InTx(ctxOf(c), func(tx *store.Store) error {
		previous, err := tx.UserByID(ctxOf(c), currentUser(c))
		if err != nil {
			return err
		}
		imageID, err := tx.CreateImage(ctxOf(c), contentType, data, currentUser(c))
		if err != nil {
			return err
		}
		if err := tx.SetAvatar(ctxOf(c), previous.ID, &imageID); err != nil {
			return err
		}
		if err := tx.DeleteImage(ctxOf(c), previous.AvatarImageID); err != nil {
			return err
		}
		if err := s.checkUploadQuota(ctxOf(c), tx, previous.ID); err != nil {
			return err
		}
		user, err = tx.UserByID(ctxOf(c), previous.ID)
		return err
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, s.userDto(user))
}

func (s *Server) RemoveAvatar(c echo.Context) error {
	var user *store.User
	err := s.store.InTx(ctxOf(c), func(tx *store.Store) error {
		previous, err := tx.UserByID(ctxOf(c), currentUser(c))
		if err != nil {
			return err
		}
		if err := tx.SetAvatar(ctxOf(c), previous.ID, nil); err != nil {
			return err
		}
		if err := tx.DeleteImage(ctxOf(c), previous.AvatarImageID); err != nil {
			return err
		}
		user, err = tx.UserByID(ctxOf(c), previous.ID)
		return err
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, s.userDto(user))
}

// GetImage is public so <img> tags work without a token; ids are random and change with every upload.
func (s *Server) GetImage(c echo.Context, imageID api.ID) error {
	image, err := s.store.ImageByID(ctxOf(c), imageID)
	if err != nil {
		return orNotFound(err, "Image not found: %s", imageID)
	}
	header := c.Response().Header()
	header.Set("Cache-Control", "public, max-age=31536000, immutable")
	// Opened directly, the image must never be able to run anything on our origin
	header.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	header.Set("X-Content-Type-Options", "nosniff")
	return c.Blob(http.StatusOK, image.ContentType, image.Data)
}

// readImage takes the multipart field "file", or loads the image at "url" (SSRF-guarded), and normalizes it
// (images.Normalize for avatars and icons, images.NormalizePreview for preview images).
func (s *Server) readImage(c echo.Context, normalize func([]byte) (string, []byte, error)) (string, []byte, error) {
	var data []byte
	if header, err := c.FormFile("file"); err == nil {
		if header.Size > images.MaxUploadBytes {
			return "", nil, badRequest("Images must be smaller than 5 MB")
		}
		file, err := header.Open()
		if err != nil {
			return "", nil, badRequest("The upload could not be read")
		}
		defer file.Close()
		if data, err = io.ReadAll(io.LimitReader(file, images.MaxUploadBytes+1)); err != nil {
			return "", nil, badRequest("The upload could not be read")
		}
		if len(data) > images.MaxUploadBytes {
			return "", nil, badRequest("Images must be smaller than 5 MB")
		}
	} else if rawURL := c.FormValue("url"); rawURL != "" {
		normalized, err := fetch.NormalizeURL(rawURL)
		if err != nil {
			return "", nil, badRequest("%s", err.Error())
		}
		if err := s.limitFetch(c); err != nil {
			return "", nil, err
		}
		res, err := s.fetch.Get(ctxOf(c), normalized, images.MaxUploadBytes)
		if err != nil {
			return "", nil, badRequest("The image could not be loaded from this URL (unreachable, not allowed or larger than 5 MB)")
		}
		data = res.Body
	} else {
		return "", nil, badRequest("Send an image file or the URL of one")
	}
	contentType, normalized, err := normalize(data)
	if err != nil {
		return "", nil, badRequest("%s", err.Error())
	}
	return contentType, normalized, nil
}
