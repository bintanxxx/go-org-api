package repositories

import (
	"go-org-api/src/models"
	"gorm.io/gorm"
)

type MemberRepository struct {
	DB *gorm.DB
}

// Fungsi untuk melakukan INSERT data ke tabel members
func (r *MemberRepository) Create(member models.Member) (models.Member, error) {
	err := r.DB.Create(&member).Error
	return member, err
}