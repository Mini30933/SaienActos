import 'package:shared_preferences/shared_preferences.dart';

/// 服务器地址配置：App 不启动手机本地后端，
/// 网页与接口全部走你自己部署的 SaienActos 后端。
class ServerConfig {
  static const String _key = 'server_url';

  /// 默认服务器地址：改成你自己部署的后端地址（域名 + HTTPS）。
  static const String defaultServerUrl = 'https://example.com';

  /// 旧版本保存的默认地址（启动时自动迁移到新默认地址）
  static const String _legacyDefaultUrl = 'http://example.com';

  static String _serverUrl = defaultServerUrl;

  static String get serverUrl => _serverUrl;

  static String normalize(String url) {
    var u = url.trim();
    if (u.isEmpty) return defaultServerUrl;
    if (!u.startsWith('http://') && !u.startsWith('https://')) {
      u = 'http://$u';
    }
    while (u.endsWith('/')) {
      u = u.substring(0, u.length - 1);
    }
    return u;
  }

  /// 读取已保存的服务器地址；没有保存过则使用默认地址。
  static Future<String> init() async {
    try {
      final prefs = await SharedPreferences.getInstance();
      final saved = prefs.getString(_key);
      if (saved != null && saved.trim().isNotEmpty) {
        var s = normalize(saved);
        // 老版本保存的是旧 IP 地址，自动迁移到 https 域名
        if (s == _legacyDefaultUrl) {
          s = defaultServerUrl;
          await prefs.setString(_key, s);
        }
        _serverUrl = s;
      }
    } catch (_) {
      // ignore, use default
    }
    return _serverUrl;
  }

  /// 保存新的服务器地址。
  static Future<String> setServerUrl(String url) async {
    final normalized = normalize(url);
    _serverUrl = normalized;
    try {
      final prefs = await SharedPreferences.getInstance();
      await prefs.setString(_key, normalized);
    } catch (_) {
      // ignore persistence failure, in-memory value still applies
    }
    return normalized;
  }

  /// 恢复默认服务器地址。
  static Future<String> reset() => setServerUrl(defaultServerUrl);
}