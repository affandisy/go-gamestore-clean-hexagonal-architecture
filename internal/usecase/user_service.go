package usecase

import (
	"context"
	"errors"
	"gamestore/internal/domain"
	"gamestore/internal/ports"
	"regexp"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	Users ports.UserRepository
}

var emailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

func (s *UserService) Register(ctx context.Context, email, plainPassword, fullName string) (*domain.User, error) {
	if !emailRe.MatchString(email) {
		return nil, errors.New("invalid email")
	}

	if len(plainPassword) < 6 {
		return nil, errors.New("password too short")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	u := &domain.User{
		Email:        email,
		PasswordHash: string(hash),
		FullName:     fullName,
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	_, err = s.Users.Create(ctx, u)
	if err != nil {
		return nil, err
	}

	return u, nil
}

func (s *UserService) Authenticate(ctx context.Context, email, plainPassword string) (*domain.User, error) {
	u, err := s.Users.GetByEmail(ctx, email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(plainPassword)) != nil {
		return nil, errors.New("invalid credentials")
	}

	return u, nil
}
