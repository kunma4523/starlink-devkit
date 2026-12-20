package main

import (
	"encoding/xml"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

type pomFile struct {
	XMLName xml.Name `xml:"project"`
	Release string   `xml:"properties>maven.compiler.release"`
	Source  string   `xml:"properties>maven.compiler.source"`
	Target  string   `xml:"properties>maven.compiler.target"`
	Java    string   `xml:"properties>java.version"`
	Plugins []struct {
		Name    string `xml:"artifactId"`
		Release string `xml:"configuration>release"`
		Source  string `xml:"configuration>source"`
		Target  string `xml:"configuration>target"`
	} `xml:"build>plugins>plugin"`
}

func level(s string) string {
	switch strings.TrimSpace(s) {
	case "8", "1.8":
		return "8"
	case "17":
		return "17"
	}
	return ""
}
func javaTarget(b []byte) string {
	var p pomFile
	if xml.Unmarshal(b, &p) != nil {
		return ""
	}
	values := []string{p.Release, p.Source, p.Target}
	for _, plugin := range p.Plugins {
		if plugin.Name == "maven-compiler-plugin" {
			values = append(values, plugin.Release, plugin.Source, plugin.Target)
		}
	}
	chosen := ""
	for _, s := range values {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if s == "${java.version}" {
			s = p.Java
		}
		l := level(s)
		if l == "" || chosen != "" && chosen != l {
			return ""
		}
		chosen = l
	}
	if chosen == "" {
		return level(p.Java)
	}
	return chosen
}

type scope struct {
	Target, JDK, Sub, Build string
	Locked                  bool
}

func (a *app) scope(path, jdk string) (scope, error) {
	p, e := checked(a.root, path)
	if e != nil {
		return scope{}, e
	}
	sc := scope{Target: filepath.ToSlash(filepath.Clean(path)), Locked: a.exists(".harness/版本.json")}
	if p != a.root {
		if info, err := os.Stat(p); err != nil || !info.IsDir() {
			p = filepath.Dir(p)
		}
	}
	for {
		rel, e := filepath.Rel(a.root, p)
		if e != nil || !validRel(rel) {
			break
		}
		for _, file := range []string{"pom.xml", "build.gradle", "build.gradle.kts", "package.json"} {
			f := filepath.Join(rel, file)
			if a.exists(f) {
				sc.Build = filepath.ToSlash(f)
				if file == "pom.xml" {
					b, _ := data(a.root, f, 2<<20)
					sc.JDK = javaTarget(b)
				}
				break
			}
		}
		if sc.Build != "" || p == a.root || filepath.Dir(p) == p {
			break
		}
		p = filepath.Dir(p)
	}
	if jdk != "" && jdk != "auto" {
		if level(jdk) == "" {
			return sc, errors.New("编译目标仅支持 8、17 或 auto。")
		}
		sc.JDK = level(jdk)
	}
	var proj map[string]any
	if readJSON(a.root, ".harness/项目.json", &proj) == nil {
		sc.Sub, _ = proj["子系统"].(string)
	}
	return sc, nil
}
func (a *app) rules(r *reply, sc scope, component, version string) error {
	if sc.Locked {
		r.add("项目有版本锁，优先核对锁定资料，暂不推荐全局规则。")
		return nil
	}
	raw, e := data(a.home, "rules/index.tsv", 8<<20)
	if e != nil {
		return errors.New("资料索引不可用。")
	}
	found := 0
	for _, line := range strings.Split(string(raw), "\n") {
		f := strings.Split(strings.TrimRight(line, "\r"), "\t")
		if len(f) != 9 {
			continue
		}
		if component == "" {
			if f[1] == "组件SDK" || f[7] != "-" {
				continue
			}
		} else if f[1] != "组件SDK" || f[7] != component || f[4] != version {
			continue
		}
		if f[5] != "通用" && f[5] != sc.JDK || f[6] != "*" && f[6] != sc.Sub {
			continue
		}
		prefix := strings.TrimSuffix(filepath.ToSlash(filepath.Clean(f[8])), "/")
		if prefix != "." && sc.Target != prefix && !strings.HasPrefix(sc.Target, prefix+"/") {
			continue
		}
		found++
		if found <= 5 {
			r.add("规范 %s　%s · %s", clip(f[0], 60), clip(f[2], 44), clip(f[4], 18))
		}
	}
	if found > 5 {
		r.add("另有 %d 条，按主题补查。", found-5)
	}
	if found == 0 && component != "" {
		r.add("未命中该组件的准确版本和适用范围。")
	}
	return nil
}
func (a *app) sdk(r *reply, args []string) error {
	if len(args) < 2 || args[0] == "" || args[1] == "" {
		return errors.New("请给出 SDK 标识与准确版本。")
	}
	sc, e := a.scope(arg(args, 2, "."), arg(args, 3, ""))
	if e != nil {
		return e
	}
	return a.rules(r, sc, args[0], args[1])
}
func (a *app) context(r *reply, args []string) error {
	kind := arg(args, 0, "quick")
	f, ok := a.cfg.Flows[kind]
	if !ok {
		return errors.New("可选 quick、bugfix、complex、research。")
	}
	sc, e := a.scope(arg(args, 1, "."), arg(args, 2, ""))
	if e != nil {
		return e
	}
	r.add("%s · %s", f.Title, clip(filepath.Base(a.root), 55))
	r.add("优先核对　%s", strings.Join(f.Reads, "、"))
	if len(f.Evidence) > 0 {
		r.add("交付依据　%s", names(f.Evidence))
	}
	if len(f.Escalate) > 0 {
		r.add("转复杂任务　%s", strings.Join(f.Escalate, "、"))
	}
	if f.Review {
		r.add("需要独立复核。没有复核记录时标为待复核。")
	}
	if kind == "research" {
		r.add("只读调研，不自动改代码。")
	}
	if sc.Build != "" {
		hint := ""
		if sc.JDK != "" {
			hint = " · 编译目标 " + sc.JDK
		} else if strings.HasSuffix(sc.Build, "pom.xml") {
			hint = " · 编译目标待确认"
		}
		r.add("构建　%s%s", clip(sc.Build, 130), hint)
	}
	if strings.HasSuffix(sc.Target, ".java") && strings.Contains("/"+sc.Target, "/src/main/java/") {
		pair := strings.TrimSuffix(strings.TrimPrefix(strings.Replace("/"+sc.Target, "/src/main/java/", "/src/test/java/", 1), "/"), ".java")
		for _, end := range []string{"Test.java", "Tests.java", "IT.java"} {
			if a.exists(pair + end) {
				r.add("相邻测试　%s", clip(pair+end, 155))
				break
			}
		}
	}
	if sc.Sub != "" {
		r.add("子系统　%s", clip(sc.Sub, 35))
	}
	if a.exists(".harness/开发约定.md") {
		r.add("项目约定　.harness/开发约定.md")
	}
	if a.exists(".harness/manifest.json") && a.exists(".harness/workflows/index.json") {
		paths := []string{}
		for _, id := range f.Topics {
			if safe.MatchString(id) && a.exists(".harness/analysis/"+id+".md") {
				paths = append(paths, id)
			}
		}
		r.add("项目已接 Harness。指定已有任务时用 kit 编号，先核对项目契约和自定义流程。")
		if len(paths) > 0 {
			r.add("仅按需定位　.harness/analysis/ 下的 %s", strings.Join(paths, "、"))
		}
	}
	if kind != "research" {
		return a.rules(r, sc, "", "")
	}
	return nil
}
