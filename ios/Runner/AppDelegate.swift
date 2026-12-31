import AudioToolbox
import CommonCrypto
import CoreLocation
import Flutter
import UIKit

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
        UIDevice.current.isBatteryMonitoringEnabled = true
        let level = UIDevice.current.batteryLevel
        if level >= 0 {
          result(Int(round(level * 100)))
        } else {
          result(-1)
        }
      case "getLocation":
        self.handleGetLocation(result: result)
      case "playBeep":
        AudioServicesPlaySystemSound(1005)
        AudioServicesPlaySystemSound(kSystemSoundID_Vibrate)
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

  private func getStableHardwareId() -> String {
    let seed: String
    if let vendorId = UIDevice.current.identifierForVendor?.uuidString, !vendorId.isEmpty {
      seed = "findnodus-ios-\(vendorId)"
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

  private func handleGetLocation(result: @escaping FlutterResult) {
    DispatchQueue.main.async {
      if self.locationManager == nil {
        let mgr = CLLocationManager()
        mgr.delegate = self
        mgr.desiredAccuracy = kCLLocationAccuracyBest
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

      if let last = mgr.location, abs(last.timestamp.timeIntervalSinceNow) < 300 {
        result([
          "lat": last.coordinate.latitude,
          "lon": last.coordinate.longitude,
          "accuracy": max(0, last.horizontalAccuracy),
        ])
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
          pending([
            "lat": loc.coordinate.latitude,
            "lon": loc.coordinate.longitude,
            "accuracy": max(0, loc.horizontalAccuracy),
          ])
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
      pending([
        "lat": loc.coordinate.latitude,
        "lon": loc.coordinate.longitude,
        "accuracy": max(0, loc.horizontalAccuracy),
      ])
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
