package message

type MessageInfo struct {
	Author string
	Text string
	Deleted bool
}

// func (s SendModule) AddInfo(id int) MessageInfo {
// 	info, ok := s.m[id]

// 	if !ok {
// 		return MessageInfo{}
// 	}

// 	return info
// }