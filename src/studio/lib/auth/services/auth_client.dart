/// 身份云客户端：账号密码登录与账号信息，端点与 lite 同一套。
///
/// 失败口径也与 lite 对齐——服务端英文原文（`error_description` 之类）不上界面，
/// 原文留在网络面板。
library;

import 'dart:convert';

import 'package:http/http.dart' as http;

import '../../app/config.dart';
import '../models/user.dart';

class AuthException implements Exception {
  const AuthException(this.message);

  final String message;

  @override
  String toString() => message;
}

class AuthClient {
  AuthClient({http.Client? client}) : _client = client ?? http.Client();

  final http.Client _client;

  /// 账号密码登录，成功返回 access_token
  Future<String> login(String username, String password) async {
    final http.Response resp;
    try {
      resp = await _client.post(
        Uri.parse('${AppConfig.authBase}/oauth/token'),
        headers: {'Content-Type': 'application/x-www-form-urlencoded'},
        body: {
          'grant_type': 'password',
          'username': username,
          'password': password,
        },
      );
    } on Exception {
      throw const AuthException('登录失败，请检查网络');
    }

    if (resp.statusCode == 401) {
      // 401 恒为凭证不通过：给中文口径，服务端英文 OAuth 原文不进界面
      throw const AuthException('账号或密码错误');
    }
    if (resp.statusCode == 502 ||
        resp.statusCode == 503 ||
        resp.statusCode == 504) {
      throw const AuthException('认证服务正在唤醒（首次访问约 1 分钟），请稍后重试');
    }
    if (resp.statusCode != 200) {
      throw const AuthException('登录失败，请稍后重试');
    }

    final body = jsonDecode(utf8.decode(resp.bodyBytes));
    final token = body is Map<String, dynamic> ? body['access_token'] : null;
    if (token is! String || token.isEmpty) {
      throw const AuthException('登录响应缺少 access_token');
    }
    return token;
  }

  /// 账号信息（Bearer）
  Future<SessionUser> userInfo(String token) async {
    final http.Response resp;
    try {
      resp = await _client.get(
        Uri.parse('${AppConfig.authBase}/userinfo'),
        headers: {'Authorization': 'Bearer $token'},
      );
    } on Exception {
      throw const AuthException('获取账号信息失败，请稍后重试');
    }

    if (resp.statusCode == 401) {
      throw const AuthException('登录已失效，请重新登录');
    }
    if (resp.statusCode != 200) {
      throw const AuthException('获取账号信息失败，请稍后重试');
    }
    final body = jsonDecode(utf8.decode(resp.bodyBytes));
    if (body is! Map<String, dynamic>) {
      throw const AuthException('账号信息格式不对');
    }
    return SessionUser.fromJson(body);
  }
}
