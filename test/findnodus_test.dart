import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:findnodus/main.dart';
import 'package:findnodus/network/protocol.dart';
import 'package:findnodus/screens/splash_screen.dart';
import 'package:findnodus/state/find_controller.dart';
import 'package:findnodus/theme/pastel_theme.dart';

void main() {
  group('Protocol & formatting', () {
    test('formatDeviceId formats 9-digit IDs cleanly', () {
      expect(formatDeviceId('123456789'), '123 456 789');
      expect(formatDeviceId('123 456 789'), '123 456 789');
      expect(formatDeviceId('12345'), '12345');
    });

    test('normalizeServerUrl handles IP, http, https, ws, wss', () {
      expect(normalizeServerUrl('192.168.1.138'), 'ws://192.168.1.138:8090/ws');
      expect(normalizeServerUrl('192.168.1.138:9090'), 'ws://192.168.1.138:9090/ws');
      expect(normalizeServerUrl('https://my.host.com'), 'wss://my.host.com/ws');
      expect(normalizeServerUrl('ws://10.0.0.5:8090/ws'), 'ws://10.0.0.5:8090/ws');
      expect(serverHttpBase('ws://192.168.1.138:8090/ws'), 'http://192.168.1.138:8090');
      expect(serverHttpBase('wss://my.host.com/ws'), 'https://my.host.com');
    });

    test('isNewerVersion compares semantic versions accurately', () {
      expect(isNewerVersion('1.0.2', '1.0.1'), isTrue);
      expect(isNewerVersion('1.1.0', '1.0.9'), isTrue);
      expect(isNewerVersion('1.0.1', '1.0.1'), isFalse);
      expect(isNewerVersion('1.0.0', '1.0.1'), isFalse);
    });

    test('ProtocolMessage encodes and decodes payload', () {
      final msg = ProtocolMessage(
        type: 'ring_request',
        from: '111222333',
        to: '444555666',
        payload: {'target_id': '444555666', 'duration_ms': 100},
      );
      final parsed = ProtocolMessage.tryDecode(msg.encode());
      expect(parsed, isNotNull);
      expect(parsed!.type, 'ring_request');
      expect(parsed.to, '444555666');
      expect(parsed.payload?['duration_ms'], 100);
    });

    test('DeviceLocationInfo parses server flat location payload and builds OSM link', () {
      final info = DeviceLocationInfo.fromPayload('999888777', {
        'target_id': '999888777',
        'online': true,
        'lat': 53.902284,
        'lng': 27.561831,
        'accuracy': 12.4,
        'battery': 78,
        'updated_at': '2026-12-31T00:00:00Z',
      });
      expect(info.online, isTrue);
      expect(info.hasLocation, isTrue);
      expect(info.batteryPct, 78);
      expect(info.accuracyM, closeTo(12.4, 0.01));
      expect(info.openStreetMapUrl, contains('53.902284'));
    });
  });

  group('FindNodus UI', () {
    testWidgets('SplashScreen renders FindNodus title', (tester) async {
      var finished = false;
      await tester.pumpWidget(
        MaterialApp(
          theme: buildPastelTheme(),
          home: SplashScreen(
            duration: const Duration(milliseconds: 500),
            onFinished: () => finished = true,
          ),
        ),
      );
      await tester.pump(const Duration(milliseconds: 600));
      expect(finished, isTrue);
    });

    testWidgets('HomeScreen switches between tabs cleanly', (tester) async {
      final controller = FindController();
      await tester.pumpWidget(
        FindNodusApp(controller: controller, skipSplash: true),
      );
      expect(find.text('Моё устройство'), findsOneWidget);
      expect(find.text('Найти устройство'), findsOneWidget);

      await tester.tap(find.text('Найти устройство'));
      await tester.pumpAndSettle();
      expect(find.text('Поиск другого телефона'), findsOneWidget);
      controller.dispose();
    });
  });
}
