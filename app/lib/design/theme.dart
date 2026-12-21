import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

/// Q 版液态玻璃设计规范：品牌蓝渐变 + 半透明玻璃 + 弹簧动效
class AppColors {
  static const Color primary = Color(0xFF2563EB);
  static const Color primaryDeep = Color(0xFF1D4ED8);
  static const Color sky = Color(0xFF38BDF8);
  static const Color cyan = Color(0xFF22D3EE);

  // Light
  static const Color bgLightTop = Color(0xFFEAF3FF);
  static const Color bgLightMid = Color(0xFFDCEEFF);
  static const Color bgLightBottom = Color(0xFFC7E4FF);
  static const Color ink = Color(0xFF12306E);
  static const Color inkSoft = Color(0xFF4B6B9E);
  static const Color glassLightStart = Color(0x9EFFFFFF); // ~62%
  static const Color glassLightEnd = Color(0x66FFFFFF); // ~40%
  static const Color borderLight = Color(0xCCFFFFFF);
  static const Color shadowBlue = Color(0x332563EB);

  // Dark
  static const Color bgDarkTop = Color(0xFF0B1220);
  static const Color bgDarkMid = Color(0xFF101C33);
  static const Color bgDarkBottom = Color(0xFF13284A);
  static const Color glassDarkStart = Color(0x661E3054);
  static const Color glassDarkEnd = Color(0x40101C33);
  static const Color borderDark = Color(0x24FFFFFF);
  static const Color shadowDark = Color(0x66000000);

  static const LinearGradient brandGradient = LinearGradient(
    begin: Alignment.topLeft,
    end: Alignment.bottomRight,
    colors: [sky, Color(0xFF3B82F6), primaryDeep],
  );
}

/// 弹簧动效参数：回弹曲线 + 统一时长
class AppMotion {
  static const Curve spring = Curves.easeOutBack;
  static const Curve softSpring = Curves.easeOutCubic;
  static const Duration fast = Duration(milliseconds: 280);
  static const Duration normal = Duration(milliseconds: 420);
  static const Duration slow = Duration(milliseconds: 560);
}

/// 带弹簧回弹的缩放出现动画
class SpringIn extends StatefulWidget {
  const SpringIn({
    super.key,
    required this.child,
    this.delay = Duration.zero,
    this.fromScale = 0.88,
    this.duration = AppMotion.normal,
    this.slideY = 0.06,
  });

  final Widget child;
  final Duration delay;
  final double fromScale;
  final Duration duration;
  final double slideY;

  @override
  State<SpringIn> createState() => _SpringInState();
}

class _SpringInState extends State<SpringIn> with SingleTickerProviderStateMixin {
  late final AnimationController _controller;

  @override
  void initState() {
    super.initState();
    _controller = AnimationController(vsync: this, duration: widget.duration);
    if (widget.delay == Duration.zero) {
      _controller.forward();
    } else {
      Future.delayed(widget.delay, () {
        if (mounted) _controller.forward();
      });
    }
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final scale = Tween<double>(begin: widget.fromScale, end: 1.0).animate(
      CurvedAnimation(parent: _controller, curve: AppMotion.spring),
    );
    final fade = CurvedAnimation(parent: _controller, curve: Curves.easeOut);
    final slide = Tween<Offset>(
      begin: Offset(0, widget.slideY),
      end: Offset.zero,
    ).animate(CurvedAnimation(parent: _controller, curve: AppMotion.spring));
    return FadeTransition(
      opacity: fade,
      child: SlideTransition(
        position: slide,
        child: ScaleTransition(scale: scale, child: widget.child),
      ),
    );
  }
}

class AppTheme {
  static ThemeData light() => _build(Brightness.light);
  static ThemeData dark() => _build(Brightness.dark);

