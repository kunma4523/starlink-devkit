/** @jsxImportSource @opentui/solid */
import { Plugin } from "@opencode/plugin/tui"
import { Panel } from "./Panel.tsx"

export default Plugin.define({
  id: "starlink.workbench.tui",
  setup(context) {
    context.ui.slot({
      append: "home.footer",
      render: () => <Panel directory={context.location?.directory ?? context.data.location.default()?.directory ?? process.cwd()} />,
    })
  },
})
