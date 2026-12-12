-- +goose Up
-- With ADMIN_2FA_REQUIRED: from then on the account's powers as an instance admin need two-factor
-- authentication. Set when the server first sees the account as an admin (the end of its time to set it up) and
-- never moved, so leaving and returning to ADMIN_USERS or turning it off starts no new period.
ALTER TABLE users ADD COLUMN totp_required_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE users DROP COLUMN totp_required_at;
