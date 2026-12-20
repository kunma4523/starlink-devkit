// 仅供发布流水线调用。用户安装、查询和编码不执行本文件。
import * as fs from 'node:fs'
import { join, dirname, resolve, relative, sep } from 'node:path'
import { fileURLToPath } from 'node:url'
import { createHash } from 'node:crypto'
const root = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const kit = join(root, 'kit')
const app = join(kit, 'payload')
const rules = join(app, 'aih', 'starlink', 'rules')
const opt = process.argv[2] || 'check'
const parse = (file) => JSON.parse(fs.readFileSync(file, 'utf8').replace(/^\uFEFF/, ''))
function assert(ok, msg) { if (!ok) throw new Error(msg) }
function files(path) {
  assert(!fs.lstatSync(path).isSymbolicLink(), '不打包链接 ' + path)
  return fs.readdirSync(path, { withFileTypes: true }).sort((a, b) => a.name < b.name ? -1 : 1).flatMap(f => {
    const child = join(path, f.name)
    assert(!f.isSymbolicLink(), '不打包链接 ' + child)
    return f.isDirectory() ? files(child) : [child]
  })
}
function compile(dir) {
  const entries = new Map()
  const index = []
  for (const group of ['公司规范', '组件SDK', '子系统']) {
    const d = join(dir,group)
    if (!fs.existsSync(d)) continue
    for (const f of files(d).filter(x => x.endsWith('.json'))) {
      const a = parse(f)
      if (['草稿','停用'].includes(a.状态)) continue
      assert(a.状态==='启用', '请确认状态 ' + f)
      const required = ['编号','标题','主题','版本','维护人']
      if (group==='组件SDK') required.push('组件')
      if (group==='子系统') required.push('子系统')
      for (const name of new Set([...required,'JDK','目录','子系统','组件'])) {
        if (!(name in a) && !required.includes(name)) continue
        const s = a[name]
        assert(typeof s==='string' && s.trim()===s && s.length && s.length<=160 && !/[\x00-\x1f]/.test(s), f+' 缺字段或格式错误 '+name)
      }
      const id = a.编号
      assert(/^[A-Za-z0-9_][A-Za-z0-9_.-]{0,100}$/.test(id) && !entries.has(id.toLowerCase()+'.md'), '编号不合法或重复 '+id)
      assert(['8','17','通用'].includes(a.JDK || '通用'), 'JDK 不匹配 '+id)
      assert(!a.目录 || !/(^\/|\\|:|(^|\/)\.\.(\/|$))/.test(a.目录),'目录越界 '+id)
      const doc=fs.readFileSync(f.slice(0,-5)+'.md','utf8').trim()
      assert(doc && !doc.startsWith('# 请填写') && doc.length<200000, '正文未完成 '+f)
      entries.set(id.toLowerCase()+'.md',{name:id+'.md',text:doc+'\n'})
      index.push([id, group, a.标题, a.主题, a.版本, a.JDK || '通用', a.子系统 || '*', a.组件 || '-', a.目录 || '.'].join('\t'))
    }
  }
  entries.set('index.tsv', {name:'index.tsv',text:index.map(x=>x+'\n').join('')})
  return entries
}
function manifest() {
  // 仅允许运行时范围内的已审查文件。扩展原始资料、测试样例和接入凭据不在 payload 下。
  return files(app).map(f=>{
    const name=relative(app,f).split(sep).join('/')
    assert(!/(^|\/)\.|[\x00-\x1f\\:]|(\.env|\.log|\.bak|\.pem|\.key|\.zip)$/i.test(name), '不打包 '+name)
    assert(/^(aih\/starlink\/|opencode\/(skills\/corp-change\/|commands\/starlink\.md$|plugins\/starlink-workbench\/|starlink-workbench\/|tui\.json$))/.test(name),'未登记路径 '+name)
    return createHash('sha256').update(fs.readFileSync(f)).digest('hex')+'\t'+name+'\n'
  }).join('')
}
function gateway(file) {
  const d=parse(file)
  const data=d.result || d
  assert(Array.isArray(data.tools),'缺少 tools 列表')
  for (const t of data.tools) {
    const s=t.inputSchema || {}
    const rows=Object.entries(s.properties || {}).map(([k,v])=>[k,v.type || '?',(s.required || []).includes(k)?'必填':'可选'])
    console.log(JSON.stringify([t.name,rows]))
  }
  if (data.nextCursor) console.log('还有下一页。')
}
if (opt==='gateway') {
  gateway(process.argv[3])
} else if (opt==='validate') {
  const rows=compile(resolve(process.argv[3] || join(root,'扩展')))
  console.log('通过，启用条目',rows.size-1)
} else {
  assert(['build','check'].includes(opt),'用法  publish.mjs check / build / validate 资料目录 / gateway 脱敏文件')
  const entries=compile(join(root,'扩展'))
  if (opt==='build') {
    fs.mkdirSync(rules,{recursive:true})
    for (const f of files(rules)) {
      assert(f.endsWith('.md') || f.endsWith('index.tsv'),'生成目录包含未识别文件 '+f)
      if (!entries.has(relative(rules,f).toLowerCase())) fs.unlinkSync(f)
    }
    for (const {name,text} of entries.values()) fs.writeFileSync(join(rules,name),text)
    fs.writeFileSync(join(kit,'manifest.tsv'),manifest())
  }
  for (const {name,text} of entries.values()) assert(fs.readFileSync(join(rules,name),'utf8')===text,'需要重新发布资料 '+name)
  assert(manifest()===fs.readFileSync(join(kit,'manifest.tsv'),'utf8'),'清单与运行文件不一致。请核对改动后执行 build。')
  console.log('发布校验通过，启用资料',entries.size-1,'条。')
}
