// Package session 管理飞牛统一网关域上「应用自有会话」的 Cookie 通道。
//
// 背景：飞牛统一网关的接入层会把请求里的 Authorization 当成它自己的会话
// token，应用自己的 `Bearer <jwt>` 会被它拒掉（回纯文本 "invalid token"），
// 请求根本到不了应用。因此网关域上前端一律不带 Authorization（见
// web/src/utils/gateway.js）。账密登录/注册换来的 JWT 改由 HttpOnly Cookie 携带：
// Path=网关前缀（`/app/techfunway-notepad`），与兄弟应用互不干扰；后续请求由
// middleware.extractToken 读取，优先级排在网关隐式认人之前——这正是账密登录
// 不需要绑定飞牛 NAS 账号也能维持会话的关键。
//
// 实测（NAS 172.18.99.151）：网关确实会把该 Cookie 转发进应用，带无效 token 时
// 应用返回「登录已过期」，不带时退回网关身份认人。
package session

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// CookieName 是网关域上应用自有会话的 cookie 名，middleware.extractToken 里
// c.Cookie("token") 与它一一对应，两边不能各改各的。
const CookieName = "token"

// gatewayPrefix 是网关部署下的应用路径前缀（如 /app/techfunway-notepad）；为空
// 表示非飞牛网关部署，不种/清 cookie。
var gatewayPrefix string

// SetGatewayPrefix 注入网关前缀（由 router.Setup 在启动时调用）。
func SetGatewayPrefix(prefix string) {
	gatewayPrefix = prefix
}

// Enabled 报告当前是否处于网关部署（用于测试与调试）。
func Enabled() bool { return gatewayPrefix != "" }

// Set 在网关域上种下应用会话 cookie。token 为空或非网关部署时不种。
func Set(c *gin.Context, token string, maxAgeSeconds int) {
	if gatewayPrefix == "" || token == "" {
		return
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     gatewayPrefix,
		MaxAge:   maxAgeSeconds,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		// 飞牛网关在局域网走 http，Secure 会让浏览器拒发 cookie。
		Secure: false,
	})
}

// Clear 清掉应用会话 cookie：飞牛一键登录/绑定/退出时恢复「会话归网关所有」的
// 语义，残留 cookie 会把用户按回账密登录的那个账号。
func Clear(c *gin.Context) {
	if gatewayPrefix == "" {
		return
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     gatewayPrefix,
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   false,
	})
}
