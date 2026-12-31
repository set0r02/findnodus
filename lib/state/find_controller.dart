import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:flutter/foundation.dart';

import '../device/device_bridge.dart';
import '../network/protocol.dart';
import '../network/signaling_client.dart';

class FindController extends ChangeNotifier {
  FindController({
    DeviceBridge? bridge,
    SignalingClient? client,
  })  : _bridge = bridge ?? DeviceBridge(),
        _client = client ?? SignalingClient();

  static const String defaultServerUrl = 'wss://findnodus.duckdns.org/ws';
  static const String _prefServerUrl = 'server_url';
  static const String _prefDeviceId = 'device_id';
  static const String _prefLastTarget = 'last_target_id';

  final DeviceBridge _bridge;
  final SignalingClient _client;

  StreamSubscription<ProtocolMessage>? _msgSub;
  StreamSubscription<bool>? _connSub;
  Timer? _telemetryTimer;
  Timer? _reconnectTimer;

  String _serverUrl = defaultServerUrl;
  String _hardwareId = '';
  String _myDeviceId = '';
  String _lastTargetId = '';

  bool _connected = false;
  bool _connecting = false;
  bool _searching = false;
  bool _ringingNow = false;
  bool _manualDisconnect = false;

  int? _myBatteryPct;
  LocalCoords? _myCoords;
  DateTime? _lastTelemetryAt;

  DeviceLocationInfo? _foundDevice;
  String? _statusMessage;
  String? _errorMessage;

  String _appVersion = '1.0.3';
  String? _availableUpdateVersion;
  String? _availableUpdateNotes;
  String? _availableUpdateUrl;
  bool _updatingNow = false;
  int _updateProgressPct = 0;

  String get serverUrl => _serverUrl;
  String get myDeviceId => _myDeviceId;
  String get lastTargetId => _lastTargetId;
  bool get connected => _connected;
  bool get connecting => _connecting;
  bool get searching => _searching;
  bool get ringingNow => _ringingNow;
  int? get myBatteryPct => _myBatteryPct;
  LocalCoords? get myCoords => _myCoords;
  DateTime? get lastTelemetryAt => _lastTelemetryAt;
  DeviceLocationInfo? get foundDevice => _foundDevice;
  String? get statusMessage => _statusMessage;
  String? get errorMessage => _errorMessage;
  String get appVersion => _appVersion;
  String? get availableUpdateVersion => _availableUpdateVersion;
  String? get availableUpdateNotes => _availableUpdateNotes;
  bool get updatingNow => _updatingNow;
  int get updateProgressPct => _updateProgressPct;

  Future<void> initialize() async {
    _bridge.setUpdateProgressListener((pct) {
      _updateProgressPct = pct;
      notifyListeners();
    });
    _appVersion = await _bridge.getAppVersion();
    _hardwareId = await _bridge.getHardwareId();
    final savedUrl = await _bridge.getPref(_prefServerUrl);
    if (savedUrl != null && savedUrl.trim().isNotEmpty) {
      _serverUrl = savedUrl.trim();
    }
    final savedId = await _bridge.getPref(_prefDeviceId);
    if (savedId != null && savedId.trim().isNotEmpty) {
      _myDeviceId = savedId.trim();
    }
    final savedTarget = await _bridge.getPref(_prefLastTarget);
    if (savedTarget != null && savedTarget.trim().isNotEmpty) {
      _lastTargetId = savedTarget.trim();
    }

    _msgSub = _client.messages.listen(_onMessage);
    _connSub = _client.connectionChanges.listen(_onConnectionChange);

    notifyListeners();
    await connect();
  }

  Future<void> updateServerAndConnect(String rawUrl) async {
    final normalized = normalizeServerUrl(rawUrl);
    if (normalized.isEmpty) {
      _errorMessage = 'Введите адрес сервера';
      notifyListeners();
      return;
    }
    _serverUrl = normalized;
    await _bridge.savePref(_prefServerUrl, _serverUrl);
    _errorMessage = null;
    notifyListeners();
    await connect();
  }

  Future<void> connect() async {
    if (_connecting) return;
    _manualDisconnect = false;
    _reconnectTimer?.cancel();
    _connecting = true;
    _errorMessage = null;
    notifyListeners();

    final osName = Platform.isIOS ? 'ios' : 'android';
    final deviceName = Platform.isIOS ? 'FindNodus iPhone' : 'FindNodus Phone';

    try {
      await _client.connect(
        _serverUrl,
        hardwareId: _hardwareId.isNotEmpty ? _hardwareId : 'findnodus-hw',
        deviceName: deviceName,
        osName: osName,
        preferredId: _myDeviceId.isNotEmpty ? _myDeviceId : null,
      );
    } catch (_) {
      _connecting = false;
      _connected = false;
      _errorMessage = 'Не удалось подключиться к серверу';
      notifyListeners();
      _scheduleReconnect();
    }
  }

  Future<void> disconnect() async {
    _manualDisconnect = true;
    _reconnectTimer?.cancel();
    _telemetryTimer?.cancel();
    await _client.disconnect();
    _connected = false;
    _connecting = false;
    notifyListeners();
  }

