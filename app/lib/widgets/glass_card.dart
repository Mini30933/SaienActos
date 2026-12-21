import 'dart:ui';

import 'package:flutter/material.dart';

import '../design/theme.dart';

/// 液态玻璃卡片：高斯模糊 + 半透明白色渐变 + 高光描边 + 蓝色柔光阴影
class GlassCard extends StatelessWidget {
  const GlassCard({
    super.key,
    required this.child,
    this.padding,
    this.margin,
    this.radius = 22,
    this.blur = 20,
    this.onTap,
    this.width,
    this.gradient,
    this.border,
    this.boxShadow,
  });

  final Widget child;
  final EdgeInsetsGeometry? padding;
  final EdgeInsetsGeometry? margin;
  final double radius;
  final double blur;
  final VoidCallback? onTap;
  final double? width;
  final Gradient? gradient;
  final BoxBorder? border;
  final List<BoxShadow>? boxShadow;

  @override
  Widget build(BuildContext context) {
    final isDark = Theme.of(context).brightness == Brightness.dark;
    final effectiveGradient = gradient ??
        LinearGradient(
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
          colors: isDark
              ? const [AppColors.glassDarkStart, AppColors.glassDarkEnd]
              : const [AppColors.glassLightStart, AppColors.glassLightEnd],
        );
    final effectiveBorder = border ??
        Border.all(
          color: isDark ? AppColors.borderDark : AppColors.borderLight,
          width: 1,
        );
    final effectiveShadow = boxShadow ??
        [
          BoxShadow(
            color: isDark ? AppColors.shadowDark : AppColors.shadowBlue,
            blurRadius: 24,
            spreadRadius: -4,
            offset: const Offset(0, 10),
          ),
        ];

    Widget content = Container(
      padding: padding,
      decoration: BoxDecoration(
        gradient: effectiveGradient,
        borderRadius: BorderRadius.circular(radius),
        border: effectiveBorder,
      ),
      child: child,
    );

    if (onTap != null) {
      content = Material(
        color: Colors.transparent,
        child: InkWell(
          borderRadius: BorderRadius.circular(radius),
          onTap: onTap,
          child: content,
        ),
      );
    }

    Widget card = DecoratedBox(
      decoration: BoxDecoration(
        borderRadius: BorderRadius.circular(radius),
        boxShadow: effectiveShadow,
      ),
      child: ClipRRect(
        borderRadius: BorderRadius.circular(radius),
        child: BackdropFilter(
          filter: ImageFilter.blur(sigmaX: blur, sigmaY: blur),
          child: content,
        ),
      ),
    );

    if (width != null) {
      card = SizedBox(width: width, child: card);
    }
    if (margin != null) {
      card = Padding(padding: margin!, child: card);
    }
    return card;
  }
}

/// 液态玻璃分组容器（列表类内容：设置页 / 日志页）
class GlassGroup extends StatelessWidget {
  const GlassGroup({
    super.key,
    required this.children,
    this.margin = const EdgeInsets.symmetric(horizontal: 14, vertical: 6),
    this.padding = const EdgeInsets.symmetric(vertical: 4),
    this.radius = 22,
  });

  final List<Widget> children;
  final EdgeInsetsGeometry margin;
  final EdgeInsetsGeometry padding;
  final double radius;

  @override
  Widget build(BuildContext context) {
    return GlassCard(
      margin: margin,
      padding: padding,
      radius: radius,
      child: Column(mainAxisSize: MainAxisSize.min, children: children),
    );
  }
}

/// 玻璃胶囊小标签（页面分组标题）
class GlassSectionTitle extends StatelessWidget {
  const GlassSectionTitle({super.key, required this.title});

  final String title;

  @override
  Widget build(BuildContext context) {
    final isDark = Theme.of(context).brightness == Brightness.dark;
    return Padding(
      padding: const EdgeInsets.fromLTRB(22, 14, 22, 6),
      child: Row(
        children: [
          Container(
            width: 5,
            height: 16,
            decoration: BoxDecoration(
              gradient: AppColors.brandGradient,
              borderRadius: BorderRadius.circular(99),
            ),
          ),
          const SizedBox(width: 8),
          Text(
            title,
            style: TextStyle(
              fontSize: 14.5,
              fontWeight: FontWeight.w800,
              letterSpacing: 0.4,
              color: isDark ? const Color(0xFFBFDBFE) : AppColors.primaryDeep,
            ),
          ),
        ],
      ),
    );
  }
}