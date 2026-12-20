/** @jsxImportSource @opentui/solid */
import { createSignal, createEffect, onCleanup } from "solid-js"
import { loadHome } from "./bridge.mjs"

// 只在首页组件挂载时调用一次。切换项目或卸载后丢弃过时的异步响应。
export function Panel(props: { directory: string }) {
  const [content, setContent] = createSignal("")
  createEffect(() => {
    const directory = props.directory
    let active = true
    onCleanup(() => { active = false })
    setContent("")
    void loadHome(directory).then((data) => {
      if (active) setContent(data)
    }).catch(() => { if (active) setContent("") })
  })
  return <box flexDirection="column" flexShrink={1}><text>{content()}</text></box>
}
