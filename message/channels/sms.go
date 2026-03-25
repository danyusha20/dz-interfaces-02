package channels

import (
	"fmt"
	"math/rand"
)

type Sms struct {}

func NewSms() Sms {
	return Sms{}
}

func (s Sms) Send(text string) int {
	fmt.Println("Отправка сообщения через канал SMS...")
	fmt.Println("Текст сообщения:", text)

	return rand.Int()
}

func (s Sms) Delete(id int) {
	fmt.Println("Удаление сообщения... ID:", id)
}