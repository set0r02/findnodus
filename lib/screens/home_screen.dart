import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../network/protocol.dart';
import '../state/find_controller.dart';
import '../theme/pastel_theme.dart';

class HomeScreen extends StatefulWidget {
  const HomeScreen({super.key, required this.controller});

  final FindController controller;

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  int _tabIndex = 0;
  late final TextEditingController _targetController;

  FindController get _ctrl => widget.controller;

  @override
  void initState() {
    super.initState();
    _targetController = TextEditingController(
      text: _ctrl.lastTargetId.isNotEmpty ? formatDeviceId(_ctrl.lastTargetId) : '',
    );
    _ctrl.addListener(_onStateChanged);
  }

  @override
  void dispose() {
    _ctrl.removeListener(_onStateChanged);
    _targetController.dispose();
    super.dispose();
  }

  void _onStateChanged() {
    if (!mounted) return;
    if (_targetController.text.isEmpty && _ctrl.lastTargetId.isNotEmpty) {
      _targetController.text = formatDeviceId(_ctrl.lastTargetId);
    }
    setState(() {});
  }

  void _showSnack(String text) {
    if (!mounted) return;
    ScaffoldMessenger.of(context)
      ..hideCurrentSnackBar()
      ..showSnackBar(SnackBar(content: Text(text)));
  }

