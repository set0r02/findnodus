import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import 'screens/home_screen.dart';
import 'screens/splash_screen.dart';
import 'state/find_controller.dart';
import 'theme/pastel_theme.dart';

void main() {
  WidgetsFlutterBinding.ensureInitialized();
  SystemChrome.setSystemUIOverlayStyle(
    const SystemUiOverlayStyle(
      statusBarColor: Colors.transparent,
      statusBarIconBrightness: Brightness.light,
      systemNavigationBarColor: PastelPalette.bg,
      systemNavigationBarIconBrightness: Brightness.light,
    ),
  );
  runApp(const FindNodusApp());
}

class FindNodusApp extends StatefulWidget {
  const FindNodusApp({super.key, this.controller, this.skipSplash = false});

  final FindController? controller;
  final bool skipSplash;

  @override
  State<FindNodusApp> createState() => _FindNodusAppState();
}

class _FindNodusAppState extends State<FindNodusApp> {
  late final FindController _controller;
  late bool _showSplash;

  @override
  void initState() {
    super.initState();
    _controller = widget.controller ?? FindController();
    _showSplash = !widget.skipSplash;
    if (widget.controller == null) {
      _controller.initialize();
    }
  }

  @override
  void dispose() {
    if (widget.controller == null) {
      _controller.dispose();
    }
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'FindNodus',
      debugShowCheckedModeBanner: false,
      theme: buildPastelTheme(),
      home: _showSplash
          ? SplashScreen(
              onFinished: () {
                if (mounted) {
                  setState(() => _showSplash = false);
                }
              },
            )
          : HomeScreen(controller: _controller),
    );
  }
}
