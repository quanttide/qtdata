/// 认领单：观测面的主表——谁认领了哪个配方、三个槽位填了什么。
///
/// 默认全量；切「我的」时按身份过滤（provider 的 listMine）。
/// 验收结论不在这里：它在量潮数据云，本端不取不存不勾。
library;

import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../models/claim.dart';
import '../services/claims_api.dart';
import '../../app/views/responsive.dart';
import '../../app/views/section_header.dart';
import '../../auth/services/session.dart';

enum _Scope { all, mine }

class ClaimListScreen extends StatefulWidget {
  const ClaimListScreen({super.key, this.api});

  /// 测试注入用；不传则用真实接口
  final ClaimsApi? api;

  @override
  State<ClaimListScreen> createState() => _ClaimListScreenState();
}

class _ClaimListScreenState extends State<ClaimListScreen> {
  late final ClaimsApi _api;
  _Scope _scope = _Scope.all;
  Future<List<Claim>>? _future;

  @override
  void initState() {
    super.initState();
    _api = widget.api ?? ClaimsApi();
    _future = _load();
  }

  Future<List<Claim>> _load() async {
    final token = Session.instance.token;
    if (token == null) {
      throw const ClaimException('登录后才能读认领记录', 401);
    }
    return _scope == _Scope.all ? _api.all(token) : _api.mine(token);
  }

  void _switch(_Scope scope) {
    if (scope == _scope) return;
    setState(() {
      _scope = scope;
      _future = _load();
    });
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Padding(
          padding: pageHPadding(context).copyWith(top: 20),
          child: Row(
            children: [
              const Expanded(
                child: SectionHeader(
                  icon: Icons.assignment_outlined,
                  title: '认领单',
                  subtitle: '配方被谁认领、槽位填了什么',
                ),
              ),
              SegmentedButton<_Scope>(
                showSelectedIcon: false,
                segments: const [
                  ButtonSegment(value: _Scope.all, label: Text('全量')),
                  ButtonSegment(value: _Scope.mine, label: Text('我的')),
                ],
                selected: {_scope},
                onSelectionChanged: (selection) => _switch(selection.first),
              ),
            ],
          ),
        ),
        const SizedBox(height: 12),
        Expanded(child: _buildList()),
      ],
    );
  }

  Widget _buildList() {
    return FutureBuilder<List<Claim>>(
      future: _future,
      builder: (context, snap) {
        if (snap.connectionState != ConnectionState.done) {
          return const Center(child: CircularProgressIndicator());
        }
        if (snap.hasError) {
          final err = snap.error;
          if (err is ClaimException && err.status == 401) {
            return _NeedSignIn(onSignIn: () => context.go('/mine'));
          }
          final message = err is ClaimException ? err.message : err.toString();
          return _ClaimFailed(
            message: message,
            onRetry: () => setState(() => _future = _load()),
          );
        }
        final claims = snap.data ?? const <Claim>[];
        if (claims.isEmpty) {
          return const Center(child: Text('还没有认领记录'));
        }
        return ListView.separated(
          padding: pageHPadding(context).copyWith(bottom: 32),
          itemCount: claims.length,
          separatorBuilder: (_, _) => const SizedBox(height: 12),
          itemBuilder: (context, index) => _ClaimCard(claim: claims[index]),
        );
      },
    );
  }
}

class _ClaimCard extends StatelessWidget {
  const _ClaimCard({required this.claim});

  final Claim claim;

  @override
  Widget build(BuildContext context) {
    final rows = <MapEntry<String, String>>[
      MapEntry('企业', claim.org),
      MapEntry('配方', claim.recipe),
      MapEntry('来源', claim.source),
      MapEntry('算力', claim.compute),
      MapEntry('产出', claim.output),
      MapEntry('认领人', claim.username),
      MapEntry('认领时间', claim.createdAt),
    ];
    return Card(
      elevation: 0,
      color: Colors.white,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(14)),
      child: Padding(
        padding: const EdgeInsets.all(18),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              claim.org.isEmpty ? '未填企业' : claim.org,
              style: const TextStyle(
                fontSize: 15,
                fontWeight: FontWeight.w600,
                color: Color(0xFF111827),
              ),
            ),
            const SizedBox(height: 10),
            for (final row in rows.skip(1))
              Padding(
                padding: const EdgeInsets.symmetric(vertical: 3),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    SizedBox(
                      width: 72,
                      child: Text(
                        row.key,
                        style: const TextStyle(
                          fontSize: 12,
                          color: Color(0xFF94A3B8),
                        ),
                      ),
                    ),
                    Expanded(
                      child: Text(
                        row.value.isEmpty ? '-' : row.value,
                        style: const TextStyle(
                          fontSize: 13,
                          color: Color(0xFF374151),
                        ),
                      ),
                    ),
                  ],
                ),
              ),
          ],
        ),
      ),
    );
  }
}

class _ClaimFailed extends StatelessWidget {
  const _ClaimFailed({required this.message, required this.onRetry});

  final String message;
  final VoidCallback onRetry;

  @override
  Widget build(BuildContext context) {
    return Center(
      child: Padding(
        padding: const EdgeInsets.all(32),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Icon(Icons.cloud_off, size: 36, color: Color(0xFF94A3B8)),
            const SizedBox(height: 12),
            Text(
              message,
              textAlign: TextAlign.center,
              style: const TextStyle(fontSize: 13, color: Color(0xFF64748B)),
            ),
            const SizedBox(height: 16),
            FilledButton.tonal(onPressed: onRetry, child: const Text('重试')),
          ],
        ),
      ),
    );
  }
}

class _NeedSignIn extends StatelessWidget {
  const _NeedSignIn({required this.onSignIn});

  final VoidCallback onSignIn;

  @override
  Widget build(BuildContext context) {
    return Center(
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          const Icon(Icons.person_outline, size: 36, color: Color(0xFF94A3B8)),
          const SizedBox(height: 12),
          const Text(
            '登录后才能读认领记录',
            style: TextStyle(fontSize: 13, color: Color(0xFF64748B)),
          ),
          const SizedBox(height: 16),
          FilledButton.tonal(onPressed: onSignIn, child: const Text('去登录')),
        ],
      ),
    );
  }
}
