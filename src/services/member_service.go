package services

import (
	"go-org-api/src/models"
	"go-org-api/src/repositories"
)

type MemberService struct {
	Repo *repositories.MemberRepository
}

// Meneruskan data dari Controller ke Repository
func (s *MemberService) RegisterMember(member models.Member) (models.Member, error) {
	return s.Repo.Create(member)
}