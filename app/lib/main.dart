import 'dart:ui' show ImageFilter;

import 'package:saienactos_mobile/design/theme.dart';
import 'package:saienactos_mobile/generated/l10n.dart';
import 'package:saienactos_mobile/widgets/app_background.dart';
import 'package:saienactos_mobile/pages/settings/settings.dart';
import 'package:saienactos_mobile/pages/web/web.dart';
import 'package:saienactos_mobile/pages/download_manager_page.dart';
import 'package:saienactos_mobile/utils/download_manager.dart';
import 'package:saienactos_mobile/utils/notification_manager.dart';
import 'package:saienactos_mobile/utils/server_config.dart';
import 'package:saienactos_mobile/utils/web_browser_manager.dart';
import 'package:saienactos_mobile/utils/language_controller.dart';
import 'package:fade_indexed_stack/fade_indexed_stack.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:flutter_inappwebview/flutter_inappwebview.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:flutter_svg/svg.dart';
import 'package:get/get.dart';

import 'contant/native_bridge.dart';

void main() async {
  WidgetsFlutterBinding.ensureInitialized();
  
  // Initialize language controller
  Get.put(LanguageController());

  await WebBrowserManager.instance.initialize();

  // Initialize notification manager
  await NotificationManager.initialize();
  
  // 服务器版：不再启动手机本地后端，读取已保存的服务器地址
  await ServerConfig.init();
  
  // Android WebView debugging
  if (!kIsWeb &&
      kDebugMode &&
      defaultTargetPlatform == TargetPlatform.android) {
    await InAppWebViewController.setWebContentsDebuggingEnabled(kDebugMode);
  }

  runApp(const MyApp());
}

class MyApp extends StatelessWidget {
  const MyApp({super.key});

  // This widget is the root of your application.
  @override
  Widget build(BuildContext context) {
    return GetBuilder<LanguageController>(
      builder: (languageController) {
        // 如果语言控制器设置为跟随系统，则使用null让系统自动选择
        // 否则使用指定的locale
        Locale? appLocale = languageController.locale;
        
        return GetMaterialApp(
          title: 'OpenList',
          themeMode: ThemeMode.system,
          theme: AppTheme.light(),
          darkTheme: AppTheme.dark(),
          locale: appLocale,
          fallbackLocale: const Locale('en'),
          supportedLocales: S.delegate.supportedLocales,
          localizationsDelegates: const [
            S.delegate,
            GlobalMaterialLocalizations.delegate,
            GlobalWidgetsLocalizations.delegate,
            GlobalCupertinoLocalizations.delegate,
          ],
          home: const MyHomePage(title: ""),
        );
      },
    );
  }
}

class MyHomePage extends StatelessWidget {
  const MyHomePage({super.key, required this.title});

  final String title;
  static const webPageIndex = 0;

  @override
  Widget build(BuildContext context) {
    final controller = Get.put(_MainController());

    return Stack(
      children: [
        const Positioned.fill(child: AppBackground()),
        Scaffold(
          backgroundColor: Colors.transparent,
          body: Obx(
            () => FadeIndexedStack(
              lazy: true,
              index: controller.selectedIndex.value,
              children: [
                WebScreen(key: webGlobalKey),
                const DownloadManagerPage(),
                const SettingsScreen()
              ],
            ),
          ),
          bottomNavigationBar: _GlassNavBar(
            child: Obx(
              () => NavigationBar(
                destinations: [
                  NavigationDestination(
                    icon: const Icon(Icons.preview),
                    selectedIcon: const Icon(Icons.preview_rounded),
                    label: S.current.webPage,
                  ),
                  NavigationDestination(
                    icon: const Icon(Icons.arrow_downward),
                    selectedIcon: const Icon(Icons.arrow_downward_rounded),
                    label: _getDownloadLabel(),
                  ),
                  NavigationDestination(
                    icon: const Icon(Icons.settings),
                    selectedIcon: const Icon(Icons.settings_rounded),
                    label: S.current.settings,
                  ),
                ],
                selectedIndex: controller.selectedIndex.value,
                onDestinationSelected: (int index) {
                  // Web
                  if (controller.selectedIndex.value == webPageIndex &&
                      controller.selectedIndex.value == webPageIndex) {
                    webGlobalKey.currentState?.onClickNavigationBar();
                  }

                  controller.setPageIndex(index);
                },
              ),
            ),
          ),
        ),
      ],
    );
  }

  String _getDownloadLabel() {
    int activeCount = DownloadManager.activeTasks.length;
    if (activeCount > 0) {
      return S.current.downloadManagerWithCount(activeCount);
    } else {
      return S.current.downloadManager;
    }
  }
}

/// 悬浮液态玻璃底部导航栏
class _GlassNavBar extends StatelessWidget {
  const _GlassNavBar({required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    final isDark = Theme.of(context).brightness == Brightness.dark;
    final radius = BorderRadius.circular(26);
    return SafeArea(
      top: false,
      minimum: const EdgeInsets.fromLTRB(14, 0, 14, 10),
      child: DecoratedBox(
        decoration: BoxDecoration(
          borderRadius: radius,
          boxShadow: [
            BoxShadow(
              color: isDark ? AppColors.shadowDark : AppColors.shadowBlue,
              blurRadius: 26,
              spreadRadius: -4,
              offset: const Offset(0, 12),
            ),
          ],
        ),
        child: ClipRRect(
          borderRadius: radius,
          child: BackdropFilter(
            filter: ImageFilter.blur(sigmaX: 26, sigmaY: 26),
            child: DecoratedBox(
              decoration: BoxDecoration(
                borderRadius: radius,
                gradient: LinearGradient(
                  begin: Alignment.topLeft,
                  end: Alignment.bottomRight,
                  colors: isDark
                      ? const [Color(0xCC1E3054), Color(0x8C101C33)]
                      : const [Color(0xD9FFFFFF), Color(0x99FFFFFF)],
                ),
                border: Border.all(
                  color: isDark ? AppColors.borderDark : AppColors.borderLight,
                  width: 1,
                ),
              ),
              child: child,
            ),
          ),
        ),
      ),
    );
  }
}

class _MainController extends GetxController {
  // 服务器版默认直接进「网页」页签（0），AutoStartWebPage 开启时同样进 0
  final selectedIndex = 0.obs;

  setPageIndex(int index) {
    selectedIndex.value = index;
  }

  @override
  void onInit() async {
    final webPage = await NativeBridge.appConfig.isAutoOpenWebPageEnabled();
    if (webPage) {
      setPageIndex(MyHomePage.webPageIndex);
    }


    super.onInit();
  }
}