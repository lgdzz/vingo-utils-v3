package official

import (
	"fmt"

	"github.com/silenceper/wechat/v2/officialaccount/menu"
	"github.com/silenceper/wechat/v2/officialaccount/user"
)

// SetMenu 设置公众号菜单
func (s *Api) SetMenu(buttons []*menu.Button) {
	if err := s.OfficialAccount.GetMenu().SetMenu(buttons); err != nil {
		panic(fmt.Sprintf("设置微信公众号菜单失败：%v", err))
	}
}

// GetMenu 获取公众号菜单配置
func (s *Api) GetMenu() menu.ResMenu {
	result, err := s.OfficialAccount.GetMenu().GetMenu()
	if err != nil {
		panic(fmt.Sprintf("获取微信公众号菜单失败：%v", err))
	}
	return result
}

// DeleteMenu 删除公众号菜单
func (s *Api) DeleteMenu() {
	if err := s.OfficialAccount.GetMenu().DeleteMenu(); err != nil {
		panic(fmt.Sprintf("删除微信公众号菜单失败：%v", err))
	}
}

// GetUserInfo 获取用户基本信息
func (s *Api) GetUserInfo(openID string) *user.Info {
	userInfo, err := s.GetUser().GetUserInfo(openID)
	if err != nil {
		panic(fmt.Sprintf("获取微信公众号用户信息失败：%v", err))
	}
	return userInfo
}

// ListUserOpenIDs 分页获取用户OpenID列表
func (s *Api) ListUserOpenIDs(nextOpenID ...string) *user.OpenidList {
	list, err := s.GetUser().ListUserOpenIDs(nextOpenID...)
	if err != nil {
		panic(fmt.Sprintf("获取微信公众号用户OpenID列表失败：%v", err))
	}
	return list
}

// CreateTag 创建用户标签
func (s *Api) CreateTag(tagName string) *user.TagInfo {
	tagInfo, err := s.GetUser().CreateTag(tagName)
	if err != nil {
		panic(fmt.Sprintf("创建微信公众号标签失败：%v", err))
	}
	return tagInfo
}

// BatchTag 批量为用户打标签
func (s *Api) BatchTag(openIDs []string, tagID int32) {
	if err := s.GetUser().BatchTag(openIDs, tagID); err != nil {
		panic(fmt.Sprintf("批量打微信公众号标签失败：%v", err))
	}
}

// BatchUntag 批量为用户取消标签
func (s *Api) BatchUntag(openIDs []string, tagID int32) {
	if err := s.GetUser().BatchUntag(openIDs, tagID); err != nil {
		panic(fmt.Sprintf("批量取消微信公众号标签失败：%v", err))
	}
}

// GetBlackList 分页获取黑名单用户OpenID列表
func (s *Api) GetBlackList(beginOpenID ...string) *user.OpenidList {
	list, err := s.GetUser().GetBlackList(beginOpenID...)
	if err != nil {
		panic(fmt.Sprintf("获取微信公众号黑名单失败：%v", err))
	}
	return list
}

// BatchBlackList 批量拉黑用户
func (s *Api) BatchBlackList(openIDs ...string) {
	if err := s.GetUser().BatchBlackList(openIDs...); err != nil {
		panic(fmt.Sprintf("拉黑微信公众号用户失败：%v", err))
	}
}

// BatchUnBlackList 批量取消拉黑用户
func (s *Api) BatchUnBlackList(openIDs ...string) {
	if err := s.GetUser().BatchUnBlackList(openIDs...); err != nil {
		panic(fmt.Sprintf("取消拉黑微信公众号用户失败：%v", err))
	}
}
