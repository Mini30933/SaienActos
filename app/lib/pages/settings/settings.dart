import 'dart:io';
import 'package:saienactos_mobile/contant/native_bridge.dart';
import 'package:saienactos_mobile/generated_api.dart';
import 'package:saienactos_mobile/pages/settings/preference_widgets.dart';
import 'package:saienactos_mobile/pages/settings/troubleshooting_page.dart';
import 'package:saienactos_mobile/utils/language_controller.dart';
import 'package:saienactos_mobile/utils/web_browser_manager.dart';
import 'package:saienactos_mobile/utils/server_config.dart';
import 'package:saienactos_mobile/pages/web/web.dart';
import 'package:file_picker/file_picker.dart';
import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:flutter_inappwebview/flutter_inappwebview.dart';
import 'package:get/get.dart';
import 'package:permission_handler/permission_handler.dart';

import '../../generated/l10n.dart';

class SettingsScreen extends StatefulWidget {
  const SettingsScreen({Key? key}) : super(key: key);

  @override
  State<SettingsScreen> createState() {
    return _SettingsScreenState();
  }
}

class _SettingsScreenState extends State<SettingsScreen> {
  late AppLifecycleListener _lifecycleListener;

  @override
  void initState() {
    _lifecycleListener = AppLifecycleListener(
      onResume: () async {
        final controller = Get.put(_SettingsController());
        controller.updateData();
      },
    );
    super.initState();
  }

