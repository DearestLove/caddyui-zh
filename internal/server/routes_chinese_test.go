// SPDX-License-Identifier: Apache-2.0

package server

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/X4Applegate/caddyui/internal/models"
)

// TestI18nChineseRoutesAndCertificates 使用内置语言包检查路由与证书页面的中文文案及表单值。
func TestI18nChineseRoutesAndCertificates(t *testing.T) {
	// 1. 为管理员选择简体中文，创建一条重定向以覆盖状态码名称和提示。
	e := newSecEnv(t)
	e.do(t, "admin", http.MethodPost, "/profile", url.Values{"action": {"update_locale"}, "locale": {"zh-CN"}})
	if _, err := models.CreateRedirectionHost(e.db, 1, 0, &models.RedirectionHost{
		Domains: "old.example.test", ForwardScheme: "https", ForwardDomain: "new.example.test",
		ForwardHTTPCode: 307, Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}

	// 2. 同时检查用户可见文案和提交给服务端的原始字段、选项及配置示例。
	pages := map[string][]string{
		"/redirection-hosts": {
			">重定向</h1>", ">临时重定向<", `title="307 临时重定向`, `href="/redirection-hosts/new"`,
		},
		"/redirection-hosts/new": {
			">新建重定向</h1>", "301 — 永久移动", "按路径重定向", "移除规则",
			`name="forward_scheme"`, `value="auto"`, `name="forward_http_code"`, `value="301"`,
		},
		"/raw-routes": {
			">高级路由</h1>", "新建路由", `href="/raw-routes/new"`,
		},
		"/raw-routes/new": {
			">新建高级路由</h1>", "监听端口", "Caddyfile 源码", "正在验证…",
			`name="listen"`, `name="json_data"`, `name="caddyfile_src"`, "reverse_proxy backend:8080",
		},
		"/certificates": {
			">证书</h1>", ">刷新状态</button>", `action="/certificates/probe"`, `href="/certificates/new"`,
		},
		"/certificates/new": {
			">新建证书</h1>", "粘贴 PEM", "托管 ACME（DNS-01）",
			`name="source" value="pem"`, `name="source" value="path"`, `name="source" value="managed"`,
		},
	}

	// 3. 通过实际路由渲染列表和新建页，逐项核对返回内容。
	for path, wants := range pages {
		rec := e.do(t, "admin", http.MethodGet, path, nil)
		if rec.Code != http.StatusOK {
			t.Errorf("%s 请求失败，状态码为 %d", path, rec.Code)
			continue
		}
		body := rec.Body.String()
		for _, want := range append(wants, `<html lang="zh-CN"`) {
			if !strings.Contains(body, want) {
				t.Errorf("%s 缺少 %q", path, want)
			}
		}
	}
}
