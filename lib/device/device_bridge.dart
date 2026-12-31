import 'dart:io';

import 'package:flutter/services.dart';

class LocalCoords {
  const LocalCoords({
    required this.lat,
    required this.lon,
    required this.accuracyM,
    this.speedKmh = 0.0,
  });

  final double lat;
  final double lon;
  final double accuracyM;
  final double speedKmh;
}

class BatteryInfo {
  const BatteryInfo({
    required this.level,
    required this.isCharging,
  });

  final int level;
  final bool isCharging;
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

  Future<BatteryInfo> getBatteryInfo() async {
    try {
      final raw = await _channel.invokeMethod<Map<dynamic, dynamic>>('getBatteryInfo');
      if (raw != null) {
        final lvl = raw['level'];
        final chg = raw['isCharging'];
        return BatteryInfo(
          level: lvl is num ? lvl.toInt() : -1,
          isCharging: chg == true,
        );
      }
    } catch (_) {}
    try {
      final pct = await _channel.invokeMethod<int>('getBatteryLevel');
      if (pct != null && pct >= 0 && pct <= 100) {
        return BatteryInfo(level: pct, isCharging: false);
      }
    } catch (_) {}
    return const BatteryInfo(level: -1, isCharging: false);
  }

  Future<String?> getWifiName() async {
    try {
      final ssid = await _channel.invokeMethod<String>('getWifiName');
      if (ssid != null && ssid.trim().isNotEmpty) return ssid.trim();
    } catch (_) {}
    return null;
  }

  Future<LocalCoords?> getLocation() async {
    try {
      final raw = await _channel.invokeMethod<Map<dynamic, dynamic>>('getLocation');
      if (raw == null) return null;
      final lat = raw['lat'];
      final lon = raw['lon'];
      final acc = raw['accuracy'];
      final spd = raw['speedKmh'];
      if (lat is num && lon is num) {
        return LocalCoords(
          lat: lat.toDouble(),
          lon: lon.toDouble(),
          accuracyM: acc is num ? acc.toDouble() : 0,
          speedKmh: spd is num ? spd.toDouble() : 0,
        );
      }
    } catch (_) {}
    return null;
  }

  Future<void> playBeep({int durationMs = 500}) async {
    try {
      await _channel.invokeMethod<bool>('playBeep', {'durationMs': durationMs});
    } catch (_) {}
  }

  Future<void> flashTorch({int durationMs = 500}) async {
    try {
      await _channel.invokeMethod<bool>('flashTorch', {'durationMs': durationMs});
    } catch (_) {}
  }

  Future<String> getAppVersion() async {
    try {
      final ver = await _channel.invokeMethod<String>('getAppVersion');
      if (ver != null && ver.trim().isNotEmpty) return ver.trim();
    } catch (_) {}
    return '1.0.1';
  }

  Future<bool> downloadAndInstallApk(String url) async {
    try {
      final ok = await _channel.invokeMethod<bool>('downloadAndInstallApk', {'url': url});
      return ok == true;
    } catch (_) {
      return false;
    }
  }

  void setUpdateProgressListener(void Function(int pct)? onProgress) {
    _channel.setMethodCallHandler((call) async {
      if (call.method == 'onUpdateProgress' && call.arguments is num) {
        onProgress?.call((call.arguments as num).toInt().clamp(0, 100));
      }
      return null;
    });
  }

  Future<void> showLostMode(String message, String phone) async {
    try {
      await _channel.invokeMethod<bool>('showLostMode', {
        'message': message,
        'phone': phone,
      });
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
