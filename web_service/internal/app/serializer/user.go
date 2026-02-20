package serializer

import "web_service/internal/app/ds"

type UserJSON struct {
	ID       uint   `json:"id"`
	Login    string `json:"login"`
	Password string `json:"password"`
	IsAdmin  bool   `json:"is_admin"`
}

func UserToJSON(user ds.User) UserJSON {
	return UserJSON{
		ID:       user.ID,
		Login:    user.Login,
		Password: user.Password,
		IsAdmin:  user.IsAdmin,
	}
}

func UserFromJSON(userJSON UserJSON) ds.User {
	return ds.User{
		ID:       userJSON.ID,
		Login:    userJSON.Login,
		Password: userJSON.Password,
		IsAdmin:  userJSON.IsAdmin,
	}
}
