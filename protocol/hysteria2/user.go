package hysteria2

import (
	"github.com/sagernet/sing-box/option"
)

func (h *Inbound) UpdateUsers(users []option.Hysteria2User) error {
	h.access.Lock()
	defer h.access.Unlock()

	userList := make([]int, 0, len(users))
	userPasswordList := make([]string, 0, len(users))
	for _, user := range users {
		id := h.nextUserID
		h.nextUserID++
		userList = append(userList, id)
		h.userNameMap[id] = user.Name
		userPasswordList = append(userPasswordList, user.Password)
	}
	h.service.UpdateUsers(userList, userPasswordList)
	return nil
}
