// SPDX-License-Identifier: Apache-2.0

package server

import (
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestI18nChineseCatalog 检查简体中文语言包中是否还有空白或缺失的英文源词条。
func TestI18nChineseCatalog(t *testing.T) {
	// 1. 读取原始词条，避免英文回退掩盖缺失的译文。
	bundle := translations()
	zh := bundle.Catalog("zh-CN")
	// 2. 逐个核对键名；产品名和协议名可以保留原文。
	for key := range bundle.Catalog("en") {
		if strings.TrimSpace(zh[key]) == "" {
			t.Errorf("缺少简体中文词条 %s", key)
		}
	}
}

// TestI18nChineseDocumentation 核对内置指南与接口文档的中文内容和可复制示例。
func TestI18nChineseDocumentation(t *testing.T) {
	// 1. 同一测试站点使用两个账号分别加载英文和简体中文页面。
	e := newSecEnv(t)
	e.do(t, "admin", http.MethodPost, "/profile", url.Values{"action": {"update_locale"}, "locale": {"zh-CN"}})
	block := regexp.MustCompile("(?s)<pre[^>]*>.*?</pre>")
	for path, phrases := range map[string][]string{
		"/docs":     {"文档与教程", "使用 Google 登录", "Caddyfile 与表单对照表", "CADDY_ADMIN_URL"},
		"/api/docs": {"令牌权限范围", "请求体", "/api/v1/proxy-hosts"},
	} {
		// 2. 检查语言和关键章节，确认标题与技术字段同时保留。
		en := e.do(t, "alice", http.MethodGet, path, nil).Body.String()
		zh := e.do(t, "admin", http.MethodGet, path, nil).Body.String()
		if !strings.Contains(en, `<html lang="en"`) || !strings.Contains(zh, `<html lang="zh-CN"`) {
			t.Errorf("%s 未按账号切换语言", path)
		}
		for _, phrase := range phrases {
			if !strings.Contains(zh, phrase) {
				t.Errorf("%s 缺少 %q", path, phrase)
			}
		}
		// 3. 可复制的命令和配置示例不随语言改变。
		examples := block.FindAllString(en, -1)
		if len(examples) == 0 || !slices.Equal(examples, block.FindAllString(zh, -1)) {
			t.Errorf("%s 的示例缺失或被翻译修改", path)
		}
	}
}

// TestI18nChineseFeedback 检查动态建议、错误说明和验证失败时的页面语言。
func TestI18nChineseFeedback(t *testing.T) {
	// 1. 检查带数量的仪表盘建议，操作仍使用原来的路径。
	recs := buildDashboardRecommendations(dashboardRecommendationInput{Lang: "zh-CN", DownCount: 3})
	if len(recs) == 0 || recs[0].Title != "上游服务不可用" || !strings.Contains(recs[0].Detail, "3 个") || recs[0].URL != "/proxy-hosts" {
		t.Fatal("仪表盘未正确显示上游异常提示")
	}

	// 2. 通过实际路由提交无效的空表单，确认校验结果已翻译。
	e := newSecEnv(t)
	e.do(t, "admin", http.MethodPost, "/profile", url.Values{"action": {"update_locale"}, "locale": {"zh-CN"}})
	for path, phrase := range map[string]string{
		"/layer4-proxies":      "请输入名称，最多 100 个字符",
		"/middleware-profiles": "请输入中间件配置名称",
		"/caddyfile-import":    "请先粘贴 Caddyfile 配置",
	} {
		res := e.do(t, "admin", http.MethodPost, path, url.Values{})
		if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), phrase) {
			t.Errorf("%s 返回 %d，未显示 %q", path, res.Code, phrase)
		}
	}
}
