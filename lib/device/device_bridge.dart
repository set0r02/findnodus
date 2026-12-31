import 'dart:io';

import 'package:flutter/services.dart';

class LocalCoords {
  const LocalCoords({
    required this.lat,
    required this.lon,
    required this.accuracyM,
  });

  final double lat;
  final double lon;
  final double accuracyM;
}

class DeviceBridge {
  static const MethodChannel _channel = MethodChannel('findnodus/device');

  Future<String> getHardwareId() async {
    try {
      final id = await _channel.invokeMethod<String>('getHardwareId');
      if (id != null && id.isNotEmpty) return id;
    } catch (_) {}
    return 'findnodus-fallback-${Platform.operatingSystem}';
  }

  Future<String?> getPref(String key) async {
    try {
      return await _channel.invokeMethod<String>('getPref', {'key': key});
    } catch (_) {
      return null;
    }
  }

  Future<void> savePref(String key, String? value) async {
    try {
      await _channel.invokeMethod<bool>('savePref', {'key': key, 'value': value});
    } catch (_) {}
  }

  Future<int> getBatteryLevel() async {
    try {
      final pct = await _channel.invokeMethod<int>('getBatteryLevel');
      if (pct != null && pct >= 0 && pct <= 100) return pct;
    } catch (_) {}
    return -1;
  }

  Future<LocalCoords?> getLocation() async {
    try {
      final raw = await _channel.invokeMethod<Map<dynamic, dynamic>>('getLocation');
      if (raw == null) return null;
      final lat = raw['lat'];
      final lon = raw['lon'];
      final acc = raw['accuracy'];
      if (lat is num && lon is num) {
        return LocalCoords(
          lat: lat.toDouble(),
          lon: lon.toDouble(),
          accuracyM: acc is num ? acc.toDouble() : 0,
        );
      }
    } catch (_) {}
    return null;
  }

  Future<void> playBeep({int durationMs = 100}) async {
    try {
      await _channel.invokeMethod<bool>('playBeep', {'durationMs': durationMs});
    } catch (_) {}
  }

  Future<bool> openUrl(String url) async {
    try {
      final ok = await _channel.invokeMethod<bool>('openUrl', {'url': url});
      return ok == true;
    } catch (_) {
      return false;
    }
  }
}
