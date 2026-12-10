/// 服务地址：构建时 `--dart-define` 注入，未注入或注入空值时回退本机地址。
///
/// 与 lite 同一套口径——网关前缀是服务标识（`/qtdata`、`/qtcloud-auth`），
/// 资源路径本身不再带 `/api/v1/` 或 `qtdata` 段。
class AppConfig {
  static const String _api = String.fromEnvironment('API_BASE_URL');
  static const String _auth = String.fromEnvironment('AUTH_BASE_URL');

  /// provider（网关服务前缀 /qtdata）
  static String get apiBase => _api.isEmpty ? 'http://localhost:8000' : _api;

  /// 身份云（网关服务前缀 /qtcloud-auth）
  static String get authBase => _auth.isEmpty ? 'http://localhost:8080' : _auth;
}
