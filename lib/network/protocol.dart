import 'dart:convert';

class ProtocolMessage {
  ProtocolMessage({
    required this.type,
    this.from,
    this.to,
    this.payload,
  });

  final String type;
  final String? from;
  final String? to;
  final Map<String, dynamic>? payload;

  String encode() {
    final map = <String, dynamic>{'type': type};
    if (from != null && from!.isNotEmpty) map['from'] = from;
    if (to != null && to!.isNotEmpty) map['to'] = to;
    if (payload != null) map['payload'] = payload;
    return jsonEncode(map);
  }

  static ProtocolMessage? tryDecode(String raw) {
    try {
      final decoded = jsonDecode(raw);
      if (decoded is! Map<String, dynamic>) return null;
      final type = decoded['type'];
      if (type is! String || type.isEmpty) return null;
      final payload = decoded['payload'];
      return ProtocolMessage(
        type: type,
        from: decoded['from'] is String ? decoded['from'] as String : null,
        to: decoded['to'] is String ? decoded['to'] as String : null,
        payload: payload is Map<String, dynamic> ? payload : null,
      );
    } catch (_) {
      return null;
    }
  }
}

class DeviceLocationInfo {
  const DeviceLocationInfo({
    required this.deviceId,
    required this.name,
    required this.online,
    required this.hasLocation,
    this.lat,
    this.lon,
    this.accuracyM,
    this.batteryPct,
    this.isCharging = false,
    this.wifiSsid,
    this.speedKmh = 0,
    this.lastGasp = false,
    this.updatedAt,
  });

  final String deviceId;
  final String name;
  final bool online;
  final bool hasLocation;
  final double? lat;
  final double? lon;
  final double? accuracyM;
  final int? batteryPct;
  final bool isCharging;
  final String? wifiSsid;
  final double speedKmh;
  final bool lastGasp;
  final DateTime? updatedAt;

  String get openStreetMapUrl {
    if (lat == null || lon == null) return '';
    final latStr = lat!.toStringAsFixed(6);
    final lonStr = lon!.toStringAsFixed(6);
    return 'https://www.openstreetmap.org/?mlat=$latStr&mlon=$lonStr#map=17/$latStr/$lonStr';
  }

  static DeviceLocationInfo fromPayload(String fallbackId, Map<String, dynamic> p) {
    final nested = p['location'] is Map<String, dynamic>
        ? p['location'] as Map<String, dynamic>
        : null;
    final src = nested ?? p;

    final rawLat = src['lat'];
    final rawLng = src['lng'] ?? src['lon'];
    final hasLoc = rawLat is num && rawLng is num;

    final rawAcc = src['accuracy'] ?? src['accuracy_m'];
    final rawBat = src['battery'] ?? src['battery_pct'];
    final rawSpeed = src['speed_kmh'];
    final rawWifi = src['wifi_ssid'];
    final rawUpdated = src['updated_at'];

    DateTime? updated;
    if (rawUpdated is String && rawUpdated.isNotEmpty) {
      updated = DateTime.tryParse(rawUpdated)?.toLocal();
    }

    final rawId = p['target_id'] ?? p['device_id'];
    final rawName = p['device_name'] ?? p['name'];

    return DeviceLocationInfo(
      deviceId: (rawId is String && rawId.isNotEmpty) ? rawId : fallbackId,
      name: (rawName is String && rawName.isNotEmpty) ? rawName : 'Устройство',
      online: p['online'] == true,
      hasLocation: hasLoc,
      lat: hasLoc ? rawLat.toDouble() : null,
      lon: hasLoc ? rawLng.toDouble() : null,
      accuracyM: hasLoc && rawAcc is num ? rawAcc.toDouble() : null,
      batteryPct: hasLoc && rawBat is num ? rawBat.toInt() : null,
      isCharging: src['is_charging'] == true,
      wifiSsid: rawWifi is String && rawWifi.trim().isNotEmpty ? rawWifi.trim() : null,
      speedKmh: rawSpeed is num ? rawSpeed.toDouble() : 0.0,
      lastGasp: src['last_gasp'] == true,
      updatedAt: updated,
    );
  }
}

/// Formats a 9-digit device ID as `123 456 789`.
String formatDeviceId(String raw) {
  final digits = raw.replaceAll(RegExp(r'\D'), '');
  if (digits.length != 9) return raw;
  return '${digits.substring(0, 3)} ${digits.substring(3, 6)} ${digits.substring(6, 9)}';
}

/// Normalizes a user-typed server address into `ws://host:port/ws` or `wss://...`.
String normalizeServerUrl(String input) {
  final trimmed = input.trim();
  if (trimmed.isEmpty) return '';
  if (trimmed.startsWith('ws://') || trimmed.startsWith('wss://')) {
    return trimmed.endsWith('/ws') ? trimmed : '$trimmed/ws';
  }
  if (trimmed.startsWith('http://')) {
    final base = trimmed.replaceFirst('http://', 'ws://').replaceAll(RegExp(r'/+$'), '');
    return base.endsWith('/ws') ? base : '$base/ws';
  }
  if (trimmed.startsWith('https://')) {
    final base = trimmed.replaceFirst('https://', 'wss://').replaceAll(RegExp(r'/+$'), '');
    return base.endsWith('/ws') ? base : '$base/ws';
  }
  final host = trimmed.replaceAll(RegExp(r'/+$'), '');
  if (host.contains(':')) {
    return 'ws://$host/ws';
  }
  return 'ws://$host:8090/ws';
}

/// Converts a WebSocket URL (`ws://host:8090/ws` or `wss://host/ws`) to HTTP base (`http://host:8090`).
String serverHttpBase(String wsUrl) {
  var base = wsUrl.trim();
  if (base.startsWith('wss://')) {
    base = 'https://${base.substring(6)}';
  } else if (base.startsWith('ws://')) {
    base = 'http://${base.substring(5)}';
  }
  if (base.endsWith('/ws')) {
    base = base.substring(0, base.length - 3);
  }
  return base.replaceAll(RegExp(r'/+$'), '');
}

/// Returns true if semantic version [remote] is strictly newer than [current].
bool isNewerVersion(String remote, String current) {
  List<int> parse(String v) {
    final clean = v.trim().replaceFirst(RegExp(r'^[vV]'), '').split('+').first.split('-').first;
    return clean.split('.').map((part) => int.tryParse(part) ?? 0).toList();
  }

  final r = parse(remote);
  final c = parse(current);
  final len = r.length > c.length ? r.length : c.length;
  for (var i = 0; i < len; i++) {
    final rv = i < r.length ? r[i] : 0;
    final cv = i < c.length ? c[i] : 0;
    if (rv > cv) return true;
    if (rv < cv) return false;
  }
  return false;
}
