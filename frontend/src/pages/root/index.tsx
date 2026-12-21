import { For, Show, createSignal, onMount } from "solid-js"
import { useRouter } from "~/hooks"
import { me } from "~/store"
import { UserMethods } from "~/types"
import { changeToken, notify, r } from "~/utils"
import {
  AVATAR_ACCEPT,
  avatarUrl,
  prepareAvatarFile,
  validateAvatarFile,
} from "~/utils/avatar"

type Account = {
  id: number
  username: string
  role: number
  disabled: boolean
  avatar?: string
  permission: number
  last_login_ip?: string
}
type AuditLog = {
  id: number
  created_at: string
  user_id: number
  username: string
  role: number
  ip: string
  action: string
  detail: string
  person: string
  purpose: string
  result: string
}
type Ban = {
  id: number
  ip: string
  reason: string
  created_by: string
  created_at: string
}

const ROLE_LABEL: Record<number, string> = {
  0: "普通用户",
  1: "游客",
  2: "管理员",
  3: "root",
}
const ROLE_CLASS: Record<number, string> = {
  0: "user",
  1: "guest",
  2: "admin",
  3: "root",
}
const fmtTime = (s: string) => {
  if (!s) return ""
  const d = new Date(s)
  if (isNaN(d.getTime())) return s.replace("T", " ").slice(0, 19)
  const p = (n: number) => String(n).padStart(2, "0")
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`
}

const RootConsole = () => {
  const { to } = useRouter()
  const [tab, setTab] = createSignal<"accounts" | "logins" | "access" | "bans">("accounts")
  const [users, setUsers] = createSignal<Account[]>([])
  const [bans, setBans] = createSignal<Ban[]>([])
  const [logs, setLogs] = createSignal<AuditLog[]>([])
  const [total, setTotal] = createSignal(0)
  const [page, setPage] = createSignal(1)
  const [logLoading, setLogLoading] = createSignal(false)
  const [avatarBust, setAvatarBust] = createSignal(0)
  const [avatarBroken, setAvatarBroken] = createSignal<Record<number, boolean>>({})

  const [newName, setNewName] = createSignal("")
  const [newPwd, setNewPwd] = createSignal("")
  const [creating, setCreating] = createSignal(false)
  const [pwdEdits, setPwdEdits] = createSignal<Record<number, string>>({})
  const [confirmDel, setConfirmDel] = createSignal<number | null>(null)
  const [openRows, setOpenRows] = createSignal<Record<number, boolean>>({})
  const toggleRow = (id: number) => setOpenRows((o) => ({ ...o, [id]: !o[id] }))

  const [fUser, setFUser] = createSignal("")
  const [fIP, setFIP] = createSignal("")
  const [fKeyword, setFKeyword] = createSignal("")

  const [banIP, setBanIP] = createSignal("")
  const [banReason, setBanReason] = createSignal("")

  const PER = 20

  const loadUsers = async () => {
    const resp: any = await r.get("/root/users")
    if (resp?.code === 200) setUsers(resp.data || [])
    else notify.error(resp?.message || "加载账户失败")
  }
  const loadBans = async () => {
    const resp: any = await r.get("/root/bans")
    if (resp?.code === 200) setBans(resp.data || [])
    else notify.error(resp?.message || "加载封禁列表失败")
  }
  const loadLogs = async (p = page()) => {
    setLogLoading(true)
    const category = tab() === "logins" ? "login" : "access"
    const qs = new URLSearchParams({
      category,
      page: String(p),
      per_page: String(PER),
      username: fUser().trim(),
      ip: fIP().trim(),
      keyword: fKeyword().trim(),
    })
    const resp: any = await r.get(`/root/audit?${qs.toString()}`)
    setLogLoading(false)
    if (resp?.code === 200) {
      setLogs(resp.data.content || [])
      setTotal(resp.data.total || 0)
      setPage(p)
    } else {
      notify.error(resp?.message || "加载日志失败")
    }
  }
  const bannedIPs = () => new Set(bans().map((b) => b.ip))
  const isIPBanned = (ip?: string) => !!ip && bannedIPs().has(ip)

  const banUserIP = async (u: Account) => {
    const ip = (u.last_login_ip || "").trim()
    if (!ip) {
      notify.error("该账户还没有登录 IP 记录，无法直接封禁")
      return
    }
    const resp: any = await r.post("/root/bans/add", {
      ip,
      reason: `封禁账户 ${u.username}`,
    })
    if (resp?.code !== 200) {
      notify.error(resp?.message || "封禁失败")
      return
    }
    notify.success(`已封禁 ${u.username} 的 IP：${ip}`)
    loadBans()
  }

  const switchTab = (t: "accounts" | "logins" | "access" | "bans") => {
    setTab(t)
    if (t === "accounts") {
      loadUsers()
      loadBans()
    } else if (t === "bans") loadBans()
    else loadLogs(1)
  }

  onMount(() => {
    if (UserMethods.is_root(me())) {
      loadUsers()
      loadBans()
    }
  })

  const createAdmin = async () => {
    if (creating()) return
    const n = newName().trim()
    if (!/^[A-Za-z0-9_]{3,32}$/.test(n)) {
      notify.error("用户名需为 3-32 位字母、数字或下划线")
      return
    }
    if (newPwd().length < 6 || newPwd().length > 64) {
      notify.error("密码长度需为 6-64 位")
      return
    }
    setCreating(true)
    const resp: any = await r.post("/root/user/create", { username: n, password: newPwd() })
    setCreating(false)
    if (resp?.code !== 200) {
      notify.error(resp?.message || "创建失败")
      return
    }
    setNewName("")
    setNewPwd("")
    notify.success(`管理员 ${n} 创建成功`)
    loadUsers()
  }

  const uploadAvatar = async (id: number, e: Event & { currentTarget: HTMLInputElement }) => {
    const file = e.currentTarget.files?.[0]
    e.currentTarget.value = ""
    if (!file) return
    const err = validateAvatarFile(file)
    if (err) {
      notify.error(err)
      return
    }
    const prepared = await prepareAvatarFile(file)
    const form = new FormData()
    form.append("user_id", String(id))
    form.append("file", prepared)
    const resp: any = await r.post("/root/user/avatar", form, {
      headers: { "Content-Type": "multipart/form-data" },
    })
    if (resp?.code !== 200) {
      notify.error(resp?.message || "头像上传失败")
      return
    }
    setAvatarBroken((o) => ({ ...o, [id]: false }))
    setAvatarBust((n) => n + 1)
    loadUsers()
  }

  const resetPwd = async (u: Account) => {
    const p = (pwdEdits()[u.id] || "").trim()
    if (p.length < 6 || p.length > 64) {
      notify.error("新密码长度需为 6-64 位")
      return
    }
    const resp: any = await r.post("/root/user/update", { id: u.id, password: p })
    if (resp?.code !== 200) {
      notify.error(resp?.message || "重置密码失败")
      return
    }
    setPwdEdits((o) => ({ ...o, [u.id]: "" }))
    notify.success(`已重置 ${u.username} 的密码`)
  }

  const toggleDisabled = async (u: Account) => {
    const resp: any = await r.post("/root/user/update", { id: u.id, disabled: !u.disabled })
    if (resp?.code !== 200) {
      notify.error(resp?.message || "操作失败")
      return
    }
    loadUsers()
  }

  const deleteUser = async (u: Account) => {
    if (confirmDel() !== u.id) {
      setConfirmDel(u.id)
      return
    }
    const resp: any = await r.post("/root/user/delete", { id: u.id })
    setConfirmDel(null)
    if (resp?.code !== 200) {
      notify.error(resp?.message || "删除失败")
      return
    }
    loadUsers()
  }

  const addBan = async () => {
    const ip = banIP().trim()
    if (!ip) {
      notify.error("请输入要封禁的公网 IP")
      return
    }
    const resp: any = await r.post("/root/bans/add", { ip, reason: banReason().trim() })
    if (resp?.code !== 200) {
      notify.error(resp?.message || "封禁失败")
      return
    }
    setBanIP("")
    setBanReason("")
    loadBans()
  }

  const removeBan = async (b: Ban) => {
    const resp: any = await r.post("/root/bans/delete", { id: b.id })
    if (resp?.code !== 200) {
      notify.error(resp?.message || "解封失败")
      return
    }
    loadBans()
  }

  const logout = async () => {
    try {
      await r.get("/auth/logout")
    } catch (e) {}
    changeToken()
    to("/@login")
  }

  const totalPages = () => Math.max(1, Math.ceil(total() / PER))

  return (
    <Show
      when={UserMethods.is_root(me())}
      fallback={
        <div className="q-root-page">
          <div className="q-root-card">
            <h2>无权访问</h2>
            <p>仅 root 账户可以打开 Root 控制台。</p>
            <button className="q-btn q-btn-primary" onClick={() => to("/")}>
              返回首页
            </button>
          </div>
        </div>
      }
    >
      <div className="q-root-page">
        <div className="q-root-head">
          <div>
            <div className="q-root-title">Root 控制台</div>
            <div className="q-root-sub">当前账户：{me().username}（最高权限）</div>
          </div>
          <div className="q-root-head-actions">
            <button className="q-btn" onClick={() => to("/")}>
              返回首页
            </button>
            <button className="q-btn" onClick={logout}>
              退出登录
            </button>
          </div>
        </div>

        <div className="q-root-tabs">
          <button className={tab() === "accounts" ? "active" : ""} onClick={() => switchTab("accounts")}>
            账户管理
          </button>
          <button className={tab() === "logins" ? "active" : ""} onClick={() => switchTab("logins")}>
            登录声明记录
          </button>
          <button className={tab() === "access" ? "active" : ""} onClick={() => switchTab("access")}>
            访问记录
          </button>
          <button className={tab() === "bans" ? "active" : ""} onClick={() => switchTab("bans")}>
            封禁名单
          </button>
        </div>

        <Show when={tab() === "accounts"}>
          <div className="q-root-card">
            <h3>新建管理员账户</h3>
            <div className="q-root-form-row">
              <input
                placeholder="管理员用户名（3-32 位字母/数字/下划线）"
                value={newName()}
                onInput={(e) => setNewName(e.currentTarget.value)}
              />
              <input
                type="password"
                placeholder="初始密码（6-64 位）"
                value={newPwd()}
                onInput={(e) => setNewPwd(e.currentTarget.value)}
              />
              <button className="q-btn q-btn-primary" disabled={creating()} onClick={createAdmin}>
                {creating() ? "创建中…" : "创建管理员"}
              </button>
            </div>
            <p className="q-root-hint">
              管理员拥有除 Root 控制台以外的全部后台权限；root 账户不可被删除、不可被禁用。点账户右侧箭头可展开重置密码、禁用、删除或封禁该账户的 IP（封禁后可在「封禁名单」里解封），普通用户也可在此重置密码。头像支持 JPG / PNG / WebP / GIF / BMP / AVIF / HEIC，最大 10MB，上传会自动压缩。
            </p>
            <div className="q-root-list">
              <For each={users()}>
                {(u) => (
                  <div className="q-root-account">
                    <div className="q-root-account-main">
                      <div className="q-avatar-md">
                        <Show
                          when={!!u.avatar && !avatarBroken()[u.id]}
                          fallback={<span>{(u.username || "?").slice(0, 1).toUpperCase()}</span>}
                        >
                          <img
                            src={avatarUrl(u.id, u.avatar, avatarBust())}
                            alt="头像"
                            onError={() => setAvatarBroken((o) => ({ ...o, [u.id]: true }))}
                          />
                        </Show>
                      </div>
                      <div className="q-root-account-info">
                        <div className="q-root-account-name">
                          {u.username}
                          <span className={`q-role-chip ${ROLE_CLASS[u.role] || ""}`}>
                            {ROLE_LABEL[u.role] || u.role}
                          </span>
                          <Show when={u.disabled}>
                            <span className="q-role-chip disabled">已禁用</span>
                          </Show>
                          <Show when={isIPBanned(u.last_login_ip)}>
                            <span className="q-role-chip disabled">IP 已封禁</span>
                          </Show>
                        </div>
                        <div className="q-root-account-id">ID {u.id}</div>
                        <div className="q-root-account-ip">IP {u.last_login_ip || "—"}</div>
                      </div>
                      <label className="q-btn q-btn-sm">
                        换头像
                        <input
                          type="file"
                          accept={AVATAR_ACCEPT}
                          hidden
                          onChange={(e) => uploadAvatar(u.id, e)}
                        />
                      </label>
                      <button
                        type="button"
                        className="q-row-chevron"
                        aria-label="展开或折叠"
                        onClick={() => toggleRow(u.id)}
                      >
                        {openRows()[u.id] ? "▾" : "▸"}
                      </button>
                    </div>
                    <Show when={openRows()[u.id]}>
                      <div className="q-root-account-ops">
                        <Show when={u.role === 1}>
                          <p className="q-root-hint">游客账户不可修改密码、禁用或删除。</p>
                        </Show>
                        <Show when={u.role === 3}>
                          <p className="q-root-hint">root 账户受保护，不可在此修改。</p>
                        </Show>
                        <Show when={u.role !== 1 && u.role !== 3}>
                          <input
                            type="password"
                            placeholder="输入新密码（6-64 位）"
                            value={pwdEdits()[u.id] || ""}
                            onInput={(e) =>
                              setPwdEdits((o) => ({ ...o, [u.id]: e.currentTarget.value }))
                            }
                          />
                          <button className="q-btn q-btn-sm" onClick={() => resetPwd(u)}>
                            重置密码
                          </button>
                          <button className="q-btn q-btn-sm" onClick={() => toggleDisabled(u)}>
                            {u.disabled ? "启用" : "禁用"}
                          </button>
                          <button
                            className="q-btn q-btn-sm q-btn-danger"
                            onClick={() => deleteUser(u)}
                          >
                            {confirmDel() === u.id ? "再点一次确认删除" : "删除"}
                          </button>
                          <button
                            className="q-btn q-btn-sm q-btn-danger"
                            disabled={!u.last_login_ip || isIPBanned(u.last_login_ip)}
                            onClick={() => banUserIP(u)}
                          >
                            {isIPBanned(u.last_login_ip) ? "IP 已封禁" : "封禁"}
                          </button>
                        </Show>
                      </div>
                    </Show>
                  </div>
                )}
              </For>
            </div>
          </div>
        </Show>

        <Show when={tab() === "logins"}>
          <div className="q-root-card">
            <h3>root 登录声明记录</h3>
            <p className="q-root-hint readonly">只追加的不可删除日志：记录每次 root 登录填写的登录人员、用途、IP 与结果。</p>
            <div className="q-root-form-row">
              <input placeholder="按 IP 筛选" value={fIP()} onInput={(e) => setFIP(e.currentTarget.value)} />
              <input placeholder="关键词（人员/用途/结果）" value={fKeyword()} onInput={(e) => setFKeyword(e.currentTarget.value)} />
              <button className="q-btn" onClick={() => loadLogs(1)}>
                查询
              </button>
            </div>
            <Show when={logLoading()}>
              <p className="q-root-hint">加载中…</p>
            </Show>
            <div className="q-root-logs">
              <For each={logs()} fallback={<p className="q-root-hint">暂无记录</p>}>
                {(l) => (
                  <div className="q-root-log">
                    <div className="q-root-log-top">
                      <span className="q-root-log-time">{fmtTime(l.created_at)}</span>
                      <span className={`q-role-chip ${l.result === "成功" ? "ok" : "disabled"}`}>{l.result}</span>
                    </div>
                    <div className="q-root-log-row">
                      <b>登录人员：</b>
                      {l.person || "（未填写）"}
                    </div>
                    <div className="q-root-log-row">
                      <b>用途：</b>
                      {l.purpose || "（未填写）"}
                    </div>
                    <div className="q-root-log-row">
                      <b>账户 / IP：</b>
                      {l.username} · {l.ip}
                    </div>
                  </div>
                )}
              </For>
            </div>
            <Pager page={page()} totalPages={totalPages()} onChange={loadLogs} />
          </div>
        </Show>

        <Show when={tab() === "access"}>
          <div className="q-root-card">
            <h3>文件访问记录</h3>
            <p className="q-root-hint readonly">只追加的不可删除日志：记录哪个账户或游客、从哪个 IP 浏览了哪些目录、查看了什么文件、下载了什么文件。</p>
            <div className="q-root-form-row">
              <input placeholder="账户名（游客填 guest）" value={fUser()} onInput={(e) => setFUser(e.currentTarget.value)} />
              <input placeholder="IP" value={fIP()} onInput={(e) => setFIP(e.currentTarget.value)} />
              <input placeholder="文件名 / 路径关键词" value={fKeyword()} onInput={(e) => setFKeyword(e.currentTarget.value)} />
              <button className="q-btn q-btn-primary" onClick={() => loadLogs(1)}>
                查询
              </button>
            </div>
            <Show when={logLoading()}>
              <p className="q-root-hint">加载中…</p>
            </Show>
            <div className="q-root-logs">
              <For each={logs()} fallback={<p className="q-root-hint">暂无记录</p>}>
                {(l) => (
                  <div className="q-root-log">
                    <div className="q-root-log-top">
                      <span className="q-root-log-time">{fmtTime(l.created_at)}</span>
                      <span className="q-root-log-action">
                        {l.action} · {ROLE_LABEL[l.role] || l.username}
                      </span>
                    </div>
                    <div className="q-root-log-row">
                      <b>账户：</b>
                      {l.username === "guest" || l.role === 1 ? "游客 (guest)" : l.username}
                    </div>
                    <div className="q-root-log-row">
                      <b>IP：</b>
                      {l.ip}
                    </div>
                    <div className="q-root-log-row q-root-log-detail">
                      <b>{l.action === "下载" || l.action === "下载(分享)" ? "下载：" : "路径："}</b>
                      {l.detail}
                    </div>
                  </div>
                )}
              </For>
            </div>
            <Pager page={page()} totalPages={totalPages()} onChange={loadLogs} />
          </div>
        </Show>

        <Show when={tab() === "bans"}>
          <div className="q-root-card">
            <h3>封禁公网 IP / 封禁名单</h3>
            <div className="q-root-form-row">
              <input placeholder="要封禁的公网 IP，例如 1.2.3.4" value={banIP()} onInput={(e) => setBanIP(e.currentTarget.value)} />
              <input placeholder="封禁原因（可选）" value={banReason()} onInput={(e) => setBanReason(e.currentTarget.value)} />
              <button className="q-btn q-btn-danger" onClick={addBan}>
                封禁
              </button>
            </div>
            <p className="q-root-hint">被封禁的 IP 打开网页和调用接口都会被拒绝（显示 403）。root 已登录的会话不受影响，要解封就在下方封禁名单里点对应那行的“解封”。</p>
            <div className="q-root-logs">
              <For each={bans()} fallback={<p className="q-root-hint">暂无封禁记录</p>}>
                {(b) => (
                  <div className="q-root-log q-root-ban">
                    <div>
                      <div className="q-root-ban-ip">{b.ip}</div>
                      <div className="q-root-hint">
                        {b.reason || "无原因"} · {b.created_by} · {fmtTime(b.created_at)}
                      </div>
                    </div>
                    <button className="q-btn q-btn-sm" onClick={() => removeBan(b)}>
                      解封
                    </button>
                  </div>
                )}
              </For>
            </div>
          </div>
        </Show>
      </div>
    </Show>
  )
}

const Pager = (props: { page: number; totalPages: number; onChange: (p: number) => void }) => (
  <div className="q-root-pager">
    <button className="q-btn q-btn-sm" disabled={props.page <= 1} onClick={() => props.onChange(props.page - 1)}>
      上一页
    </button>
    <span>
      第 {props.page} / {props.totalPages} 页
    </span>
    <button
      className="q-btn q-btn-sm"
      disabled={props.page >= props.totalPages}
      onClick={() => props.onChange(props.page + 1)}
    >
      下一页
    </button>
  </div>
)

export default RootConsole
