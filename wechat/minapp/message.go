package minapp

import (
	"fmt"
	"net/http"

	"github.com/silenceper/wechat/v2/miniprogram/message"
)

// ParsePushMessage 解析微信小程序消息推送
func (s *Api) ParsePushMessage(r *http.Request) (message.MsgType, message.EventType, message.PushData) {
	msgType, eventType, data, err := s.GetMessageReceiver().GetMsgData(r)
	if err != nil {
		panic(fmt.Sprintf("解析微信小程序消息推送失败：%v", err))
	}
	return msgType, eventType, data
}