  Future<void> reportTelemetryNow() async {
    final bat = await _bridge.getBatteryInfo();
    if (bat.level >= 0) {
      _myBatteryPct = bat.level;
    }
    final wifi = await _bridge.getWifiName();
    final coords = await _bridge.getLocation();
    if (coords != null) {
      _myCoords = coords;
    }

    if (_connected && _myCoords != null) {
      final payload = <String, dynamic>{
        'lat': _myCoords!.lat,
        'lng': _myCoords!.lon,
        'accuracy': _myCoords!.accuracyM,
        'is_charging': bat.isCharging,
        'speed_kmh': _myCoords!.speedKmh,
      };
      if (_myBatteryPct != null) {
        payload['battery'] = _myBatteryPct;
        if (_myBatteryPct! > 0 && _myBatteryPct! <= 5 && !bat.isCharging) {
          payload['last_gasp'] = true;
        }
      }
      if (wifi != null && wifi.isNotEmpty) {
        payload['wifi_ssid'] = wifi;
      }
      _client.send(ProtocolMessage(
        type: 'location_update',
        from: _myDeviceId,
        payload: payload,
      ));
      _lastTelemetryAt = DateTime.now();
    }
    notifyListeners();
  }

  Future<void> locateDevice(String rawTargetId) async {
    final cleanId = rawTargetId.replaceAll(RegExp(r'\D'), '');
    if (cleanId.length != 9) {
      _errorMessage = 'Введите корректный 9-значный ID устройства';
      notifyListeners();
      return;
    }
    if (!_connected) {
      _errorMessage = 'Нет подключения к серверу';
      notifyListeners();
      return;
    }

    _lastTargetId = cleanId;
    await _bridge.savePref(_prefLastTarget, cleanId);
    _searching = true;
    _errorMessage = null;
    _statusMessage = null;
    notifyListeners();

    _client.send(ProtocolMessage(
      type: 'location_request',
      from: _myDeviceId,
      to: cleanId,
      payload: {'target_id': cleanId},
    ));
  }

  Future<void> ringDevice(String rawTargetId, {int durationMs = 500}) async {
    final cleanId = rawTargetId.replaceAll(RegExp(r'\D'), '');
    if (cleanId.length != 9) {
      _errorMessage = 'Введите корректный 9-значный ID устройства';
      notifyListeners();
      return;
    }
    if (!_connected) {
      _errorMessage = 'Нет подключения к серверу';
      notifyListeners();
      return;
    }
    _errorMessage = null;
    _client.send(ProtocolMessage(
      type: 'ring_request',
      from: _myDeviceId,
      to: cleanId,
      payload: {
        'target_id': cleanId,
        'duration_ms': durationMs,
      },
    ));
    _statusMessage = 'Звуковой сигнал (0.5 сек) отправлен на ${formatDeviceId(cleanId)}';
    notifyListeners();
  }

  Future<void> flashDevice(String rawTargetId, {int durationMs = 500}) async {
    final cleanId = rawTargetId.replaceAll(RegExp(r'\D'), '');
    if (cleanId.length != 9) {
      _errorMessage = 'Введите корректный 9-значный ID устройства';
      notifyListeners();
      return;
    }
    if (!_connected) {
      _errorMessage = 'Нет подключения к серверу';
      notifyListeners();
      return;
    }
    _errorMessage = null;
    _client.send(ProtocolMessage(
      type: 'flash_request',
      from: _myDeviceId,
      to: cleanId,
      payload: {
        'target_id': cleanId,
        'duration_ms': durationMs,
      },
    ));
    _statusMessage = 'Вспышка фонарика (0.5 сек) отправлена на ${formatDeviceId(cleanId)}';
    notifyListeners();
  }

  Future<bool> openFoundOnMap() async {
    final url = _foundDevice?.openStreetMapUrl ?? '';
    if (url.isEmpty) return false;
    return _bridge.openUrl(url);
  }

  Future<void> checkForUpdate() async {
    final base = serverHttpBase(_serverUrl);
    if (base.isEmpty) return;
    final client = HttpClient()..connectionTimeout = const Duration(seconds: 6);
    try {
      final req = await client.getUrl(Uri.parse('$base/api/version'));
      final res = await req.close().timeout(const Duration(seconds: 8));
      if (res.statusCode != 200) return;
      final body = await res.transform(utf8.decoder).join();
      final data = jsonDecode(body);
      if (data is! Map<String, dynamic>) return;
      final redirectRaw = data['redirect_server_url'] is String
          ? (data['redirect_server_url'] as String).trim()
          : '';
      if (redirectRaw.isNotEmpty) {
        final normalizedRedirect = normalizeServerUrl(redirectRaw);
        if (normalizedRedirect.isNotEmpty && normalizedRedirect != _serverUrl) {
          _serverUrl = normalizedRedirect;
          await _bridge.savePref(_prefServerUrl, _serverUrl);
          notifyListeners();
          unawaited(connect());
          return;
        }
      }

      final hasApk = data['has_apk'] == true;
      final remoteVer = data['version'] is String ? (data['version'] as String).trim() : '';
      final apkPath = data['apk_path'] is String ? (data['apk_path'] as String).trim() : '/updates/FindNodus.apk';
      final notes = data['notes'] is String ? (data['notes'] as String).trim() : '';
      if (hasApk && remoteVer.isNotEmpty && isNewerVersion(remoteVer, _appVersion)) {
        _availableUpdateVersion = remoteVer;
        _availableUpdateNotes = notes.isNotEmpty ? notes : null;
        _availableUpdateUrl = '$base$apkPath';
        notifyListeners();
      } else if (_availableUpdateVersion != null) {
        _availableUpdateVersion = null;
        _availableUpdateNotes = null;
        _availableUpdateUrl = null;
        notifyListeners();
      }
    } catch (_) {
    } finally {
      client.close(force: true);
    }
  }

