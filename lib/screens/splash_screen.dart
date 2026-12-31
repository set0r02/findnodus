import 'dart:async';

import 'package:flutter/material.dart';

import '../theme/pastel_theme.dart';

class SplashScreen extends StatefulWidget {
  const SplashScreen({
    super.key,
    required this.onFinished,
    this.duration = const Duration(milliseconds: 2200),
  });

  final VoidCallback onFinished;
  final Duration duration;

  @override
  State<SplashScreen> createState() => _SplashScreenState();
}

class _SplashScreenState extends State<SplashScreen>
    with TickerProviderStateMixin {
  static const String _title = 'FindNodus';

  late final AnimationController _rippleController;
  late final AnimationController _revealController;
  Timer? _doneTimer;

  @override
  void initState() {
    super.initState();
    _rippleController = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 1900),
    )..repeat();

    _revealController = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 1450),
    )..forward();

    _doneTimer = Timer(widget.duration, () {
      if (mounted) widget.onFinished();
    });
  }

  @override
  void dispose() {
    _doneTimer?.cancel();
    _rippleController.dispose();
    _revealController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: PastelPalette.bg,
      body: Container(
        decoration: const BoxDecoration(
          gradient: RadialGradient(
            center: Alignment(0, -0.2),
            radius: 1.15,
            colors: [
              Color(0xFF241D36),
              PastelPalette.bg,
            ],
          ),
        ),
        child: Center(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              SizedBox(
                width: 176,
                height: 176,
                child: AnimatedBuilder(
                  animation: _rippleController,
                  builder: (context, child) {
                    return CustomPaint(
                      painter: _RadarRipplePainter(_rippleController.value),
                      child: Center(child: child),
                    );
                  },
                  child: ScaleTransition(
                    scale: CurvedAnimation(
                      parent: _revealController,
                      curve: const Interval(0.0, 0.55, curve: Curves.easeOutBack),
                    ),
                    child: Container(
                      width: 88,
                      height: 88,
                      decoration: BoxDecoration(
                        borderRadius: BorderRadius.circular(24),
                        boxShadow: [
                          BoxShadow(
                            color: PastelPalette.lavender.withOpacity(0.28),
                            blurRadius: 28,
                            spreadRadius: 2,
                          ),
                        ],
                      ),
                      child: ClipRRect(
                        borderRadius: BorderRadius.circular(24),
                        child: Image.asset(
                          'assets/icon/app_icon.png',
                          fit: BoxFit.cover,
                          errorBuilder: (_, _, _) => Container(
                            decoration: const BoxDecoration(
                              gradient: PastelPalette.primaryGradient,
                            ),
                            child: const Icon(
                              Icons.location_on_rounded,
                              color: Color(0xFF181422),
                              size: 42,
                            ),
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
              ),
              const SizedBox(height: 22),
              AnimatedBuilder(
                animation: _revealController,
                builder: (context, _) {
                  return Row(
                    mainAxisSize: MainAxisSize.min,
                    children: List.generate(_title.length, (i) {
                      final start = 0.18 + (i * 0.055);
                      final end = (start + 0.32).clamp(0.0, 1.0);
                      final t = Interval(start, end, curve: Curves.easeOutCubic)
                          .transform(_revealController.value);
                      return Opacity(
                        opacity: t,
                        child: Transform.translate(
                          offset: Offset(0, (1 - t) * 14),
                          child: ShaderMask(
                            shaderCallback: (bounds) =>
                                PastelPalette.primaryGradient.createShader(bounds),
                            child: Text(
                              _title[i],
                              style: const TextStyle(
                                fontSize: 34,
                                fontWeight: FontWeight.w700,
                                letterSpacing: 1.2,
                                color: Colors.white,
                              ),
                            ),
                          ),
                        ),
                      );
                    }),
                  );
                },
              ),
              const SizedBox(height: 10),
              FadeTransition(
                opacity: CurvedAnimation(
                  parent: _revealController,
                  curve: const Interval(0.65, 1.0, curve: Curves.easeOut),
                ),
                child: const Text(
                  'Спокойный и точный поиск устройств',
                  style: TextStyle(
                    fontSize: 13.5,
                    color: PastelPalette.textSecondary,
                    letterSpacing: 0.3,
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _RadarRipplePainter extends CustomPainter {
  _RadarRipplePainter(this.progress);

  final double progress;

  @override
  void paint(Canvas canvas, Size size) {
    final center = Offset(size.width / 2, size.height / 2);
    final maxRadius = size.width / 2;

    for (var i = 0; i < 2; i++) {
      final phase = (progress + i * 0.5) % 1.0;
      final radius = 42 + (maxRadius - 42) * phase;
      final opacity = (1.0 - phase) * 0.35;
      final color = Color.lerp(PastelPalette.lavender, PastelPalette.rose, phase)!
          .withOpacity(opacity);

      final paint = Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = 1.6
        ..color = color;

      canvas.drawCircle(center, radius, paint);
    }
  }

  @override
  bool shouldRepaint(covariant _RadarRipplePainter oldDelegate) {
    return oldDelegate.progress != progress;
  }
}
