/** @jsxImportSource @opentui/solid */
import { Panel } from "./Panel.tsx"

export default {
  id: "starlink.workbench",
  async tui(api: any) {
    if (!api?.slots?.register) return
    api.slots.register({
      order: 40,
      slots: { home_bottom: () => <Panel directory={api.state?.path?.directory || process.cwd()} /> },
    })
  },
}
