// 端到端冒烟：启动 → 配方目录 → 切到我的 → 回配方。
//
// 用 `-d linux` 真跑（`flutter test integration_test -d linux`）；测试环境
// 内容服务连不上，断言落在导航与路由上，不断言业务数据。
import 'package:flutter_test/flutter_test.dart';
import 'package:integration_test/integration_test.dart';

import 'package:qtdata_studio/main.dart' as app;

void main() {
  IntegrationTestWidgetsFlutterBinding.ensureInitialized();

  testWidgets('启动后能从配方目录切到我的再回来', (tester) async {
    await app.main();
    await tester.pumpAndSettle();

    expect(find.text('配方'), findsOneWidget);
    expect(find.text('我的'), findsOneWidget);

    await tester.tap(find.text('我的'));
    await tester.pumpAndSettle();
    expect(find.text('用量潮账号登录，登录后可查看账号信息。'), findsOneWidget);

    await tester.tap(find.text('配方'));
    await tester.pumpAndSettle();
    expect(find.text('配方'), findsOneWidget);
  });
}
