package user

var userMap = map[string]int{
	"jason:123":      1,
	"anthony:513421": 2,
	"jackson:13212":  3,
	"maria:123123":   4,
	"johana:131":     5,
}

type UserService struct{}

func (us UserService) GetUser(userCreds UserCreds) (int, error) {
	creds := userCreds.GetCreds()

	userId, ok := userMap[creds]
	if !ok {
		return -1, UserNotFoundErr
	}

	return userId, nil
}
