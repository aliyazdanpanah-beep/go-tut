package main

import "fmt"

type Notifier interface {
	Send(user string, messeg string)
}

type emailSender struct {
	senderEmail string
}

func (e emailSender) Send(user, messeg string) {
	fmt.Println("Sending email to", user, ":", messeg)
}

type SMSsender struct {
	Phoneline string
}

func (e SMSsender) Send(user, messeg string) {
	fmt.Println("Sending SMS to", user, ":", messeg)
}

func NotifyUser (n Notifier, user string) {
	fmt.Println("Log: Notification started ...")

	n.Send(user, "Order confirmed !")
}

func main () {
	user := "Ali"
	emailProvider := emailSender{senderEmail: "aliyazdanpanah@gmail.com"}
	NotifyUser(emailProvider, user)

	smsProvider := SMSsender{Phoneline: "09931001382"}
	NotifyUser(smsProvider, user)
}