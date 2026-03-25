package message

type SendMethod interface {
	Send(text string) int
	Delete(id int)
}

type SendModule struct {
	sendMethod SendMethod
	messageInfo map[int]MessageInfo
}

func NewSendModule(sendMethod SendMethod) *SendModule {
	return &SendModule{
		sendMethod: sendMethod,
		messageInfo: make(map[int]MessageInfo),
	}
}

// Метод SendMessage
// Принимает:
// 1. Автор
// 2. Текст сообщения
// Возвращает:
// 1. ID сообщения
func (s *SendModule) SendMessage(author string, text string) int {
	id := s.sendMethod.Send(text)

	info := MessageInfo {
		Author: author,
		Text: text,
		Deleted: false,
	}

	s.messageInfo[id] = info

	return id
}

// Метод DeleteMessage
// Принимает:
// 1. ID сообщения
// Возвращает:
// 1. Ничего
func (s *SendModule) DeleteMessage(id int) {
	s.sendMethod.Delete(id)

	info, ok := s.messageInfo[id]
	if !ok {
		return
	}

	info.Deleted = true
}

// Метод Info()
// Принимает:
// 1. ID
// Возвращает:
// 1. Информацию о сообщении
func (s *SendModule) Info(id int) MessageInfo {
	info, ok := s.messageInfo[id]
	if !ok {
		return MessageInfo{}
	}

	return info
}

// Метод AllInfo()
// Принимает:
// - ничего не принимает
// Возвращает:
// 1. Информацию о всех сообщениях
func (s *SendModule) AllInfo() map[int]MessageInfo {
	tempMap := make(map[int]MessageInfo, len(s.messageInfo))

	for k, v := range tempMap {
		tempMap[k] = v
	}

	return tempMap
}