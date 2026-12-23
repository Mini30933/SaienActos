# SaienActos

基于 [OpenList](https://github.com/OpenListTeam/OpenList) 深度定制的资源站：液态玻璃视觉、SaienActos 品牌，以及一整套账户与安全扩展。网页端、Go 后端、Flutter 手机 App 三端源码都在这个仓库里。

## 功能

- **液态玻璃 UI**：网页端与 App 端统一的磨砂玻璃视觉、新 Logo / 图标 / 标题
- **Root 最高权限账户**（role=3）：不可删除、不可禁用、用户名不可改，普通管理员看不到也改不了；专属 Root 控制台（`/@root`）
- **账户管理**：新建管理员、重置密码、禁用/启用、删除、查看最近登录 IP、一键封禁该 IP
- **不可篡改审计日志**：SQLite 触发器禁止 UPDATE/DELETE；root 登录必须填写「登录人员」和「本次用途」，成功/失败都写入审计
- **公网 IP 封禁**：全局中间件最先执行，手动封禁任意公网 IP
- **访问记录**：哪个账户/游客、从哪个 IP 浏览了哪些目录、查看/下载了什么文件
- **个人主页与头像**：换头像（多格式，服务端自动转换压缩）、改用户名、改密码
- **手机 App**：Flutter（Android + iOS），包名 `com.saienactos.mobile`，已移除「检查更新」

## 目录结构

```
backend/    Go 后端（OpenList 定制版，含 root/审计/封禁/头像等新增代码）
frontend/   SolidJS 网页前端源码（液态玻璃 UI、Root 控制台、个人主页）
app/        Flutter 手机 App 源码
assets/     SaienActos 品牌图标
```

## 构建

前端：

```bash
cd frontend && pnpm i && pnpm run build
# 把 dist/ 同步到 backend/public/dist/ 后重编后端才会嵌入生效
```

后端（Linux，需 Go + gcc/g++，HEIC 转换用到 cgo）：

```bash
cd backend && GOFLAGS=-mod=mod go build -ldflags "-s -w" -o openlist .
```

手机 App：

```bash
cd app && flutter pub get
flutter build apk --release --split-per-abi --target-platform android-arm64
```

> App 默认服务器地址在 `app/lib/utils/server_config.dart`，改成你自己部署的后端地址；签名请使用你自己的 keystore（`app/android/local.properties` 自行配置，不要提交到仓库）。

## 贡献者

| 贡献者 | 角色 |
| --- | --- |
| [Mini30933](https://github.com/Mini30933) | 主要开发（写代码） |
| [@XNSaien](https://github.com/XNSaien) | 策划 |

## 许可证

后端与 App 基于 OpenList，采用 [AGPL-3.0](LICENSE)；前端部分为 MIT（见 `frontend/LICENSE`）。使用与分发请遵守相应许可证。
