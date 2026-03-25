package channels

import (
	"fmt"
	"math/rand"
)

type Push struct {}

func NewPush() Push {
	return Push{}
}

func (p Push) Send(text string) int {
	fmt.Println("Отправка сообщения через канал Push...")
	fmt.Println("Текст сообщения:", text)

	return rand.Int()
}

func (p Push) Delete(id int) {
	fmt.Println("Удаление сообщения... ID:", id)
}