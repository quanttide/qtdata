/// 配方：字段与 provider 的 `internal/content/data/recipes.json` 一致。
///
/// studio 不存配方数据，内容全部由 `GET /content` 下发——与 lite 同一份契约，
/// 改内容 = 改 JSON 再发一版 provider，两端都不用重部署。
library;

/// 一条验收标准：判什么、怎么判、判完留什么证据。
class Criterion {
  const Criterion({
    required this.id,
    required this.standard,
    required this.check,
    required this.evidence,
  });

  final String id;
  final String standard;

  /// 怎么判：可执行的一步，最好能重跑
  final String check;

  /// 判完留什么证据
  final String evidence;

  factory Criterion.fromJson(Map<String, dynamic> json) => Criterion(
    id: json['id'] as String? ?? '',
    standard: json['standard'] as String? ?? '',
    check: json['check'] as String? ?? '',
    evidence: json['evidence'] as String? ?? '',
  );
}

/// 三个槽位的名字：换一个客户只改本单接入，槽位不动。
class Slots {
  const Slots({
    required this.source,
    required this.compute,
    required this.output,
  });

  final String source;
  final String compute;
  final String output;

  factory Slots.fromJson(Map<String, dynamic> json) => Slots(
    source: json['source'] as String? ?? '',
    compute: json['compute'] as String? ?? '',
    output: json['output'] as String? ?? '',
  );
}

/// 本单接入：这一单实际接的产品，换客户只改这里。
class Deployment {
  const Deployment({
    required this.source,
    required this.compute,
    required this.output,
  });

  final String source;
  final String compute;
  final String output;

  factory Deployment.fromJson(Map<String, dynamic> json) => Deployment(
    source: json['source'] as String? ?? '',
    compute: json['compute'] as String? ?? '',
    output: json['output'] as String? ?? '',
  );
}

class Recipe {
  const Recipe({
    required this.slug,
    required this.name,
    required this.belongsTo,
    required this.summary,
    required this.status,
    required this.steps,
    this.goal,
    this.slots,
    this.deployment,
    this.acceptance = const [],
  });

  final String slug;
  final String name;
  final String belongsTo;
  final String summary;

  /// `wip` 在做、`live` 已上架
  final String status;
  final List<String> steps;
  final String? goal;
  final Slots? slots;
  final Deployment? deployment;
  final List<Criterion> acceptance;

  bool get isLive => status == 'live';

  factory Recipe.fromJson(Map<String, dynamic> json) => Recipe(
    slug: json['slug'] as String? ?? '',
    name: json['name'] as String? ?? '',
    belongsTo: json['belongsTo'] as String? ?? '',
    summary: json['summary'] as String? ?? '',
    status: json['status'] as String? ?? 'wip',
    steps: (json['steps'] as List?)?.whereType<String>().toList() ?? const [],
    goal: json['goal'] as String?,
    slots: json['slots'] is Map<String, dynamic>
        ? Slots.fromJson(json['slots'] as Map<String, dynamic>)
        : null,
    deployment: json['deployment'] is Map<String, dynamic>
        ? Deployment.fromJson(json['deployment'] as Map<String, dynamic>)
        : null,
    acceptance:
        (json['acceptance'] as List?)
            ?.whereType<Map<String, dynamic>>()
            .map(Criterion.fromJson)
            .toList() ??
        const [],
  );
}