  @override
  void dispose() {
    _lifecycleListener.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final controller = Get.put(_SettingsController());
    return Scaffold(
        body: Obx(
      () => ListView(
        padding: EdgeInsets.only(
          top: MediaQuery.of(context).padding.top + 6,
          bottom: 110,
        ),
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(22, 10, 22, 6),
            child: Text(
              S.of(context).settings,
              style: const TextStyle(
                fontSize: 26,
                fontWeight: FontWeight.w900,
                letterSpacing: 0.5,
              ),
            ),
          ),
          // SizedBox(height: MediaQuery.of(context).padding.top),
          // Android-specific permission requests
          if (Platform.isAndroid) ...[
          Visibility(
            visible: !controller._managerStorageGranted.value ||
                !controller._notificationGranted.value ||
                !controller._storageGranted.value,
            child: DividerPreference(title: S.of(context).importantSettings),
          ),
          Visibility(
            visible: !controller._managerStorageGranted.value,
            child: BasicPreference(
              title: S.of(context).grantManagerStoragePermission,
              subtitle: S.of(context).grantStoragePermissionDesc,
              onTap: () {
                Permission.manageExternalStorage.request();
              },
            ),
          ),
          Visibility(
              visible: !controller._storageGranted.value,
              child: BasicPreference(
                title: S.of(context).grantStoragePermission,
                subtitle: S.of(context).grantStoragePermissionDesc,
                onTap: () {
                  Permission.storage.request();
                },
              )),

          Visibility(
              visible: !controller._notificationGranted.value,
              child: BasicPreference(
                title: S.of(context).grantNotificationPermission,
                subtitle: S.of(context).grantNotificationPermissionDesc,
                onTap: () {
                  Permission.notification.request();
                },
              )),
          ], // End of Android-specific permissions

          DividerPreference(title: S.of(context).general),

          // 服务器地址（后端部署在雨云服务器上，这里可修改）
          BasicPreference(
            title: "服务器地址",
            subtitle: controller.serverUrl,
            leading: const Icon(Icons.cloud_outlined),
            onTap: () {
              _showServerDialog(context, controller);
            },
          ),

          // 修改密码（通过 WebView 里的免密登录 Cookie 调服务器接口）
          BasicPreference(
            title: "修改密码",
            subtitle: "修改管理员登录密码，改完需用新密码重新登录",
            leading: const Icon(Icons.lock_outline),
            onTap: () {
              _showChangePasswordDialog(context);
            },
          ),

          // Language Settings
          BasicPreference(
            title: S.of(context).language,
            subtitle: _getLanguageDisplayName(),
            leading: const Icon(Icons.language),
            onTap: () {
              _showLanguageSelectionDialog(context);
            },
          ),

          SwitchPreference(
            title: S.of(context).wakeLock,
            subtitle: S.of(context).wakeLockDesc,
            icon: const Icon(Icons.screen_lock_portrait),
            value: controller.wakeLock,
            onChanged: (value) {
              controller.wakeLock = value;
            },
          ),
          // 服务器版不再使用本地后端，开机自启开关已移除
          // AutoStartWebPage
          SwitchPreference(
            title: S.of(context).autoStartWebPage,
            subtitle: S.of(context).autoStartWebPageDesc,
            icon: const Icon(Icons.open_in_browser),
            value: controller._autoStartWebPage.value,
            onChanged: (value) {
              controller.autoStartWebPage = value;
            },
          ),
          BasicPreference(
            title: S.of(context).webBrowserStatus,
            subtitle: WebBrowserManager.instance.running.value
                ? S.of(context).running
                : S.of(context).stopped,
            leading: const Icon(Icons.web),
            trailing: WebBrowserManager.instance.running.value
                ? TextButton(
                    onPressed: WebBrowserManager.instance.stop,
                    child: Text(S.of(context).stopWebBrowser),
                  )
                : null,
          ),
          SwitchPreference(
            title: S.of(context).enableWebBrowser,
            subtitle: S.of(context).enableWebBrowserDesc,
            icon: const Icon(Icons.web_asset),
            value: WebBrowserManager.instance.enabled.value,
            onChanged: WebBrowserManager.instance.setEnabled,
          ),

          DividerPreference(title: S.of(context).uiSettings),
          SwitchPreference(
              icon: const Icon(Icons.pan_tool_alt_outlined),
              title: S.of(context).silentJumpApp,
              subtitle: S.of(context).silentJumpAppDesc,
              value: controller._silentJumpApp.value,
              onChanged: (value) {
                controller.silentJumpApp = value;
              }),
          
          BasicPreference(
            title: S.of(context).troubleshooting,
            subtitle: S.of(context).troubleshootingDesc,
            leading: const Icon(Icons.help_outline),
            onTap: () {
              Navigator.push(
                context,
                MaterialPageRoute(
                  builder: (context) => const TroubleshootingPage(),
                ),
              );
            },
          ),
        ],
      ),
    ));
  }

  String _getLanguageDisplayName() {
    final languageController = Get.find<LanguageController>();
    final currentOption = languageController.currentLanguageOption;
    
    switch (currentOption.name) {
      case 'followSystem':
        return S.of(context).followSystem;
      case 'simplifiedChinese':
        return S.of(context).simplifiedChinese;
      case 'english':
        return S.of(context).english;
      default:
        return currentOption.name;
    }
  }

  void _showChangePasswordDialog(BuildContext context) {
    final pwdCtrl = TextEditingController();
    final confirmCtrl = TextEditingController();
    bool submitting = false;
    String? errorText;
    showDialog(
      context: context,
      builder: (dialogCtx) {
        return StatefulBuilder(builder: (ctx, setDialogState) {
          Future<void> submit() async {
            final p1 = pwdCtrl.text;
            final p2 = confirmCtrl.text;
            if (p1.isEmpty) {
              setDialogState(() => errorText = "新密码不能为空");
              return;
            }
            if (p1 != p2) {
              setDialogState(() => errorText = "两次输入的新密码不一致");
              return;
            }
            setDialogState(() {
              submitting = true;
              errorText = null;
            });
            final err = await _doChangePassword(p1);
            if (!ctx.mounted) return;
            if (err != null) {
              setDialogState(() {
                submitting = false;
                errorText = err;
              });
              return;
            }
            Navigator.pop(dialogCtx);
            if (context.mounted) {
              ScaffoldMessenger.of(context).showSnackBar(
                const SnackBar(content: Text("密码已修改，请用新密码重新登录")),
              );
            }
            await webGlobalKey.currentState?.loadServerPath("/@login");
          }

          return AlertDialog(
            title: const Text("修改密码"),
            content: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const Text("设置一个新的管理员登录密码："),
                const SizedBox(height: 12),
                TextField(
                  controller: pwdCtrl,
                  obscureText: true,
                  enabled: !submitting,
                  decoration: const InputDecoration(
                    labelText: "新密码",
                    border: OutlineInputBorder(),
                  ),
                ),
                const SizedBox(height: 10),
                TextField(
                  controller: confirmCtrl,
                  obscureText: true,
                  enabled: !submitting,
                  decoration: const InputDecoration(
                    labelText: "确认新密码",
                    border: OutlineInputBorder(),
                  ),
                ),
                if (errorText != null) ...[
                  const SizedBox(height: 10),
                  Text(
                    errorText!,
                    style: const TextStyle(color: Colors.redAccent, fontSize: 13),
                  ),
                ],
                if (submitting) ...[
                  const SizedBox(height: 14),
                  const Center(
                    child: SizedBox(
                      width: 22,
                      height: 22,
                      child: CircularProgressIndicator(strokeWidth: 2.4),
                    ),
                  ),
                ],
              ],
            ),
            actions: [
              TextButton(
                onPressed: submitting ? null : () => Navigator.pop(dialogCtx),
                child: Text(S.of(context).cancel),
              ),
              FilledButton(
                onPressed: submitting ? null : submit,
                child: Text(S.of(context).confirm),
              ),
            ],
          );
        });
      },
    );
  }

  /// 调服务器 /api/me/update 改密码；成功返回 null，失败返回错误文案。
  Future<String?> _doChangePassword(String newPassword) async {
    try {
      final baseUrl = ServerConfig.serverUrl;
      String? token;
      final cookies = await CookieManager.instance()
          .getCookies(url: WebUri(baseUrl));
      for (final c in cookies) {
        if (c.name == "openlist_token") {
          token = c.value;
          break;
        }
      }
      final dio = Dio(BaseOptions(
        baseUrl: baseUrl,
        connectTimeout: const Duration(seconds: 15),
        receiveTimeout: const Duration(seconds: 15),
        headers: {
          "Content-Type": "application/json",
          if (token != null && token.isNotEmpty) "Authorization": token,
        },
        validateStatus: (_) => true,
      ));
      final meResp = await dio.get("/api/me");
      final meData = meResp.data is Map ? meResp.data["data"] : null;
      if (meResp.statusCode != 200 ||
          meData == null ||
          meData["username"] == null) {
        return "登录已失效，请先在网页里登录后再改密码";
      }
      final username = meData["username"] as String;
      final resp = await dio.post("/api/me/update", data: {
        "username": username,
        "password": newPassword,
        "sso_id": meData["sso_id"] ?? "",
      });
      final body = resp.data is Map ? resp.data : null;
      if (resp.statusCode == 200 && body != null && body["code"] == 200) {
        return null;
      }
      final msg = body != null ? body["message"] : null;
      return (msg == null || "$msg".isEmpty)
          ? "修改失败（HTTP ${resp.statusCode}）"
          : "$msg";
    } catch (e) {
      return "网络异常，修改失败：$e";
    }
  }

  void _showServerDialog(BuildContext context, _SettingsController controller) {
    final textCtrl = TextEditingController(text: controller.serverUrl);
    showDialog(
      context: context,
      builder: (dialogCtx) {
        return AlertDialog(
          title: const Text("服务器地址"),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              const Text("后端在雨云服务器上，填服务器公网地址："),
              const SizedBox(height: 8),
              TextField(
                controller: textCtrl,
                keyboardType: TextInputType.url,
                autocorrect: false,
                decoration: const InputDecoration(
                  hintText: ServerConfig.defaultServerUrl,
                  border: OutlineInputBorder(),
                ),
              ),
            ],
          ),
          actions: [
            TextButton(
              onPressed: () async {
                await controller.resetServerUrl();
                if (dialogCtx.mounted) Navigator.pop(dialogCtx);
              },
              child: const Text("恢复默认"),
            ),
            TextButton(
              onPressed: () => Navigator.pop(dialogCtx),
              child: Text(S.of(context).cancel),
            ),
            FilledButton(
              onPressed: () async {
                await controller.setServerUrl(textCtrl.text);
                if (dialogCtx.mounted) Navigator.pop(dialogCtx);
                if (context.mounted) {
                  ScaffoldMessenger.of(context).showSnackBar(
                    const SnackBar(content: Text("服务器地址已保存，正在打开新地址")),
                  );
                }
              },
              child: Text(S.of(context).confirm),
            ),
          ],
        );
      },
    );
  }

  void _showLanguageSelectionDialog(BuildContext context) {
    showDialog(
      context: context,
      builder: (BuildContext context) {
        return AlertDialog(
          title: Text(S.of(context).languageSettings),
          content: SingleChildScrollView(
            child: LanguageSelector(
              onLanguageChanged: () {
                Navigator.of(context).pop();
                setState(() {}); // 刷新界面以显示新的语言设置
              },
            ),
          ),
          actions: [
            TextButton(
              onPressed: () {
                Navigator.of(context).pop();
              },
              child: Text(S.of(context).cancel),
            ),
          ],
        );
      },
    );
  }
}

