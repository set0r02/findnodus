package com.findnodus.findnodus

import android.app.Activity
import android.content.Intent
import android.graphics.Color
import android.graphics.Typeface
import android.graphics.drawable.GradientDrawable
import android.net.Uri
import android.os.Build
import android.os.Bundle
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
