package storage

import (
	"auth-service/internal/model"
	"errors"
	"log/slog"
	"sync"
)

type UserStorage struct {
	mu    sync.RWMutex
	uData map[string]*model.User
}

func NewUserStorage() *UserStorage {
	return &UserStorage{
		uData: make(map[string]*model.User),
	}
}

func (us *UserStorage) SaveUser(u *model.User) (*model.User, error) {
	if u == nil {
		slog.Error("storage: attempted to save nil user")
		return nil, errors.New("user is nil")
	}

	slog.Debug("storage: saving user", "user_id", u.ID, "email", u.Email)

	us.mu.Lock()
	defer us.mu.Unlock()

	us.uData[u.ID] = u
	slog.Debug("storage: user saved successfully", "user_id", u.ID, "email", u.Email, "total_users", len(us.uData))

	return u, nil
}

func (us *UserStorage) GetUserByEmail(email string) (*model.User, error) {
	us.mu.RLock()
	defer us.mu.RUnlock()

	slog.Debug("storage: searching for user by email", "email", email, "total_users", len(us.uData))
	for _, user := range us.uData {
		if user.Email == email {
			slog.Debug("storage: user found", "user_id", user.ID, "email", email)
			return user, nil
		}
	}

	slog.Debug("storage: user not found", "email", email)
	return nil, errors.New("user not found")
}
