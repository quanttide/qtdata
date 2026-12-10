import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import 'package:qtdata_studio/recipe/services/content_api.dart';

void main() {
  const payload = {
    'version': 1,
    'recipes': [
      {
        'slug': 'market-management',
        'name': '获取麦肯锡官网的营销案例',
        'belongsTo': '营销管理',
        'summary': '从官网抓取公开案例并结构化',
        'status': 'live',
        'steps': ['打开国际站', '筛出案例列表'],
        'goal': '拿到可复用的案例清单',
        'slots': {'source': '国际站', 'compute': '容器', 'output': 'JSON 元数据'},
        'deployment': {'source': '国际站', 'compute': '容器', 'output': 'JSON 元数据'},
        'acceptance': [
          {
            'id': 'coverage',
            'standard': '五条验收标准全部有证据',
            'check': '按标准逐条复跑',
            'evidence': '截图与响应原文',
          },
        ],
      },
    ],
  };

  test('版本对得上就装载配方，字段齐全', () async {
    final api = ContentApi(
      client: MockClient(
        (request) async => http.Response.bytes(
          utf8.encode(jsonEncode(payload)),
          200,
          headers: {'content-type': 'application/json'},
        ),
      ),
    );

    final recipes = await api.load();
    expect(recipes, hasLength(1));
    final recipe = api.bySlug('market-management');
    expect(recipe, isNotNull);
    expect(recipe!.name, '获取麦肯锡官网的营销案例');
    expect(recipe.isLive, isTrue);
    expect(recipe.slots?.source, '国际站');
    expect(recipe.acceptance.single.check, '按标准逐条复跑');
    expect(recipe.steps, hasLength(2));
  });

  test('版本不认识就不猜字段', () async {
    final api = ContentApi(
      client: MockClient(
        (request) async => http.Response.bytes(
          utf8.encode(jsonEncode({'version': 2, 'recipes': <dynamic>[]})),
          200,
        ),
      ),
    );

    await expectLater(
      api.load(),
      throwsA(
        isA<ContentException>().having(
          (e) => e.message,
          'message',
          contains('不兼容'),
        ),
      ),
    );
  });

  test('网关 504 给唤醒提示，不是英文原文', () async {
    final api = ContentApi(
      client: MockClient((request) async => http.Response('', 504)),
    );

    await expectLater(
      api.load(),
      throwsA(
        isA<ContentException>().having(
          (e) => e.message,
          'message',
          contains('唤醒'),
        ),
      ),
    );
  });

  test('载荷缺 recipes 给格式错', () async {
    final api = ContentApi(
      client: MockClient(
        (request) async =>
            http.Response.bytes(utf8.encode(jsonEncode({'version': 1})), 200),
      ),
    );

    await expectLater(
      api.load(),
      throwsA(
        isA<ContentException>().having(
          (e) => e.message,
          'message',
          contains('配方列表'),
        ),
      ),
    );
  });
}
