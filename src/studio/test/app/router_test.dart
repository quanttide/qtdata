import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'package:qtdata_studio/app/router.dart';
import 'package:qtdata_studio/auth/screens/mine_screen.dart';
import 'package:qtdata_studio/claim/screens/claim_list_screen.dart';
import 'package:qtdata_studio/recipe/screens/recipe_list_screen.dart';

void main() {
  setUp(() {
    // session 启动时读本地 token，测试给一份空的
    SharedPreferences.setMockInitialValues({});
  });

  /// 调大视口让列表一次性 build 全部内容
  void useTallViewport(WidgetTester tester) {
    tester.view.physicalSize = const Size(900, 2400);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.reset);
  }

  Future<void> pumpAt(WidgetTester tester, String location) async {
    useTallViewport(tester);
    final router = buildRouter(initialLocation: location);
    addTearDown(router.dispose);
    await tester.pumpWidget(MaterialApp.router(routerConfig: router));
    await tester.pumpAndSettle();
  }

  testWidgets('入口 / 渲染配方目录与三项导航', (tester) async {
    await pumpAt(tester, '/');

    expect(find.byType(RecipeListScreen), findsOneWidget);
    expect(find.text('配方'), findsOneWidget);
    expect(find.text('认领单'), findsOneWidget);
    expect(find.text('我的'), findsOneWidget);
  });

  testWidgets('未登录进 /claims 提示并给去登录', (tester) async {
    await pumpAt(tester, '/claims');

    expect(find.byType(ClaimListScreen), findsOneWidget);
    expect(find.text('登录后才能读认领记录'), findsOneWidget);
    expect(find.text('去登录'), findsOneWidget);
  });

  testWidgets('未登录进 /mine 显登录表单', (tester) async {
    await pumpAt(tester, '/mine');

    expect(find.byType(MineScreen), findsOneWidget);
    expect(find.text('登录'), findsWidgets);
    expect(find.text('账号（手机号/邮箱/用户名）'), findsOneWidget);
  });

  testWidgets('点导航切页且路径跟着走', (tester) async {
    useTallViewport(tester);
    final router = buildRouter(initialLocation: '/');
    addTearDown(router.dispose);
    await tester.pumpWidget(MaterialApp.router(routerConfig: router));
    await tester.pumpAndSettle();

    await tester.tap(find.text('认领单'));
    await tester.pumpAndSettle();
    expect(router.state.uri.path, '/claims');
    expect(find.byType(ClaimListScreen), findsOneWidget);

    await tester.tap(find.text('配方'));
    await tester.pumpAndSettle();
    expect(router.state.uri.path, '/');
    expect(find.byType(RecipeListScreen), findsOneWidget);
  });

  testWidgets('深链 /recipes/:slug 落在配方详情且导航归配方', (tester) async {
    await pumpAt(tester, '/recipes/market-management');

    // 详情页按 slug 找配方；测试环境内容服务连不上，页面给失败态而不是白屏
    expect(find.byType(RecipeListScreen), findsNothing);
    expect(find.text('配方'), findsOneWidget);
  });
}
