package main

import (
	"encoding/xml"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var errNotVerified = errors.New("未验证通过。请核对测试命令、失败原因和本次实际运行。")

type suite struct {
	XMLName xml.Name `xml:"testsuite"`
	Count   *int     `xml:"tests,attr"`
	Fail    *int     `xml:"failures,attr"`
	Errors  *int     `xml:"errors,attr"`
	Skip    *int     `xml:"skipped,attr"`
	Cases   []struct {
		Name       string    `xml:"name,attr"`
		Failure    *struct{} `xml:"failure"`
		Error      *struct{} `xml:"error"`
		Skipped    *struct{} `xml:"skipped"`
		Retry      *struct{} `xml:"flakyFailure"`
		RetryError *struct{} `xml:"flakyError"`
	} `xml:"testcase"`
}

func (s *suite) tally() (int, int, int, int, bool) {
	if s.Count == nil || s.Fail == nil || s.Errors == nil || s.Skip == nil {
		return 0, 0, 0, 0, false
	}
	n, f, e, k := *s.Count, *s.Fail, *s.Errors, *s.Skip
	if n != len(s.Cases) || n < 0 || f < 0 || e < 0 || k < 0 || f > n || e > n || k > n || f+e+k > n {
		return 0, 0, 0, 0, false
	}
	a, b, c := 0, 0, 0
	for _, t := range s.Cases {
		if t.Failure != nil {
			a++
		}
		if t.Error != nil {
			b++
		}
		if t.Skipped != nil {
			c++
		}
		if t.Retry != nil || t.RetryError != nil {
			return 0, 0, 0, 0, false
		}
	}
	return n, f, e, k, a == f && b == e && c == k
}
func (a *app) reports(r *reply, args []string) error {
	mod := arg(args, 0, ".")
	modPath, err := checked(a.root, mod)
	if err != nil || !a.exists(filepath.Join(mod, "pom.xml")) {
		return errors.New("请指定有 pom.xml 的模块相对目录。")
	}
	var latest time.Time
	inspected := 0
	for _, name := range []string{"pom.xml", "src"} {
		path := filepath.Join(modPath, name)
		if _, e := os.Lstat(path); os.IsNotExist(e) {
			continue
		}
		e := filepath.WalkDir(path, func(p string, d fs.DirEntry, e error) error {
			inspected++
			if e != nil || inspected > 30000 || d.Type()&os.ModeSymlink != 0 {
				return errNotVerified
			}
			if d.IsDir() {
				return nil
			}
			st, e := d.Info()
			if e != nil {
				return e
			}
			if st.ModTime().After(latest) {
				latest = st.ModTime()
			}
			return nil
		})
		if e != nil {
			return errors.New("无法确认源码时间，需手工核验。")
		}
	}
	n, f, b, k, count, stale, bytesTotal := 0, 0, 0, 0, 0, 0, 0
	failed := []string{}
	for _, folder := range []string{"surefire-reports", "failsafe-reports"} {
		rel := filepath.Join(mod, "target", folder)
		dir, e := checked(a.root, rel)
		if e != nil {
			return e
		}
		files, e := os.ReadDir(dir)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return errors.New("报告目录不可读。")
		}
		for _, d := range files {
			if !strings.HasPrefix(d.Name(), "TEST-") || !strings.HasSuffix(d.Name(), ".xml") {
				continue
			}
			count++
			st, e := d.Info()
			if e != nil || count > 500 {
				return errNotVerified
			}
			if st.ModTime().Before(latest) || st.ModTime().After(time.Now().Add(time.Minute)) {
				stale++
			}
			raw, e := data(a.root, filepath.Join(rel, d.Name()), 8<<20)
			bytesTotal += len(raw)
			if e != nil || bytesTotal > 32<<20 {
				return errors.New("报告无法读取或超过范围，请缩小到单一模块。")
			}
			var s suite
			if xml.Unmarshal(raw, &s) != nil {
				return errors.New("报告格式异常或不支持。")
			}
			total, fail, errs, skip, ok := s.tally()
			if !ok {
				r.add("统计与用例不一致、字段不全或有不稳定重跑，请核对原报告。")
				return errNotVerified
			}
			n += total
			f += fail
			b += errs
			k += skip
			for _, tc := range s.Cases {
				if tc.Error == nil && tc.Failure == nil {
					continue
				}
				if len(failed) < 5 {
					failed = append(failed, clip(tc.Name, 55))
				}
			}
		}
	}
	r.add("读取 %d 份报告。总计 %d，执行 %d，失败 %d，错误 %d，跳过 %d。", count, n, n-k, f, b, k)
	if len(failed) > 0 {
		r.add("失败用例节选　%s", strings.Join(failed, "、"))
	}
	if stale > 0 {
		r.add("%d 份报告早于源码、POM 或时间异常。", stale)
	}
	if n <= k || f+b > 0 || stale > 0 {
		return errNotVerified
	}
	r.add("已执行的报告用例未见失败。仍需确认是本轮结果、覆盖改动且符合预期；未执行测试命令。")
	return nil
}
