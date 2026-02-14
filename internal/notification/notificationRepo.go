package notification

var emails = map[int]string{
	1: "jason@gmail.com",
	2: "anthony@hotmail.com",
	3: "jackson@yahoo.com",
	4: "maria@gmail.com",
}

var phoneNumbers = map[int]string{
	1: "124312435",
	2: "993413124",
	3: "514324144",
	4: "414214132",
	5: "51232141231",
}

type NotificationRepo interface {
	GetPhoneNumber(userId int) (string, error)
	GetEmail(userId int) (string, error)
}

type InMemoryRepo struct{}
type PostGresRepo struct{}

func (imr InMemoryRepo) GetPhoneNumber(userId int) (string, error) {
	pn, ok := phoneNumbers[userId]
	if !ok {
		return "", ErrPhoneNumberNotFound
	}

	return pn, nil
}

func (imr InMemoryRepo) GetEmail(userId int) (string, error) {
	e, ok := emails[userId]
	if !ok {
		return "", ErrEmailNotFound
	}

	return e, nil
}

func (pgr PostGresRepo) GetPhoneNumber(userId int) (string, error) {
	return "", ErrMissingRepoImplemenation
}

func (pgr PostGresRepo) GetEmail(userId int) (string, error) {
	return "", ErrMissingRepoImplemenation
}