class _SettingsController extends GetxController {
  final _serverUrl = ServerConfig.serverUrl.obs;

  String get serverUrl => _serverUrl.value;

  Future<void> setServerUrl(String url) async {
    final normalized = await ServerConfig.setServerUrl(url);
    _serverUrl.value = normalized;
    await webGlobalKey.currentState?.reloadWithServerUrl();
  }

  Future<void> resetServerUrl() async {
    final normalized = await ServerConfig.reset();
    _serverUrl.value = normalized;
    await webGlobalKey.currentState?.reloadWithServerUrl();
  }

  final _dataDir = "".obs;
  final _managerStorageGranted = true.obs;
  final _notificationGranted = true.obs;
  final _storageGranted = true.obs;

  setDataDir(String value) async {
    NativeBridge.appConfig.setDataDir(value);
    _dataDir.value = await NativeBridge.appConfig.getDataDir();
  }

  get dataDir => _dataDir.value;

  final _wakeLock = true.obs;

  set wakeLock(value) => {
        _wakeLock.value = value,
        NativeBridge.appConfig.setWakeLockEnabled(value)
      };

  get wakeLock => _wakeLock.value;

  final _autoStart = true.obs;

  set startAtBoot(value) => {
        _autoStart.value = value,
        NativeBridge.appConfig.setStartAtBootEnabled(value)
      };

