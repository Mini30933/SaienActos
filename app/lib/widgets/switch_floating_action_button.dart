import 'package:flutter/material.dart';

import '../design/theme.dart';

/// 液态玻璃悬浮开关按钮：弹簧回弹 + 旋转切换
class SwitchFloatingButton extends StatefulWidget {
  final bool isSwitch;
  final ValueChanged<bool> onSwitchChange;

  const SwitchFloatingButton(
      {super.key, required this.isSwitch, required this.onSwitchChange});

  @override
  State<SwitchFloatingButton> createState() => _SwitchFloatingButtonState();
}

class _SwitchFloatingButtonState extends State<SwitchFloatingButton>
    with SingleTickerProviderStateMixin {
  late final AnimationController _controller;
  late final Animation<double> _rotation;
  late final Animation<double> _scale;

  @override
  void initState() {
    super.initState();
    _controller = AnimationController(
      vsync: this,
      duration: AppMotion.normal,
    );
    _rotation = CurvedAnimation(parent: _controller, curve: AppMotion.softSpring);
    _scale = TweenSequence<double>([
      TweenSequenceItem(tween: Tween(begin: 1.0, end: 0.82), weight: 30),
      TweenSequenceItem(
        tween: Tween(begin: 0.82, end: 1.0).chain(
          CurveTween(curve: Curves.elasticOut),
        ),
        weight: 70,
      ),
    ]).animate(_controller);
  }

  @override
  Widget build(BuildContext context) {
    final isRunning = widget.isSwitch;
    final icon = isRunning
        ? const Icon(Icons.stop_rounded, size: 38)
        : const Icon(Icons.send_rounded, size: 30);

    return ScaleTransition(
      scale: _scale,
      child: Container(
        decoration: BoxDecoration(
          shape: BoxShape.circle,
          gradient: isRunning
              ? const LinearGradient(
                  begin: Alignment.topLeft,
                  end: Alignment.bottomRight,
                  colors: [Color(0xFF60A5FA), Color(0xFF2563EB), Color(0xFF1E40AF)],
                )
              : AppColors.brandGradient,
          boxShadow: const [
            BoxShadow(
              color: Color(0x802563EB),
              blurRadius: 20,
              spreadRadius: -2,
              offset: Offset(0, 8),
            ),
          ],
        ),
        child: Material(
          color: Colors.transparent,
          shape: const CircleBorder(),
          clipBehavior: Clip.antiAlias,
          child: InkWell(
            onTap: () {
              _controller.forward(from: 0);
              widget.onSwitchChange(!widget.isSwitch);
            },
            child: SizedBox(
              width: 62,
              height: 62,
              child: RotationTransition(
                turns: Tween(begin: 0.0, end: 0.5).animate(_rotation),
                child: IconTheme(
                  data: const IconThemeData(color: Colors.white),
                  child: Center(child: icon),
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }
}