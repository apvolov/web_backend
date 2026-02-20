package pkg

import "sync"

type UserSession struct {
	UserID uint
	Role   string
}

var (
	instance *UserSession
	once     sync.Once
)

func GetCurrentUser() *UserSession {
	once.Do(func() {
		instance = &UserSession{
			UserID: 1,
			Role:   "creator",
		}
	})
	return instance
}
