// Package usecase coordina las operaciones de la aplicación.
package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/Denas30/devboard/internal/domain"
)

// UserRepository define lo que el Use case necesita
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
}

// UserUseCase coordina la creación y la consulta de usuarios.
type UserUseCase struct {
	repo UserRepository
}

// NewUserUseCase crea un caso de uso con el repositorio indicado.
func NewUserUseCase(repo UserRepository) *UserUseCase {
	return &UserUseCase{repo: repo}
}

// CreateUser orquesta la creación de un usuario
func (uc *UserUseCase) CreateUser(ctx context.Context, email, name, passwordHash string) (*domain.User, error) {
	existing, err := uc.repo.GetByEmail(ctx, email)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, fmt.Errorf("verificando email existente: %w", err)
	}

	if existing != nil {
		return nil, fmt.Errorf("email %s: %w", email, domain.ErrAlreadyExists)
	}

	user := domain.NewUser(email, name, passwordHash)
	if !user.Isvalid() {
		return nil, domain.ErrInvalidInput
	}

	if err := uc.repo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("creando usuario: %w", err)
	}
	return user, nil
}

// GetUser obtiene usuario por ID
func (uc *UserUseCase) GetUser(ctx context.Context, id string) (*domain.User, error) {
	user, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("obteniendo usuario %s: %w", id, err)
	}
	return user, nil
}
