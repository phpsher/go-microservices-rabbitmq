package service

import (
	"auth-service/config"
	"auth-service/internal/model"
	"auth-service/internal/storage"
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

type SimpleTestBroker struct {
	publishError error
	messages     []string
}

func (b *SimpleTestBroker) Publish(exchange, routingKey string, body []byte, persistent bool) error {
	if b.publishError != nil {
		return b.publishError
	}
	b.messages = append(b.messages, string(body))
	return nil
}

func (b *SimpleTestBroker) Close() error { return nil }

func createTestConfig() *config.Config {
	cfg := &config.Config{}
	cfg.JWT.SecretKey = "test-secret-key-12345"
	cfg.RabbitMQ.Url = "amqp://guest:guest@localhost:5672/"
	return cfg
}

func TestRegisterUser_Success(t *testing.T) {
	cfg := createTestConfig()
	us := storage.NewUserStorage()
	jwtSvc := NewJWTService(cfg)
	broker := &SimpleTestBroker{}

	authSvc := &AuthService{userStorage: us, jwtService: jwtSvc, rmq: broker, cfg: cfg}

	user := &model.User{Email: "test@example.com", Password: "password123"}
	resp, err := authSvc.RegisterUser(user)
	assert.NoError(t, err)
	assert.NotEmpty(t, resp.Token)
	assert.Empty(t, resp.User.Password)
}

func TestRegisterUser_UniqueIDs(t *testing.T) {
	cfg := createTestConfig()
	us := storage.NewUserStorage()
	jwtSvc := NewJWTService(cfg)
	broker := &SimpleTestBroker{}

	authSvc := &AuthService{userStorage: us, jwtService: jwtSvc, rmq: broker, cfg: cfg}

	u1 := &model.User{Email: "a@example.com", Password: "p1"}
	u2 := &model.User{Email: "b@example.com", Password: "p2"}

	r1, err1 := authSvc.RegisterUser(u1)
	r2, err2 := authSvc.RegisterUser(u2)
	assert.NoError(t, err1)
	assert.NoError(t, err2)
	assert.NotEqual(t, r1.User.ID, r2.User.ID)
}

func TestLoginUser_Success(t *testing.T) {
	cfg := createTestConfig()
	us := storage.NewUserStorage()
	jwtSvc := NewJWTService(cfg)
	broker := &SimpleTestBroker{}

	authSvc := &AuthService{userStorage: us, jwtService: jwtSvc, rmq: broker, cfg: cfg}

	reg := &model.User{Email: "test@example.com", Password: "password123"}
	_, err := authSvc.RegisterUser(reg)
	assert.NoError(t, err)

	login := &model.User{Email: "test@example.com", Password: "password123"}
	_, err = authSvc.LoginUser(login)
	assert.NoError(t, err)
}

func TestPasswordHashing(t *testing.T) {
	cfg := createTestConfig()
	us := storage.NewUserStorage()
	jwtSvc := NewJWTService(cfg)
	broker := &SimpleTestBroker{}

	authSvc := &AuthService{userStorage: us, jwtService: jwtSvc, rmq: broker, cfg: cfg}

	plain := "mySecurePassword123"
	user := &model.User{Email: "test@example.com", Password: plain}
	_, err := authSvc.RegisterUser(user)
	assert.NoError(t, err)

	stored, err := us.GetUserByEmail("test@example.com")
	assert.NoError(t, err)
	assert.NotEqual(t, plain, stored.Password)
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(stored.Password), []byte(plain)))
}

func TestRabbitMQFailure_DoesNotFailRegistration(t *testing.T) {
	cfg := createTestConfig()
	us := storage.NewUserStorage()
	jwtSvc := NewJWTService(cfg)
	broker := &SimpleTestBroker{publishError: errDummy}

	authSvc := &AuthService{userStorage: us, jwtService: jwtSvc, rmq: broker, cfg: cfg}

	user := &model.User{Email: "test@example.com", Password: "password123"}
	_, err := authSvc.RegisterUser(user)
	assert.NoError(t, err)
}

var errDummy = &struct{ error }{}
