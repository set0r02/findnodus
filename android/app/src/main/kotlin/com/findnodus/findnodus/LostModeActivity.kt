package com.findnodus.findnodus

import android.app.Activity
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.graphics.Color
import android.graphics.Typeface
import android.graphics.drawable.GradientDrawable
import android.media.AudioManager
import android.media.ToneGenerator
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.util.TypedValue
import android.view.Gravity
import android.view.WindowManager
import android.widget.Button
import android.widget.LinearLayout
import android.widget.TextView

class LostModeActivity : Activity() {
    companion object {
        const val EXTRA_MESSAGE = "lost_message"
        const val EXTRA_PHONE = "lost_phone"
        private const val ALERT_CHANNEL_ID = "findnodus_lost_alert"
        private const val ALERT_NOTIF_ID = 8091

        fun trigger(context: Context, message: String, phone: String) {
            val text = if (message.isNotBlank()) message else "Телефон потерян! Пожалуйста, свяжитесь с владельцем."
            val appCtx = context.applicationContext

            // 1. Play distinct 3-second emergency alarm tone (different from 0.5s ring beep).
            playLostModeAlarm3s()

            // 2. Always post high-priority notification (visible in notification bar & lock screen).
            val lostIntent = Intent(appCtx, LostModeActivity::class.java).apply {
                addFlags(
                    Intent.FLAG_ACTIVITY_NEW_TASK or
                        Intent.FLAG_ACTIVITY_SINGLE_TOP or
                        Intent.FLAG_ACTIVITY_CLEAR_TOP
                )
                putExtra(EXTRA_MESSAGE, text)
                putExtra(EXTRA_PHONE, phone)
            }

            try {
                val mgr = appCtx.getSystemService(Context.NOTIFICATION_SERVICE) as? NotificationManager
                if (mgr != null) {
                    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                        val ch = NotificationChannel(
                            ALERT_CHANNEL_ID,
                            "FindNodus — Режим пропажи",
                            NotificationManager.IMPORTANCE_HIGH
                        ).apply {
                            description = "Срочные уведомления режима пропажи"
                            lockscreenVisibility = Notification.VISIBILITY_PUBLIC
                        }
                        mgr.createNotificationChannel(ch)
                    }
                    val piFlags = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) {
                        PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT
                    } else {
                        PendingIntent.FLAG_UPDATE_CURRENT
                    }
                    val fullPi = PendingIntent.getActivity(appCtx, ALERT_NOTIF_ID, lostIntent, piFlags)
                    val body = if (phone.isNotBlank()) "$text\nТел: $phone" else text

                    val builder = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                        Notification.Builder(appCtx, ALERT_CHANNEL_ID)
                    } else {
                        @Suppress("DEPRECATION")
                        Notification.Builder(appCtx)
                    }

                    val notif = builder
                        .setContentTitle("FindNodus • Режим пропажи")
                        .setContentText(body)
                        .setStyle(Notification.BigTextStyle().bigText(body))
                        .setSmallIcon(R.mipmap.ic_launcher)
                        .setCategory(Notification.CATEGORY_ALARM)
                        .setVisibility(Notification.VISIBILITY_PUBLIC)
                        .setFullScreenIntent(fullPi, true)
                        .setContentIntent(fullPi)
                        .setAutoCancel(true)
                        .build()

                    mgr.notify(ALERT_NOTIF_ID, notif)
                }
            } catch (_: Exception) {}

            // 3. Also launch lock-screen overlay activity directly.
            try {
                appCtx.startActivity(lostIntent)
            } catch (_: Exception) {}
        }

        private fun playLostModeAlarm3s() {
            try {
                val handler = Handler(Looper.getMainLooper())
                val tone = ToneGenerator(AudioManager.STREAM_ALARM, 100)
                // Distinct emergency ringback cadence for 3 seconds (3000 ms).
                tone.startTone(ToneGenerator.TONE_CDMA_EMERGENCY_RINGBACK, 3000)
                handler.postDelayed({
                    try {
                        tone.stopTone()
                        tone.release()
                    } catch (_: Exception) {}
                }, 3150L)
            } catch (_: Exception) {}
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O_MR1) {
            setShowWhenLocked(true)
            setTurnScreenOn(true)
        } else {
            @Suppress("DEPRECATION")
            window.addFlags(
                WindowManager.LayoutParams.FLAG_SHOW_WHEN_LOCKED or
                    WindowManager.LayoutParams.FLAG_TURN_SCREEN_ON or
                    WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON
            )
        }
        window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)

        val message = intent.getStringExtra(EXTRA_MESSAGE)?.takeIf { it.isNotBlank() }
            ?: "Телефон потерян! Пожалуйста, свяжитесь с владельцем."
        val phone = intent.getStringExtra(EXTRA_PHONE)?.trim().orEmpty()

        val dp = { v: Int ->
            TypedValue.applyDimension(
                TypedValue.COMPLEX_UNIT_DIP,
                v.toFloat(),
                resources.displayMetrics
            ).toInt()
        }

        val root = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER
            setBackgroundColor(Color.parseColor("#14121B"))
            setPadding(dp(26), dp(40), dp(26), dp(40))
        }

        val card = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER_HORIZONTAL
            setPadding(dp(24), dp(28), dp(24), dp(26))
            background = GradientDrawable(
                GradientDrawable.Orientation.TL_BR,
                intArrayOf(Color.parseColor("#211D2D"), Color.parseColor("#1B1726"))
            ).apply {
                cornerRadius = dp(24).toFloat()
                setStroke(dp(1), Color.parseColor("#B794F4"))
            }
        }

        val badge = TextView(this).apply {
            text = "FINDNODUS • РЕЖИМ ПРОПАЖИ"
            setTextColor(Color.parseColor("#181422"))
            setTextSize(TypedValue.COMPLEX_UNIT_SP, 12f)
            typeface = Typeface.DEFAULT_BOLD
            setPadding(dp(14), dp(7), dp(14), dp(7))
            background = GradientDrawable(
                GradientDrawable.Orientation.LEFT_RIGHT,
                intArrayOf(Color.parseColor("#B794F4"), Color.parseColor("#F4A5C4"))
            ).apply {
                cornerRadius = dp(99).toFloat()
            }
        }
        card.addView(badge)

        val msgView = TextView(this).apply {
            text = message
            setTextColor(Color.parseColor("#F4F1FA"))
            setTextSize(TypedValue.COMPLEX_UNIT_SP, 20f)
            typeface = Typeface.DEFAULT_BOLD
            gravity = Gravity.CENTER
            setPadding(0, dp(22), 0, dp(14))
        }
        card.addView(msgView)

        if (phone.isNotEmpty()) {
            val phoneBox = TextView(this).apply {
                text = phone
                setTextColor(Color.parseColor("#B794F4"))
                setTextSize(TypedValue.COMPLEX_UNIT_SP, 26f)
                typeface = Typeface.MONOSPACE
                gravity = Gravity.CENTER
                setPadding(dp(16), dp(14), dp(16), dp(14))
                background = GradientDrawable().apply {
                    setColor(Color.parseColor("#14121B"))
                    cornerRadius = dp(16).toFloat()
                    setStroke(dp(1), Color.parseColor("#332D45"))
                }
            }
            val lpPhone = LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT,
                LinearLayout.LayoutParams.WRAP_CONTENT
            ).apply { bottomMargin = dp(18) }
            card.addView(phoneBox, lpPhone)

            val callBtn = Button(this).apply {
                text = "Позвонить владельцу"
                isAllCaps = false
                setTextColor(Color.parseColor("#181422"))
                setTextSize(TypedValue.COMPLEX_UNIT_SP, 15.5f)
                typeface = Typeface.DEFAULT_BOLD
                background = GradientDrawable(
                    GradientDrawable.Orientation.LEFT_RIGHT,
                    intArrayOf(Color.parseColor("#B794F4"), Color.parseColor("#F4A5C4"))
                ).apply {
                    cornerRadius = dp(15).toFloat()
                }
                setOnClickListener {
                    try {
                        val dial = Intent(Intent.ACTION_DIAL, Uri.parse("tel:$phone"))
                        dial.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                        startActivity(dial)
                    } catch (_: Exception) {}
                }
            }
            val lpCall = LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT,
                dp(50)
            ).apply { bottomMargin = dp(12) }
            card.addView(callBtn, lpCall)
        }

        val closeBtn = Button(this).apply {
            text = "Закрыть"
            isAllCaps = false
            setTextColor(Color.parseColor("#A9A2BE"))
            setTextSize(TypedValue.COMPLEX_UNIT_SP, 14f)
            background = GradientDrawable().apply {
                setColor(Color.parseColor("#272236"))
                cornerRadius = dp(14).toFloat()
                setStroke(dp(1), Color.parseColor("#332D45"))
            }
            setOnClickListener { finish() }
        }
        val lpClose = LinearLayout.LayoutParams(
            LinearLayout.LayoutParams.MATCH_PARENT,
            dp(46)
        )
        card.addView(closeBtn, lpClose)

        root.addView(
            card,
            LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT,
                LinearLayout.LayoutParams.WRAP_CONTENT
            )
        )
        setContentView(root)
    }
}
