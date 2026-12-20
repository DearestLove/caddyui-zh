// SPDX-License-Identifier: Apache-2.0

package server

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/X4Applegate/caddyui/internal/models"
)

// TestI18nChineseManagement 核对代理主机、用户、服务器及登录流程使用的真实中文语言包。
func TestI18nChineseManagement(t *testing.T) {
	// 1. 设置站点默认语言，验证登录前的页面也能显示中文。
	e := newSecEnv(t)
	if err := models.SetSetting(e.db, settingDefaultLocale, "zh-CN"); err != nil {
		t.Fatal(err)
	}
	host := fmt.Sprintf("/proxy-hosts/%d", e.bobHost(t))
	for _, tc := range []struct {
		who, path string
		want      []string
	}{
		{"", "/login", []string{"欢迎回来", "忘记密码"}},
		{"", "/forgot-password", []string{"重置密码", "发送重置链接"}},
		{"", "/reset-password?token=invalid", []string{"此重置链接无效或已过期"}},
		{"", "/accept-invite?token=invalid", []string{"此邀请链接无效或已过期"}},
		{"", "/login/totp?t=test", []string{"动态验证码", "备用码"}},
		{"admin", "/totp/setup", []string{"设置身份验证器", "启用双重验证"}},
		{"admin", "/sessions", []string{"活跃会话", "到期时间"}},
		{"admin", "/users", []string{"新建用户", "发送邀请"}},
		{"admin", "/users/new", []string{"创建用户", "确认密码", `name="role" value="view"`}},
		{"admin", "/groups/new", []string{"新建用户组", "创建用户组"}},
		{"admin", "/servers", []string{"环境列表", "添加 Caddy 服务器"}},
		{"admin", "/servers/new", []string{"连接 Caddy 环境", "管理接口地址", `name="type" value="managed"`}},
		{"admin", "/proxy-hosts", []string{"导出 JSON", "代理主机"}},
		{"admin", "/proxy-hosts/defaults", []string{"代理主机默认设置"}},
		{"admin", "/proxy-hosts/new?mode=advanced", []string{"创建代理主机", `name="forward_host"`, `name="forward_port"`}},
		{"admin", "/proxy-hosts/new?mode=guided", []string{"发布服务", "部署服务", "核对部署配置"}},
		{"admin", host + "/edit", []string{"编辑代理主机", "保存更改", "bob.example.test"}},
		{"admin", host + "/health", []string{"每 5 分钟一次"}},
	} {
		// 2. 检查实际返回的标题、按钮和表单值。
		rec := e.do(t, tc.who, http.MethodGet, tc.path, nil)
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

	// 3. 检查用户选择英文后，同一张表单及其校验提示会切换语言。
	for _, lang := range []string{"zh-CN", "en"} {
		e.do(t, "admin", http.MethodPost, "/profile", url.Values{"action": {"update_locale"}, "locale": {lang}})
		rec := e.do(t, "admin", http.MethodPost, "/users", url.Values{})
		want := "请输入邮箱和密码"
		if lang == "en" {
			want = "Email and password are required"
		}
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("%s 用户表单缺少 %q", lang, want)
		}
	}
}

// TestI18nProxyFieldLabels 确认所有可选默认字段都有对应中文，并保留原英文名称。
func TestI18nProxyFieldLabels(t *testing.T) {
	// 1. 收集字段和单独存储的中间件配置。
	names := []string{proxyDefaultProfileField}
	for _, f := range proxyDefaultFields() {
		names = append(names, f.Name)
	}
	// 2. 用真实字段名验证动态生成的翻译键。
	zh := translations().Catalog("zh-CN")
	for _, name := range names {
		key := "proxy_field." + name
		if zh[key] == "" || translations().T("en", key) != proxyFieldLabel(name) {
			t.Errorf("默认字段 %s 缺少中文或英文名称不一致", name)
		}
	}
}

// TestI18nRelativeTime 检查相对时间的方向、单位及未翻译语言的英文回退。
func TestI18nRelativeTime(t *testing.T) {
	// 1. 使用远离单位边界的时间，覆盖过去和未来两种情况。
	now := time.Now()
	for _, tc := range []struct {
		lang string
		at   time.Time
		want string
	}{
		{"zh-CN", time.Time{}, "暂无记录"},
		{"zh-CN", now.Add(-150 * time.Second), "2 分钟前"},
		{"zh-CN", now.Add(90 * time.Minute), "1 小时后"},
		{"en", now.Add(-150 * time.Second), "2m ago"},
		{"unknown", now.Add(90 * time.Minute), "in 1h"},
	} {
		// 2. 按照真实页面的数据结构检查输出。
		if got := relativeTime(map[string]any{"Lang": tc.lang}, tc.at); got != tc.want {
			t.Errorf("%s 的时间显示为 %q，预期 %q", tc.lang, got, tc.want)
		}
	}
}
