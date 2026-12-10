/// 账号信息：来自身份云 `/userinfo`，字段与 lite 一致。
library;

class SessionUser {
  const SessionUser({
    required this.sub,
    required this.username,
    this.email = '',
    this.nickname = '',
  });

  final String sub;
  final String username;
  final String email;
  final String nickname;

  factory SessionUser.fromJson(Map<String, dynamic> json) => SessionUser(
    sub: json['sub'] as String? ?? '',
    username: json['username'] as String? ?? '',
    email: json['email'] as String? ?? '',
    nickname: json['nickname'] as String? ?? '',
  );
}
