/// 导航骨架：桌面左栏、移动底部栏，三个去处——配方、认领单、我的。
///
/// 页面内容由路由给（[child]），骨架只管导航与当前高亮。
library;

import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

class AppShell extends StatelessWidget {
  const AppShell({super.key, required this.location, required this.child});

  /// 当前路径，用来算该高亮哪一项（含详情页归到配方）
  final String location;
  final Widget child;

  static const destinations = <(IconData, String, String)>[
    (Icons.menu_book_outlined, '配方', '/'),
    (Icons.assignment_outlined, '认领单', '/claims'),
    (Icons.person_outline, '我的', '/mine'),
  ];

  int get _index {
    if (location.startsWith('/claims')) return 1;
    if (location.startsWith('/mine')) return 2;
    return 0;
  }

  void _go(BuildContext context, int index) {
    context.go(destinations[index].$3);
  }

  @override
  Widget build(BuildContext context) {
    final index = _index;
    return LayoutBuilder(
      builder: (context, constraints) {
        final wide = constraints.maxWidth >= 640;
        if (wide) {
          return Row(
            children: [
              NavigationRail(
                selectedIndex: index,
                onDestinationSelected: (i) => _go(context, i),
                labelType: NavigationRailLabelType.all,
                leading: const Padding(
                  padding: EdgeInsets.only(top: 12, bottom: 20),
                  child: Text(
                    '量',
                    style: TextStyle(
                      fontSize: 20,
                      fontWeight: FontWeight.w700,
                      color: Color(0xFF4F46E5),
                    ),
                  ),
                ),
                destinations: [
                  for (final (icon, label, _) in destinations)
                    NavigationRailDestination(
                      icon: Icon(icon),
                      label: Text(label),
                    ),
                ],
              ),
              const VerticalDivider(
                width: 1,
                thickness: 1,
                color: Color(0xFFE2E8F0),
              ),
              Expanded(child: child),
            ],
          );
        }
        return Scaffold(
          body: child,
          bottomNavigationBar: NavigationBar(
            selectedIndex: index,
            onDestinationSelected: (i) => _go(context, i),
            destinations: [
              for (final (icon, label, _) in destinations)
                NavigationDestination(icon: Icon(icon), label: label),
            ],
          ),
        );
      },
    );
  }
}
