package main

import (
	"log"

	"github.com/Currymeister1/go-concepts/internal/notification"
	"github.com/Currymeister1/go-concepts/internal/order"
	"github.com/Currymeister1/go-concepts/internal/user"
)

/*
    creds				id		hasEmail	hasPhone

 	"jason:123":      	1			Y			Y
	"anthony:513421": 	2			Y			Y
	"jackson:13212":  	3			Y			Y
	"maria:123123":  	4			Y			Y
	"johana:131":     	5			N			Y
*/

func main() {
	uc1 := user.UserCreds{Username: "jason", Password: "123"}
	uc2 := user.UserCreds{Username: "anthony", Password: "513421"}
	uc3 := user.UserCreds{Username: "jackson", Password: "13212"}
	uc4 := user.UserCreds{Username: "maria", Password: "123123"}
	uc5 := user.UserCreds{Username: "johana", Password: "131"}

	uc6 := user.UserCreds{Username: "Unkown", Password: "User"}

	ucs := []user.UserCreds{uc1, uc2, uc3, uc4, uc5, uc6}

	userService := user.UserService{}

	userId, err := userService.GetUser(ucs[0])
	if err != nil {
		log.Fatal(err)
	}

	oService := order.OrderServoce{NotificationService: notification.SimpleNotificationService{NotificationRepo: notification.InMemoryRepo{}}}

	oService.ProccesOrder(userId)

}
