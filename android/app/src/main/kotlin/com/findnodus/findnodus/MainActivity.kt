package com.findnodus.findnodus

import android.Manifest
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.content.pm.PackageManager
import android.hardware.camera2.CameraCharacteristics
import android.hardware.camera2.CameraManager
import android.location.Location
import android.location.LocationListener
import android.location.LocationManager
import android.media.AudioManager
import android.media.ToneGenerator
import android.net.Uri
import android.net.wifi.WifiManager
import android.os.BatteryManager
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.provider.Settings
import androidx.core.app.ActivityCompat
import androidx.core.content.ContextCompat
import androidx.core.content.FileProvider
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel
import java.io.File
import java.io.FileOutputStream
import java.net.HttpURLConnection
import java.net.URL
import java.security.MessageDigest
import java.util.UUID

class MainActivity : FlutterActivity() {
    companion object {
        private const val CHANNEL = "findnodus/device"
        private const val PREFS_NAME = "findnodus_prefs"
        private const val REQ_LOCATION = 4102
    }

    private var pendingLocationResult: MethodChannel.Result? = null
    private var methodChannel: MethodChannel? = null
    private val mainHandler = Handler(Looper.getMainLooper())

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            if (ContextCompat.checkSelfPermission(this, Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
                ActivityCompat.requestPermissions(this, arrayOf(Manifest.permission.POST_NOTIFICATIONS), 4103)
            }
        }
        FindNodusBackgroundService.setUiActive(true)
        notifyBackgroundService(FindNodusBackgroundService.ACTION_UI_ATTACHED)
    }

    override fun onResume() {
        super.onResume()
        FindNodusBackgroundService.setUiActive(true)
    }

    override fun onDestroy() {
        FindNodusBackgroundService.setUiActive(false)
        super.onDestroy()
    }

    private fun notifyBackgroundService(actionName: String) {
        val intent = Intent(this, FindNodusBackgroundService::class.java).apply {
            action = actionName
        }
        try {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                startForegroundService(intent)
            } else {
                startService(intent)
            }
        } catch (_: Exception) {
        }
    }

    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)
        val ch = MethodChannel(flutterEngine.dartExecutor.binaryMessenger, CHANNEL)
        methodChannel = ch
        ch.setMethodCallHandler { call, result ->
            when (call.method) {
                "getHardwareId" -> result.success(getStableHardwareId())
                "getPref" -> {
                    val key = call.argument<String>("key")
                    if (key == null) {
                        result.success(null)
                    } else {
                        val prefs = getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE)
                        result.success(prefs.getString(key, null))
                    }
                }
                "savePref" -> {
                    val key = call.argument<String>("key")
                    val value = call.argument<String>("value")
                    if (key != null) {
                        val prefs = getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE)
                        if (value == null) {
                            prefs.edit().remove(key).apply()
                        } else {
                            prefs.edit().putString(key, value).apply()
                        }
                    }
                    result.success(true)
                }
                "getBatteryLevel" -> result.success(readBatteryInfo()["level"] as Int)
                "getBatteryInfo" -> result.success(readBatteryInfo())
                "getWifiName" -> result.success(readWifiSsid())
                "getLocation" -> handleGetLocation(result)
                "playBeep" -> {
                    val ms = (call.argument<Int>("durationMs") ?: 500).coerceIn(50, 2000)
                    playAcousticBeep(ms)
                    result.success(true)
                }
                "flashTorch" -> {
                    val ms = (call.argument<Int>("durationMs") ?: 500).coerceIn(100, 3000)
                    result.success(flashCameraTorch(ms))
                }
                "getAppVersion" -> {
                    val ver = try {
                        packageManager.getPackageInfo(packageName, 0).versionName ?: "1.0.0"
                    } catch (_: Exception) {
                        "1.0.0"
                    }
                    result.success(ver)
                }
                "downloadAndInstallApk" -> {
                    val url = call.argument<String>("url")
                    if (url.isNullOrBlank()) {
                        result.success(false)
                    } else {
                        downloadAndInstallApk(url, result)
                    }
                }
                "showLostMode" -> {
                    val message = call.argument<String>("message").orEmpty()
                    val phone = call.argument<String>("phone").orEmpty()
                    val lostIntent = Intent(this, LostModeActivity::class.java).apply {
                        addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_SINGLE_TOP)
                        putExtra(LostModeActivity.EXTRA_MESSAGE, message)
                        putExtra(LostModeActivity.EXTRA_PHONE, phone)
                    }
                    startActivity(lostIntent)
                    result.success(true)
                }
                "openUrl" -> {
                    val url = call.argument<String>("url")
                    if (!url.isNullOrBlank()) {
                        try {
                            val intent = Intent(Intent.ACTION_VIEW, Uri.parse(url))
                            intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                            startActivity(intent)
                            result.success(true)
                        } catch (_: Exception) {
                            result.success(false)
                        }
                    } else {
                        result.success(false)
                    }
                }
                else -> result.notImplemented()
            }
        }
    }

    private fun getStableHardwareId(): String {
        val raw = Settings.Secure.getString(contentResolver, Settings.Secure.ANDROID_ID)
        val seed = if (!raw.isNullOrBlank() && raw != "9774d56d682e549c") {
            "nodus-device-android:$raw"
        } else {
            val prefs = getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE)
            val saved = prefs.getString("fallback_hw_seed", null)
            if (!saved.isNullOrBlank()) {
                saved
            } else {
                val created = "findnodus-android-${UUID.randomUUID()}"
                prefs.edit().putString("fallback_hw_seed", created).apply()
                created
            }
        }
        val digest = MessageDigest.getInstance("SHA-256").digest(seed.toByteArray(Charsets.UTF_8))
        return digest.joinToString("") { "%02x".format(it) }
    }

    private fun readBatteryInfo(): Map<String, Any> {
        var level = -1
        var isCharging = false

        val intent = registerReceiver(null, IntentFilter(Intent.ACTION_BATTERY_CHANGED))
        if (intent != null) {
            val rawLevel = intent.getIntExtra(BatteryManager.EXTRA_LEVEL, -1)
            val scale = intent.getIntExtra(BatteryManager.EXTRA_SCALE, -1)
            if (rawLevel >= 0 && scale > 0) {
                level = ((rawLevel * 100f) / scale.toFloat()).toInt().coerceIn(0, 100)
            }
            val status = intent.getIntExtra(BatteryManager.EXTRA_STATUS, -1)
            isCharging = status == BatteryManager.BATTERY_STATUS_CHARGING ||
                status == BatteryManager.BATTERY_STATUS_FULL
        }

        if (level < 0) {
            val bm = getSystemService(Context.BATTERY_SERVICE) as? BatteryManager
            if (bm != null) {
                val pct = bm.getIntProperty(BatteryManager.BATTERY_PROPERTY_CAPACITY)
                if (pct in 1..100) level = pct
            }
        }

        return mapOf(
            "level" to level,
            "isCharging" to isCharging
        )
    }

    @Suppress("DEPRECATION")
    private fun readWifiSsid(): String? {
        return try {
            val wm = applicationContext.getSystemService(Context.WIFI_SERVICE) as? WifiManager ?: return null
            val info = wm.connectionInfo ?: return null
            val raw = info.ssid?.trim() ?: return null
            val cleaned = raw.removePrefix("\"").removeSuffix("\"")
            if (cleaned.isBlank() || cleaned.equals("<unknown ssid>", ignoreCase = true)) {
                null
            } else {
                cleaned
            }
        } catch (_: Exception) {
            null
        }
    }

    private fun flashCameraTorch(durationMs: Int): Boolean {
        return try {
            val cm = getSystemService(Context.CAMERA_SERVICE) as? CameraManager ?: return false
            val camId = cm.cameraIdList.firstOrNull { id ->
                val chars = cm.getCameraCharacteristics(id)
                val hasFlash = chars.get(CameraCharacteristics.FLASH_INFO_AVAILABLE) == true
                val facing = chars.get(CameraCharacteristics.LENS_FACING)
                hasFlash && facing == CameraCharacteristics.LENS_FACING_BACK
            } ?: cm.cameraIdList.firstOrNull { id ->
                cm.getCameraCharacteristics(id).get(CameraCharacteristics.FLASH_INFO_AVAILABLE) == true
            } ?: return false

            cm.setTorchMode(camId, true)
            mainHandler.postDelayed({
                try {
                    cm.setTorchMode(camId, false)
                } catch (_: Exception) {}
            }, durationMs.toLong())
            true
        } catch (_: Exception) {
            false
        }
    }

    private fun hasLocationPermission(): Boolean {
        val fine = ContextCompat.checkSelfPermission(this, Manifest.permission.ACCESS_FINE_LOCATION) == PackageManager.PERMISSION_GRANTED
        val coarse = ContextCompat.checkSelfPermission(this, Manifest.permission.ACCESS_COARSE_LOCATION) == PackageManager.PERMISSION_GRANTED
        return fine || coarse
    }

    private fun handleGetLocation(result: MethodChannel.Result) {
        if (!hasLocationPermission()) {
            pendingLocationResult = result
            ActivityCompat.requestPermissions(
                this,
                arrayOf(
                    Manifest.permission.ACCESS_FINE_LOCATION,
                    Manifest.permission.ACCESS_COARSE_LOCATION
                ),
                REQ_LOCATION
            )
            return
        }
        fetchLocationNow(result)
    }

    override fun onRequestPermissionsResult(requestCode: Int, permissions: Array<out String>, grantResults: IntArray) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults)
        if (requestCode == REQ_LOCATION) {
            val pending = pendingLocationResult
            pendingLocationResult = null
            if (pending != null) {
                if (hasLocationPermission()) {
                    fetchLocationNow(pending)
                } else {
                    pending.success(null)
                }
            }
        }
    }

    @Suppress("MissingPermission")
    private fun fetchLocationNow(result: MethodChannel.Result) {
        val lm = getSystemService(Context.LOCATION_SERVICE) as? LocationManager
        if (lm == null) {
            result.success(null)
            return
        }

        val providers = listOf(
            LocationManager.GPS_PROVIDER,
            LocationManager.NETWORK_PROVIDER,
            LocationManager.PASSIVE_PROVIDER
        )

        var best: Location? = null
        for (p in providers) {
            try {
                val loc = lm.getLastKnownLocation(p) ?: continue
                if (best == null || loc.time > best.time || (loc.accuracy < best.accuracy && best.time - loc.time < 60_000)) {
                    best = loc
                }
            } catch (_: Exception) {
            }
        }

        if (best != null && (System.currentTimeMillis() - best.time) < 2 * 60_000) {
            result.success(locationToMap(best))
            return
        }

        val activeProvider = when {
            lm.isProviderEnabled(LocationManager.GPS_PROVIDER) -> LocationManager.GPS_PROVIDER
            lm.isProviderEnabled(LocationManager.NETWORK_PROVIDER) -> LocationManager.NETWORK_PROVIDER
            else -> null
        }

        if (activeProvider == null) {
            result.success(best?.let { locationToMap(it) })
            return
        }

        var replied = false
        val listener = object : LocationListener {
            override fun onLocationChanged(location: Location) {
                if (!replied) {
                    replied = true
                    try { lm.removeUpdates(this) } catch (_: Exception) {}
                    result.success(locationToMap(location))
                }
            }
            @Deprecated("Deprecated in Java")
            override fun onStatusChanged(provider: String?, status: Int, extras: Bundle?) {}
            override fun onProviderEnabled(provider: String) {}
            override fun onProviderDisabled(provider: String) {}
        }

        try {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
                lm.getCurrentLocation(activeProvider, null, mainExecutor) { loc ->
                    if (!replied) {
                        replied = true
                        val chosen = loc ?: best
                        result.success(chosen?.let { locationToMap(it) })
                    }
                }
            } else {
                lm.requestLocationUpdates(activeProvider, 0L, 0f, listener, Looper.getMainLooper())
            }
            mainHandler.postDelayed({
                if (!replied) {
                    replied = true
                    try { lm.removeUpdates(listener) } catch (_: Exception) {}
                    result.success(best?.let { locationToMap(it) })
                }
            }, 6000L)
        } catch (_: Exception) {
            if (!replied) {
                replied = true
                result.success(best?.let { locationToMap(it) })
            }
        }
    }

    private fun locationToMap(loc: Location): Map<String, Any> {
        val speedKmh = if (loc.hasSpeed() && loc.speed >= 0f) (loc.speed * 3.6).toDouble() else 0.0
        return mapOf(
            "lat" to loc.latitude,
            "lon" to loc.longitude,
            "accuracy" to loc.accuracy.toDouble(),
            "speedKmh" to speedKmh
        )
    }

    private fun playAcousticBeep(durationMs: Int) {
        try {
            val tone = ToneGenerator(AudioManager.STREAM_ALARM, 100)
            tone.startTone(ToneGenerator.TONE_CDMA_ALERT_CALL_GUARD, durationMs)
            mainHandler.postDelayed({
                try {
                    tone.stopTone()
                    tone.release()
                } catch (_: Exception) {}
            }, (durationMs + 120).toLong())
        } catch (_: Exception) {
        }
    }

    private fun downloadAndInstallApk(apkUrl: String, result: MethodChannel.Result) {
        Thread {
            try {
                val updatesDir = File(cacheDir, "updates")
                if (!updatesDir.exists()) updatesDir.mkdirs()
                val outFile = File(updatesDir, "FindNodus-update.apk")

                val conn = (URL(apkUrl).openConnection() as HttpURLConnection).apply {
                    connectTimeout = 15_000
                    readTimeout = 60_000
                    instanceFollowRedirects = true
                }
                if (conn.responseCode !in 200..299) {
                    conn.disconnect()
                    mainHandler.post { result.success(false) }
                    return@Thread
                }
                val totalBytes = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.N) {
                    conn.contentLengthLong
                } else {
                    conn.contentLength.toLong()
                }
                var downloaded = 0L
                var lastPct = -1
                mainHandler.post { methodChannel?.invokeMethod("onUpdateProgress", 0) }
                conn.inputStream.use { input ->
                    FileOutputStream(outFile).use { output ->
                        val buf = ByteArray(16 * 1024)
                        while (true) {
                            val read = input.read(buf)
                            if (read <= 0) break
                            output.write(buf, 0, read)
                            downloaded += read
                            if (totalBytes > 0) {
                                val pct = ((downloaded * 100L) / totalBytes).toInt().coerceIn(0, 100)
                                if (pct != lastPct && (pct == 100 || pct - lastPct >= 2)) {
                                    lastPct = pct
                                    mainHandler.post { methodChannel?.invokeMethod("onUpdateProgress", pct) }
                                }
                            }
                        }
                    }
                }
                conn.disconnect()
                mainHandler.post { methodChannel?.invokeMethod("onUpdateProgress", 100) }

                mainHandler.post {
                    try {
                        val uri = FileProvider.getUriForFile(
                            this,
                            "$packageName.fileprovider",
                            outFile
                        )
                        val installIntent = Intent(Intent.ACTION_VIEW).apply {
                            setDataAndType(uri, "application/vnd.android.package-archive")
                            addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
                            addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                        }
                        startActivity(installIntent)
                        result.success(true)
                    } catch (_: Exception) {
                        result.success(false)
                    }
                }
            } catch (_: Exception) {
                mainHandler.post { result.success(false) }
            }
        }.start()
    }
}
