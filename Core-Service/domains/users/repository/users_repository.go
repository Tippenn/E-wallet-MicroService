package repository

import (
	"context"

	"github.com/Tippenn/E-wallet-MicroService/domains/users"
	"github.com/Tippenn/E-wallet-MicroService/domains/users/entities"
	"github.com/Tippenn/E-wallet-MicroService/infrastructure/database"
)

type userRepository struct {
	db database.Database
}

func NewUserRepository(db database.Database) users.UserRepository {
	return userRepository{db: db}
}

// CreateUser implements [users.UserRepository].
func (u userRepository) CreateUser(ctx context.Context, userId string, email string, name string, password string) error {
	user := &entities.User{
		Id:       userId,
		Email:    email,
		Name:     name,
		Password: password,
		Enabled:  1,
	}

	result := u.db.GetInstance(ctx).Create(user)
	if result.Error != nil {
		return result.Error
	}

	return nil
}

// FindUserbyID implements [users.UserRepository].
func (u userRepository) FindUserbyID(ctx context.Context,Id string) (*entities.User, error) {
	var user *entities.User
	result := u.db.GetInstance(ctx).First(&user, "id=?", Id)

	if result.Error != nil {
		println("repo")
		return nil, result.Error
	}

	return user, nil
}

// FindUserbyUsername implements [users.UserRepository].
func (u userRepository) FindUserbyEmail(ctx context.Context,email string) (*entities.User, error) {
	var user *entities.User
	result := u.db.GetInstance(ctx).First(&user, "email=?", email)

	if result.Error != nil {
		return nil, result.Error
	}

	return user, nil
}

// UpdateUser implements [users.UserRepository].
func (u userRepository) UpdateUser(username *entities.User) error {
	panic("unimplemented")
}
