import 'package:go_router/go_router.dart';

import '../auth/screens/mine_screen.dart';
import '../claim/screens/claim_list_screen.dart';
import '../recipe/screens/recipe_detail_screen.dart';
import '../recipe/screens/recipe_list_screen.dart';
import './shell.dart';

/// 路由表（平台契约：Studio 统一用 go_router）。
///
/// - `/`                    配方目录
/// - `/recipes/:slug`       配方详情（四段：目标 / 本单接入 / 步骤 / 验收标准）
/// - `/claims`              认领单（全量 / 我的）
/// - `/mine`                我的（登录、账号信息）
///
/// 四条都在 [AppShell] 里，导航高亮按路径算（详情页归配方）。
///
/// [initialLocation] 非空时用 `overridePlatformDefaultLocation` 强制生效：
/// Web 构建里平台默认路由会退化成 `/`（深链冷启动曾落到列表页），生产入口
/// （`main.dart` 的 `_webInitialLocation`）从 `Uri.base` 取浏览器地址传进来；
/// 测试也通过本参数注入入口地址。
GoRouter buildRouter({String? initialLocation}) {
  return GoRouter(
    initialLocation: initialLocation,
    overridePlatformDefaultLocation: initialLocation != null,
    routes: <RouteBase>[
      ShellRoute(
        builder: (context, state, child) =>
            AppShell(location: state.uri.path, child: child),
        routes: <RouteBase>[
          GoRoute(
            path: '/',
            builder: (context, state) => const RecipeListScreen(),
          ),
          GoRoute(
            path: '/recipes/:slug',
            builder: (context, state) =>
                RecipeDetailScreen(slug: state.pathParameters['slug'] ?? ''),
          ),
          GoRoute(
            path: '/claims',
            builder: (context, state) => const ClaimListScreen(),
          ),
          GoRoute(
            path: '/mine',
            builder: (context, state) => const MineScreen(),
          ),
        ],
      ),
    ],
  );
}
