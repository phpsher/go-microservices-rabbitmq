package storage

import (
	"sync"
	"testing"

	"auth-service/internal/model"

	"github.com/stretchr/testify/assert"
)

func TestSaveUserSuccess(t *testing.T) {
	storage := NewUserStorage()
	user := &model.User{ID: "1", Email: "test@example.com", Password: "pass"}

	result, err := storage.SaveUser(user)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "1", result.ID)
}

func TestSaveUserNil(t *testing.T) {
	storage := NewUserStorage()
	result, err := storage.SaveUser(nil)

	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestGetUserByEmailFound(t *testing.T) {
	storage := NewUserStorage()
	user := &model.User{ID: "1", Email: "test@example.com", Password: "pass"}
	storage.SaveUser(user)

	result, err := storage.GetUserByEmail("test@example.com")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "1", result.ID)
}

func TestGetUserByEmailNotFound(t *testing.T) {
	storage := NewUserStorage()
	result, err := storage.GetUserByEmail("notfound@example.com")

	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestMultipleUsers(t *testing.T) {
	storage := NewUserStorage()

	user1 := &model.User{ID: "1", Email: "user1@example.com"}
	user2 := &model.User{ID: "2", Email: "user2@example.com"}

	storage.SaveUser(user1)
	storage.SaveUser(user2)

	result1, _ := storage.GetUserByEmail("user1@example.com")
	assert.Equal(t, "1", result1.ID)

	result2, _ := storage.GetUserByEmail("user2@example.com")
	assert.Equal(t, "2", result2.ID)
}

func TestConcurrentWrites(t *testing.T) {
	storage := NewUserStorage()
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			id := string(rune('0' + idx%10))
			user := &model.User{ID: id, Email: "user@test.com"}
			storage.SaveUser(user)
		}(i)
	}

	wg.Wait()
	result, err := storage.GetUserByEmail("user@test.com")
	assert.NoError(t, err)
	assert.NotNil(t, result)
}

func TestConcurrentReadsWrites(t *testing.T) {
	storage := NewUserStorage()

	for i := 0; i < 10; i++ {
		user := &model.User{ID: string(rune('0' + i)), Email: "user" + string(rune('0'+i)) + "@test.com"}
		storage.SaveUser(user)
	}

	var wg sync.WaitGroup

	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			user := &model.User{ID: string(rune('0' + idx%10)), Email: "user" + string(rune('0'+idx%10)) + "@test.com"}
			storage.SaveUser(user)
		}(i)
	}

	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			storage.GetUserByEmail("user" + string(rune('0'+idx%10)) + "@test.com")
		}(i)
	}

	wg.Wait()
}

func TestCaseSensitiveEmail(t *testing.T) {
	storage := NewUserStorage()
	user := &model.User{ID: "1", Email: "Test@Example.com"}
	storage.SaveUser(user)

	_, err := storage.GetUserByEmail("test@example.com")
	assert.Error(t, err)

	result, err := storage.GetUserByEmail("Test@Example.com")
	assert.NoError(t, err)
	assert.Equal(t, "1", result.ID)
}



