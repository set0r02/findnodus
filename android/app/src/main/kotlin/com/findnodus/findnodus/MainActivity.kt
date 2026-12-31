package com.findnodus.findnodus

import android.Manifest
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.content.pm.PackageManager
import android.location.Location
import android.location.LocationListener
import android.location.LocationManager
import android.media.AudioManager
import android.media.ToneGenerator
import android.net.Uri
import android.os.BatteryManager
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.provider.Settings
import androidx.core.app.ActivityCompat
import androidx.core.content.ContextCompat
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel
import java.security.MessageDigest
import java.util.UUID

class MainActivity : FlutterActivity() {
    companion object {
        private const val CHANNEL = "findnodus/device"
        private const val PREFS_NAME = "findnodus_prefs"
        private const val REQ_LOCATION = 4102
    }

    private var pendingLocationResult: MethodChannel.Result? = null
    private val mainHandler = Handler(Looper.getMainLooper())

    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)
        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, CHANNEL).setMethodCallHandler { call, result ->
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
                "getBatteryLevel" -> result.success(readBatteryPercent())
                "getLocation" -> handleGetLocation(result)
                "playBeep" -> {
                    val ms = (call.argument<Int>("durationMs") ?: 100).coerceIn(50, 2000)
                    playAcousticBeep(ms)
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
            "findnodus-android-$raw"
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

    private fun readBatteryPercent(): Int {
        val bm = getSystemService(Context.BATTERY_SERVICE) as? BatteryManager
        if (bm != null) {
            val pct = bm.getIntProperty(BatteryManager.BATTERY_PROPERTY_CAPACITY)
            if (pct in 1..100) return pct
        }
        val intent = registerReceiver(null, IntentFilter(Intent.ACTION_BATTERY_CHANGED))
        if (intent != null) {
            val level = intent.getIntExtra(BatteryManager.EXTRA_LEVEL, -1)
            val scale = intent.getIntExtra(BatteryManager.EXTRA_SCALE, -1)
            if (level >= 0 && scale > 0) {
                return ((level * 100f) / scale.toFloat()).toInt().coerceIn(0, 100)
            }
        }
        return -1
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

        if (best != null && (System.currentTimeMillis() - best.time) < 5 * 60_000) {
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
        return mapOf(
            "lat" to loc.latitude,
            "lon" to loc.longitude,
            "accuracy" to loc.accuracy.toDouble()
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
}
