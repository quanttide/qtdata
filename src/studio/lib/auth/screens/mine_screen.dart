/// 我的：未登录显登录表单，已登录显账号信息与退出。
///
/// 失败口径与 lite 一致——服务端英文原文不上界面。
library;

import 'package:flutter/material.dart';

import '../models/user.dart';
import '../services/auth_client.dart';
import '../services/session.dart';
import '../../app/views/section_header.dart';

class MineScreen extends StatefulWidget {
  const MineScreen({super.key, this.auth});

  /// 测试注入用；不传则用真实身份云客户端
  final AuthClient? auth;

  @override
  State<MineScreen> createState() => _MineScreenState();
}

class _MineScreenState extends State<MineScreen> {
  late final AuthClient _auth;
  final _username = TextEditingController();
  final _password = TextEditingController();

  bool _submitting = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _auth = widget.auth ?? AuthClient();
  }

  @override
  void dispose() {
    _username.dispose();
    _password.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    final username = _username.text.trim();
    final password = _password.text;
    if (username.isEmpty || password.isEmpty) {
      setState(() => _error = '请填账号和密码');
      return;
    }
    setState(() {
      _submitting = true;
      _error = null;
    });
    try {
      final token = await _auth.login(username, password);
      final user = await _auth.userInfo(token);
      await Session.instance.signIn(token, user);
      if (!mounted) return;
      setState(() => _submitting = false);
    } on AuthException catch (err) {
      if (!mounted) return;
      setState(() {
        _error = err.message;
        _submitting = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: Session.instance,
      builder: (context, _) {
        final session = Session.instance;
        if (session.signedIn && session.user != null) {
          return _AccountPanel(user: session.user!, onSignOut: session.signOut);
        }
        return _SignInForm(
          username: _username,
          password: _password,
          submitting: _submitting,
          error: _error,
          onSubmit: _submit,
        );
      },
    );
  }
}

class _SignInForm extends StatelessWidget {
  const _SignInForm({
    required this.username,
    required this.password,
    required this.submitting,
    required this.error,
    required this.onSubmit,
  });

  final TextEditingController username;
  final TextEditingController password;
  final bool submitting;
  final String? error;
  final Future<void> Function() onSubmit;

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      padding: const EdgeInsets.symmetric(horizontal: 24, vertical: 32),
      child: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 420),
          child: Card(
            elevation: 0,
            color: Colors.white,
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(16),
            ),
            child: Padding(
              padding: const EdgeInsets.all(24),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                mainAxisSize: MainAxisSize.min,
                children: [
                  const SectionHeader(icon: Icons.login, title: '登录'),
                  const SizedBox(height: 8),
                  const Text(
                    '用量潮账号登录，登录后可看全量认领与自己的那部分。',
                    style: TextStyle(fontSize: 13, color: Color(0xFF64748B)),
                  ),
                  const SizedBox(height: 20),
                  TextField(
                    controller: username,
                    decoration: const InputDecoration(
                      labelText: '账号（手机号/邮箱/用户名）',
                      border: OutlineInputBorder(),
                    ),
                    autofillHints: const [AutofillHints.username],
                    onSubmitted: (_) => onSubmit(),
                  ),
                  const SizedBox(height: 12),
                  TextField(
                    controller: password,
                    decoration: const InputDecoration(
                      labelText: '密码',
                      border: OutlineInputBorder(),
                    ),
                    obscureText: true,
                    autofillHints: const [AutofillHints.password],
                    onSubmitted: (_) => onSubmit(),
                  ),
                  if (error != null) ...[
                    const SizedBox(height: 12),
                    Text(
                      error!,
                      style: const TextStyle(
                        fontSize: 13,
                        color: Color(0xFFDC2626),
                      ),
                    ),
                  ],
                  const SizedBox(height: 16),
                  SizedBox(
                    width: double.infinity,
                    child: FilledButton(
                      onPressed: submitting ? null : onSubmit,
                      child: Text(submitting ? '登录中…' : '登录'),
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _AccountPanel extends StatelessWidget {
  const _AccountPanel({required this.user, required this.onSignOut});

  final SessionUser user;
  final Future<void> Function() onSignOut;

  @override
  Widget build(BuildContext context) {
    final rows = <MapEntry<String, String>>[
      MapEntry('昵称', _blank(user.nickname)),
      MapEntry('用户名', _blank(user.username)),
      MapEntry('邮箱', _blank(user.email)),
    ];
    return SingleChildScrollView(
      padding: const EdgeInsets.symmetric(horizontal: 24, vertical: 32),
      child: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 560),
          child: Card(
            elevation: 0,
            color: Colors.white,
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(16),
            ),
            child: Padding(
              padding: const EdgeInsets.all(24),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                mainAxisSize: MainAxisSize.min,
                children: [
                  const SectionHeader(icon: Icons.badge_outlined, title: '我的'),
                  const SizedBox(height: 16),
                  for (final row in rows)
                    Padding(
                      padding: const EdgeInsets.symmetric(vertical: 6),
                      child: Row(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          SizedBox(
                            width: 72,
                            child: Text(
                              row.key,
                              style: const TextStyle(
                                fontSize: 13,
                                color: Color(0xFF94A3B8),
                              ),
                            ),
                          ),
                          Expanded(
                            child: Text(
                              row.value,
                              style: const TextStyle(
                                fontSize: 14,
                                color: Color(0xFF1F2937),
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
                  const SizedBox(height: 20),
                  OutlinedButton.icon(
                    onPressed: () => onSignOut(),
                    icon: const Icon(Icons.logout, size: 16),
                    label: const Text('退出登录'),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }

  static String _blank(String value) => value.isEmpty ? '-' : value;
}
