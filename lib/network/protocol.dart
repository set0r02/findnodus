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
  final DateTime? updatedAt;

  String get openStreetMapUrl {
    if (lat == null || lon == null) return '';
    final latStr = lat!.toStringAsFixed(6);
    final lonStr = lon!.toStringAsFixed(6);
    return 'https://www.openstreetmap.org/?mlat=$latStr&mlon=$lonStr#map=17/$latStr/$lonStr';
  }

  static DeviceLocationInfo fromPayload(String fallbackId, Map<String, dynamic> p) {
    final loc = p['location'] is Map<String, dynamic>
        ? p['location'] as Map<String, dynamic>
        : null;
    final hasLoc = loc != null && loc['lat'] != null && loc['lon'] != null;
    DateTime? updated;
    final rawUpdated = loc?['updated_at'];
    if (rawUpdated is String && rawUpdated.isNotEmpty) {
      updated = DateTime.tryParse(rawUpdated)?.toLocal();
    }
    return DeviceLocationInfo(
      deviceId: (p['device_id'] is String && (p['device_id'] as String).isNotEmpty)
          ? p['device_id'] as String
          : fallbackId,
      name: (p['name'] is String && (p['name'] as String).isNotEmpty)
          ? p['name'] as String
          : 'Устройство',
      online: p['online'] == true,
      hasLocation: hasLoc,
      lat: hasLoc ? (loc['lat'] as num).toDouble() : null,
      lon: hasLoc ? (loc['lon'] as num).toDouble() : null,
      accuracyM: hasLoc && loc['accuracy_m'] is num
          ? (loc['accuracy_m'] as num).toDouble()
          : null,
      batteryPct: hasLoc && loc['battery_pct'] is num
          ? (loc['battery_pct'] as num).toInt()
          : null,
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
  return 'ws://$host:8080/ws';
}
