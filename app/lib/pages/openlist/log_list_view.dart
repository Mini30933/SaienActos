import 'package:saienactos_mobile/pages/openlist/log_level_view.dart';
import 'package:flutter/material.dart';
import 'package:flutter_svg/flutter_svg.dart';

import '../../design/theme.dart';

class Log {
  final int level;
  final String time;
  final String content;

  Log(this.level, this.time, this.content);
}

class LogListView extends StatefulWidget {
  const LogListView({Key? key, required this.logs, this.controller}) : super(key: key);

  final List<Log> logs;
  final ScrollController? controller;

  @override
  State<LogListView> createState() => _LogListViewState();
}

class _LogListViewState extends State<LogListView> {
  @override
  Widget build(BuildContext context) {
    if (widget.logs.isEmpty) {
      return Center(
        child: SpringIn(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              SvgPicture.asset('assets/q_mascot.svg', width: 132, height: 132),
              const SizedBox(height: 12),
              const Text(
                '暂无日志',
                style: TextStyle(
                  fontSize: 14.5,
                  fontWeight: FontWeight.w700,
                  color: AppColors.ink,
                ),
              ),
            ],
          ),
        ),
      );
    }
    return ListView.builder(
      padding: const EdgeInsets.only(top: 4, bottom: 6),
      itemCount: widget.logs.length,
      controller: widget.controller,
      itemBuilder: (context, index) {
        final log = widget.logs[index];
        return Padding(
          padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
          child: Material(
            color: Colors.transparent,
            child: ListTile(
              dense: true,
              shape: RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(14),
              ),
              title: SelectableText(
                log.content,
                style: const TextStyle(fontSize: 13.2, height: 1.4),
              ),
              subtitle: SelectableText(
                log.time,
                style: TextStyle(
                  fontSize: 11.5,
                  color: Theme.of(context).colorScheme.onSurfaceVariant,
                ),
              ),
              leading: LogLevelView(level: log.level),
            ),
          ),
        );
      },
    );
  }
}
