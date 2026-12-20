package main

import (
	"errors"
	"sort"
	"strings"
)

type meta struct {
	Schema  int    `json:"schema_version"`
	Version string `json:"kit_version"`
}
type entry struct {
	ID, Title, Kind, Status, Priority string
	Updated                           string `json:"updated_at"`
}
type task struct {
	entry
	Schema     int `json:"schema_version"`
	Workflow   struct{ ID string }
	Acceptance []string
	Evidence   map[string]struct{ Summary, Source string }
	Subtasks   map[string]struct {
		Status         string
		ReviewRequired bool   `json:"review_required"`
		ReviewHash     string `json:"review_hash"`
	}
	Last *struct {
		Passed    bool
		Unchanged *bool `json:"source_unchanged"`
	} `json:"last_check"`
}

func (a *app) kit(r *reply, args []string) error {
	var m meta
	if readJSON(a.root, ".harness/manifest.json", &m) != nil || m.Schema != 1 || m.Version == "" {
		return errors.New("没有兼容的项目 Harness 清单。普通开发仍可继续。")
	}
	r.add("项目 Harness %s · 只读 · 任务归属以项目为准", clip(m.Version, 25))
	id := arg(args, 0, "")
	if id == "" {
		var idx struct {
			Schema int `json:"schema_version"`
			Tasks  []entry
		}
		if readJSON(a.root, ".harness/tasks/index.json", &idx) != nil || idx.Schema != 1 {
			return errors.New("任务索引不可用，请核对项目版本。")
		}
		sort.SliceStable(idx.Tasks, func(i, j int) bool { return idx.Tasks[i].Updated > idx.Tasks[j].Updated })
		n := 0
		for _, x := range idx.Tasks {
			if x.Status == "done" || x.Status == "cancelled" || !safe.MatchString(x.ID) {
				continue
			}
			r.add("%s  %s  %s  %s", x.ID, clip(x.Kind, 16), clip(x.Status, 24), clip(x.Title, 45))
			n++
			if n == 5 {
				break
			}
		}
		if n == 0 {
			r.add("暂无未结束任务。")
		}
		return nil
	}
	if !safe.MatchString(id) {
		return errors.New("只接受安全的单个任务编号。")
	}
	var t task
	dir := ".harness/tasks/" + id + "/"
	if readJSON(a.root, dir+"task.json", &t) != nil || t.Schema != 1 || t.ID != id {
		return errors.New("未找到匹配的任务记录或版本不兼容。")
	}
	kind := t.Workflow.ID
	if kind == "" {
		kind = t.Kind
	}
	r.add("%s · %s · %s · %s", id, clip(kind, 32), clip(t.Status, 24), clip(t.Title, 80))
	wf, ok := a.cfg.Flows[kind]
	if !ok || a.exists(".harness/custom/workflows/"+kind+".json") {
		r.add("这是自定义流程。只按项目的契约和工作流索引审阅，不套用内置完成条件。")
		return nil
	}
	if m.Version != a.cfg.Version {
		r.add("项目版本与整合基线不同，以下提示须与项目流程复核。")
	}
	if len(t.Acceptance) > 0 {
		r.add("验收共 %d 项，首项节选　%s", len(t.Acceptance), clip(t.Acceptance[0], 110))
		if len(t.Acceptance) > 1 || len([]rune(t.Acceptance[0])) > 110 {
			r.add("动手前核对 task.json 的 acceptance 全部条目。")
		}
	} else {
		r.add("未记录验收条件。")
	}
	miss := []string{}
	for _, key := range wf.Evidence {
		ev := t.Evidence[key]
		if strings.TrimSpace(ev.Source) == "" || strings.TrimSpace(ev.Summary) == "" {
			miss = append(miss, key)
		}
	}
	if len(miss) > 0 {
		r.add("待补证据　%s", names(miss))
	} else if len(wf.Evidence) > 0 {
		r.add("所需证据已有登记，真实性仍需核对。")
	}
	reviewed := false
	open := 0
	for _, ch := range t.Subtasks {
		if ch.Status != "collected" {
			open++
			continue
		}
		if ch.ReviewRequired && ch.ReviewHash != "" {
			reviewed = true
		}
	}
	if open > 0 {
		r.add("未回收的子任务　%d", open)
	}
	if wf.Review && !reviewed {
		r.add("缺少已回收的独立复核记录。")
	} else if wf.Review {
		r.add("已回收的子任务有复核记录，未核验独立性和内容。")
	}
	if t.Last == nil {
		r.add("暂无检查记录。")
	} else if !t.Last.Passed {
		r.add("上次检查未通过。")
		if t.Last.Unchanged != nil && !*t.Last.Unchanged {
			r.add("检查期间文件发生变化。请核对实际改动与构建产物。")
		}
	} else {
		r.add("上次检查有通过记录，未核验当前代码是否仍一致。")
	}
	docs := []string{}
	for _, name := range []string{"brief.md", "context.md", "plan.md", "review.md", "delivery.md"} {
		if a.exists(dir + name) {
			docs = append(docs, name)
		}
	}
	if len(docs) > 0 {
		r.add("按需查看　%s 下的 %s", dir, strings.Join(docs, "、"))
	}
	r.add("以上仅为项目记录。不得据此宣布通过、执行脚本或关闭任务。")
	return nil
}
