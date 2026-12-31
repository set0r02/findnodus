import 'dart:async';
import 'dart:io';

import 'protocol.dart';

class SignalingClient {
  WebSocket? _socket;
  StreamSubscription<dynamic>? _sub;
  Timer? _pingTimer;
  final _messages = StreamController<ProtocolMessage>.broadcast();
  final _connected = StreamController<bool>.broadcast();
  bool _isConnected = false;

  Stream<ProtocolMessage> get messages => _messages.stream;
  Stream<bool> get connectionChanges => _connected.stream;
  bool get isConnected => _isConnected;

  Future<void> connect(
    String url, {
    required String hardwareId,
    required String deviceName,
    required String osName,
    String? preferredId,
  }) async {
    await disconnect();

    final ws = await WebSocket.connect(url).timeout(const Duration(seconds: 8));
    ws.pingInterval = const Duration(seconds: 20);
    _socket = ws;
    _setConnected(true);

    _sub = ws.listen(
      (event) {
        if (event is String) {
          final msg = ProtocolMessage.tryDecode(event);
          if (msg != null) {
            _messages.add(msg);
          }
        }
      },
      onDone: () => _handleDrop(),
      onError: (_) => _handleDrop(),
      cancelOnError: true,
    );

    final payload = <String, dynamic>{
      'name': deviceName,
      'os': osName,
      'device_type': 'phone',
      'hardware_id': hardwareId,
    };
    if (preferredId != null && preferredId.isNotEmpty) {
      payload['device_id'] = preferredId;
    }

    send(ProtocolMessage(type: 'register', payload: payload));

    _pingTimer = Timer.periodic(const Duration(seconds: 25), (_) {
      if (_isConnected) {
        send(ProtocolMessage(type: 'ping'));
      }
    });
  }

  void send(ProtocolMessage msg) {
    final ws = _socket;
    if (ws == null || ws.readyState != WebSocket.open) return;
    try {
      ws.add(msg.encode());
    } catch (_) {
      _handleDrop();
    }
  }

  Future<void> disconnect() async {
    _pingTimer?.cancel();
    _pingTimer = null;
    await _sub?.cancel();
    _sub = null;
    try {
      await _socket?.close();
    } catch (_) {}
    _socket = null;
    _setConnected(false);
  }

  void _handleDrop() {
    _pingTimer?.cancel();
    _pingTimer = null;
    _socket = null;
    _setConnected(false);
  }

  void _setConnected(bool value) {
    if (_isConnected != value) {
      _isConnected = value;
      if (!_connected.isClosed) {
        _connected.add(value);
      }
    }
  }

  void dispose() {
    unawaited(disconnect());
    _messages.close();
    _connected.close();
  }
}
