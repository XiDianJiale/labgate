package service

import (
	"errors"
	"os"
	"sync"
)

// 独立用于写一个PIN验证的业务
type AdminAuth struct {
	pin string
	//failCount int
	//lockUntil time.Time
	mu sync.Mutex
}

func NewAdminAuth() *AdminAuth {
	pin := os.Getenv("PIN")
	return &AdminAuth{
		pin: pin,
	}
}

// verify
func (a *AdminAuth) Verify(input string) error {
	a.mu.Lock()
	defer a.mu.Unlock() //defer表示当函数return时执行

	if input != a.pin {
		return errors.New("invalid pin")
	}
	return nil
}