  get startAtBoot => _autoStart.value;

  final _autoStartWebPage = false.obs;

  set autoStartWebPage(value) => {
        _autoStartWebPage.value = value,
        NativeBridge.appConfig.setAutoOpenWebPageEnabled(value)
      };

  get autoStartWebPage => _autoStartWebPage.value;

  final _silentJumpApp = false.obs;

  get silentJumpApp => _silentJumpApp.value;

  set silentJumpApp(value) => {
        _silentJumpApp.value = value,
        NativeBridge.appConfig.setSilentJumpAppEnabled(value)
      };

  @override
  void onInit() async {
    updateData();

    super.onInit();
  }

  void updateData() async {
    final cfg = AppConfig();
    cfg.isWakeLockEnabled().then((value) => wakeLock = value);
    cfg.isStartAtBootEnabled().then((value) => startAtBoot = value);
    cfg.isAutoOpenWebPageEnabled().then((value) => autoStartWebPage = value);
    cfg.isSilentJumpAppEnabled().then((value) => silentJumpApp = value);

    _dataDir.value = await cfg.getDataDir();

    final sdk = await NativeBridge.common.getDeviceSdkInt();
    // A11
    if (sdk >= 30) {
      _managerStorageGranted.value =
          await Permission.manageExternalStorage.isGranted;
    } else {
      _managerStorageGranted.value = true;
      _storageGranted.value = await Permission.storage.isGranted;
    }

    // A12
    if (sdk >= 32) {
      _notificationGranted.value = await Permission.notification.isGranted;
    } else {
      _notificationGranted.value = true;
    }
  }
}