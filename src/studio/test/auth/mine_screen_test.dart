import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'package:qtdata_studio/auth/screens/mine_screen.dart';
import 'package:qtdata_studio/auth/services/auth_client.dart';

void main() {
  setUp(() => SharedPreferences.setMockInitialValues({}));

  AuthClient authReturning(http.Response response) =>
      AuthClient(client: MockClient((_) async => response));

  Future<void> submit(WidgetTester tester, AuthClient auth) async {
    tester.view.physicalSize = const Size(900, 1400);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.reset);

    await tester.pumpWidget(MaterialApp(home: MineScreen(auth: auth)));
    await tester.pumpAndSettle();

    await tester.enterText(find.byType(TextField).first, 'zhangguo');
    await tester.enterText(find.byType(TextField).at(1), 'secret');
    await tester.tap(find.widgetWithText(FilledButton, '登录'));
    await tester.pumpAndSettle();
  }

  testWidgets('凭证错误给中文口径，不回显服务端英文原文', (tester) async {
    await submit(
      tester,
      authReturning(
        http.Response(
          '{"error":"invalid_grant","error_description":"The provided authorization grant is invalid, expired, revoked"}',
          401,
        ),
      ),
    );

    expect(find.text('账号或密码错误'), findsOneWidget);
    expect(find.textContaining('authorization grant'), findsNothing);
  });

  testWidgets('非 401 服务端错误给中文口径，不回显英文', (tester) async {
    await submit(
      tester,
      authReturning(
        http.Response(
          '{"error":"server_error","error_description":"load failed"}',
          500,
        ),
      ),
    );

    expect(find.text('登录失败，请稍后重试'), findsOneWidget);
    expect(find.textContaining('load failed'), findsNothing);
  });

  testWidgets('网关唤醒给唤醒提示', (tester) async {
    await submit(tester, authReturning(http.Response('', 504)));

    expect(find.textContaining('唤醒'), findsOneWidget);
  });

  testWidgets('登录成功后显示账号信息与退出', (tester) async {
    var call = 0;
    final auth = AuthClient(
      client: MockClient((request) async {
        call++;
        if (request.url.path.endsWith('/oauth/token')) {
          return http.Response.bytes(
            utf8.encode('{"access_token":"tk-1"}'),
            200,
          );
        }
        return http.Response.bytes(
          utf8.encode(
            '{"sub":"u-1","username":"zhangguo","email":"z@example.com","nickname":"量潮同学"}',
          ),
          200,
        );
      }),
    );

    await submit(tester, auth);

    expect(call, 2);
    expect(find.text('量潮同学'), findsOneWidget);
    expect(find.text('z@example.com'), findsOneWidget);
    expect(find.text('退出登录'), findsOneWidget);
  });
}
