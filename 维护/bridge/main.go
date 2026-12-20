// Read-only runtime for Starlink. No subprocess, no network, no writes to .harness.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

type flow struct {
	Title                                    string
	Strategy                                 string
	Reads, Defer, Topics, Evidence, Escalate []string
	Review                                   bool
}
type role struct {
	Title, Description string
	Topics             []string
}
type catalog struct {
	Version string
	Flows   map[string]flow
	Roles   map[string]role
}
type app struct {
	root, home string
	cfg        catalog
}
type reply struct{ strings.Builder }

func (r *reply) add(format string, args ...any) { fmt.Fprintf(&r.Builder, format+"\n", args...) }
func clip(s string, n int) string {
	s = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf) {
			return ' '
		}
		return r
	}, s)), " ")
	if v := []rune(s); len(v) > n {
		return string(v[:n-1]) + "…"
	}
	return s
}
func arg(xs []string, i int, fallback string) string {
	if i < len(xs) && xs[i] != "" {
		return xs[i]
	}
	return fallback
}
func validRel(s string) bool {
	if s == "" || !filepath.IsLocal(s) || strings.ContainsAny(s, ":\x00\r\n\t") {
		return false
	}
	for _, part := range strings.Split(strings.ReplaceAll(s, "\\", "/"), "/") {
		if part == ".." {
			return false
		}
	}
	return true
}
func checked(root, name string) (string, error) {
	if !validRel(name) {
		return "", errors.New("请使用仓库内的相对路径。")
	}
	p := root
	for _, part := range strings.Split(filepath.ToSlash(filepath.Clean(name)), "/") {
		p = filepath.Join(p, part)
		fi, err := os.Lstat(p)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return "", errors.New("路径不可访问。")
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("不读取符号链接。")
		}
	}
	return p, nil
}
func data(root, name string, max int64) ([]byte, error) {
	p, err := checked(root, name)
	if err != nil {
		return nil, err
	}
	st, err := os.Lstat(p)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() || st.Size() > max {
		return nil, errors.New("输入超限或不是普通文件。")
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil || int64(len(b)) > max {
		return nil, errors.New("读取内容超限。")
	}
	return bytes.TrimPrefix(b, []byte{239, 187, 191}), nil
}
func readJSON(root, name string, out any) error {
	b, e := data(root, name, 2<<20)
	if e != nil {
		return e
	}
	if json.Unmarshal(b, out) != nil {
		return errors.New("JSON 格式无效。")
	}
	return nil
}
func (a *app) exists(name string) bool {
	p, e := checked(a.root, name)
	if e != nil {
		return false
	}
	fi, e := os.Lstat(p)
	return e == nil && fi.Mode().IsRegular()
}

var safe = regexp.MustCompile("^[\\p{L}0-9_][\\p{L}0-9_.-]{0,119}$")
var labels = map[string]string{
	"reproduction": "复现", "root_cause": "根因", "regression": "回归",
	"requirements": "需求边界", "architecture": "架构与契约", "risks": "风险与回滚",
	"sources": "来源", "comparison": "比较依据",
}

func names(keys []string) string {
	var res []string
	for _, k := range keys {
		if s, ok := labels[k]; ok {
			res = append(res, s)
		} else {
			res = append(res, k)
		}
	}
	return strings.Join(res, "、")
}
func (a *app) run(args []string) (string, int) {
	var r reply
	var e error
	switch arg(args, 0, "") {
	case "context":
		e = a.context(&r, args[1:])
	case "kit":
		e = a.kit(&r, args[1:])
	case "reports":
		e = a.reports(&r, args[1:])
	case "sdk":
		e = a.sdk(&r, args[1:])
	case "role":
		v, ok := a.cfg.Roles[arg(args, 1, "")]
		if !ok {
			e = errors.New("未知角色。")
		} else {
			r.add("%s　%s", v.Title, v.Description)
			r.add("按需查阅　%s", strings.Join(v.Topics, "、"))
		}
	default:
		e = errors.New("可用命令 context、kit、reports、sdk、role。")
	}
	code := 0
	if e != nil {
		code = 2
		if errors.Is(e, errNotVerified) {
			code = 3
		}
		r.add("%s", e.Error())
	}
	s := r.String()
	if len([]rune(s)) > 1200 {
		s = string([]rune(s)[:1160]) + "\n已截断，需核对原文件。\n"
	}
	return s, code
}
func main() {
	bin, e := os.Executable()
	if e != nil {
		os.Exit(2)
	}
	dir, e := os.Getwd()
	if e != nil {
		os.Exit(2)
	}
	a := app{root: dir, home: filepath.Dir(filepath.Dir(bin))}
	if e = readJSON(a.home, "policy.json", &a.cfg); e != nil || len(a.cfg.Flows) != 4 {
		fmt.Println("缺少已发布的工作流，请检查安装包。")
		os.Exit(2)
	}
	s, c := a.run(os.Args[1:])
	fmt.Print(s)
	os.Exit(c)
}
