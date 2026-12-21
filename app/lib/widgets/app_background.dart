import 'package:flutter/material.dart';

import '../design/theme.dart';

/// 全屏蓝色渐变背景（亮色叠加清新天空插画，暗色为深海蓝渐变）
class AppBackground extends StatelessWidget {
  const AppBackground({super.key});

  @override
  Widget build(BuildContext context) {
    final isDark = Theme.of(context).brightness == Brightness.dark;
    return Stack(
      fit: StackFit.expand,
      children: [
        DecoratedBox(
          decoration: BoxDecoration(
            gradient: LinearGradient(
              begin: Alignment.topCenter,
              end: Alignment.bottomCenter,
              colors: isDark
                  ? const [
                      AppColors.bgDarkTop,
                      AppColors.bgDarkMid,
                      AppColors.bgDarkBottom,
                    ]
                  : const [
                      AppColors.bgLightTop,
                      AppColors.bgLightMid,
                      AppColors.bgLightBottom,
                    ],
            ),
          ),
        ),
        if (!isDark)
          Image.asset(
            'assets/q_bg.webp',
            fit: BoxFit.cover,
            alignment: Alignment.topCenter,
            gaplessPlayback: true,
            errorBuilder: (_, __, ___) => const SizedBox.shrink(),
          ),
        // 柔光罩层：让插画更柔和通透，文字更清晰
        if (!isDark)
          const DecoratedBox(
            decoration: BoxDecoration(
              gradient: LinearGradient(
                begin: Alignment.topCenter,
                end: Alignment.bottomCenter,
                colors: [
                  Color(0x1FBFE3FF),
                  Color(0x2EDBEEFF),
                  Color(0x66EAF4FF),
                ],
              ),
            ),
          ),
        if (isDark) ...[
          const Positioned(
            top: -110,
            right: -80,
            child: _GlowBlob(size: 300, color: Color(0x3338BDF8)),
          ),
          const Positioned(
            bottom: 60,
            left: -100,
            child: _GlowBlob(size: 280, color: Color(0x2E2563EB)),
          ),
        ],
      ],
    );
  }
}

class _GlowBlob extends StatelessWidget {
  const _GlowBlob({required this.size, required this.color});

  final double size;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return IgnorePointer(
      child: Container(
        width: size,
        height: size,
        decoration: BoxDecoration(
          shape: BoxShape.circle,
          gradient: RadialGradient(
            colors: [color, color.withValues(alpha: 0)],
          ),
        ),
      ),
    );
  }
}