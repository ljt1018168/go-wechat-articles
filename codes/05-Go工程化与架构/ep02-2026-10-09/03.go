// notify/notify.go
package notify

import (
	"context"
	"fmt"

	"example.com/mockdemo/store"
)

// UserGetter 由消费方声明。store.UserStore 天然满足它，不需要任何声明式绑定。
type UserGetter interface {
	Get(ctx context.Context, id int64) (*store.User, error)
}

// Sender 是发信通道。真实实现是 SMTP / 短信网关 / 推送服务。
type Sender interface {
	Send(ctx context.Context, to, subject, body string) error
}

type Service struct {
	users  UserGetter
	sender Sender
}

// New 返回具体类型 *Service，不是接口。
func New(users UserGetter, sender Sender) *Service {
	return &Service{users: users, sender: sender}
}

// Welcome 给一批用户发欢迎邮件，返回实际发出的封数。
func (s *Service) Welcome(ctx context.Context, ids []int64) (int, error) {
	sent := 0
	for _, id := range ids {
		u, err := s.users.Get(ctx, id)
		if err != nil {
			return sent, fmt.Errorf("get user %d: %w", id, err)
		}
		if u.Banned {
			continue
		}
		if err := s.sender.Send(ctx, u.Email, "欢迎加入", "你好，"+u.Name); err != nil {
			return sent, fmt.Errorf("send to %s: %w", u.Email, err)
		}
		sent++
	}
	return sent, nil
}