  static ThemeData _build(Brightness brightness) {
    final isDark = brightness == Brightness.dark;
    final scheme = ColorScheme.fromSeed(
      seedColor: AppColors.primary,
      brightness: brightness,
    ).copyWith(
      primary: AppColors.primary,
      onPrimary: Colors.white,
      secondary: AppColors.sky,
      onSecondary: Colors.white,
      tertiary: AppColors.cyan,
      surface: isDark ? const Color(0xFF13203A) : const Color(0xFFF4F9FF),
      onSurface: isDark ? const Color(0xFFE8F1FF) : AppColors.ink,
      onSurfaceVariant: isDark ? const Color(0xFFA7C0E4) : AppColors.inkSoft,
      outline: isDark ? AppColors.borderDark : const Color(0x66FFFFFF),
      outlineVariant: isDark ? const Color(0x1FFFFFFF) : const Color(0x59FFFFFF),
    );

    final textColor = scheme.onSurface;
    final softColor = scheme.onSurfaceVariant;

    final base = ThemeData(
      useMaterial3: true,
      brightness: brightness,
      colorScheme: scheme,
      scaffoldBackgroundColor: Colors.transparent,
      canvasColor: Colors.transparent,
      splashFactory: InkSparkle.splashFactory,
      visualDensity: VisualDensity.standard,
    );

    return base.copyWith(
      textTheme: base.textTheme.apply(bodyColor: textColor, displayColor: textColor),
      iconTheme: IconThemeData(color: isDark ? const Color(0xFFCFE1FF) : AppColors.ink),
      appBarTheme: AppBarTheme(
        backgroundColor: Colors.transparent,
        surfaceTintColor: Colors.transparent,
        elevation: 0,
        scrolledUnderElevation: 0,
        centerTitle: false,
        foregroundColor: textColor,
        iconTheme: IconThemeData(color: isDark ? const Color(0xFFCFE1FF) : AppColors.ink),
        titleTextStyle: TextStyle(
          fontSize: 19,
          fontWeight: FontWeight.w800,
          letterSpacing: 0.3,
          color: textColor,
        ),
        systemOverlayStyle: isDark ? SystemUiOverlayStyle.light : SystemUiOverlayStyle.dark,
      ),
      cardTheme: CardThemeData(
        color: isDark ? const Color(0x521E3054) : const Color(0x7AFFFFFF),
        surfaceTintColor: Colors.transparent,
        shadowColor: isDark ? AppColors.shadowDark : AppColors.shadowBlue,
        elevation: 0,
        margin: const EdgeInsets.symmetric(horizontal: 16, vertical: 6),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(20),
          side: BorderSide(
            color: isDark ? AppColors.borderDark : AppColors.borderLight,
            width: 1,
          ),
        ),
      ),
      dialogTheme: DialogThemeData(
        backgroundColor: isDark ? const Color(0xF2162745) : const Color(0xF2FFFFFF),
        surfaceTintColor: Colors.transparent,
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(26)),
        titleTextStyle: TextStyle(
          fontSize: 19,
          fontWeight: FontWeight.w800,
          color: textColor,
        ),
      ),
      bottomSheetTheme: BottomSheetThemeData(
        backgroundColor: isDark ? const Color(0xF213203A) : const Color(0xF2FFFFFF),
        surfaceTintColor: Colors.transparent,
        shape: const RoundedRectangleBorder(
          borderRadius: BorderRadius.vertical(top: Radius.circular(26)),
        ),
      ),
      dividerTheme: DividerThemeData(
        color: isDark ? const Color(0x1FFFFFFF) : const Color(0x4DFFFFFF),
        thickness: 1,
      ),
      listTileTheme: ListTileThemeData(
        iconColor: isDark ? AppColors.sky : AppColors.primary,
        textColor: textColor,
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
      ),
      inputDecorationTheme: InputDecorationTheme(
        filled: true,
        fillColor: isDark ? const Color(0x331E3054) : const Color(0x8CFFFFFF),
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(16),
          borderSide: BorderSide(color: isDark ? AppColors.borderDark : AppColors.borderLight),
        ),
        enabledBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(16),
          borderSide: BorderSide(color: isDark ? AppColors.borderDark : AppColors.borderLight),
        ),
        focusedBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(16),
          borderSide: const BorderSide(color: AppColors.primary, width: 1.6),
        ),
      ),
      filledButtonTheme: FilledButtonThemeData(
        style: FilledButton.styleFrom(
          backgroundColor: AppColors.primary,
          foregroundColor: Colors.white,
          shape: const StadiumBorder(),
          padding: const EdgeInsets.symmetric(horizontal: 26, vertical: 13),
          textStyle: const TextStyle(fontWeight: FontWeight.w700, letterSpacing: 0.3),
        ),
      ),
      textButtonTheme: TextButtonThemeData(
        style: TextButton.styleFrom(
          foregroundColor: AppColors.primary,
          textStyle: const TextStyle(fontWeight: FontWeight.w700),
        ),
      ),
      floatingActionButtonTheme: FloatingActionButtonThemeData(
        backgroundColor: AppColors.primary,
        foregroundColor: Colors.white,
        elevation: 6,
        highlightElevation: 2,
        shape: const CircleBorder(),
      ),
      tabBarTheme: TabBarThemeData(
        labelColor: AppColors.primary,
        unselectedLabelColor: softColor,
        indicatorColor: AppColors.primary,
        indicatorSize: TabBarIndicatorSize.label,
        dividerColor: Colors.transparent,
        labelStyle: const TextStyle(fontWeight: FontWeight.w800),
        unselectedLabelStyle: const TextStyle(fontWeight: FontWeight.w600),
      ),
      switchTheme: SwitchThemeData(
        thumbColor: WidgetStateProperty.resolveWith(
          (states) => states.contains(WidgetState.selected) ? Colors.white : null,
        ),
        trackColor: WidgetStateProperty.resolveWith(
          (states) => states.contains(WidgetState.selected)
              ? AppColors.primary
              : (isDark ? const Color(0x3D93C5FD) : const Color(0x4D93C5FD)),
        ),
        trackOutlineColor: WidgetStateProperty.resolveWith(
          (states) => states.contains(WidgetState.selected)
              ? AppColors.primary
              : (isDark ? AppColors.borderDark : Colors.white),
        ),
      ),
      navigationBarTheme: NavigationBarThemeData(
        backgroundColor: Colors.transparent,
        surfaceTintColor: Colors.transparent,
        elevation: 0,
        indicatorColor: isDark ? const Color(0x3D38BDF8) : const Color(0x2E2563EB),
        indicatorShape: const StadiumBorder(),
        height: 64,
        labelBehavior: NavigationDestinationLabelBehavior.alwaysShow,
        labelTextStyle: WidgetStateProperty.resolveWith((states) {
          final selected = states.contains(WidgetState.selected);
          return TextStyle(
            fontSize: 11.5,
            fontWeight: selected ? FontWeight.w800 : FontWeight.w600,
            color: selected
                ? AppColors.primary
                : (isDark ? const Color(0xFFA7C0E4) : const Color(0xFF5B7BAE)),
          );
        }),
        iconTheme: WidgetStateProperty.resolveWith((states) {
          final selected = states.contains(WidgetState.selected);
          return IconThemeData(
            size: 24,
            color: selected
                ? AppColors.primary
                : (isDark ? const Color(0xFFA7C0E4) : const Color(0xFF5B7BAE)),
          );
        }),
      ),
      snackBarTheme: SnackBarThemeData(
        behavior: SnackBarBehavior.floating,
        backgroundColor: isDark ? const Color(0xF213203A) : const Color(0xF2FFFFFF),
        contentTextStyle: TextStyle(color: textColor, fontWeight: FontWeight.w600),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(18)),
        elevation: 6,
      ),
      popupMenuTheme: PopupMenuThemeData(
        color: isDark ? const Color(0xF213203A) : const Color(0xF5FFFFFF),
        surfaceTintColor: Colors.transparent,
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(18)),
      ),
      progressIndicatorTheme: ProgressIndicatorThemeData(
        color: AppColors.primary,
        linearTrackColor: isDark ? const Color(0x33FFFFFF) : const Color(0x66FFFFFF),
        linearMinHeight: 3,
      ),
      pageTransitionsTheme: const PageTransitionsTheme(
        builders: {
          TargetPlatform.android: SpringPageTransitionsBuilder(),
          TargetPlatform.iOS: SpringPageTransitionsBuilder(),
          TargetPlatform.linux: SpringPageTransitionsBuilder(),
          TargetPlatform.macOS: SpringPageTransitionsBuilder(),
          TargetPlatform.windows: SpringPageTransitionsBuilder(),
        },
      ),
    );
  }
}

/// 页面切换弹簧转场：轻微上移 + 回弹放大 + 淡入
class SpringPageTransitionsBuilder extends PageTransitionsBuilder {
  const SpringPageTransitionsBuilder();

  @override
  Widget buildTransitions<T>(
    PageRoute<T> route,
    BuildContext context,
    Animation<double> animation,
    Animation<double> secondaryAnimation,
    Widget child,
  ) {
    final fade = CurvedAnimation(parent: animation, curve: Curves.easeOut);
    final slide = Tween<Offset>(
      begin: const Offset(0, 0.05),
      end: Offset.zero,
    ).animate(CurvedAnimation(parent: animation, curve: AppMotion.spring));
    final scale = Tween<double>(begin: 0.96, end: 1.0).animate(
      CurvedAnimation(parent: animation, curve: AppMotion.spring),
    );
    return FadeTransition(
      opacity: fade,
      child: SlideTransition(
        position: slide,
        child: ScaleTransition(scale: scale, child: child),
      ),
    );
  }
}