package helper

import (
	"context"
	"errors"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"-"`
}

type PublicUser struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}

type Response struct {
	Status  bool        `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type Request struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

var (
	users = []User{
		{ID: 1, Username: "superadmin", Password: "$2a$12$.omJS/60zAV1nVkn/cNUI.os3C52OOC0Nz8GEZS8ylxg6wFfwN1Wi"},
		{ID: 2, Username: "admin", Password: "$2a$12$bZYrBRVhvk9xSHNdwdT.MOI6Rhu1ntd2rHg8TrRkaDDlU6Qh9GNuC"},
	}
	mu         sync.RWMutex
	bcryptCost = 12
)

func NewResponse(status bool, message string, data interface{}) Response {
	return Response{Status: status, Message: message, Data: data}
}

func toPublic(u User) PublicUser { return PublicUser{ID: u.ID, Username: u.Username} }

func compareHashAndPassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

func generateHash(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	return string(b), err
}

func Login(ctx context.Context, req *Request) (*Response, error) {
	_ = ctx
	if req == nil || req.Username == "" || req.Password == "" {
		res := NewResponse(false, "username/password required", nil)
		return &res, nil
	}

	mu.RLock()
	defer mu.RUnlock()

	for _, user := range users {
		if user.Username == req.Username {
			if err := compareHashAndPassword(user.Password, req.Password); err != nil {
				res := NewResponse(false, "invalid credentials", nil)
				return &res, nil
			}
			res := NewResponse(true, "login success", toPublic(user))
			return &res, nil
		}
	}

	res := NewResponse(false, "invalid credentials", nil)
	return &res, nil
}

func Register(ctx context.Context, req *Request) (*Response, error) {
	_ = ctx
	if req == nil || req.Username == "" || req.Password == "" {
		res := NewResponse(false, "username/password required", nil)
		return &res, nil
	}

	mu.Lock()
	defer mu.Unlock()

	for _, user := range users {
		if user.Username == req.Username {
			res := NewResponse(false, "username already exists", nil)
			return &res, nil
		}
	}

	hash, err := generateHash(req.Password)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	// buat user baru (auto-increment ID sederhana)
	newID := 1
	if len(users) > 0 {
		newID = users[len(users)-1].ID + 1
	}
	u := User{ID: newID, Username: req.Username, Password: hash}
	users = append(users, u)

	res := NewResponse(true, "register success", toPublic(u))
	return &res, nil
}
