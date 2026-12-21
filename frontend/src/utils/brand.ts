import qLogoUrl from "~/assets/q-logo.svg"
import qMascotUrl from "~/assets/q-mascot.svg"

/** 内置的 Q 版液态玻璃站点图标（与 App 左上角图标一致，离线可用） */
export const Q_LOGO = qLogoUrl
/** 内置的 Q 版果冻小助手（无存储时的空状态插画） */
export const Q_MASCOT = qMascotUrl

/** 官方远端 logo 地址：未自定义过 logo 的站点会返回这些值，统一替换为内置图标 */
const REMOTE_LOGO_MARKS = ["res.oplist.org/logo", "cdn.oplist.org"]

/**
 * 解析 logo 设置（首行亮色、末行暗色）。
 * 当设置为空或仍是官方远端地址时，回退到内置的 Q 版图标，保证网页图标与左上角图标一致、且离线可见。
 */
export function brandLogo(raw: string | undefined | null, dark = false): string {
  const lines = (raw ?? "")
    .split("\n")
    .map((i) => i.trim())
    .filter(Boolean)
  const candidate = dark ? lines[lines.length - 1] : lines[0]
  if (!candidate) return Q_LOGO
  if (REMOTE_LOGO_MARKS.some((m) => candidate.includes(m))) return Q_LOGO
  return candidate
}