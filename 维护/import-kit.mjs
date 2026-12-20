// 仅在维护端对已审阅的上游快照运行。只导入指定数据，不执行上游代码。
import {readFileSync,writeFileSync} from "node:fs"
import {join,resolve,dirname} from "node:path"
import {fileURLToPath} from "node:url"
import {createHash} from "node:crypto"
const root=resolve(dirname(fileURLToPath(import.meta.url)),"..")
const target=join(root,"kit/payload/aih/starlink")
const [source,commit]=process.argv.slice(2)
if(!source || !/^[0-9a-f]{40}$/.test(commit))throw Error("请指定源码根和核实的完整提交号")
const hashes={}
function read(name) {
  const raw=readFileSync(join(source,name))
  hashes[name]=createHash("sha256").update(raw).digest("hex")
  return raw.toString("utf8")
}
const lic=read("LICENSE")
if(!lic.startsWith("MIT License"))throw Error("许可证已变化，请审核")
const ver=JSON.parse(read(".harness/manifest.json")).kit_version
const workflows=JSON.parse(read(".harness/workflows/index.json")).workflows
const roles=JSON.parse(read(".harness/roles/index.json")).roles
const policy={version:ver,commit,flows:{},roles:{}}
for (const key of ["quick","bugfix","complex","research"]) {
  const w=workflows[key], p=w.context_policy
  if(w.origin!=="builtin" || !p || !Array.isArray(p.required_evidence))throw Error("上游流程需核对 "+key)
  policy.flows[key]={title:w.title,strategy:p.strategy,reads:p.required_reads,defer:p.deferred_reads,
    topics:p.analysis_topics,evidence:p.required_evidence,escalate:p.escalate_if,review:w.subagent_policy.review_required}
}
for(const [id,r] of Object.entries(roles)){
  if (r.origin==="builtin") policy.roles[id]={title:r.title,description:r.description,topics:r.context_topics}
}
if(Object.keys(policy.roles).length!==9 || policy.flows.complex.review!==true)throw Error("上游复核规则有变化。")
const fmt=o=>JSON.stringify(o,null,2)+"\n"
writeFileSync(join(target,"policy.json"),fmt(policy))
writeFileSync(join(target,"ai-harness-kit.LICENSE"),lic)
writeFileSync(join(root,"扩展/工作流/来源.json"),fmt({repository:"https://github.com/HAOFUYANG/ai-harness-kit",commit,version:ver,sha256:hashes}))
console.log("已提取 4 类上下文规则、9 个角色索引，版本",ver)
