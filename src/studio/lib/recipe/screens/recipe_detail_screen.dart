/// 配方详情：目标 / 本单接入 / 步骤 / 验收标准 四段。
///
/// 字段缺省时该段整段不渲染（不猜、不留空标题）——与 lite 同一口径。
library;

import 'package:flutter/material.dart';

import '../models/recipe.dart';
import '../services/content_api.dart';
import '../../app/views/responsive.dart';
import '../../app/views/section_header.dart';

class RecipeDetailScreen extends StatefulWidget {
  const RecipeDetailScreen({super.key, required this.slug});

  final String slug;

  @override
  State<RecipeDetailScreen> createState() => _RecipeDetailScreenState();
}

class _RecipeDetailScreenState extends State<RecipeDetailScreen> {
  late final ContentApi _api;
  Future<Recipe?>? _future;

  @override
  void initState() {
    super.initState();
    _api = ContentApi();
    _future = _load();
  }

  Future<Recipe?> _load() async {
    await _api.load();
    return _api.bySlug(widget.slug);
  }

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<Recipe?>(
      future: _future,
      builder: (context, snap) {
        if (snap.connectionState != ConnectionState.done) {
          return const Center(child: CircularProgressIndicator());
        }
        final recipe = snap.data;
        if (recipe == null) {
          return const Center(child: Text('没有这份配方'));
        }
        return ListView(
          padding: pageHPadding(context).copyWith(top: 20, bottom: 32),
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        recipe.name,
                        style: const TextStyle(
                          fontSize: 20,
                          fontWeight: FontWeight.w700,
                          color: Color(0xFF111827),
                        ),
                      ),
                      const SizedBox(height: 4),
                      Text(
                        recipe.belongsTo,
                        style: const TextStyle(
                          fontSize: 12,
                          color: Color(0xFF94A3B8),
                        ),
                      ),
                    ],
                  ),
                ),
                Text(
                  recipe.isLive ? '已上架' : '在做',
                  style: TextStyle(
                    fontSize: 12,
                    fontWeight: FontWeight.w600,
                    color: recipe.isLive
                        ? const Color(0xFF059669)
                        : const Color(0xFFD97706),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 16),
            if (recipe.goal case final goal?)
              _Section(title: '目标', child: Text(goal)),
            if (recipe.deployment case final deployment?)
              _Section(
                title: '本单接入',
                child: _DeploymentTable(recipe: recipe, deployment: deployment),
              ),
            if (recipe.steps.isNotEmpty)
              _Section(
                title: '步骤',
                child: _StepsList(steps: recipe.steps),
              ),
            if (recipe.acceptance.isNotEmpty)
              _Section(
                title: '验收标准',
                subtitle: '怎么判、留什么证据',
                child: _AcceptanceList(criteria: recipe.acceptance),
              ),
          ],
        );
      },
    );
  }
}

class _Section extends StatelessWidget {
  const _Section({required this.title, required this.child, this.subtitle});

  final String title;
  final String? subtitle;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    return Card(
      elevation: 0,
      color: Colors.white,
      margin: const EdgeInsets.only(bottom: 14),
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(14)),
      child: Padding(
        padding: const EdgeInsets.all(18),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            SectionHeader(
              icon: Icons.crop_square,
              title: title,
              subtitle: subtitle ?? '',
            ),
            const SizedBox(height: 12),
            child,
          ],
        ),
      ),
    );
  }
}

class _DeploymentTable extends StatelessWidget {
  const _DeploymentTable({required this.recipe, required this.deployment});

  final Recipe recipe;
  final Deployment deployment;

  @override
  Widget build(BuildContext context) {
    final slots = recipe.slots;
    final rows = <(String, String)>[
      (slots?.source ?? '来源', deployment.source),
      (slots?.compute ?? '算力', deployment.compute),
      (slots?.output ?? '产出', deployment.output),
    ];
    return Column(
      children: [
        for (final (label, value) in rows)
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 5),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                SizedBox(
                  width: 84,
                  child: Text(
                    label,
                    style: const TextStyle(
                      fontSize: 13,
                      color: Color(0xFF94A3B8),
                    ),
                  ),
                ),
                Expanded(
                  child: Text(
                    value.isEmpty ? '-' : value,
                    style: const TextStyle(
                      fontSize: 14,
                      color: Color(0xFF1F2937),
                    ),
                  ),
                ),
              ],
            ),
          ),
      ],
    );
  }
}

class _StepsList extends StatelessWidget {
  const _StepsList({required this.steps});

  final List<String> steps;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        for (var i = 0; i < steps.length; i++)
          Padding(
            padding: const EdgeInsets.only(bottom: 8),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Container(
                  width: 20,
                  height: 20,
                  alignment: Alignment.center,
                  decoration: const BoxDecoration(
                    color: Color(0xFFE0E7FF),
                    shape: BoxShape.circle,
                  ),
                  child: Text(
                    '${i + 1}',
                    style: const TextStyle(
                      fontSize: 11,
                      color: Color(0xFF4F46E5),
                    ),
                  ),
                ),
                const SizedBox(width: 10),
                Expanded(
                  child: Text(
                    steps[i],
                    style: const TextStyle(
                      fontSize: 13,
                      height: 1.6,
                      color: Color(0xFF374151),
                    ),
                  ),
                ),
              ],
            ),
          ),
      ],
    );
  }
}

class _AcceptanceList extends StatelessWidget {
  const _AcceptanceList({required this.criteria});

  final List<Criterion> criteria;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        for (final criterion in criteria)
          Container(
            width: double.infinity,
            margin: const EdgeInsets.only(bottom: 10),
            padding: const EdgeInsets.all(14),
            decoration: BoxDecoration(
              color: const Color(0xFFF8FAFC),
              borderRadius: BorderRadius.circular(10),
              border: Border.all(color: const Color(0xFFE2E8F0)),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  criterion.standard,
                  style: const TextStyle(
                    fontSize: 14,
                    fontWeight: FontWeight.w600,
                    color: Color(0xFF111827),
                  ),
                ),
                const SizedBox(height: 8),
                _LabelRow(label: '怎么判', value: criterion.check),
                const SizedBox(height: 4),
                _LabelRow(label: '留什么证据', value: criterion.evidence),
              ],
            ),
          ),
      ],
    );
  }
}

class _LabelRow extends StatelessWidget {
  const _LabelRow({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        SizedBox(
          width: 84,
          child: Text(
            label,
            style: const TextStyle(fontSize: 12, color: Color(0xFF94A3B8)),
          ),
        ),
        Expanded(
          child: Text(
            value.isEmpty ? '-' : value,
            style: const TextStyle(
              fontSize: 13,
              height: 1.6,
              color: Color(0xFF475569),
            ),
          ),
        ),
      ],
    );
  }
}
