package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/muratakdere/expense-tracker/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrRefreshTokenNotFound = errors.New("refresh token not found")

type RefreshTokenRepository interface {
	Create(ctx context.Context, refreshToken *models.RefreshToken) error
	Rotate(ctx context.Context, oldTokenHash, newTokenHash string, newExpiresAt, now time.Time) (*models.RefreshToken, error)
	Revoke(ctx context.Context, tokenHash string, revokedAt time.Time) error
}

type GormRefreshTokenRepository struct {
	db *gorm.DB
}

func NewRefreshTokenRepository(db *gorm.DB) *GormRefreshTokenRepository {
	return &GormRefreshTokenRepository{db: db}
}

func (r *GormRefreshTokenRepository) Create(ctx context.Context, refreshToken *models.RefreshToken) error {
	return r.db.WithContext(ctx).Create(refreshToken).Error
}

func (r *GormRefreshTokenRepository) Rotate(ctx context.Context, oldTokenHash, newTokenHash string, newExpiresAt, now time.Time) (*models.RefreshToken, error) {
	var oldRefreshToken models.RefreshToken

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("token_hash = ? AND revoked_at IS NULL AND expires_at > ?", oldTokenHash, now).
			First(&oldRefreshToken).
			Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrRefreshTokenNotFound
		}
		if err != nil {
			return err
		}

		newRefreshToken := models.RefreshToken{
			UserID:    oldRefreshToken.UserID,
			TokenHash: newTokenHash,
			ExpiresAt: newExpiresAt,
		}
		if err := tx.Create(&newRefreshToken).Error; err != nil {
			return err
		}

		oldRefreshToken.RevokedAt = &now
		oldRefreshToken.ReplacedByTokenID = &newRefreshToken.ID

		return tx.Save(&oldRefreshToken).Error
	})
	if err != nil {
		return nil, err
	}

	return &oldRefreshToken, nil
}

func (r *GormRefreshTokenRepository) Revoke(ctx context.Context, tokenHash string, revokedAt time.Time) error {
	result := r.db.WithContext(ctx).
		Model(&models.RefreshToken{}).
		Where("token_hash = ? AND revoked_at IS NULL", tokenHash).
		Update("revoked_at", revokedAt)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrRefreshTokenNotFound
	}

	return nil
}
