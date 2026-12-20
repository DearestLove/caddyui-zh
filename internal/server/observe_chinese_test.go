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

// TestI18nChineseObservability 验证流量、日志、快照和分析详情页的中文渲染及筛选状态。
func TestI18nChineseObservability(t *testing.T) {
	// 1. 使用真实语言包，准备一条请求和一份带有旧版自动备注的快照。
	e := newSecEnv(t)
	e.do(t, "admin", http.MethodPost, "/profile", url.Values{"action": {"update_locale"}, "locale": {"zh-CN"}})
	event := models.AccessEvent{
		TS: time.Now().Add(-time.Minute), ServerID: 1, Host: "edge.example.test",
		Path: "/health", Method: "GET", Status: 503, ClientIP: "203.0.113.9",
	}
	if err := models.InsertAccessEvent(e.db, event); err != nil {
		t.Fatal(err)
	}
	id, err := models.CreateSnapshot(e.db, 1, models.SnapshotSourceAuto, "auto: before layer4 sync", "{}")
	if err != nil {
		t.Fatal(err)
	}

	// 2. 保留选项原始值，验证切换语言后仍按查询参数高亮选定的时间范围。
	for _, tc := range []struct {
		path string
		want []string
	}{
		{"/analytics", []string{"按主机、状态码、用户代理或时间搜索请求", "状态码分布（7 天）", `data-net-choice="lan"`}},
		{"/analytics/requests?status=5xx", []string{"请求查询", "匹配的请求", `value="5xx" selected`, event.Host}},
		{"/analytics/edge.example.test?window=30d", []string{"最近 30 天", `bg-brand-50 text-brand-700 font-medium">30 天</a>`, "平均响应时间", `title="未知">未知</div>`}},
		{"/analytics/edge.example.test/status?class=4xx&window=1d", []string{"4xx 客户端错误", `bg-brand-50 text-brand-700 font-medium">24 小时</a>`}},
		{"/analytics/edge.example.test/path?p=/health", []string{"访问此路径的访客", `bg-brand-50 text-brand-700 font-medium">7 天</a>`}},
		{"/analytics/edge.example.test/visitor?ip=203.0.113.9", []string{"全局拦截", "用户代理", event.ClientIP}},
		{"/live-traffic", []string{"实时流量", "没有符合筛选条件的记录", "发送字节数"}},
		{"/server-logs", []string{"最低日志级别", `value="WARN">警告`, "正在重新连接日志流"}},
		{"/activity", []string{"所有操作", `value="snapshot"`, "最近 500 条记录"}},
		{"/snapshots", []string{"配置快照", "自动快照：同步四层代理前", "从文件导入快照"}},
		{fmt.Sprintf("/snapshots/%d/diff", id), []string{"配置差异", "自动快照：同步四层代理前"}},
	} {
		// 3. 检查真实路由的状态码、页面语言及代表性文案。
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
