import AVFoundation
import AudioToolbox
import CommonCrypto
import CoreLocation
import Flutter
import UIKit
import UserNotifications

@main
@objc class AppDelegate: FlutterAppDelegate, FlutterImplicitEngineDelegate, CLLocationManagerDelegate {
  private let channelName = "findnodus/device"
  private let prefsPrefix = "findnodus_"
  private var locationManager: CLLocationManager?
  private var pendingLocationResult: FlutterResult?

  override func application(
    _ application: UIApplication,
    didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]?
  ) -> Bool {
    UIDevice.current.isBatteryMonitoringEnabled = true
    return super.application(application, didFinishLaunchingWithOptions: launchOptions)
  }

  func didInitializeImplicitFlutterEngine(_ engineBridge: FlutterImplicitEngineBridge) {
    GeneratedPluginRegistrant.register(with: engineBridge.pluginRegistry)

    let channel = FlutterMethodChannel(
      name: channelName,
      binaryMessenger: engineBridge.applicationRegistrar.messenger()
    )
    channel.setMethodCallHandler { [weak self] call, result in
      guard let self = self else {
        result(nil)
        return
      }
      switch call.method {
      case "getHardwareId":
        result(self.getStableHardwareId())
      case "getPref":
        let args = call.arguments as? [String: Any]
        if let key = args?["key"] as? String {
          result(UserDefaults.standard.string(forKey: self.prefsPrefix + key))
        } else {
          result(nil)
        }
      case "savePref":
        let args = call.arguments as? [String: Any]
        if let key = args?["key"] as? String {
          if let value = args?["value"] as? String {
            UserDefaults.standard.set(value, forKey: self.prefsPrefix + key)
          } else {
            UserDefaults.standard.removeObject(forKey: self.prefsPrefix + key)
          }
        }
        result(true)
      case "getBatteryLevel":
        result(self.readBatteryInfo()["level"])
      case "getBatteryInfo":
        result(self.readBatteryInfo())
      case "getWifiName":
        result(nil)
      case "getLocation":
        self.handleGetLocation(result: result)
      case "playBeep":
        AudioServicesPlaySystemSound(1005)
        AudioServicesPlaySystemSound(kSystemSoundID_Vibrate)
        result(true)
      case "flashTorch":
        let args = call.arguments as? [String: Any]
        let ms = (args?["durationMs"] as? Int) ?? 500
        result(self.flashCameraTorch(durationMs: ms))
      case "getAppVersion":
        let ver = Bundle.main.infoDictionary?["CFBundleShortVersionString"] as? String ?? "1.0.0"
        result(ver)
      case "showLostMode":
        let args = call.arguments as? [String: Any]
        let msg = (args?["message"] as? String) ?? "Телефон потерян! Свяжитесь с владельцем."
        let phone = (args?["phone"] as? String) ?? ""
        self.postLostModeNotification(message: msg, phone: phone)
        result(true)
      case "openUrl":
        let args = call.arguments as? [String: Any]
        if let urlStr = args?["url"] as? String, let url = URL(string: urlStr) {
          DispatchQueue.main.async {
            UIApplication.shared.open(url, options: [:]) { ok in
              result(ok)
            }
          }
        } else {
          result(false)
        }
      default:
        result(FlutterMethodNotImplemented)
      }
    }
  }

  private func postLostModeNotification(message: String, phone: String) {
    // Distinct 3-second alarm cadence on iOS
    AudioServicesPlaySystemSound(1005)
    AudioServicesPlaySystemSound(kSystemSoundID_Vibrate)
    DispatchQueue.main.asyncAfter(deadline: .now() + 1.0) {
      AudioServicesPlaySystemSound(1005)
      AudioServicesPlaySystemSound(kSystemSoundID_Vibrate)
    }
    DispatchQueue.main.asyncAfter(deadline: .now() + 2.0) {
      AudioServicesPlaySystemSound(1005)
      AudioServicesPlaySystemSound(kSystemSoundID_Vibrate)
    }

    let center = UNUserNotificationCenter.current()
    center.requestAuthorization(options: [.alert, .sound, .badge]) { granted, _ in
      guard granted else { return }
      let content = UNMutableNotificationContent()
      content.title = "FindNodus • Режим пропажи"
      content.body = phone.isEmpty ? message : "\(message) (\(phone))"
      content.sound = .default
      let req = UNNotificationRequest(identifier: "findnodus_lost_mode", content: content, trigger: nil)
      center.add(req, withCompletionHandler: nil)
    }
  }

  private func readBatteryInfo() -> [String: Any] {
    UIDevice.current.isBatteryMonitoringEnabled = true
    let level = UIDevice.current.batteryLevel
    let pct = level >= 0 ? Int(round(level * 100)) : -1
    let state = UIDevice.current.batteryState
    let isCharging = (state == .charging || state == .full)
    return ["level": pct, "isCharging": isCharging]
  }

  private func flashCameraTorch(durationMs: Int) -> Bool {
    guard let device = AVCaptureDevice.default(for: .video), device.hasTorch else {
      return false
    }
    do {
      try device.lockForConfiguration()
      try device.setTorchModeOn(level: AVCaptureDevice.maxAvailableTorchLevel)
      device.unlockForConfiguration()
      let secs = Double(max(100, min(durationMs, 3000))) / 1000.0
      DispatchQueue.main.asyncAfter(deadline: .now() + secs) {
        do {
          try device.lockForConfiguration()
          device.torchMode = .off
          device.unlockForConfiguration()
        } catch {}
      }
      return true
    } catch {
      return false
    }
  }

  private func getStableHardwareId() -> String {
    let seed: String
    if let vendorId = UIDevice.current.identifierForVendor?.uuidString, !vendorId.isEmpty {
      seed = "nodus-device-ios:\(vendorId)"
    } else if let saved = UserDefaults.standard.string(forKey: prefsPrefix + "fallback_hw_seed"), !saved.isEmpty {
      seed = saved
    } else {
      let created = "findnodus-ios-\(UUID().uuidString)"
      UserDefaults.standard.set(created, forKey: prefsPrefix + "fallback_hw_seed")
      seed = created
    }
    return sha256Hex(seed)
  }

  private func sha256Hex(_ input: String) -> String {
    let data = Data(input.utf8)
    var hash = [UInt8](repeating: 0, count: Int(CC_SHA256_DIGEST_LENGTH))
    data.withUnsafeBytes { bytes in
      _ = CC_SHA256(bytes.baseAddress, CC_LONG(data.count), &hash)
    }
    return hash.map { String(format: "%02x", $0) }.joined()
  }

  private func locationToMap(_ loc: CLLocation) -> [String: Any] {
    let speedKmh = loc.speed >= 0 ? (loc.speed * 3.6) : 0.0
    return [
      "lat": loc.coordinate.latitude,
      "lon": loc.coordinate.longitude,
      "accuracy": max(0, loc.horizontalAccuracy),
      "speedKmh": speedKmh,
    ]
  }

  private func handleGetLocation(result: @escaping FlutterResult) {
    DispatchQueue.main.async {
      if self.locationManager == nil {
        let mgr = CLLocationManager()
        mgr.delegate = self
        mgr.desiredAccuracy = kCLLocationAccuracyBest
        mgr.allowsBackgroundLocationUpdates = true
        mgr.pausesLocationUpdatesAutomatically = false
        self.locationManager = mgr
      }
      guard let mgr = self.locationManager else {
        result(nil)
        return
      }
      let status: CLAuthorizationStatus
      if #available(iOS 14.0, *) {
        status = mgr.authorizationStatus
      } else {
        status = CLLocationManager.authorizationStatus()
      }

      if status == .denied || status == .restricted {
        result(nil)
        return
      }

      if let last = mgr.location, abs(last.timestamp.timeIntervalSinceNow) < 120 {
        result(self.locationToMap(last))
        return
      }

      self.pendingLocationResult = result
      if status == .notDetermined {
        mgr.requestWhenInUseAuthorization()
      } else {
        mgr.requestLocation()
      }

      DispatchQueue.main.asyncAfter(deadline: .now() + 6.0) { [weak self] in
        guard let self = self, let pending = self.pendingLocationResult else { return }
        self.pendingLocationResult = nil
        if let loc = self.locationManager?.location {
          pending(self.locationToMap(loc))
        } else {
          pending(nil)
        }
      }
    }
  }

  func locationManagerDidChangeAuthorization(_ manager: CLLocationManager) {
    guard pendingLocationResult != nil else { return }
    let status: CLAuthorizationStatus
    if #available(iOS 14.0, *) {
      status = manager.authorizationStatus
    } else {
      status = CLLocationManager.authorizationStatus()
    }
    if status == .authorizedWhenInUse || status == .authorizedAlways {
      manager.requestLocation()
    } else if status == .denied || status == .restricted {
      let pending = pendingLocationResult
      pendingLocationResult = nil
      pending?(nil)
    }
  }

  func locationManager(_ manager: CLLocationManager, didUpdateLocations locations: [CLLocation]) {
    guard let pending = pendingLocationResult else { return }
    pendingLocationResult = nil
    if let loc = locations.last {
      pending(locationToMap(loc))
    } else {
      pending(nil)
    }
  }

  func locationManager(_ manager: CLLocationManager, didFailWithError error: Error) {
    guard let pending = pendingLocationResult else { return }
    pendingLocationResult = nil
    pending(nil)
  }
}
