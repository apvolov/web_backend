package session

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
			UserID: 100,
		}
	})
	return instance
}

func GetCurrentAdmin() *UserSession {
	once.Do(func() {
		instance = &UserSession{
			UserID: 200,
		}
	})
	return instance
}
