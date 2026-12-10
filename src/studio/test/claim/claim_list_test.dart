import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'package:qtdata_studio/auth/models/user.dart';
import 'package:qtdata_studio/auth/services/session.dart';
import 'package:qtdata_studio/claim/screens/claim_list_screen.dart';
import 'package:qtdata_studio/claim/services/claims_api.dart';

void main() {
  setUp(() async {
    SharedPreferences.setMockInitialValues({});
    await Session.instance.signOut();
  });

  tearDown(() async {
    await Session.instance.signOut();
  });

  const claims = {
    'claims': [
      {
        'id': 'c-1',
        'recipe': 'market-management',
        'org': '试点企业',
        'source': '国际站',
        'compute': '容器',
        'output': 'JSON 元数据',
        'owner': 'sub-1',
        'username': '数据负责人',
        'created_at': '2026-12-10T00:00:00Z',
      },
      {
        'id': 'c-2',
        'recipe': 'market-management',
        'org': '别家企业',
        'source': '国内站',
        'compute': '容器',
        'output': 'CSV',
        'owner': 'sub-2',
        'username': '别家的人',
        'created_at': '2026-12-09T00:00:00Z',
      },
    ],
  };

  Future<void> pumpClaims(WidgetTester tester, ClaimsApi api) async {
    tester.view.physicalSize = const Size(900, 1600);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.reset);

    await tester.pumpWidget(MaterialApp(home: ClaimListScreen(api: api)));
    await tester.pumpAndSettle();
  }

  testWidgets('全量：跨企业的认领都在列表里', (tester) async {
    await Session.instance.signIn(
      'tk-1',
      const SessionUser(sub: 'sub-1', username: '数据负责人'),
    );

    final seen = <String>[];
    final api = ClaimsApi(
      client: MockClient((request) async {
        seen.add('${request.method} ${request.url.path}');
        return http.Response.bytes(
          utf8.encode(jsonEncode(claims)),
          200,
          headers: {'content-type': 'application/json'},
        );
      }),
    );

    await pumpClaims(tester, api);

    expect(seen.single, 'GET /recipe-claims/all');
    expect(find.text('试点企业'), findsOneWidget);
    expect(find.text('别家企业'), findsOneWidget);
    expect(find.text('JSON 元数据'), findsOneWidget);
  });

  testWidgets('切「我的」走 listMine，不再打全量', (tester) async {
    await Session.instance.signIn(
      'tk-1',
      const SessionUser(sub: 'sub-1', username: '数据负责人'),
    );

    final seen = <String>[];
    final api = ClaimsApi(
      client: MockClient((request) async {
        seen.add(request.url.path);
        // listMine 只回自己那条
        final mine = {
          'claims': [claims['claims']!.first],
        };
        return http.Response.bytes(
          utf8.encode(jsonEncode(mine)),
          200,
          headers: {'content-type': 'application/json'},
        );
      }),
    );

    await pumpClaims(tester, api);
    expect(seen, ['/recipe-claims/all']);

    await tester.tap(find.text('我的'));
    await tester.pumpAndSettle();

    expect(seen, ['/recipe-claims/all', '/recipe-claims']);
    expect(find.text('试点企业'), findsOneWidget);
    expect(find.text('别家企业'), findsNothing);
  });

  testWidgets('未登录给去登录入口', (tester) async {
    final api = ClaimsApi(
      client: MockClient((request) async => http.Response('', 401)),
    );

    await pumpClaims(tester, api);

    expect(find.text('登录后才能读认领记录'), findsOneWidget);
    expect(find.text('去登录'), findsOneWidget);
  });
}
