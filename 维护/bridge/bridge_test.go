package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func put(t *testing.T, root, rel, s string) string {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0600); err != nil {
		t.Fatal(err)
	}
	return p
}
func fixture(t *testing.T) *app {
	t.Helper()
	a := &app{root: t.TempDir(), home: t.TempDir()}
	if e := readJSON("../../kit/payload/aih/starlink", "policy.json", &a.cfg); e != nil {
		t.Fatal(e)
	}
	put(t, a.home, "rules/index.tsv", "J8\t公司规范\tJDK8规则\t编码\t1\t8\t*\t-\t.\nJ17\t公司规范\tJDK17规则\t编码\t2\t17\t*\t-\t.\nSYS\t子系统\t约定\t编码\t1\t通用\t订单\t-\tapp/src\nSDK2\t组件SDK\t组件规则\t接入\t2.1\t8\t*\tdemo:api\t.\n")
	return a
}
func check(t *testing.T, a *app, line string, code int, terms ...string) string {
	t.Helper()
	s, c := a.run(strings.Fields(line))
	if c != code || len([]rune(s)) > 1200 {
		t.Fatalf("%s -> %d %s", line, c, s)
	}
	for _, k := range terms {
		if !strings.Contains(s, k) {
			t.Fatalf("%s 缺少 %s\n%s", line, k, s)
		}
	}
	return s
}
func exclude(t *testing.T, s string, items ...string) {
	t.Helper()
	for _, n := range items {
		if strings.Contains(s, n) {
			t.Fatalf("意外包含 %s\n%s", n, s)
		}
	}
}
func TestContexts(t *testing.T) {
	a := fixture(t)
	for cmd, want := range map[string]string{"context quick": "快速研发", "context bugfix": "复现、根因、回归", "context complex": "独立复核", "context research": "只读调研", "role reviewer": "审"} {
		check(t, a, cmd, 0, want)
	}
	check(t, a, "context unknown", 2)
	check(t, a, "role unknown", 2)
	check(t, a, "context quick ../x", 2)
	check(t, a, "sdk order", 2)
	check(t, a, "context quick . 21", 2)
}
func TestJavaScope(t *testing.T) {
	a := fixture(t)
	put(t, a.root, "pom.xml", "<project><properties><java.version>17</java.version></properties></project>")
	put(t, a.root, "app/pom.xml", "<project><properties><maven.compiler.source>1.8</maven.compiler.source></properties></project>")
	put(t, a.root, "app/src/test/java/p/OrderTest.java", "")
	put(t, a.root, ".harness/项目.json", "{\"子系统\":\"订单\"}")
	exclude(t, check(t, a, "context quick app/src/main/java/p/Order.java", 0, "编译目标 8", "OrderTest.java", "J8", "SYS"), "J17", "SDK2")
	exclude(t, check(t, a, "context quick", 0, "编译目标 17", "J17"), "J8", "SYS", "SDK2")
	exclude(t, check(t, a, "context quick app/src2/f", 0, "J8"), "SYS")
	check(t, a, "sdk demo:api 2.1 app", 0, "SDK2")
	exclude(t, check(t, a, "sdk demo:api 2.0 app", 0, "未命中"), "SDK2")
	exclude(t, check(t, a, "sdk demo:api 2.1 .", 0, "未命中"), "SDK2")
	put(t, a.root, "app/pom.xml", "<project><properties><maven.compiler.source>8</maven.compiler.source><maven.compiler.target>17</maven.compiler.target></properties></project>")
	exclude(t, check(t, a, "context quick app", 0, "待确认"), "J8", "J17")
	put(t, a.root, ".harness/版本.json", "{}")
	exclude(t, check(t, a, "context quick app 17", 0, "版本锁"), "J17")
}
func TestTasks(t *testing.T) {
	a := fixture(t)
	check(t, a, "kit", 2)
	put(t, a.root, ".harness/manifest.json", "{\"schema_version\":1,\"kit_version\":\"1.0.1\"}")
	put(t, a.root, ".harness/tasks/index.json", `{"schema_version":1,"tasks":[{"id":"done","status":"done"},{"id":"c","status":"cancelled"},{"id":"bad/x"},{"id":"one","title":"修复","status":"ready"}]}`)
	exclude(t, check(t, a, "kit", 0, "修复", "只读"), "done", "cancelled", "bad/x")
	check(t, a, "kit ../bad", 2)
	check(t, a, "kit missing", 2)
	path := ".harness/tasks/one/task.json"
	put(t, a.root, path, `{"schema_version":1,"id":"one","kind":"bugfix","evidence":{"reproduction":{"source":"本地","summary":"复现记录"}},"last_check":{"passed":false}}`)
	exclude(t, check(t, a, "kit one", 0, "根因、回归", "上次检查未通过"), "复现记录", "待补证据　复现")
	put(t, a.root, path, `{"schema_version":1,"id":"one","workflow":{"id":"complex"},"subtasks":{"r":{"status":"assigned","review_required":true}}}`)
	check(t, a, "kit one", 0, "独立复核", "未回收", "风险与回滚")
	put(t, a.root, path, `{"schema_version":1,"id":"one","workflow":{"id":"complex"},"subtasks":{"r":{"status":"collected","review_required":true,"review_hash":"abc"}}}`)
	exclude(t, check(t, a, "kit one", 0, "风险与回滚"), "缺少已回收")
	put(t, a.root, ".harness/custom/workflows/complex.json", "{}")
	exclude(t, check(t, a, "kit one", 0, "自定义流程"), "风险与回滚")
	put(t, a.root, path, "{")
	check(t, a, "kit one", 2)
}
func TestReports(t *testing.T) {
	a := fixture(t)
	put(t, a.root, "pom.xml", "<project/>")
	check(t, a, "reports", 3, "0 份")
	path := "target/surefire-reports/TEST-Orders.xml"
	for _, test := range []struct {
		xml  string
		code int
		want string
	}{
		{`<testsuite tests="1" errors="0" failures="1" skipped="0"><testcase name="bad"><failure>do not print</failure></testcase></testsuite>`, 3, "bad"},
		{`<testsuite tests="1" errors="0" failures="0" skipped="1"><testcase><skipped/></testcase></testsuite>`, 3, "跳过 1"},
		{`<testsuite tests="1" errors="0" failures="0" skipped="0"><testcase><failure/></testcase></testsuite>`, 3, "不一致"},
		{`<testsuite tests="1" errors="0" failures="0" skipped="0"><testcase><flakyFailure/></testcase></testsuite>`, 3, "重跑"},
		{`<testsuite tests="0" errors="0" failures="0" skipped="0"/>`, 3, "执行 0"},
		{`<testsuite tests="1" errors="0" failures="0" skipped="0"><testcase/></testsuite>`, 0, "仍需确认"},
	} {
		put(t, a.root, path, test.xml)
		exclude(t, check(t, a, "reports .", test.code, test.want), "do not print")
	}
	now := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(a.root, path), now, now); err != nil {
		t.Fatal(err)
	}
	check(t, a, "reports", 3, "早于源码")
}
func TestDoNotFollow(t *testing.T) {
	a := fixture(t)
	if err := os.Symlink(t.TempDir(), filepath.Join(a.root, "linked")); err != nil {
		t.Skip(err)
	}
	check(t, a, "context quick linked/file", 2, "符号链接")
	check(t, a, "reports linked", 2)
}
