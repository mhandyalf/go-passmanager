package repository

import (
	"github.com/google/uuid"
	"github.com/mhandyalf/go-passmanager/models"
	"gorm.io/gorm"
)

type PasswordRepository interface {
	Create(p *models.Password) error
	GetByUserID(userID uuid.UUID) ([]models.Password, error)
	GetByIDAndUserID(id string, userID uuid.UUID) (*models.Password, error)
	Update(p *models.Password, userID uuid.UUID, updates map[string]interface{}) error
	Delete(p *models.Password, userID uuid.UUID) error
}

type passwordRepo struct {
	db *gorm.DB
}

func NewPasswordRepository(db *gorm.DB) PasswordRepository {
	return &passwordRepo{db: db}
}

func (r *passwordRepo) Create(p *models.Password) error {
	return r.db.Create(p).Error
}

func (r *passwordRepo) GetByUserID(userID uuid.UUID) ([]models.Password, error) {
	var list []models.Password
	if err := r.db.Where("user_id = ?", userID).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *passwordRepo) GetByIDAndUserID(id string, userID uuid.UUID) (*models.Password, error) {
	var p models.Password
	if err := r.db.Where("user_id = ?", userID).First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *passwordRepo) Update(p *models.Password, userID uuid.UUID, updates map[string]interface{}) error {
	result := r.db.Model(&models.Password{}).Where("id = ? AND user_id = ?", p.ID, userID).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *passwordRepo) Delete(p *models.Password, userID uuid.UUID) error {
	result := r.db.Where("id = ? AND user_id = ?", p.ID, userID).Delete(&models.Password{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
