package repositories

import (
	"context"
	"errors"

	"github.com/muratakdere/expense-tracker/models"

	"gorm.io/gorm"
)

var ErrCategoryNotFound = errors.New("category not found")

type CategoryRepository interface {
	Create(ctx context.Context, category *models.Category) error
	Delete(ctx context.Context, category *models.Category) error
	FindAllByUserID(ctx context.Context, userID uint64) ([]models.Category, error)
	FindByIDAndUserID(ctx context.Context, id, userID uint64) (*models.Category, error)
	FindByUserIDNameAndType(ctx context.Context, userID uint64, name string, categoryType models.TransactionType) (*models.Category, error)
	Update(ctx context.Context, category *models.Category) error
}

type GormCategoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) *GormCategoryRepository {
	return &GormCategoryRepository{db: db}
}

func (r *GormCategoryRepository) Create(ctx context.Context, category *models.Category) error {
	return r.db.WithContext(ctx).Create(category).Error
}

func (r *GormCategoryRepository) Delete(ctx context.Context, category *models.Category) error {
	return r.db.WithContext(ctx).Delete(category).Error
}

func (r *GormCategoryRepository) FindAllByUserID(ctx context.Context, userID uint64) ([]models.Category, error) {
	var categories []models.Category

	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&categories).
		Error
	if err != nil {
		return nil, err
	}

	return categories, nil
}

func (r *GormCategoryRepository) FindByIDAndUserID(ctx context.Context, id, userID uint64) (*models.Category, error) {
	var category models.Category

	err := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		First(&category).
		Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrCategoryNotFound
	}
	if err != nil {
		return nil, err
	}

	return &category, nil
}

func (r *GormCategoryRepository) FindByUserIDNameAndType(ctx context.Context, userID uint64, name string, categoryType models.TransactionType) (*models.Category, error) {
	var category models.Category

	err := r.db.WithContext(ctx).
		Where("user_id = ? AND name = ? AND type = ?", userID, name, categoryType).
		First(&category).
		Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrCategoryNotFound
	}
	if err != nil {
		return nil, err
	}

	return &category, nil
}

func (r *GormCategoryRepository) Update(ctx context.Context, category *models.Category) error {
	return r.db.WithContext(ctx).Save(category).Error
}
