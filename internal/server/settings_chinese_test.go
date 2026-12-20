// SPDX-License-Identifier: Apache-2.0

package server

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// TestChineseSettings 验证简体中文设置页的标题和表单文案，同时保证提交给服务端的选项值不变。
func TestChineseSettings(t *testing.T) {
	// 1. 使用真实语言包，按个人资料页的流程切换管理员语言。
	e := newSecEnv(t)
	e.do(t, "admin", http.MethodPost, "/profile", url.Values{"action": {"update_locale"}, "locale": {"zh-CN"}})

	// 2. 为各分区选取可见文案和实际提交的字段或选项。
	for _, tc := range []struct {
		slug, heading string
		want          []string
	}{
		{"general", "常规", []string{"站点标题", `name="site_title"`, `value="forest"`}},
		{"notifications", "通知", []string{"发送测试邮件", "上游提醒", `name="smtp_security" value="starttls"`}},
		{"dns", "DNS", []string{"证书密钥类型", "ECDSA P-384（推荐）", `name="certificate_key_type"`, `value="p384"`, "在此粘贴令牌"}},
		{"security", "安全", []string{"邮箱验证策略", `name="oidc_verification_policy" value="strict"`}},
		{"analytics", "分析", []string{"将 Caddy 访问日志转发至 CaddyUI", `name="analytics_retention_days"`}},
		{"integrations", "集成", []string{"Prometheus 指标", "控制台", `name="fleet_access_log_format"`, `value="console"`}},
		{"ai", "AI 助手", []string{"AI 服务提供商", `name="ai_provider"`, `value="ollama_cloud"`}},
		{"backup", "备份", []string{"数据库备份", "立即备份", `name="backup_schedule_dir"`}},
	} {
		// 3. 逐页检查渲染内容，单独核对标题以免误命中侧边栏。
		t.Run(tc.slug, func(t *testing.T) {
			rec := e.do(t, "admin", http.MethodGet, "/settings/"+tc.slug, nil)
			if rec.Code != http.StatusOK {
				t.Fatalf("设置页返回 HTTP %d", rec.Code)
			}
			body := rec.Body.String()
			_, rest, _ := strings.Cut(body, "<h1")
			title, _, _ := strings.Cut(rest, "</h1>")
			if !strings.Contains(title, "设置") || !strings.Contains(title, tc.heading) {
				t.Errorf("设置页标题缺少“设置”或“%s”", tc.heading)
			}
			for _, want := range tc.want {
				if !strings.Contains(body, want) {
					t.Errorf("设置页缺少 %q", want)
				}
			}
		})
	}
}
