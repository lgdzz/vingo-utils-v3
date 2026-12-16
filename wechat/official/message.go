package official

import (
	"fmt"
	"net/http"

	"github.com/silenceper/wechat/v2/officialaccount/message"
)

// SendTemplateMessage 发送模板消息并返回消息ID
func (s *Api) SendTemplateMessage(msg *message.TemplateMessage) int64 {
	msgID, err := s.GetTemplate().Send(msg)
	if err != nil {
		panic(fmt.Sprintf("发送微信公众号模板消息失败：%v", err))
	}
	return msgID
}

// SendSubscribeMessage 发送订阅通知
func (s *Api) SendSubscribeMessage(msg *message.SubscribeMessage) {
	if err := s.GetSubscribe().Send(msg); err != nil {
		panic(fmt.Sprintf("发送微信公众号订阅通知失败：%v", err))
	}
}

// SendCustomerText 发送客服文本消息
func (s *Api) SendCustomerText(toUser, content string) {
	msg := message.NewCustomerTextMessage(toUser, content)
	if err := s.GetCustomerMessageManager().Send(msg); err != nil {
		panic(fmt.Sprintf("发送微信公众号客服消息失败：%v", err))
	}
}

// HandlePush 处理微信消息与事件推送，返回请求中的OpenID
func (s *Api) HandlePush(writer http.ResponseWriter, request *http.Request, handler func(*message.MixMessage) *message.Reply) string {
	if handler == nil {
		panic("微信公众号消息处理回调不能为空")
	}
	server := s.GetServer(request, writer)
	server.SetMessageHandler(handler)
	if err := server.Serve(); err != nil {
		panic(fmt.Sprintf("处理微信公众号消息推送失败：%v", err))
	}
	return server.GetOpenID()
}
