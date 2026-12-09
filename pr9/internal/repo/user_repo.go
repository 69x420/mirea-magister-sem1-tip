package repo

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/69x420/mirea-magister-sem1-tip/pr9/internal/core"
)

var ErrUserNotFound = errors.New("user not found")
var ErrEmailTaken = errors.New("email already in use")

// UserRepo инкапсулирует работу с таблицей users.
type UserRepo struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) *UserRepo { return &UserRepo{db: db} }

// AutoMigrate создаёт/обновляет таблицу users.
func (r *UserRepo) AutoMigrate() error {
	return r.db.AutoMigrate(&core.User{})
}

// Create сохраняет пользователя; при повторе email возвращает ErrEmailTaken.
func (r *UserRepo) Create(ctx context.Context, u *core.User) error {
	if err := r.db.WithContext(ctx).Create(u).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return ErrEmailTaken
		}
		return err
	}
	return nil
}

// ByEmail возвращает пользователя по email или ErrUserNotFound.
func (r *UserRepo) ByEmail(ctx context.Context, email string) (core.User, error) {
	var u core.User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return core.User{}, ErrUserNotFound
	}
	return u, err
}
