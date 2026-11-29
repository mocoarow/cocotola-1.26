package gateway

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	domaintoken "github.com/mocoarow/cocotola-1.26/cocotola-auth/domain/token"
	libversioned "github.com/mocoarow/cocotola-1.26/cocotola-lib/domain/versioned"
	"github.com/mocoarow/cocotola-1.26/cocotola-lib/gateway/gormsave"
)

const (
	refreshTokenTable = "refresh_token"
	sessionTokenTable = "session_token"
)

type opaqueTokenRecord struct {
	ID               string     `gorm:"column:id;primaryKey"`
	Version          int        `gorm:"column:version"`
	CreatedAt        time.Time  `gorm:"column:created_at"`
	UpdatedAt        time.Time  `gorm:"column:updated_at"`
	UserID           string     `gorm:"column:user_id"`
	LoginID          string     `gorm:"column:login_id"`
	OrganizationName string     `gorm:"column:organization_name"`
	TokenHash        string     `gorm:"column:token_hash"`
	ExpiresAt        time.Time  `gorm:"column:expires_at"`
	RevokedAt        *time.Time `gorm:"column:revoked_at"`
}

func (r *opaqueTokenRecord) GetVersion() int { return r.Version }

type opaqueToken interface {
	ID() string
	UserID() domain.AppUserID
	LoginID() domain.LoginID
	OrganizationName() string
	TokenHash() domain.TokenHash
	CreatedAt() time.Time
	ExpiresAt() time.Time
	RevokedAt() *time.Time
}

type reconstructOpaqueTokenFunc[T any] func(id string, userID domain.AppUserID, loginID domain.LoginID, organizationName string, tokenHash domain.TokenHash, createdAt time.Time, expiresAt time.Time, revokedAt *time.Time) *T

func newOpaqueTokenRecord(token opaqueToken, version int) opaqueTokenRecord {
	return opaqueTokenRecord{
		ID:               token.ID(),
		Version:          version,
		CreatedAt:        token.CreatedAt(),
		UpdatedAt:        time.Now(),
		UserID:           token.UserID().String(),
		LoginID:          string(token.LoginID()),
		OrganizationName: token.OrganizationName(),
		TokenHash:        string(token.TokenHash()),
		ExpiresAt:        token.ExpiresAt(),
		RevokedAt:        token.RevokedAt(),
	}
}

func saveOpaqueToken(ctx context.Context, db *gorm.DB, table string, token opaqueToken) error {
	record := newOpaqueTokenRecord(token, 1)
	if err := db.WithContext(ctx).Table(table).Save(&record).Error; err != nil {
		return fmt.Errorf("save %s: %w", table, err)
	}
	return nil
}

// findOpaqueTokenByHash looks up a token in the given table and returns ErrTokenNotFound when none matches.
func findOpaqueTokenByHash[T any](ctx context.Context, db *gorm.DB, table string, hash string, reconstruct reconstructOpaqueTokenFunc[T]) (*T, int, error) {
	var record opaqueTokenRecord
	if err := db.WithContext(ctx).Table(table).Where("token_hash = ?", hash).First(&record).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, 0, domain.ErrTokenNotFound
		}
		return nil, 0, fmt.Errorf("find %s by hash: %w", table, err)
	}
	userID, err := domain.ParseAppUserID(record.UserID)
	if err != nil {
		return nil, 0, fmt.Errorf("invalid user id %q in %s: %w", record.UserID, table, err)
	}
	return reconstruct(record.ID, userID, domain.LoginID(record.LoginID), record.OrganizationName, domain.TokenHash(record.TokenHash), record.CreatedAt, record.ExpiresAt, record.RevokedAt), record.Version, nil
}

// RefreshTokenRepository implements refresh token persistence using GORM.
type RefreshTokenRepository struct{ db *gorm.DB }

// NewRefreshTokenRepository returns a new RefreshTokenRepository.
func NewRefreshTokenRepository(db *gorm.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

// Save inserts a new refresh token (version 0) or updates a loaded one via CAS on the version column.
func (r *RefreshTokenRepository) Save(ctx context.Context, token *domaintoken.RefreshToken) error {
	record := newOpaqueTokenRecord(token, token.Version()+1)
	err := gormsave.SaveVersioned(ctx, gormsave.SaveArgs[*opaqueTokenRecord]{
		DB:     r.db.Table(refreshTokenTable),
		Entity: token,
		Record: &record,
		PK:     map[string]any{"id": record.ID},
		Updates: map[string]any{
			"expires_at": record.ExpiresAt,
			"revoked_at": record.RevokedAt,
		},
		EntityName:   refreshTokenTable,
		OmitOnInsert: nil,
	})
	if errors.Is(err, libversioned.ErrNotFound) {
		return domain.ErrTokenNotFound
	}
	if err != nil {
		return fmt.Errorf("save %s: %w", refreshTokenTable, err)
	}
	return nil
}

// FindByTokenHash looks up a refresh token by its SHA256 hash.
func (r *RefreshTokenRepository) FindByTokenHash(ctx context.Context, hash string) (*domaintoken.RefreshToken, error) {
	token, version, err := findOpaqueTokenByHash(ctx, r.db, refreshTokenTable, hash, domaintoken.ReconstructRefreshToken)
	if err != nil {
		return nil, err
	}
	token.SetVersion(version)
	return token, nil
}

// SessionTokenRepository implements session token persistence using GORM.
type SessionTokenRepository struct{ db *gorm.DB }

// NewSessionTokenRepository returns a new SessionTokenRepository.
func NewSessionTokenRepository(db *gorm.DB) *SessionTokenRepository {
	return &SessionTokenRepository{db: db}
}

// Save persists a session token record (upsert: insert or update).
func (r *SessionTokenRepository) Save(ctx context.Context, token *domaintoken.SessionToken) error {
	return saveOpaqueToken(ctx, r.db, sessionTokenTable, token)
}

// FindByTokenHash looks up a session token by its SHA256 hash.
func (r *SessionTokenRepository) FindByTokenHash(ctx context.Context, hash string) (*domaintoken.SessionToken, error) {
	token, _, err := findOpaqueTokenByHash(ctx, r.db, sessionTokenTable, hash, domaintoken.ReconstructSessionToken)
	return token, err
}
