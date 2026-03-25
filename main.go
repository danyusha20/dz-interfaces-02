package main

import (
	"study/message"
	"study/message/channels"

	"github.com/k0kubun/pp"
)

func main() {
	channel := channels.NewSms()
	
	messageModule := message.NewSendModule(channel)
	messageModule.SendMessage("Даня", "Привет, как дела?")

	allInfo := messageModule.AllInfo()
	pp.Println(allInfo)
}