  Future<void> _openServerSheet() async {
    final textCtrl = TextEditingController(text: _ctrl.serverUrl);
    await showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      backgroundColor: PastelPalette.surface,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(24)),
      ),
      builder: (ctx) {
        return Padding(
          padding: EdgeInsets.fromLTRB(
            22,
            20,
            22,
            MediaQuery.of(ctx).viewInsets.bottom + 24,
          ),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Center(
                child: Container(
                  width: 40,
                  height: 4,
                  decoration: BoxDecoration(
                    color: PastelPalette.border,
                    borderRadius: BorderRadius.circular(2),
                  ),
                ),
              ),
              const SizedBox(height: 18),
              const Text(
                'Адрес сервера',
                textAlign: TextAlign.center,
                style: TextStyle(
                  fontSize: 18,
                  fontWeight: FontWeight.w600,
                  color: PastelPalette.textPrimary,
                ),
              ),
              const SizedBox(height: 6),
              const Text(
                'Сохраняется автоматически — вводить заново при каждом запуске не нужно.',
                textAlign: TextAlign.center,
                style: TextStyle(
                  fontSize: 12.5,
                  color: PastelPalette.textSecondary,
                ),
              ),
              const SizedBox(height: 16),
              TextField(
                controller: textCtrl,
                textAlign: TextAlign.center,
                style: const TextStyle(
                  color: PastelPalette.textPrimary,
                  fontSize: 14.5,
                ),
                decoration: const InputDecoration(
                  hintText: '192.168.1.138 или ws://IP:8090/ws',
                ),
              ),
              const SizedBox(height: 16),
              _PastelGradientButton(
                label: 'Сохранить и подключиться',
                icon: Icons.check_rounded,
                onPressed: () {
                  Navigator.of(ctx).pop();
                  _ctrl.updateServerAndConnect(textCtrl.text);
                },
              ),
            ],
          ),
        );
      },
    );
    textCtrl.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: PastelPalette.bg,
      body: SafeArea(
        child: Column(
          children: [
            _buildHeader(),
            if (_ctrl.availableUpdateVersion != null) _buildUpdateBanner(),
            if (_ctrl.ringingNow) _buildRingingBanner(),
            if (_ctrl.errorMessage != null)
              _buildNoticeBanner(_ctrl.errorMessage!, isError: true)
            else if (_ctrl.statusMessage != null)
              _buildNoticeBanner(_ctrl.statusMessage!, isError: false),
            const SizedBox(height: 12),
            _buildTabSwitcher(),
            const SizedBox(height: 14),
            Expanded(
              child: SingleChildScrollView(
                padding: const EdgeInsets.fromLTRB(18, 4, 18, 28),
                child: _tabIndex == 0 ? _buildMyDeviceTab() : _buildFindTab(),
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildHeader() {
    final Color dotColor;
    final String statusLabel;
    if (_ctrl.connected) {
      dotColor = PastelPalette.mint;
      statusLabel = 'В сети';
    } else if (_ctrl.connecting) {
      dotColor = PastelPalette.lavender;
      statusLabel = 'Подключение...';
    } else {
      dotColor = PastelPalette.coral;
      statusLabel = 'Офлайн';
    }

    return Padding(
      padding: const EdgeInsets.fromLTRB(18, 12, 18, 6),
      child: Row(
        children: [
          ClipRRect(
            borderRadius: BorderRadius.circular(11),
            child: Image.asset(
              'assets/icon/app_icon.png',
              width: 34,
              height: 34,
              fit: BoxFit.cover,
              errorBuilder: (_, _, _) => Container(
                width: 34,
                height: 34,
                decoration: const BoxDecoration(
                  gradient: PastelPalette.primaryGradient,
                ),
                child: const Icon(
                  Icons.location_on_rounded,
                  size: 20,
                  color: Color(0xFF181422),
                ),
              ),
            ),
          ),
          const SizedBox(width: 10),
          const Text(
            'FindNodus',
            style: TextStyle(
              fontSize: 19,
              fontWeight: FontWeight.w700,
              color: PastelPalette.textPrimary,
              letterSpacing: 0.2,
            ),
          ),
          const SizedBox(width: 10),
          GestureDetector(
            onTap: _ctrl.connected ? null : _ctrl.connect,
            child: Container(
              padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 5),
              decoration: BoxDecoration(
                color: PastelPalette.surface,
                borderRadius: BorderRadius.circular(20),
                border: Border.all(color: PastelPalette.border),
              ),
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Container(
                    width: 7,
                    height: 7,
                    decoration: BoxDecoration(
                      color: dotColor,
                      shape: BoxShape.circle,
                    ),
                  ),
                  const SizedBox(width: 6),
                  Text(
                    statusLabel,
                    style: TextStyle(
                      fontSize: 12,
                      fontWeight: FontWeight.w600,
                      color: dotColor,
                    ),
                  ),
                ],
              ),
            ),
          ),
          const Spacer(),
          IconButton(
            onPressed: _openServerSheet,
            tooltip: 'Настройки сервера',
            style: IconButton.styleFrom(
              backgroundColor: PastelPalette.surface,
              side: const BorderSide(color: PastelPalette.border),
              shape: RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(12),
              ),
            ),
            icon: const Icon(
              Icons.tune_rounded,
              color: PastelPalette.lavender,
              size: 20,
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildUpdateBanner() {
    final ver = _ctrl.availableUpdateVersion ?? '';
    final notes = _ctrl.availableUpdateNotes;
    final pct = _ctrl.updateProgressPct;
    return Container(
      margin: const EdgeInsets.fromLTRB(18, 8, 18, 0),
      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 11),
      decoration: BoxDecoration(
        gradient: PastelPalette.subtleCardGradient,
        borderRadius: BorderRadius.circular(16),
        border: Border.all(color: PastelPalette.lavender.withOpacity(0.55)),
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          Row(
            children: [
              Container(
                width: 34,
                height: 34,
                decoration: BoxDecoration(
                  gradient: PastelPalette.primaryGradient,
                  borderRadius: BorderRadius.circular(10),
                ),
                child: const Icon(Icons.system_update_rounded,
                    color: Color(0xFF181422), size: 19),
              ),
              const SizedBox(width: 11),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      _ctrl.updatingNow
                          ? 'Загрузка обновления $pct%...'
                          : 'Доступно обновление v$ver',
                      style: const TextStyle(
                        fontSize: 13.5,
                        fontWeight: FontWeight.w700,
                        color: PastelPalette.textPrimary,
                      ),
                    ),
                    if (!_ctrl.updatingNow && notes != null && notes.isNotEmpty)
                      Text(
                        notes,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: const TextStyle(
                          fontSize: 11.5,
                          color: PastelPalette.textSecondary,
                        ),
                      ),
                  ],
                ),
              ),
              const SizedBox(width: 8),
              FilledButton(
                onPressed: _ctrl.updatingNow ? null : _ctrl.installAvailableUpdate,
                style: FilledButton.styleFrom(
                  backgroundColor: PastelPalette.lavender,
                  foregroundColor: const Color(0xFF181422),
                  padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 8),
                  minimumSize: const Size(0, 36),
                  shape: RoundedRectangleBorder(
                    borderRadius: BorderRadius.circular(11),
                  ),
                ),
                child: Text(
                  _ctrl.updatingNow ? '$pct%' : 'Обновить',
                  style: const TextStyle(fontSize: 12.5, fontWeight: FontWeight.w700),
                ),
              ),
            ],
          ),
          if (_ctrl.updatingNow) ...[
            const SizedBox(height: 10),
            ClipRRect(
              borderRadius: BorderRadius.circular(99),
              child: LinearProgressIndicator(
                value: pct > 0 ? pct / 100.0 : null,
                minHeight: 6,
                backgroundColor: PastelPalette.bg,
                valueColor: const AlwaysStoppedAnimation<Color>(PastelPalette.lavender),
              ),
            ),
          ],
        ],
      ),
    );
  }

  Widget _buildRingingBanner() {
    return Container(
      margin: const EdgeInsets.fromLTRB(18, 8, 18, 0),
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
      decoration: BoxDecoration(
        gradient: PastelPalette.primaryGradient,
        borderRadius: BorderRadius.circular(16),
      ),
      child: const Row(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          Icon(Icons.notifications_active_rounded, color: Color(0xFF181422), size: 20),
          SizedBox(width: 8),
          Text(
            'Звуковой сигнал поиска!',
            style: TextStyle(
              color: Color(0xFF181422),
              fontWeight: FontWeight.w700,
              fontSize: 14,
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildNoticeBanner(String message, {required bool isError}) {
    final accent = isError ? PastelPalette.coral : PastelPalette.lavender;
    return Container(
      margin: const EdgeInsets.fromLTRB(18, 8, 18, 0),
      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
      decoration: BoxDecoration(
        color: accent.withOpacity(0.12),
        borderRadius: BorderRadius.circular(14),
        border: Border.all(color: accent.withOpacity(0.35)),
      ),
      child: Row(
        children: [
          Icon(
            isError ? Icons.info_outline_rounded : Icons.check_circle_outline_rounded,
            color: accent,
            size: 18,
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Text(
              message,
              style: TextStyle(color: accent, fontSize: 12.5, fontWeight: FontWeight.w500),
            ),
          ),
          GestureDetector(
            onTap: _ctrl.clearBanner,
            child: Icon(Icons.close_rounded, color: accent, size: 17),
          ),
        ],
      ),
    );
  }

  Widget _buildTabSwitcher() {
    return Container(
      margin: const EdgeInsets.symmetric(horizontal: 18),
      padding: const EdgeInsets.all(4),
      decoration: BoxDecoration(
        color: PastelPalette.surface,
        borderRadius: BorderRadius.circular(16),
        border: Border.all(color: PastelPalette.border),
      ),
      child: Row(
        children: [
          _buildTabButton(0, 'Моё устройство', Icons.smartphone_rounded),
          _buildTabButton(1, 'Найти устройство', Icons.travel_explore_rounded),
        ],
      ),
    );
  }

  Widget _buildTabButton(int index, String label, IconData icon) {
    final active = _tabIndex == index;
    return Expanded(
      child: GestureDetector(
        onTap: () => setState(() => _tabIndex = index),
        child: AnimatedContainer(
          duration: const Duration(milliseconds: 200),
          padding: const EdgeInsets.symmetric(vertical: 11),
          decoration: BoxDecoration(
            gradient: active ? PastelPalette.primaryGradient : null,
            borderRadius: BorderRadius.circular(12),
          ),
          child: Row(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Icon(
                icon,
                size: 17,
                color: active ? const Color(0xFF181422) : PastelPalette.textSecondary,
              ),
              const SizedBox(width: 6),
              Text(
                label,
                style: TextStyle(
                  fontSize: 13.5,
                  fontWeight: FontWeight.w600,
                  color: active ? const Color(0xFF181422) : PastelPalette.textSecondary,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildMyDeviceTab() {
    final formattedId = _ctrl.myDeviceId.isNotEmpty
        ? formatDeviceId(_ctrl.myDeviceId)
        : '— — —';

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _PastelCard(
          child: Column(
            children: [
              const Text(
                'Постоянный ID этого телефона',
                style: TextStyle(
                  fontSize: 13.5,
                  color: PastelPalette.textSecondary,
                  fontWeight: FontWeight.w500,
                ),
              ),
              const SizedBox(height: 14),
              Container(
                width: double.infinity,
                padding: const EdgeInsets.symmetric(vertical: 18, horizontal: 16),
                decoration: BoxDecoration(
                  color: PastelPalette.bg,
                  borderRadius: BorderRadius.circular(16),
                  border: Border.all(color: PastelPalette.border),
                ),
                child: Text(
                  formattedId,
                  textAlign: TextAlign.center,
                  style: const TextStyle(
                    fontSize: 30,
                    fontWeight: FontWeight.w700,
                    letterSpacing: 3.2,
                    color: PastelPalette.textPrimary,
                  ),
                ),
              ),
              const SizedBox(height: 14),
              _PastelGradientButton(
                label: 'Скопировать ID',
                icon: Icons.copy_rounded,
                onPressed: _ctrl.myDeviceId.isEmpty
                    ? null
                    : () {
                        Clipboard.setData(ClipboardData(text: _ctrl.myDeviceId));
                        _showSnack('ID скопирован: $formattedId');
                      },
              ),
            ],
          ),
        ),
        const SizedBox(height: 14),
        _PastelCard(
          child: Row(
            children: [
              Container(
                width: 38,
                height: 38,
                decoration: BoxDecoration(
                  color: PastelPalette.mint.withOpacity(0.14),
                  borderRadius: BorderRadius.circular(12),
                ),
                child: const Icon(
                  Icons.my_location_rounded,
                  color: PastelPalette.mint,
                  size: 20,
                ),
              ),
              const SizedBox(width: 12),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    const Text(
                      'Геолокация отправляется автоматически',
                      style: TextStyle(
                        fontSize: 13.5,
                        fontWeight: FontWeight.w600,
                        color: PastelPalette.textPrimary,
                      ),
                    ),
                    const SizedBox(height: 3),
                    Text(
                      _ctrl.lastTelemetryAt != null
                          ? 'Синхронизировано в ${_formatClock(_ctrl.lastTelemetryAt!)}'
                          : 'Подготовка передачи координат...',
                      style: const TextStyle(
                        fontSize: 12,
                        color: PastelPalette.textSecondary,
                      ),
                    ),
                  ],
                ),
              ),
              IconButton(
                onPressed: _ctrl.reportTelemetryNow,
                tooltip: 'Обновить сейчас',
                icon: const Icon(
                  Icons.refresh_rounded,
                  color: PastelPalette.lavender,
                  size: 20,
                ),
              ),
            ],
          ),
        ),
        const SizedBox(height: 14),
        _PastelCard(
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Container(
                width: 36,
                height: 36,
                decoration: BoxDecoration(
                  color: PastelPalette.lavender.withOpacity(0.14),
                  borderRadius: BorderRadius.circular(11),
                ),
                child: const Icon(
                  Icons.public_rounded,
                  color: PastelPalette.lavender,
                  size: 19,
                ),
              ),
              const SizedBox(width: 12),
              const Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      'Поиск с любого компьютера',
                      style: TextStyle(
                        fontSize: 14,
                        fontWeight: FontWeight.w600,
                        color: PastelPalette.textPrimary,
                      ),
                    ),
                    SizedBox(height: 4),
                    Text(
                      'Откройте в браузере http://<IP-сервера>:8090 — телефон сразу появится на живой карте OpenStreetMap.',
                      style: TextStyle(
                        fontSize: 12.5,
                        color: PastelPalette.textSecondary,
                        height: 1.4,
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }

  Widget _buildFindTab() {
    final found = _ctrl.foundDevice;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _PastelCard(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const Text(
                'Поиск другого телефона',
                textAlign: TextAlign.center,
                style: TextStyle(
                  fontSize: 16,
                  fontWeight: FontWeight.w600,
                  color: PastelPalette.textPrimary,
                ),
              ),
              const SizedBox(height: 6),
              const Text(
                'Введите 9-значный ID устройства, которое нужно найти',
                textAlign: TextAlign.center,
                style: TextStyle(
                  fontSize: 12.5,
                  color: PastelPalette.textSecondary,
                ),
              ),
              const SizedBox(height: 16),
              TextField(
                controller: _targetController,
                keyboardType: TextInputType.number,
                textAlign: TextAlign.center,
                style: const TextStyle(
                  fontSize: 22,
                  fontWeight: FontWeight.w600,
                  letterSpacing: 2.4,
                  color: PastelPalette.textPrimary,
                ),
                decoration: const InputDecoration(
                  hintText: '123 456 789',
                ),
              ),
              const SizedBox(height: 14),
              _PastelGradientButton(
                label: _ctrl.searching ? 'Поиск...' : 'Найти на карте',
                icon: Icons.search_rounded,
                onPressed: _ctrl.searching
                    ? null
                    : () => _ctrl.locateDevice(_targetController.text),
              ),
              const SizedBox(height: 10),
              Row(
                children: [
                  Expanded(
                    child: _PastelOutlineButton(
                      label: 'Сигнал 0.5с',
                      icon: Icons.notifications_active_outlined,
                      accent: PastelPalette.rose,
                      onPressed: () => _ctrl.ringDevice(_targetController.text),
                    ),
                  ),
                  const SizedBox(width: 10),
                  Expanded(
                    child: _PastelOutlineButton(
                      label: 'Вспышка 0.5с',
                      icon: Icons.flashlight_on_rounded,
                      accent: const Color(0xFFF7D08A),
                      onPressed: () => _ctrl.flashDevice(_targetController.text),
                    ),
                  ),
                ],
              ),
            ],
          ),
        ),
        if (found != null) ...[
          const SizedBox(height: 14),
          _PastelCard(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Row(
                  children: [
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            found.name,
                            style: const TextStyle(
                              fontSize: 16,
                              fontWeight: FontWeight.w700,
                              color: PastelPalette.textPrimary,
                            ),
                          ),
                          const SizedBox(height: 2),
                          Text(
                            'ID: ${formatDeviceId(found.deviceId)}',
                            style: const TextStyle(
                              fontSize: 12.5,
                              color: PastelPalette.textSecondary,
                            ),
                          ),
                        ],
                      ),
                    ),
                    Container(
                      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 5),
                      decoration: BoxDecoration(
                        color: (found.online ? PastelPalette.mint : PastelPalette.coral)
                            .withOpacity(0.14),
                        borderRadius: BorderRadius.circular(20),
                      ),
                      child: Text(
                        found.online ? 'В сети' : 'Офлайн',
                        style: TextStyle(
                          fontSize: 12,
                          fontWeight: FontWeight.w600,
                          color: found.online ? PastelPalette.mint : PastelPalette.coral,
                        ),
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 14),
                if (found.hasLocation) ...[
                  Row(
                    children: [
                      _MetricPill(
                        icon: found.isCharging
                            ? Icons.bolt_rounded
                            : Icons.battery_std_rounded,
                        label: found.isCharging ? 'Заряжается' : 'Заряд',
                        value: found.batteryPct != null ? '${found.batteryPct}%' : '—',
                        color: found.isCharging
                            ? const Color(0xFFF7D08A)
                            : PastelPalette.mint,
                      ),
                      const SizedBox(width: 10),
                      _MetricPill(
                        icon: Icons.radar_rounded,
                        label: 'Точность',
                        value: found.accuracyM != null
                            ? '±${found.accuracyM!.round()} м'
                            : '—',
                        color: PastelPalette.lavender,
                      ),
                    ],
                  ),
                  const SizedBox(height: 10),
                  Row(
                    children: [
                      _MetricPill(
                        icon: Icons.wifi_rounded,
                        label: 'Wi-Fi',
                        value: found.wifiSsid ?? 'Мобильная сеть',
                        color: PastelPalette.lavender,
                      ),
                      const SizedBox(width: 10),
                      _MetricPill(
                        icon: Icons.speed_rounded,
                        label: 'Движение',
                        value: found.speedKmh >= 1.5
                            ? '${found.speedKmh.toStringAsFixed(1)} км/ч'
                            : 'На месте',
                        color: found.speedKmh >= 1.5
                            ? PastelPalette.rose
                            : PastelPalette.mint,
                      ),
                    ],
                  ),
                  const SizedBox(height: 12),
                  Container(
                    padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 11),
                    decoration: BoxDecoration(
                      color: PastelPalette.bg,
                      borderRadius: BorderRadius.circular(14),
                      border: Border.all(color: PastelPalette.border),
                    ),
                    child: Column(
                      children: [
                        Text(
                          '${found.lat!.toStringAsFixed(6)}, ${found.lon!.toStringAsFixed(6)}',
                          textAlign: TextAlign.center,
                          style: const TextStyle(
                            fontSize: 14,
                            fontWeight: FontWeight.w600,
                            color: PastelPalette.textPrimary,
                          ),
                        ),
                        if (found.updatedAt != null) ...[
                          const SizedBox(height: 3),
                          Text(
                            'Последнее обновление: ${_formatClock(found.updatedAt!)}',
                            style: const TextStyle(
                              fontSize: 11.5,
                              color: PastelPalette.textSecondary,
                            ),
                          ),
                        ],
                      ],
                    ),
                  ),
                  const SizedBox(height: 14),
                  _PastelGradientButton(
                    label: 'Открыть на карте',
                    icon: Icons.map_rounded,
                    onPressed: () async {
                      final ok = await _ctrl.openFoundOnMap();
                      if (!ok) {
                        _showSnack('Не удалось открыть карту в браузере');
                      }
                    },
                  ),
                ] else
                  const Padding(
                    padding: EdgeInsets.symmetric(vertical: 8),
                    child: Text(
                      'Координаты этого устройства пока не поступали на сервер.',
                      textAlign: TextAlign.center,
                      style: TextStyle(
                        fontSize: 13,
                        color: PastelPalette.textSecondary,
                      ),
                    ),
                  ),
              ],
            ),
          ),
        ],
      ],
    );
  }

  String _formatClock(DateTime dt) {
    final h = dt.hour.toString().padLeft(2, '0');
    final m = dt.minute.toString().padLeft(2, '0');
    final s = dt.second.toString().padLeft(2, '0');
    return '$h:$m:$s';
  }
}

class _PastelCard extends StatelessWidget {
  const _PastelCard({required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(18),
      decoration: BoxDecoration(
        gradient: PastelPalette.subtleCardGradient,
        borderRadius: BorderRadius.circular(22),
        border: Border.all(color: PastelPalette.border),
      ),
      child: child,
    );
  }
}

class _PastelGradientButton extends StatelessWidget {
  const _PastelGradientButton({
    required this.label,
    required this.icon,
    required this.onPressed,
  });

  final String label;
  final IconData icon;
  final VoidCallback? onPressed;

  @override
  Widget build(BuildContext context) {
    final disabled = onPressed == null;
    return Opacity(
      opacity: disabled ? 0.5 : 1.0,
      child: Material(
        color: Colors.transparent,
        child: InkWell(
          onTap: onPressed,
          borderRadius: BorderRadius.circular(15),
          child: Ink(
            height: 48,
            decoration: BoxDecoration(
              gradient: PastelPalette.primaryGradient,
              borderRadius: BorderRadius.circular(15),
            ),
            child: Row(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                Icon(icon, size: 18, color: const Color(0xFF181422)),
                const SizedBox(width: 7),
                Text(
                  label,
                  style: const TextStyle(
                    fontSize: 14,
                    fontWeight: FontWeight.w700,
                    color: Color(0xFF181422),
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _PastelOutlineButton extends StatelessWidget {
  const _PastelOutlineButton({
    required this.label,
    required this.icon,
    required this.onPressed,
    this.accent = PastelPalette.lavender,
  });

  final String label;
  final IconData icon;
  final VoidCallback? onPressed;
  final Color accent;

  @override
  Widget build(BuildContext context) {
    return Material(
      color: Colors.transparent,
      child: InkWell(
        onTap: onPressed,
        borderRadius: BorderRadius.circular(15),
        child: Ink(
          height: 48,
          decoration: BoxDecoration(
            color: accent.withOpacity(0.11),
            borderRadius: BorderRadius.circular(15),
            border: Border.all(color: accent.withOpacity(0.45)),
          ),
          child: Row(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Icon(icon, size: 18, color: accent),
              const SizedBox(width: 7),
              Text(
                label,
                style: TextStyle(
                  fontSize: 14,
                  fontWeight: FontWeight.w600,
                  color: accent,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _MetricPill extends StatelessWidget {
  const _MetricPill({
    required this.icon,
    required this.label,
    required this.value,
    required this.color,
  });

  final IconData icon;
  final String label;
  final String value;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Expanded(
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
        decoration: BoxDecoration(
          color: PastelPalette.bg,
          borderRadius: BorderRadius.circular(14),
          border: Border.all(color: PastelPalette.border),
        ),
        child: Row(
          children: [
            Icon(icon, size: 18, color: color),
            const SizedBox(width: 8),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    label,
                    overflow: TextOverflow.ellipsis,
                    style: const TextStyle(
                      fontSize: 11,
                      color: PastelPalette.textSecondary,
                    ),
                  ),
                  Text(
                    value,
                    overflow: TextOverflow.ellipsis,
                    style: const TextStyle(
                      fontSize: 13.5,
                      fontWeight: FontWeight.w700,
                      color: PastelPalette.textPrimary,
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
