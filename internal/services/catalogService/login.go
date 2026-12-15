package catalogService

import (
	"context"
	"errors"
	"strings"

	"github.com/AlwayWL/RatingGo/internal/models"
	"golang.org/x/crypto/bcrypt"
)

// Действительный bcrypt-хеш используется и для неизвестного логина.
const unknownPasswordHash = "$2a$10$7hOeAmfXtL2ZLE4q1XtTMeNxcSdZBz1sMLa5VLGgqjva4ekRm6A7W"

// Login находит пользователя по логину и сверяет пароль с хешем через bcrypt.
func (service *CatalogService) Login(ctx context.Context, login, password string) (models.User, error) {
	user, err := service.catalogStorage.User(ctx, strings.ToLower(strings.TrimSpace(login)))
	hash := user.PasswordHash
	if errors.Is(err, models.ErrNotFound) {
		hash = unknownPasswordHash
	} else if err != nil {
		return models.User{}, err
	}

	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil || err != nil {
		return models.User{}, models.ErrLogin
	}
	user.PasswordHash = ""
	return user, nil
}
