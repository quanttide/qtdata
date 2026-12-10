/// 认领单读取：全量给观测面，「我的」给企业自看。
///
/// 验证结论不在这里也不在 provider——它在量潮数据云那边，本端不取不存不勾。
library;

import 'dart:convert';

import 'package:http/http.dart' as http;

import '../../app/config.dart';
import '../models/claim.dart';

/// 认领接口异常：口径与 lite 一致（英文服务端原文不上界面）
class ClaimException implements Exception {
  const ClaimException(this.message, [this.status]);

  final String message;
  final int? status;

  @override
  String toString() => message;
}

class ClaimsApi {
  ClaimsApi({http.Client? client}) : _client = client ?? http.Client();

  final http.Client _client;

  /// 全量认领：观测面的数据源
  Future<List<Claim>> all(String token) => _list('/recipe-claims/all', token);

  /// 我认领的
  Future<List<Claim>> mine(String token) => _list('/recipe-claims', token);

  Future<List<Claim>> _list(String path, String token) async {
    final http.Response resp;
    try {
      resp = await _client.get(
        Uri.parse('${AppConfig.apiBase}$path'),
        headers: {'Authorization': 'Bearer $token'},
      );
    } on Exception {
      throw const ClaimException('请求没成功，请稍后再试');
    }

    switch (resp.statusCode) {
      case 401:
        throw const ClaimException('登录已失效，请重新登录', 401);
      case 403:
        throw const ClaimException('只能看自己认领的记录', 403);
      case 502:
      case 503:
      case 504:
        throw const ClaimException('身份服务正在唤醒，稍后再试');
      case 200:
        break;
      default:
        throw ClaimException('请求没成功，请稍后再试', resp.statusCode);
    }

    final body = jsonDecode(utf8.decode(resp.bodyBytes));
    if (body is! Map<String, dynamic> || body['claims'] is! List) {
      throw const ClaimException('认领数据格式不对');
    }
    return (body['claims'] as List)
        .whereType<Map<String, dynamic>>()
        .map(Claim.fromJson)
        .toList(growable: false);
  }
}
