package minapp

import (
	"fmt"

	"github.com/silenceper/wechat/v2/miniprogram/subscribe"
)

// SendSubscribe 发送订阅消息并返回消息ID
func (s *Api) SendSubscribe(toUser, templateID, page string, data map[string]any) int64 {
	items := make(map[string]*subscribe.DataItem, len(data))
	for key, value := range data {
		items[key] = &subscribe.DataItem{Value: value}
	}
	msgID, err := s.GetSubscribe().SendGetMsgID(&subscribe.Message{
		ToUser:     toUser,
		TemplateID: templateID,
		Page:       page,
		Data:       items,
	})
	if err != nil {
		panic(fmt.Sprintf("发送微信小程序订阅消息失败：%v", err))
	}
	return msgID
}
