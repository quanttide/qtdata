/// 认领单：企业认领一份配方留下的记录，字段与 provider 的 recipe-claims 一致。
library;

class Claim {
  const Claim({
    required this.id,
    required this.recipe,
    required this.org,
    required this.source,
    required this.compute,
    required this.output,
    required this.owner,
    required this.username,
    required this.createdAt,
  });

  final String id;
  final String recipe;

  /// 企业名
  final String org;

  /// 三个槽位的实际接入值
  final String source;
  final String compute;
  final String output;

  /// 认领人（身份云回填，客户端传什么都不采纳）
  final String owner;
  final String username;
  final String createdAt;

  factory Claim.fromJson(Map<String, dynamic> json) => Claim(
    id: json['id'] as String? ?? '',
    recipe: json['recipe'] as String? ?? '',
    org: json['org'] as String? ?? '',
    source: json['source'] as String? ?? '',
    compute: json['compute'] as String? ?? '',
    output: json['output'] as String? ?? '',
    owner: json['owner'] as String? ?? '',
    username: json['username'] as String? ?? '',
    createdAt: json['created_at'] as String? ?? '',
  );
}
