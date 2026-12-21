import 'package:flutter/material.dart';

import '../../widgets/glass_card.dart';

/// 分组标题：蓝色渐变竖条 + 渐变文字（替代原来的分割线标题）
class DividerPreference extends StatelessWidget {
  const DividerPreference({super.key, required this.title});

  final String title;

  @override
  Widget build(BuildContext context) {
    return GlassSectionTitle(title: title);
  }
}

/// 单个设置项：液态玻璃胶囊卡片
class BasicPreference extends StatelessWidget {
  final String title;
  final String subtitle;
  final Widget? leading;
  final Widget? trailing;
  final GestureTapCallback? onTap;

  const BasicPreference({
    super.key,
    required this.title,
    required this.subtitle,
    this.onTap,
    this.leading,
    this.trailing,
  });

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return GlassCard(
      margin: const EdgeInsets.symmetric(horizontal: 14, vertical: 4),
      radius: 20,
      blur: 16,
      child: ListTile(
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(20)),
        contentPadding: const EdgeInsets.symmetric(horizontal: 16, vertical: 2),
        title: Text(
          title,
          style: const TextStyle(fontSize: 15, fontWeight: FontWeight.w700),
        ),
        subtitle: subtitle.isEmpty
            ? null
            : Padding(
                padding: const EdgeInsets.only(top: 2),
                child: Text(
                  subtitle,
                  style: TextStyle(
                    fontSize: 12.5,
                    height: 1.35,
                    color: theme.colorScheme.onSurfaceVariant,
                  ),
                ),
              ),
        leading: leading == null
            ? null
            : Container(
                width: 38,
                height: 38,
                decoration: BoxDecoration(
                  gradient: const LinearGradient(
                    begin: Alignment.topLeft,
                    end: Alignment.bottomRight,
                    colors: [Color(0x3338BDF8), Color(0x2E2563EB)],
                  ),
                  borderRadius: BorderRadius.circular(12),
                ),
                child: IconTheme(
                  data: IconThemeData(
                    size: 21,
                    color: theme.colorScheme.primary,
                  ),
                  child: Center(child: leading!),
                ),
              ),
        trailing: trailing,
        onTap: onTap,
      ),
    );
  }
}

class SwitchPreference extends StatelessWidget {
  const SwitchPreference({
    super.key,
    required this.title,
    required this.subtitle,
    this.icon,
    required this.value,
    required this.onChanged,
  });

  final String title;
  final String subtitle;
  final Widget? icon;
  final bool value;
  final ValueChanged<bool> onChanged;

  @override
  Widget build(BuildContext context) {
    return BasicPreference(
      title: title,
      subtitle: subtitle,
      leading: icon,
      trailing: Switch(value: value, onChanged: onChanged),
      onTap: () {
        onChanged(!value);
      },
    );
  }
}