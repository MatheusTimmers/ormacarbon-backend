package user

import (
	"github.com/MatheusTimmers/backend-test/internal/application/usecase"
	"github.com/MatheusTimmers/backend-test/pkg/logger"
	"github.com/MatheusTimmers/backend-test/pkg/models"

	appErr "github.com/MatheusTimmers/backend-test/pkg/errors"
	"github.com/google/uuid"
)

func (s *userService) Register(input models.RegisterRequest) (*models.User, error) {
	inviter, err := s.findInviter(input.InviteCode)
	if err != nil {
		return nil, err
	}

	var invitedBy *uint
	if inviter != nil {
		invitedBy = &inviter.ID
	}

	user := models.User{
		Name:       input.Name,
		Email:      input.Email,
		Phone:      input.Phone,
		InvitedBy:  invitedBy,
		InviteCode: generateInviteCode(),
	}

	if err = s.repo.CreateUser(&user); err != nil {
		return nil, err
	}

	// Atualiza pontos do invitador somente após o usuário ser criado com sucesso
	if inviter != nil {
		inviter.Points++
		if err = s.repo.SaveInviter(inviter); err != nil {
			logger.Log().Errorf("failed to update inviter points for %s: %v", inviter.Email, err)
		} else {
			if err = s.mailer.SendEmail(inviter.Name, inviter.Email, inviter.InviteCode, usecase.NewPoint); err != nil {
				logger.Log().Errorf("failed to send new_point email to %s: %v", inviter.Email, err)
			}
		}
	}

	// Falha no envio de email de boas-vindas não desfaz o cadastro
	if err = s.mailer.SendEmail(user.Name, user.Email, user.InviteCode, usecase.NewUser); err != nil {
		logger.Log().Errorf("failed to send welcome email to %s: %v", user.Email, err)
	}

	return &user, nil
}

func (s *userService) findInviter(inviteCode string) (*models.User, error) {
	if inviteCode == "" {
		return nil, nil
	}

	inviter, err := s.repo.FindInviterByInviteCode(inviteCode)
	if err != nil {
		return nil, appErr.DBError(err, "failed to find inviter")
	}

	return inviter, nil
}

func generateInviteCode() string {
	return uuid.New().String()[:8]
}
