import {
  Button,
  HStack,
  Input,
  Modal,
  ModalBody,
  ModalCloseButton,
  ModalContent,
  ModalFooter,
  ModalHeader,
  ModalOverlay,
  Text,
  VStack,
} from "@hope-ui/solid"
import { Show, createSignal, onCleanup } from "solid-js"
import { Portal } from "solid-js/web"
import { useRouter } from "~/hooks"
import { me, setMe } from "~/store"
import { UserMethods } from "~/types"
import { changeToken, notify, r } from "~/utils"
import {
  AVATAR_ACCEPT,
  avatarUrl,
  prepareAvatarFile,
  validateAvatarFile,
} from "~/utils/avatar"

const ROLE_LABEL = ["普通用户", "游客", "管理员", "root"]

/** 顶栏右上角小头像：点开可进入个人主页（改头像 / 改用户名 / 改密码），root 额外有控制台入口 */
export const UserMenu = () => {
  const { to } = useRouter()
  const [menuOpen, setMenuOpen] = createSignal(false)
  const [menuPos, setMenuPos] = createSignal<{ top: number; right: number }>({
    top: 0,
    right: 0,
  })
  let btnRef: HTMLButtonElement | undefined

  const toggleMenu = () => {
    if (menuOpen()) {
      setMenuOpen(false)
      return
    }
    const rect = btnRef?.getBoundingClientRect()
    if (rect) {
      setMenuPos({ top: rect.bottom + 6, right: window.innerWidth - rect.right })
    }
    setMenuOpen(true)
  }

  const onScrollOrResize = () => setMenuOpen(false)
  window.addEventListener("resize", onScrollOrResize)
  window.addEventListener("scroll", onScrollOrResize, true)
  onCleanup(() => {
    window.removeEventListener("resize", onScrollOrResize)
    window.removeEventListener("scroll", onScrollOrResize, true)
  })
  const [modalOpen, setModalOpen] = createSignal(false)
  const [avatarBust, setAvatarBust] = createSignal(0)
  const [avatarBroken, setAvatarBroken] = createSignal(false)

  const [avatarLoading, setAvatarLoading] = createSignal(false)
  const [username, setUsername] = createSignal("")
  const [oldPwd, setOldPwd] = createSignal("")
  const [newPwd, setNewPwd] = createSignal("")
  const [newPwd2, setNewPwd2] = createSignal("")
  const [savingName, setSavingName] = createSignal(false)
  const [savingPwd, setSavingPwd] = createSignal(false)

  const isGuest = () => !me().username || UserMethods.is_guest(me())
  const isRoot = () => UserMethods.is_root(me())
  const initial = () => (me().username || "?").slice(0, 1).toUpperCase()
  const hasAvatar = () => !!me().avatar && !avatarBroken()

  const openProfile = () => {
    setMenuOpen(false)
    setUsername(me().username || "")
    setOldPwd("")
    setNewPwd("")
    setNewPwd2("")
    setAvatarBroken(false)
    setAvatarBust((n) => n + 1)
    setModalOpen(true)
  }

  const logout = async () => {
    setMenuOpen(false)
    try {
      await r.get("/auth/logout")
    } catch (e) {}
    changeToken()
    to("/@login")
  }

  const uploadAvatar = async (e: Event & { currentTarget: HTMLInputElement }) => {
    const file = e.currentTarget.files?.[0]
    e.currentTarget.value = ""
    if (!file) return
    const err = validateAvatarFile(file)
    if (err) {
      notify.error(err)
      return
    }
    setAvatarLoading(true)
    const prepared = await prepareAvatarFile(file)
    const form = new FormData()
    form.append("file", prepared)
    const resp: any = await r.post("/me/avatar", form, {
      headers: { "Content-Type": "multipart/form-data" },
    })
    setAvatarLoading(false)
    if (resp?.code !== 200) {
      notify.error(resp?.message || "头像上传失败")
      return
    }
    setAvatarBroken(false)
    setMe({ ...me(), avatar: resp.data.avatar })
    setAvatarBust((n) => n + 1)
  }

  const saveUsername = async () => {
    if (savingName()) return
    const name = username().trim()
    if (!name || name === me().username) return
    setSavingName(true)
    const resp: any = await r.post("/me/profile", { username: name })
    setSavingName(false)
    if (resp?.code !== 200) {
      notify.error(resp?.message || "用户名修改失败")
      return
    }
    if (resp.data?.relogin) {
      changeToken()
      setModalOpen(false)
      notify.success("用户名已修改，请用新用户名重新登录")
      to(`/@login?redirect=${encodeURIComponent(location.pathname)}`)
    }
  }

  const savePassword = async () => {
    if (savingPwd()) return
    if (newPwd().length < 6 || newPwd().length > 64) {
      notify.error("新密码长度需为 6-64 位")
      return
    }
    if (newPwd() !== newPwd2()) {
      notify.error("两次输入的新密码不一致")
      return
    }
    if (!oldPwd()) {
      notify.error("请输入原密码")
      return
    }
    setSavingPwd(true)
    const resp: any = await r.post("/me/profile", {
      old_password: oldPwd(),
      new_password: newPwd(),
    })
    setSavingPwd(false)
    if (resp?.code !== 200) {
      notify.error(resp?.message || "密码修改失败")
      return
    }
    changeToken()
    setModalOpen(false)
    notify.success("密码已修改，请重新登录")
    to(`/@login?redirect=${encodeURIComponent(location.pathname)}`)
  }

  return (
    <div class="q-user-menu">
      <button
        type="button"
        ref={(el) => (btnRef = el)}
        class="q-avatar-btn"
        aria-label="个人主页"
        onClick={toggleMenu}
      >
        <Show
          when={hasAvatar()}
          fallback={<span class="q-avatar-fallback">{initial()}</span>}
        >
          <img
            src={avatarUrl(me().id, me().avatar, avatarBust())}
            alt="头像"
            onError={() => setAvatarBroken(true)}
          />
        </Show>
      </button>
      <Portal>
        <Show when={menuOpen()}>
          <div class="q-dropdown-mask" onClick={() => setMenuOpen(false)} />
          <div
            class="q-user-dropdown"
            style={{
              top: `${menuPos().top}px`,
              right: `${menuPos().right}px`,
            }}
          >
            <div class="q-user-dropdown-name">
              {me().username}
              <span class="q-role-chip">{ROLE_LABEL[me().role] || ""}</span>
            </div>
            <button type="button" onClick={openProfile}>
              个人主页
            </button>
            <Show when={isRoot()}>
              <button
                type="button"
                onClick={() => {
                  setMenuOpen(false)
                  to("/@root")
                }}
              >
                Root 控制台
              </button>
            </Show>
            <button type="button" onClick={logout}>
              退出登录
            </button>
          </div>
        </Show>
      </Portal>

      <Modal opened={modalOpen()} onClose={() => setModalOpen(false)} scrollBehavior="inside">
        <ModalOverlay />
        <ModalContent>
          <ModalCloseButton />
          <ModalHeader>个人主页</ModalHeader>
          <ModalBody>
            <VStack class="q-profile" spacing="$4" alignItems="stretch">
              <div class="q-profile-avatar-row">
                <div class="q-avatar-lg">
                  <Show
                    when={hasAvatar()}
                    fallback={<span>{initial()}</span>}
                  >
                    <img
                      src={avatarUrl(me().id, me().avatar, avatarBust())}
                      alt="头像"
                      onError={() => setAvatarBroken(true)}
                    />
                  </Show>
                </div>
                <div class="q-profile-avatar-actions">
                  <label class="q-btn q-btn-primary">
                    {avatarLoading() ? "上传中…" : "更换头像"}
                    <input
                      type="file"
                      accept={AVATAR_ACCEPT}
                      hidden
                      disabled={avatarLoading()}
                      onChange={uploadAvatar}
                    />
                  </label>
                  <Text fontSize="$xs" color="$neutral10">
                    支持 JPG / PNG / WebP / GIF / BMP / AVIF / HEIC，最大 10MB，上传会自动压缩
                  </Text>
                </div>
              </div>

              <div class="q-field">
                <label>用户名</label>
                <HStack spacing="$2">
                  <Input
                    value={username()}
                    disabled={isRoot()}
                    onInput={(e) => setUsername(e.currentTarget.value)}
                  />
                  <Button
                    loading={savingName()}
                    disabled={isRoot() || username().trim() === me().username}
                    onClick={saveUsername}
                  >
                    保存
                  </Button>
                </HStack>
                <Show when={isRoot()}>
                  <Text fontSize="$xs" color="$neutral10">
                    root 账户用户名不可修改
                  </Text>
                </Show>
                <Text fontSize="$xs" color="$neutral10">
                  3-32 位字母、数字或下划线，修改后需重新登录
                </Text>
              </div>

              <div class="q-field">
                <label>修改密码</label>
                <Input
                  type="password"
                  autocomplete="current-password"
                  placeholder="原密码"
                  value={oldPwd()}
                  onInput={(e) => setOldPwd(e.currentTarget.value)}
                />
                <Input
                  type="password"
                  autocomplete="new-password"
                  placeholder="新密码（6-64 位）"
                  value={newPwd()}
                  onInput={(e) => setNewPwd(e.currentTarget.value)}
                />
                <Input
                  type="password"
                  autocomplete="new-password"
                  placeholder="确认新密码"
                  value={newPwd2()}
                  onInput={(e) => setNewPwd2(e.currentTarget.value)}
                />
                <Button loading={savingPwd()} onClick={savePassword}>
                  修改密码
                </Button>
                <Text fontSize="$xs" color="$neutral10">
                  只能修改当前登录账号自己的密码，修改后需重新登录
                </Text>
              </div>
            </VStack>
          </ModalBody>
          <ModalFooter>
            <Button colorScheme="neutral" onClick={() => setModalOpen(false)}>
              关闭
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </div>
  )
}
