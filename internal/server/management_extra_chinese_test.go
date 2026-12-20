// SPDX-License-Identifier: Apache-2.0

package server

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// TestI18nChineseResourceManagement 核对管理页面的中文文案、接口示例和原始表单值。
func TestI18nChineseResourceManagement(t *testing.T) {
	// 1. 通过个人资料切换语言，并创建一条可搜索的测试记录。
	e := newSecEnv(t)
	e.do(t, "admin", http.MethodPost, "/profile", url.Values{"action": {"update_locale"}, "locale": {"zh-CN"}})
	e.bobHost(t)

	// 2. 同时检查本地化文案和不应翻译的路径、参数名及选项值。
	for _, tc := range []struct {
		path string
		want []string
	}{
		{"/api/docs", []string{"本页目录", "请求体", "普通用户提交的 Caddyfile", "/api/v1/raw-routes/{id}/held-json", "middleware_profile_id"}},
		{"/api-tokens", []string{"完全访问", "代理主机写入", `name="scopes"`, `value="proxy_write"`, `value="read_only"`}},
		{"/caddy-config", []string{"Caddy 当前配置", "复制 JSON", `id="caddy-json"`}},
		{"/import", []string{"通过管理接口扫描当前 Caddy 配置", `action="/import"`}},
		{"/caddyfile-import", []string{"自动将站点块归类", `name="auto_classify" value="on"`, "reverse_proxy localhost:3000"}},
		{"/layer4-proxies", []string{"新建四层代理", "暂无四层代理", "caddy-l4"}},
		{"/layer4-proxies/new", []string{"监听方式", "由 Caddy 终止 TLS", `value="shared"`, `value="tls_sni"`}},
		{"/middleware-profiles", []string{"新建配置", "暂无中间件配置"}},
		{"/middleware-profiles/new", []string{"前置认证", "仅检测（只记录，不拦截）", `name="waf_mode"`, `value="detect"`, "X-Frame-Options"}},
		{"/search?q=bob.example.test", []string{"找到 1 项", "bob.example.test"}},
		{"/search?q=missing.example.test", []string{"未找到与“missing.example.test”匹配的结果"}},
	} {
		// 3. 逐页验证真实路由的响应状态和渲染结果。
		rec := e.do(t, "admin", http.MethodGet, tc.path, nil)
		if rec.Code != http.StatusOK {
			t.Errorf("%s 返回状态码 %d", tc.path, rec.Code)
			continue
		}
		for _, want := range append(tc.want, `<html lang="zh-CN"`) {
			if !strings.Contains(rec.Body.String(), want) {
				t.Errorf("%s 缺少 %q", tc.path, want)
			}
		}
	}
}
