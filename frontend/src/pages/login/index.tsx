import {
  Image,
  Flex,
  Heading,
  Text,
  Input,
  Button,
  useColorModeValue,
  HStack,
  VStack,
  Checkbox,
  Icon,
} from "@hope-ui/solid"
import { createMemo, createSignal, Show, onMount, onCleanup } from "solid-js"
import { SwitchColorMode, SwitchLanguageWhite } from "~/components"
import { useFetch, useLoading, useT, useTitle, useRouter } from "~/hooks"
import {
  changeToken,
  r,
  notify,
  handleRespWithoutAuthAndNotify,
  base_path,
  handleResp,
  hashPwd,
} from "~/utils"
import { PResp, Resp } from "~/types"
import { createStorageSignal } from "@solid-primitives/storage"
import { getSetting, getSettingBool } from "~/store"
import { brandLogo } from "~/utils/brand"
import { SSOLogin } from "./SSOLogin"
import { IoFingerPrint } from "solid-icons/io"
const supported = () =>
  !!globalThis.PublicKeyCredential?.parseRequestOptionsFromJSON

const Login = () => {
  const logo = useColorModeValue(
    brandLogo(getSetting("logo")),
    brandLogo(getSetting("logo"), true),
  )
  const t = useT()
  const title = createMemo(() => {
    return `${t("login.login_to")} ${getSetting("site_title")}`
  })
  useTitle(title)
  const bgColor = useColorModeValue("white", "$neutral1")
  const [username, setUsername] = createSignal(
    localStorage.getItem("username") || "",
  )
  const [password, setPassword] = createSignal("")
  // root 账户登录必须声明“登录人员 + 本次用途”
  const [loginPerson, setLoginPerson] = createSignal("")
  const [loginPurpose, setLoginPurpose] = createSignal("")
  const isRootLogin = () => username().trim().toLowerCase() === "root"
  const [opt, setOpt] = createSignal("")
  const [useauthn, setuseauthn] = createSignal(false)
  // 7 天内免密登录（默认开启）：后端写 7 天 HttpOnly Cookie，重开浏览器/App 免密进入
  const [remember, setRemember] = createStorageSignal("remember-7d", "true")
  const [useLdap, setUseLdap] = createSignal(false)
  // 人机验证（登录 / 注册 / 游客访问都必须先通过）
  const [captchaId, setCaptchaId] = createSignal("")
  const [captchaImg, setCaptchaImg] = createSignal("")
  const [captchaCode, setCaptchaCode] = createSignal("")
  const [captchaLoading, setCaptchaLoading] = createSignal(false)
  // 注册模式
  const [registering, setRegistering] = createSignal(false)
  const [regUsername, setRegUsername] = createSignal("")
  const [regPassword, setRegPassword] = createSignal("")
  const [regPassword2, setRegPassword2] = createSignal("")
  const [regLoading, setRegLoading] = createSignal(false)
  const [guestLoading, setGuestLoading] = createSignal(false)

  const loadCaptcha = async () => {
    if (captchaLoading()) return
    setCaptchaLoading(true)
    setCaptchaCode("")
    try {
      const resp = await r.get("/auth/captcha")
      handleRespWithoutAuthAndNotify(
        resp,
        (data: { captcha_id: string; image: string }) => {
          setCaptchaId(data.captcha_id)
          setCaptchaImg(data.image)
        },
        (msg) => notify.error(msg),
      )
    } catch (e: any) {
      notify.error(e?.message || "验证码加载失败")
    } finally {
      setCaptchaLoading(false)
    }
  }
  const [loading, data] = useLoading(
    async (): Promise<Resp<{ token: string }>> => {
      if (useLdap()) {
        return r.post("/auth/login/ldap", {
          username: username(),
          password: password(),
          otp_code: opt(),
          captcha_id: captchaId(),
          captcha_code: captchaCode(),
        })
      } else {
        return r.post("/auth/login/hash", {
          username: username(),
          password: hashPwd(password()),
          otp_code: opt(),
          remember: isRootLogin() ? false : remember() === "true",
          captcha_id: captchaId(),
          captcha_code: captchaCode(),
          login_person: loginPerson().trim(),
          login_purpose: loginPurpose().trim(),
        })
      }
    },
  )
  const [, postauthnlogin] = useFetch(
    (
      session: string,
      credentials: PublicKeyCredential,
      username: string,
      signal: AbortSignal | undefined,
    ): Promise<Resp<{ token: string }>> =>
      r.post(
        "/authn/webauthn_finish_login?username=" + username,
        JSON.stringify(credentials.toJSON()),
        {
          headers: {
            session: session,
          },
          signal,
        },
      ),
  )
  interface WebAuthnTemp {
    session: string
    options: { publicKey: PublicKeyCredentialRequestOptionsJSON }
  }
  const [, getauthntemp] = useFetch(
    (username, signal: AbortSignal | undefined): PResp<WebAuthnTemp> =>
      r.get("/authn/webauthn_begin_login?username=" + username, {
        signal,
      }),
  )
  const { searchParams, to } = useRouter()
  const isAuthnConditionalAvailable = async (): Promise<boolean> => {
    if (
      PublicKeyCredential &&
      "isConditionalMediationAvailable" in PublicKeyCredential
    ) {
      return await PublicKeyCredential.isConditionalMediationAvailable()
    } else {
      return false
    }
  }
  const AuthnSignEnabled = getSettingBool("webauthn_login_enabled")
  const AuthnSwitch = async () => {
    setuseauthn(!useauthn())
  }
  let AuthnSignal: AbortController | null = null
  const AuthnLogin = async (conditional?: boolean) => {
    if (!supported()) {
      if (!conditional) {
        notify.error(t("users.webauthn_not_supported"))
      }
      return
    }
    if (conditional && !(await isAuthnConditionalAvailable())) {
      return
    }
    AuthnSignal?.abort()
    const controller = new AbortController()
    AuthnSignal = controller
    if (!conditional && !captchaCode().trim()) {
      notify.error(t("login.captcha-tips"))
      return
    }
    const username_login: string = conditional ? "" : username()
    if (!conditional && remember() === "true") {
      localStorage.setItem("username", username())
    } else {
      localStorage.removeItem("username")
    }
    const resp = await getauthntemp(
      username_login +
        (conditional
          ? ""
          : "&captcha_id=" +
            encodeURIComponent(captchaId()) +
            "&captcha_code=" +
            encodeURIComponent(captchaCode())),
      controller.signal,
    )
    if (resp?.code !== 200 && !conditional) loadCaptcha()
    handleResp(resp, async (data) => {
      try {
        const requestOptions: CredentialRequestOptions = {
          publicKey: PublicKeyCredential.parseRequestOptionsFromJSON(
            data.options.publicKey,
          ),
          signal: controller.signal,
        }
        if (conditional) {
          requestOptions.mediation = "conditional"
        }
        const credentials = (await navigator.credentials.get(
          requestOptions,
        )) as PublicKeyCredential
        const resp = await postauthnlogin(
          data.session,
          credentials,
          username_login,
          controller.signal,
        )
        handleRespWithoutAuthAndNotify(
          resp,
          (data) => {
            notify.success(t("login.success"))
            changeToken(data.token)
            to(
              decodeURIComponent(searchParams.redirect || base_path || "/"),
              true,
            )
          },
          (msg) => {
            notify.error(msg)
          },
        )
      } catch (error: unknown) {
        if (error instanceof Error && error.name != "AbortError")
          notify.error(error.message)
      }
    })
  }
  const AuthnCleanUpHandler = () => AuthnSignal?.abort()
  // 进入登录页先加载验证码
  onMount(() => {
    loadCaptcha()
  })
  // 已有有效登录态（本地 token 或 7 天免密 Cookie）时，访问登录页直接回首页/目标页
  onMount(async () => {
    const resp = await r.get("/me")
    if (
      resp?.code === 200 &&
      resp?.data?.username &&
      resp.data.username !== "guest"
    ) {
      to(decodeURIComponent(searchParams.redirect || base_path || "/"), true)
    }
  })
  onMount(() => {
    if (AuthnSignEnabled) {
      window.addEventListener("beforeunload", AuthnCleanUpHandler)
      AuthnLogin(true)
    }
  })
  onCleanup(() => {
    AuthnSignal?.abort()
    window.removeEventListener("beforeunload", AuthnCleanUpHandler)
  })

  const Login = async () => {
    if (loading()) return
    if (!useauthn() && !captchaCode().trim()) {
      notify.error(t("login.captcha-tips"))
      return
    }

    if (!useauthn() && isRootLogin()) {
      if (!loginPerson().trim() || !loginPurpose().trim()) {
        notify.error("root 登录必须填写登录人员和本次用途")
        return
      }
      if (loginPerson().trim().length > 64 || loginPurpose().trim().length > 300) {
        notify.error("登录人员最多 64 字，用途最多 300 字")
        return
      }
    }

    if (!useauthn()) {
      if (remember() === "true") {
        localStorage.setItem("username", username())
      } else {
        localStorage.removeItem("username")
      }
      // 旧版把密码明文存在 localStorage，这里顺手清掉
      localStorage.removeItem("password")
      const resp = await data()
      handleRespWithoutAuthAndNotify(
        resp,
        (data) => {
          notify.success(t("login.success"))
          changeToken(data.token)
          to(
            decodeURIComponent(searchParams.redirect || base_path || "/"),
            true,
          )
        },
        (msg, code) => {
          loadCaptcha()
          if (!needOpt() && code === 402) {
            setNeedOpt(true)
          } else {
            notify.error(msg)
          }
        },
      )
    } else {
      await AuthnLogin()
    }
  }
  const afterAuth = (token: string) => {
    changeToken(token)
    to(decodeURIComponent(searchParams.redirect || base_path || "/"), true)
  }

  const GuestLogin = async () => {
    if (guestLoading()) return
    if (!captchaCode().trim()) {
      notify.error(t("login.captcha-tips"))
      return
    }
    setGuestLoading(true)
    const resp = await r.post("/auth/guest", {
      captcha_id: captchaId(),
      captcha_code: captchaCode(),
      remember: remember() === "true",
    })
    setGuestLoading(false)
    handleRespWithoutAuthAndNotify(
      resp,
      (data: { token: string }) => {
        afterAuth(data.token)
      },
      () => {
        loadCaptcha()
      },
    )
  }

  const Register = async () => {
    if (regLoading()) return
    const u = regUsername().trim()
    if (!u || !regPassword()) {
      notify.error(t("login.register-tips"))
      return
    }
    if (regPassword() !== regPassword2()) {
      notify.error(t("login.password-not-match"))
      return
    }
    if (!captchaCode().trim()) {
      notify.error(t("login.captcha-tips"))
      return
    }
    setRegLoading(true)
    const resp = await r.post("/auth/register", {
      username: u,
      password: regPassword(),
      captcha_id: captchaId(),
      captcha_code: captchaCode(),
    })
    setRegLoading(false)
    handleRespWithoutAuthAndNotify(
      resp,
      (data: { token: string }) => {
        notify.success(t("login.register-success"))
        afterAuth(data.token)
      },
      () => {
        loadCaptcha()
      },
    )
  }

  const [needOpt, setNeedOpt] = createSignal(false)
  const ldapLoginEnabled = getSettingBool("ldap_login_enabled")
  const ldapLoginTips = getSetting("ldap_login_tips")
  if (ldapLoginEnabled) {
    setUseLdap(true)
  }

  return (
    <div class="q-login-page">
      <VStack
        class="q-login-card"
        rounded="$xl"
        p="24px"
        spacing="$4"
      >
        <Show when={!registering()} fallback={
          <>
        <Flex alignItems="center" justifyContent="space-around">
          <Image mr="$2" boxSize="$12" src={logo()} />
          <Heading color="$info9" fontSize="$2xl">
            {t("login.register")}
          </Heading>
        </Flex>
        <Input
          name="reg-username"
          autocomplete="username"
          placeholder={t("login.username-tips")}
          value={regUsername()}
          onInput={(e) => setRegUsername(e.currentTarget.value)}
        />
        <Input
          name="reg-password"
          type="password"
          autocomplete="new-password"
          placeholder={t("login.password-tips")}
          value={regPassword()}
          onInput={(e) => setRegPassword(e.currentTarget.value)}
        />
        <Input
          name="reg-password2"
          type="password"
          autocomplete="new-password"
          placeholder={t("login.confirm-password-tips")}
          value={regPassword2()}
          onInput={(e) => setRegPassword2(e.currentTarget.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter") Register()
          }}
        />
        <div class="q-captcha-row">
          <div>
            <Input
              w="$full"
              name="captcha"
              autocomplete="off"
              placeholder={t("login.captcha-tips")}
              value={captchaCode()}
              onInput={(e) => setCaptchaCode(e.currentTarget.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter") Register()
              }}
            />
          </div>
          <img
            class="q-captcha-img"
            src={captchaImg()}
            alt="captcha"
            title={t("login.captcha-refresh")}
            onClick={loadCaptcha}
          />
        </div>
        <Button
          class="q-glass-btn q-login-primary"
          w="$full"
          loading={regLoading()}
          onClick={Register}
        >
          {t("login.register")}
        </Button>
          </>
        }>
        <Flex alignItems="center" justifyContent="space-around">
          <Image mr="$2" boxSize="$12" src={logo()} />
          <Heading color="$info9" fontSize="$2xl">
            {title()}
          </Heading>
        </Flex>
        <Show
          when={!needOpt()}
          fallback={
            <Input
              id="totp"
              name="otp"
              placeholder={t("login.otp-tips")}
              value={opt()}
              onInput={(e) => {
                const code = e.currentTarget.value
                setOpt(code)
                if (/^\d{6}$/.test(code)) {
                  void Login()
                }
              }}
              onKeyDown={(e) => {
                if (e.key === "Enter") {
                  Login()
                }
              }}
            />
          }
        >
          <Input
            name="username"
            placeholder={t("login.username-tips")}
            value={username()}
            onInput={(e) => setUsername(e.currentTarget.value)}
          />
          <Show when={!useauthn()}>
            <Input
              name="password"
              placeholder={t("login.password-tips")}
              type="password"
              value={password()}
              onInput={(e) => setPassword(e.currentTarget.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter") {
                  Login()
                }
              }}
            />
          </Show>
          <Show when={!useauthn() && isRootLogin()}>
            <Input
              name="login-person"
              autocomplete="off"
              placeholder="登录人员：真实姓名或身份（必填）"
              value={loginPerson()}
              onInput={(e) => setLoginPerson(e.currentTarget.value)}
            />
            <Input
              name="login-purpose"
              autocomplete="off"
              placeholder="本次登录用途（必填）"
              value={loginPurpose()}
              onInput={(e) => setLoginPurpose(e.currentTarget.value)}
            />
          </Show>
          <Flex
            px="$1"
            w="$full"
            fontSize="$sm"
            color="$neutral10"
            justifyContent="space-between"
            alignItems="center"
          >
            <Show when={!isRootLogin()}>
              <Checkbox
                checked={remember() === "true"}
                onChange={() =>
                  setRemember(remember() === "true" ? "false" : "true")
                }
              >
                {t("login.remember")}
              </Checkbox>
            </Show>
            <Show when={isRootLogin()}>
              <Text fontSize="$sm" color="$neutral10">
                root 每次登录都需重新验证，不支持 7 天免密
              </Text>
            </Show>
            <Text as="a" target="_blank" href={t("login.forget_url")}>
              {t("login.forget")}
            </Text>
          </Flex>
        </Show>
        <div class="q-captcha-row">
          <div>
            <Input
              w="$full"
              name="captcha"
              autocomplete="off"
              placeholder={t("login.captcha-tips")}
              value={captchaCode()}
              onInput={(e) => setCaptchaCode(e.currentTarget.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter") Login()
              }}
            />
          </div>
          <img
            class="q-captcha-img"
            src={captchaImg()}
            alt="captcha"
            title={t("login.captcha-refresh")}
            onClick={loadCaptcha}
          />
        </div>
        <HStack w="$full" spacing="$2">
          <Show when={!useauthn()}>
            <Button
              class="q-login-secondary"
              w="$full"
              onClick={() => {
                if (needOpt()) {
                  setOpt("")
                } else {
                  setUsername("")
                  setPassword("")
                }
              }}
            >
              {t("login.clear")}
            </Button>
          </Show>
          <Button
            class="q-glass-btn q-login-primary"
            w="$full"
            loading={loading()}
            onClick={Login}
          >
            {t("login.login")}
          </Button>
        </HStack>
        <Button
          class="q-login-secondary"
          w="$full"
          loading={guestLoading()}
          onClick={GuestLogin}
        >
          {t("login.use_guest")}
        </Button>
        <Show when={ldapLoginEnabled}>
          <Checkbox
            w="$full"
            checked={useLdap() === true}
            onChange={() => setUseLdap(!useLdap())}
          >
            {ldapLoginTips}
          </Checkbox>
        </Show>
        </Show>
        <Flex
          mt="$2"
          justifyContent="space-evenly"
          alignItems="center"
          color="$neutral10"
          w="$full"
        >
          <SwitchLanguageWhite />
          <SwitchColorMode />
          <SSOLogin />
          <Show when={AuthnSignEnabled}>
            <Icon
              cursor="pointer"
              boxSize="$8"
              as={IoFingerPrint}
              p="$0_5"
              onclick={AuthnSwitch}
            />
          </Show>
        </Flex>
        <button
          type="button"
          class="q-auth-switch"
          onClick={() => {
            setRegistering(!registering())
            setCaptchaCode("")
            loadCaptcha()
          }}
        >
          {registering() ? t("login.back-to-login") : t("login.go-register")}
        </button>
      </VStack>
    </div>
  )
}

export default Login
