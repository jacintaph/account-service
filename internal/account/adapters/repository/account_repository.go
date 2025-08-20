package repository

import (
    "context"
    "gorm.io/gorm"
    "github.com/jacintaph/account-service/internal/account/domain"
)

type UserRepository interface {
    GetAllUsers(ctx context.Context) ([]domain.User, error)
    GetUserByID(ctx context.Context, id int) (*domain.User, error)
    CreateUser(ctx context.Context, user *domain.User) error
}

type userRepository struct {
    db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
    return &userRepository{db: db}
}

func (r *userRepository) GetAllAccounts(ctx context.Context) ([]domain.User, error) {
    var users []domain.User
    err := r.db.WithContext(ctx).Find(&users).Error
    return users, err
}