package user

import "fmt"

type UserCreds struct {
	Username string
	Password string
}

func (uc UserCreds) GetCreds() string {
	return fmt.Sprintf("%s:%s", uc.Username, uc.Password)
}
