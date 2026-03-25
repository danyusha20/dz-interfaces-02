package channels

import (
	"fmt"
	"math/rand"
)

type Email struct {}

func NewEmail() Email {
	return Email{}
}

func (e Email) Send(text string) int {
	fmt.Println("Отправка сообщения через канал E-Mail")
	fmt.Println("Текст сообщения:", text)

	return rand.Int()
}

func (e Email) Delete(id int) {
	fmt.Println("Удаление сообщения... ID:", id)
}