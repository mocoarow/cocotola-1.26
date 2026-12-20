package gateway

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/mocoarow/cocotola-1.26/cocotola-auth/domain"
	domaintoken "github.com/mocoarow/cocotola-1.26/cocotola-auth/domain/token"
	"github.com/mocoarow/cocotola-1.26/cocotola-lib/gateway/gormsave"
)

type tokenWhitelistRootRecord struct {
	UserID    string    `gorm:"column:user_id;primaryKey"`
	Version   int       `gorm:"column:version"`
	CreatedAt time.Time `gorm:"column:created_at;->"`
	UpdatedAt time.Time `gorm:"column:updated_at;->"`
}

func (r *tokenWhitelistRootRecord) GetVersion() int { return r.Version }

type tokenWhitelistRecord struct {
	UserID    string    `gorm:"column:user_id;primaryKey"`
	TokenID   string    `gorm:"column:token_id;primaryKey"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

// whitelistRow is the root row when TokenID is nil, an entry otherwise.
type whitelistRow struct {
	Version   int        `gorm:"column:version"`
	TokenID   *string    `gorm:"column:token_id"`
	CreatedAt *time.Time `gorm:"column:created_at"`
}

type tokenWhitelistRepository struct {
	db        *gorm.DB
	rootTable string
	table     string
}

// AccessTokenWhitelistRepository implements whitelist persistence for access tokens.
type AccessTokenWhitelistRepository struct{ tokenWhitelistRepository }

// NewAccessTokenWhitelistRepository returns a new AccessTokenWhitelistRepository.
func NewAccessTokenWhitelistRepository(db *gorm.DB) *AccessTokenWhitelistRepository {
	return &AccessTokenWhitelistRepository{tokenWhitelistRepository{db: db, rootTable: "access_token_whitelist_root", table: "access_token_whitelist"}}
}

// RefreshTokenWhitelistRepository implements whitelist persistence for refresh tokens.
type RefreshTokenWhitelistRepository struct{ tokenWhitelistRepository }

// NewRefreshTokenWhitelistRepository returns a new RefreshTokenWhitelistRepository.
func NewRefreshTokenWhitelistRepository(db *gorm.DB) *RefreshTokenWhitelistRepository {
	return &RefreshTokenWhitelistRepository{tokenWhitelistRepository{db: db, rootTable: "refresh_token_whitelist_root", table: "refresh_token_whitelist"}}
}

// SessionTokenWhitelistRepository implements whitelist persistence for session tokens.
type SessionTokenWhitelistRepository struct{ tokenWhitelistRepository }

// NewSessionTokenWhitelistRepository returns a new SessionTokenWhitelistRepository.
func NewSessionTokenWhitelistRepository(db *gorm.DB) *SessionTokenWhitelistRepository {
	return &SessionTokenWhitelistRepository{tokenWhitelistRepository{db: db, rootTable: "session_token_whitelist_root", table: "session_token_whitelist"}}
}

// FindByUserID returns the whitelist of the given user. A user without a saved whitelist gets an empty one at version 0.
func (r *tokenWhitelistRepository) FindByUserID(ctx context.Context, userID domain.AppUserID) (*domaintoken.Whitelist, error) {
	// One round trip reads both tables. UNION ALL keeps either side usable when the other has no row.
	query := "SELECT " + gormsave.VersionColumn + " AS version, NULL AS token_id, NULL AS created_at FROM " + r.rootTable + " WHERE " + userIDColumn + " = ? " +
		"UNION ALL " +
		"SELECT 0, token_id, created_at FROM " + r.table + " WHERE " + userIDColumn + " = ?"
	var rows []whitelistRow
	if err := r.db.WithContext(ctx).Raw(query, userID.String(), userID.String()).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("find %s of user %s: %w", r.table, userID, err)
	}

	version := 0
	entries := make([]domaintoken.WhitelistEntry, 0, len(rows))
	for _, row := range rows {
		if row.TokenID == nil {
			version = row.Version
			continue
		}
		entries = append(entries, domaintoken.WhitelistEntry{ID: *row.TokenID, TouchedAt: *row.CreatedAt})
	}
	whitelist, err := domaintoken.NewWhitelist(userID, entries)
	if err != nil {
		return nil, fmt.Errorf("reconstruct whitelist of user %s: %w", userID, err)
	}
	whitelist.SetVersion(version)
	return whitelist, nil
}

// Save persists the whitelist with an optimistic lock on its root row.
func (r *tokenWhitelistRepository) Save(ctx context.Context, whitelist *domaintoken.Whitelist) error {
	userID := whitelist.UserID().String()
	if err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		root := tokenWhitelistRootRecord{UserID: userID, Version: whitelist.Version() + 1, CreatedAt: time.Time{}, UpdatedAt: time.Time{}}
		if err := saveVersionedRoot(ctx, tx, r.rootTable, whitelist, &root, map[string]any{userIDColumn: userID}); err != nil {
			return err
		}
		return r.replaceEntries(tx, userID, whitelist.Entries())
	}); err != nil {
		return fmt.Errorf("save whitelist: %w", err)
	}
	return nil
}

func (r *tokenWhitelistRepository) replaceEntries(tx *gorm.DB, userID string, entries []domaintoken.WhitelistEntry) error {
	if err := tx.Table(r.table).Where(userIDColumn+" = ?", userID).Delete(new(tokenWhitelistRecord)).Error; err != nil {
		return fmt.Errorf("delete %s: %w", r.table, err)
	}
	if len(entries) == 0 {
		return nil
	}
	records := make([]tokenWhitelistRecord, len(entries))
	for i, e := range entries {
		records[i] = tokenWhitelistRecord{UserID: userID, TokenID: e.ID, CreatedAt: e.TouchedAt}
	}
	if err := tx.Table(r.table).Create(&records).Error; err != nil {
		return fmt.Errorf("insert %s: %w", r.table, err)
	}
	return nil
}
