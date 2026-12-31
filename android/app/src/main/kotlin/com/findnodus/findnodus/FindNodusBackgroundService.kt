package com.findnodus.findnodus

import android.Manifest
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.content.pm.PackageManager
import android.content.pm.ServiceInfo
import android.hardware.camera2.CameraCharacteristics
import android.hardware.camera2.CameraManager
import android.location.Location
import android.location.LocationManager
import android.media.AudioManager
import android.media.ToneGenerator
import android.net.wifi.WifiManager
import android.os.BatteryManager
import android.os.Build
import android.os.Handler
import android.os.IBinder
import android.os.Looper
import android.provider.Settings
import androidx.core.content.ContextCompat
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import org.json.JSONObject
import java.security.MessageDigest
import java.util.UUID
import java.util.concurrent.TimeUnit

class FindNodusBackgroundService : Service() {
    companion object {
        const val ACTION_UI_ATTACHED = "com.findnodus.ACTION_UI_ATTACHED"
        const val ACTION_UI_DETACHED = "com.findnodus.ACTION_UI_DETACHED"
        private const val PREFS_NAME = "findnodus_prefs"
        private const val CHANNEL_ID = "findnodus_bg_channel"
        private const val NOTIF_ID = 8090
        private const val DEFAULT_SERVER_URL = "wss://findnodus.duckdns.org/ws"

        @Volatile
        private var instance: FindNodusBackgroundService? = null

        @Volatile
        private var desiredUiActive: Boolean = false

        fun setUiActive(active: Boolean) {
            desiredUiActive = active
            instance?.applyUiState(active)
        }
    }

    private val handler = Handler(Looper.getMainLooper())
    private val httpClient = OkHttpClient.Builder()
        .pingInterval(20, TimeUnit.SECONDS)
        .readTimeout(0, TimeUnit.MILLISECONDS)
        .build()

    @Volatile
    private var uiActive = false
    private var ws: WebSocket? = null
    private var registeredId: String = ""

    private val telemetryRunnable = object : Runnable {
        override fun run() {
            if (!uiActive && ws != null) {
                sendTelemetry()
                handler.postDelayed(this, 30_000L)
            }
        }
    }

    private val reconnectRunnable = Runnable {
        if (!uiActive && ws == null) {
            connectBackgroundSocket()
        }
    }

    override fun onCreate() {
        super.onCreate()
        instance = this
        createNotificationChannel()
        startForegroundCompat()
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        instance = this
        startForegroundCompat()
        when (intent?.action) {
            ACTION_UI_ATTACHED -> applyUiState(true)
            ACTION_UI_DETACHED -> applyUiState(false)
            null -> applyUiState(desiredUiActive)
        }
        return START_STICKY
    }

    private fun applyUiState(active: Boolean) {
        handler.post {
            uiActive = active
            if (active) {
                stopBackgroundSocket()
            } else if (ws == null) {
                connectBackgroundSocket()
            }
        }
    }

    override fun onTaskRemoved(rootIntent: Intent?) {
        super.onTaskRemoved(rootIntent)
        desiredUiActive = false
        applyUiState(false)
    }

    override fun onDestroy() {
        if (instance === this) instance = null
        stopBackgroundSocket()
        super.onDestroy()
    }

    override fun onBind(intent: Intent?): IBinder? = null

