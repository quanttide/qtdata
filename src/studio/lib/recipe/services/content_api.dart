/// 内容服务：`GET /recipes/` 一次拿全，装进内存供各页同步读取。
///
/// 与 lite 同一口径——页面不各自请求、不各自兜底；版本不认识时不猜字段。
library;

import 'dart:convert';

import 'package:http/http.dart' as http;

import '../../app/config.dart';
import '../models/recipe.dart';

/// 本端能渲染的内容契约版本；服务端版本不认识时给提示，不猜字段
const int supportedContentVersion = 1;

/// 内容异常：版本不认识、网关不可用、响应不是合法自持载荷
class ContentException implements Exception {
  const ContentException(this.message, [this.status]);

  final String message;
  final int? status;

  @override
  String toString() => message;
}

class ContentApi {
  ContentApi({http.Client? client}) : _client = client ?? http.Client();

  final http.Client _client;

  List<Recipe>? _cached;

  /// 已装载的配方；未装载会发起请求（调用方 await）
  Future<List<Recipe>> load() async {
    final cached = _cached;
    if (cached != null) return cached;

    final http.Response resp;
    try {
      resp = await _client.get(Uri.parse('${AppConfig.apiBase}/recipes/'));
    } on Exception {
      throw const ContentException('内容服务连不上，请检查网络后重试');
    }

    if (resp.statusCode == 502 ||
        resp.statusCode == 503 ||
        resp.statusCode == 504) {
      throw const ContentException('内容服务正在唤醒（首次访问约 1 分钟），请稍后重试');
    }
    if (resp.statusCode != 200) {
      throw ContentException(
        '内容加载失败（HTTP ${resp.statusCode}）',
        resp.statusCode,
      );
    }

    final body = jsonDecode(utf8.decode(resp.bodyBytes));
    if (body is! Map<String, dynamic>) {
      throw const ContentException('内容载荷格式不对');
    }
    if (body['version'] != supportedContentVersion) {
      throw ContentException(
        '内容版本 ${body['version']} 与本端不兼容（本端支持 $supportedContentVersion）',
      );
    }
    final recipes = body['recipes'];
    if (recipes is! List) {
      throw const ContentException('内容载荷里没有配方列表');
    }

    final parsed = recipes
        .whereType<Map<String, dynamic>>()
        .map(Recipe.fromJson)
        .toList(growable: false);
    _cached = parsed;
    return parsed;
  }

  /// 已装载的配方（未装载即未调用过 [load]，属编程错误）
  List<Recipe> loaded() {
    final cached = _cached;
    if (cached == null) {
      throw StateError('内容尚未装载：先 await load()');
    }
    return cached;
  }

  /// 按 slug 取一条
  Recipe? bySlug(String slug) {
    final all = _cached;
    if (all == null) return null;
    for (final recipe in all) {
      if (recipe.slug == slug) return recipe;
    }
    return null;
  }

  /// 测试清场：把内存内容清掉，用例之间互不影响
  void reset() => _cached = null;
}