  Future<void> installAvailableUpdate() async {
    final url = _availableUpdateUrl;
    if (url == null || url.isEmpty || _updatingNow) return;
    _updatingNow = true;
    _updateProgressPct = 0;
    _errorMessage = null;
    notifyListeners();

    bool ok;
    if (Platform.isAndroid) {
      ok = await _bridge.downloadAndInstallApk(url);
    } else {
      ok = await _bridge.openUrl(url);
    }

    _updatingNow = false;
    if (!ok) {
      _errorMessage = 'Не удалось загрузить обновление. Проверьте соединение с сервером.';
    }
    notifyListeners();
  }

  void clearBanner() {
    _statusMessage = null;
    _errorMessage = null;
    notifyListeners();
  }

  void _onConnectionChange(bool isConnected) {
    _connected = isConnected;
    if (isConnected) {
      _connecting = false;
      _errorMessage = null;
      _startTelemetryLoop();
    } else {
      _connecting = false;
      _searching = false;
      _telemetryTimer?.cancel();
      if (!_manualDisconnect) {
        _scheduleReconnect();
      }
    }
    notifyListeners();
  }

  void _onMessage(ProtocolMessage msg) {
    switch (msg.type) {
      case 'registered':
        final assigned = msg.payload?['device_id'];
        if (assigned is String && assigned.isNotEmpty) {
          _myDeviceId = assigned;
          unawaited(_bridge.savePref(_prefDeviceId, assigned));
        }
        _connected = true;
        _connecting = false;
        _errorMessage = null;
        notifyListeners();
        unawaited(reportTelemetryNow());
        unawaited(checkForUpdate());
        break;

      case 'location_response':
        _searching = false;
        if (msg.payload != null) {
          _foundDevice = DeviceLocationInfo.fromPayload(_lastTargetId, msg.payload!);
          _errorMessage = null;
        }
        notifyListeners();
        break;

      case 'ring_phone':
        final ms = (msg.payload?['duration_ms'] is num)
            ? (msg.payload!['duration_ms'] as num).toInt()
            : 500;
        _ringingNow = true;
        _statusMessage = 'Получен сигнал поиска!';
        notifyListeners();
        unawaited(_bridge.playBeep(durationMs: ms));
        Timer(const Duration(seconds: 2), () {
          _ringingNow = false;
          notifyListeners();
        });
        break;

      case 'flash_phone':
        final ms = (msg.payload?['duration_ms'] is num)
            ? (msg.payload!['duration_ms'] as num).toInt()
            : 500;
        _statusMessage = 'Включена вспышка поиска (0.5 сек)!';
        notifyListeners();
        unawaited(_bridge.flashTorch(durationMs: ms));
        break;

      case 'lost_mode_alert':
        final text = msg.payload?['message'] is String
            ? (msg.payload!['message'] as String)
            : 'Телефон потерян! Свяжитесь с владельцем.';
        final phone = msg.payload?['phone'] is String
            ? (msg.payload!['phone'] as String)
            : '';
        _statusMessage = 'Включён режим пропажи!';
        notifyListeners();
        unawaited(_bridge.showLostMode(text, phone));
        break;

      case 'error':
        _searching = false;
        final text = msg.payload?['message'];
        if (text is String && text.isNotEmpty) {
          _errorMessage = text;
        }
        notifyListeners();
        break;
    }
  }

  void _startTelemetryLoop() {
    _telemetryTimer?.cancel();
    _telemetryTimer = Timer.periodic(const Duration(seconds: 30), (_) {
      if (_connected) {
        unawaited(reportTelemetryNow());
      }
    });
  }

  void _scheduleReconnect() {
    _reconnectTimer?.cancel();
    _reconnectTimer = Timer(const Duration(seconds: 4), () {
      if (!_manualDisconnect && !_connected && !_connecting) {
        unawaited(connect());
      }
    });
  }

  @override
  void dispose() {
    _reconnectTimer?.cancel();
    _telemetryTimer?.cancel();
    _msgSub?.cancel();
    _connSub?.cancel();
    _client.dispose();
    super.dispose();
  }
}
