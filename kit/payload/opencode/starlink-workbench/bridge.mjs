// 由 OpenCode 加载。只用宿主内置的 Node 兼容接口，不需要外置运行时。
import { execFile } from "node:child_process"
import { homedir } from "node:os"
import { join, isAbsolute } from "node:path"

export function loadHome(directory, exec = execFile) {
  if (!directory || !isAbsolute(directory)) return Promise.resolve("")
  const base = join(process.env.XDG_CONFIG_HOME || join(homedir(), ".config"), "aih", "starlink")
  const win = process.platform === "win32"
  const file = win ? join(process.env.SystemRoot || "C:\\Windows", "System32", "WindowsPowerShell", "v1.0", "powershell.exe") : "/bin/sh"
  const args = win ? ["-NoProfile", "-NonInteractive", "-File", join(base, "starlink.ps1"), "home"] : [join(base, "starlink"), "home"]
  return new Promise((resolve) => {
    exec(file, args, {
      cwd: directory, shell: false, windowsHide: true, encoding: "utf8",
      timeout: 3500, killSignal: "SIGKILL", maxBuffer: 16 * 1024
    }, (err, out) => {
      if (err) return resolve("Starlink · 暂时无法读取任务    /starlink 我的任务")
      resolve(out.replace(/[\u0000-\u0009\u000b-\u001f\u007f-\u009f]/g, "").trim().slice(0, 800))
    })
  }).catch(() => "")
}
