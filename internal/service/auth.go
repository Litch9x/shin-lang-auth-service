package service

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shin-lang/auth-service/internal/config"
	"github.com/shin-lang/auth-service/internal/model"
	"github.com/shin-lang/auth-service/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrEmailExists  = errors.New("email_exists")
	ErrInvalidCreds = errors.New("invalid_credentials")
)

type AuthService struct {
	cfg *config.Config
	db  *gorm.DB
}

func NewAuth(cfg *config.Config, db *gorm.DB) *AuthService {
	return &AuthService{cfg: cfg, db: db}
}

func (s *AuthService) Register(email, password, displayName, uiLang string) (*model.User, string, error) {
	var existing model.User
	if err := s.db.Where("email = ?", email).First(&existing).Error; err == nil {
		return nil, "", ErrEmailExists
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", err
	}
	u := &model.User{
		Email:        email,
		PasswordHash: string(hash),
		DisplayName:  displayName,
		UILang:       uiLang,
	}
	if u.UILang == "" {
		u.UILang = "vi"
	}
	if err := s.db.Create(u).Error; err != nil {
		return nil, "", err
	}
	token, err := jwt.Issue(s.cfg.JWTSecret, time.Duration(s.cfg.JWTTTLHours)*time.Hour, u.ID, u.Email)
	if err != nil {
		return nil, "", err
	}
	return u, token, nil
}

func (s *AuthService) FindByID(id uuid.UUID) (*model.User, error) {
	var u model.User
	if err := s.db.First(&u, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *AuthService) Login(email, password string) (*model.User, string, error) {
	var u model.User
	if err := s.db.Where("email = ?", email).First(&u).Error; err != nil {
		return nil, "", ErrInvalidCreds
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return nil, "", ErrInvalidCreds
	}
	token, err := jwt.Issue(s.cfg.JWTSecret, time.Duration(s.cfg.JWTTTLHours)*time.Hour, u.ID, u.Email)
	if err != nil {
		return nil, "", err
	}
	return &u, token, nil
}