    private fun startForegroundCompat() {
        val notif = buildNotification()
        try {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                val hasLoc = hasLocationPermission()
                val type = if (hasLoc) {
                    ServiceInfo.FOREGROUND_SERVICE_TYPE_LOCATION or ServiceInfo.FOREGROUND_SERVICE_TYPE_DATA_SYNC
                } else {
                    ServiceInfo.FOREGROUND_SERVICE_TYPE_DATA_SYNC
                }
                startForeground(NOTIF_ID, notif, type)
            } else {
                startForeground(NOTIF_ID, notif)
            }
        } catch (_: Exception) {
            try {
                startForeground(NOTIF_ID, notif)
            } catch (_: Exception) {}
        }
    }

    private fun createNotificationChannel() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            val mgr = getSystemService(Context.NOTIFICATION_SERVICE) as? NotificationManager ?: return
            val channel = NotificationChannel(
                CHANNEL_ID,
                "FindNodus — фоновая работа",
                NotificationManager.IMPORTANCE_LOW
            ).apply {
                description = "Поддерживает телефон в сети для поиска и сигнала"
                setShowBadge(false)
            }
            mgr.createNotificationChannel(channel)
        }
    }

    private fun buildNotification(): Notification {
        val launchIntent = Intent(this, MainActivity::class.java).apply {
            flags = Intent.FLAG_ACTIVITY_SINGLE_TOP or Intent.FLAG_ACTIVITY_CLEAR_TOP
        }
        val piFlags = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) {
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT
        } else {
            PendingIntent.FLAG_UPDATE_CURRENT
        }
        val pending = PendingIntent.getActivity(this, 0, launchIntent, piFlags)

        val builder = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            Notification.Builder(this, CHANNEL_ID)
        } else {
            @Suppress("DEPRECATION")
            Notification.Builder(this)
        }

        return builder
            .setContentTitle("FindNodus активен")
            .setContentText("Устройство в сети • поиск и сигнал готовы")
            .setSmallIcon(R.mipmap.ic_launcher)
            .setContentIntent(pending)
            .setOngoing(true)
            .build()
    }

    private fun connectBackgroundSocket() {
        if (uiActive) return
        handler.removeCallbacks(reconnectRunnable)
        val prefs = getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE)
        val url = prefs.getString("server_url", null)?.takeIf { it.isNotBlank() } ?: DEFAULT_SERVER_URL
        val preferredId = prefs.getString("device_id", null) ?: ""
        val hwId = getStableHardwareId()

        val req = try {
            Request.Builder().url(url).build()
        } catch (_: Exception) {
            scheduleReconnect()
            return
        }

        ws = httpClient.newWebSocket(req, object : WebSocketListener() {
            override fun onOpen(webSocket: WebSocket, response: Response) {
                val payload = JSONObject().apply {
                    put("device_name", "FindNodus Phone")
                    put("platform", "android")
                    put("hardware_id", hwId)
                    if (preferredId.isNotBlank()) put("device_id", preferredId)
                }
                val env = JSONObject().apply {
                    put("type", "register")
                    put("payload", payload)
                }
                webSocket.send(env.toString())
            }

            override fun onMessage(webSocket: WebSocket, text: String) {
                try {
                    val obj = JSONObject(text)
                    val type = obj.optString("type")
                    val payload = obj.optJSONObject("payload")
                    when (type) {
                        "registered" -> {
                            val id = payload?.optString("device_id").orEmpty()
                            if (id.isNotBlank()) {
                                registeredId = id
                                getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE)
                                    .edit().putString("device_id", id).apply()
                            }
                            handler.removeCallbacks(telemetryRunnable)
                            handler.post(telemetryRunnable)
                        }
                        "ring_phone" -> {
                            val ms = (payload?.optInt("duration_ms", 500) ?: 500).coerceIn(50, 2000)
                            handler.post { playAcousticBeep(ms) }
                        }
                        "flash_phone" -> {
                            val ms = (payload?.optInt("duration_ms", 500) ?: 500).coerceIn(100, 3000)
                            handler.post { flashCameraTorch(ms) }
                        }
                        "lost_mode_alert" -> {
                            val msg = payload?.optString("message").orEmpty()
                            val phone = payload?.optString("phone").orEmpty()
                            handler.post { LostModeActivity.trigger(this@FindNodusBackgroundService, msg, phone) }
                        }
                    }
                } catch (_: Exception) {}
            }

            override fun onClosed(webSocket: WebSocket, code: Int, reason: String) {
                if (ws == webSocket) ws = null
                handler.removeCallbacks(telemetryRunnable)
                if (!uiActive) scheduleReconnect()
            }

            override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
                if (ws == webSocket) ws = null
                handler.removeCallbacks(telemetryRunnable)
                if (!uiActive) scheduleReconnect()
            }
        })
    }

    private fun stopBackgroundSocket() {
        handler.removeCallbacks(telemetryRunnable)
        handler.removeCallbacks(reconnectRunnable)
        try {
            ws?.close(1000, "ui_attached")
        } catch (_: Exception) {}
        ws = null
    }

    private fun scheduleReconnect() {
        handler.removeCallbacks(reconnectRunnable)
        handler.postDelayed(reconnectRunnable, 5_000L)
    }

    private fun sendTelemetry() {
        val socket = ws ?: return
        val loc = readBestLastLocation() ?: return
        val (level, isCharging) = readBatteryInfo()
        val wifi = readWifiSsid()
        val speedKmh = if (loc.hasSpeed() && loc.speed >= 0f) (loc.speed * 3.6).toDouble() else 0.0

        val payload = JSONObject().apply {
            put("lat", loc.latitude)
            put("lng", loc.longitude)
            put("accuracy", loc.accuracy.toDouble())
            put("is_charging", isCharging)
            put("speed_kmh", speedKmh)
            if (level >= 0) {
                put("battery", level)
                if (level in 1..5 && !isCharging) {
                    put("last_gasp", true)
                }
            }
            if (!wifi.isNullOrBlank()) {
                put("wifi_ssid", wifi)
            }
        }
        val env = JSONObject().apply {
            put("type", "location_update")
            if (registeredId.isNotBlank()) put("from", registeredId)
            put("payload", payload)
        }
        socket.send(env.toString())
    }

    private fun hasLocationPermission(): Boolean {
        val fine = ContextCompat.checkSelfPermission(this, Manifest.permission.ACCESS_FINE_LOCATION) == PackageManager.PERMISSION_GRANTED
        val coarse = ContextCompat.checkSelfPermission(this, Manifest.permission.ACCESS_COARSE_LOCATION) == PackageManager.PERMISSION_GRANTED
        return fine || coarse
    }

    @Suppress("MissingPermission")
    private fun readBestLastLocation(): Location? {
        if (!hasLocationPermission()) return null
        val lm = getSystemService(Context.LOCATION_SERVICE) as? LocationManager ?: return null
        val providers = listOf(
            LocationManager.GPS_PROVIDER,
            LocationManager.NETWORK_PROVIDER,
            LocationManager.PASSIVE_PROVIDER
        )
        var best: Location? = null
        for (p in providers) {
            try {
                val loc = lm.getLastKnownLocation(p) ?: continue
                if (best == null || loc.time > best.time) {
                    best = loc
                }
            } catch (_: Exception) {}
        }
        return best
    }

    private fun readBatteryInfo(): Pair<Int, Boolean> {
        var level = -1
        var isCharging = false
        val intent = registerReceiver(null, IntentFilter(Intent.ACTION_BATTERY_CHANGED))
        if (intent != null) {
            val raw = intent.getIntExtra(BatteryManager.EXTRA_LEVEL, -1)
            val scale = intent.getIntExtra(BatteryManager.EXTRA_SCALE, -1)
            if (raw >= 0 && scale > 0) {
                level = ((raw * 100f) / scale.toFloat()).toInt().coerceIn(0, 100)
            }
            val status = intent.getIntExtra(BatteryManager.EXTRA_STATUS, -1)
            isCharging = status == BatteryManager.BATTERY_STATUS_CHARGING ||
                status == BatteryManager.BATTERY_STATUS_FULL
        }
        return Pair(level, isCharging)
    }

    @Suppress("DEPRECATION")
    private fun readWifiSsid(): String? {
        return try {
            val wm = applicationContext.getSystemService(Context.WIFI_SERVICE) as? WifiManager ?: return null
            val raw = wm.connectionInfo?.ssid?.trim() ?: return null
            val cleaned = raw.removePrefix("\"").removeSuffix("\"")
            if (cleaned.isBlank() || cleaned.equals("<unknown ssid>", ignoreCase = true)) null else cleaned
        } catch (_: Exception) {
            null
        }
    }

    private fun getStableHardwareId(): String {
        val raw = Settings.Secure.getString(contentResolver, Settings.Secure.ANDROID_ID)
        val seed = if (!raw.isNullOrBlank() && raw != "9774d56d682e549c") {
            "nodus-device-android:$raw"
        } else {
            val prefs = getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE)
            val saved = prefs.getString("fallback_hw_seed", null)
            if (!saved.isNullOrBlank()) saved else {
                val created = "findnodus-android-${UUID.randomUUID()}"
                prefs.edit().putString("fallback_hw_seed", created).apply()
                created
            }
        }
        val digest = MessageDigest.getInstance("SHA-256").digest(seed.toByteArray(Charsets.UTF_8))
        return digest.joinToString("") { "%02x".format(it) }
    }

    private fun playAcousticBeep(durationMs: Int) {
        try {
            val tone = ToneGenerator(AudioManager.STREAM_ALARM, 100)
            tone.startTone(ToneGenerator.TONE_CDMA_ALERT_CALL_GUARD, durationMs)
            handler.postDelayed({
                try {
                    tone.stopTone()
                    tone.release()
                } catch (_: Exception) {}
            }, (durationMs + 120).toLong())
        } catch (_: Exception) {}
    }

    private fun flashCameraTorch(durationMs: Int) {
        try {
            val cm = getSystemService(Context.CAMERA_SERVICE) as? CameraManager ?: return
            val camId = cm.cameraIdList.firstOrNull { id ->
                val chars = cm.getCameraCharacteristics(id)
                chars.get(CameraCharacteristics.FLASH_INFO_AVAILABLE) == true &&
                    chars.get(CameraCharacteristics.LENS_FACING) == CameraCharacteristics.LENS_FACING_BACK
            } ?: return
            cm.setTorchMode(camId, true)
            handler.postDelayed({
                try { cm.setTorchMode(camId, false) } catch (_: Exception) {}
            }, durationMs.toLong())
        } catch (_: Exception) {}
    }

    private fun showLostModeOverlay(message: String, phone: String) {
        val text = if (message.isNotBlank()) message else "Телефон потерян! Свяжитесь с владельцем."
        val lostIntent = Intent(this, LostModeActivity::class.java).apply {
            addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_SINGLE_TOP or Intent.FLAG_ACTIVITY_CLEAR_TOP)
            putExtra(LostModeActivity.EXTRA_MESSAGE, text)
            putExtra(LostModeActivity.EXTRA_PHONE, phone)
        }
        try {
            startActivity(lostIntent)
        } catch (_: Exception) {}

        try {
            val mgr = getSystemService(Context.NOTIFICATION_SERVICE) as? NotificationManager ?: return
            val alertChannel = "findnodus_lost_alert"
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                val ch = NotificationChannel(
                    alertChannel,
                    "FindNodus — Режим пропажи",
                    NotificationManager.IMPORTANCE_HIGH
                )
                mgr.createNotificationChannel(ch)
            }
            val piFlags = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) {
                PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT
            } else {
                PendingIntent.FLAG_UPDATE_CURRENT
            }
            val fullPi = PendingIntent.getActivity(this, 8091, lostIntent, piFlags)
            val body = if (phone.isNotBlank()) "$text ($phone)" else text
            val builder = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                Notification.Builder(this, alertChannel)
            } else {
                @Suppress("DEPRECATION")
                Notification.Builder(this)
            }
            val notif = builder
                .setContentTitle("FindNodus • Режим пропажи")
                .setContentText(body)
                .setSmallIcon(R.mipmap.ic_launcher)
                .setFullScreenIntent(fullPi, true)
                .setContentIntent(fullPi)
                .setAutoCancel(true)
                .build()
            mgr.notify(8091, notif)
        } catch (_: Exception) {}
    }
}
