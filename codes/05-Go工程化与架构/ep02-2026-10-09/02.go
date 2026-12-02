// store/store.go
package store

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var ErrNotFound = errors.New("store: user not found")

type User struct {
	ID     int64
	Name   string
	Email  string
	Banned bool
}

// UserStore 是具体类型，不是接口。
// 它有 5 个方法，以后还会有第 6 个。消费方需要几个就自己声明几个。
type UserStore struct {
	mu    sync.RWMutex
	users map[int64]User
	query int // 真实打到"底层"的查询次数，实验用
}

func NewUserStore(users ...User) *UserStore {
	m := make(map[int64]User, len(users))
	for _, u := range users {
		m[u.ID] = u
	}
	return &UserStore{users: m}
}

func (s *UserStore) Get(ctx context.Context, id int64) (*User, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.query++
	u, ok := s.users[id]
	s.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("user %d: %w", id, ErrNotFound)
	}
	return &u, nil
}

// List / Search / Save 略，见文末说明

func (s *UserStore) Queries() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.query
}
