/// 登录态：token 存本地（Web 落 localStorage，桌面落应用配置），全局唯一来源。
///
/// 页面只读 [token] / [user] 并监听变化，不自己持有凭据——与 lite 的口径一致。
library;

import 'package:flutter/foundation.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../models/user.dart';

class Session extends ChangeNotifier {
  Session._();

  static final Session instance = Session._();

  static const String _tokenKey = 'quanttide-auth-jwt';

  String? _token;
  SessionUser? _user;
  bool _restored = false;

  String? get token => _token;
  SessionUser? get user => _user;
  bool get signedIn => _token != null;

  /// 启动时从本地恢复 token；账号信息按需拉，不启动就打接口
  Future<void> restore() async {
    if (_restored) return;
    _restored = true;
    final prefs = await SharedPreferences.getInstance();
    _token = prefs.getString(_tokenKey);
    notifyListeners();
  }

  Future<void> signIn(String token, SessionUser user) async {
    _token = token;
    _user = user;
    final prefs = await SharedPreferences.getInstance();
    await prefs.setString(_tokenKey, token);
    notifyListeners();
  }

  /// 换 token 对应的账号信息（恢复登录后拉一次）
  void adoptUser(SessionUser user) {
    _user = user;
    notifyListeners();
  }

  Future<void> signOut() async {
    _token = null;
    _user = null;
    final prefs = await SharedPreferences.getInstance();
    await prefs.remove(_tokenKey);
    notifyListeners();
  }
}
