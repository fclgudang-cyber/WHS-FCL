package com.fcl.warehouse.util

import android.content.Context
import android.media.AudioManager
import android.media.ToneGenerator
import android.os.Build
import android.os.VibrationEffect
import android.os.Vibrator
import android.os.VibratorManager

/** Bunyi + getar saat scan berhasil/gagal, seperti mode PDA versi web. */
object Feedback {
    private var tone: ToneGenerator? = null

    fun ok(context: Context) = play(context, true)
    fun fail(context: Context) = play(context, false)

    private fun play(context: Context, success: Boolean) {
        try {
            tone?.release()
            val t = ToneGenerator(AudioManager.STREAM_NOTIFICATION, 80)
            tone = t
            t.startTone(
                if (success) ToneGenerator.TONE_PROP_BEEP else ToneGenerator.TONE_PROP_NACK,
                if (success) 70 else 200,
            )
        } catch (_: Exception) {
            // Perangkat tanpa audio — abaikan.
        }
        vibrate(context, if (success) 50L else 80L)
    }

    private fun vibrate(context: Context, ms: Long) {
        try {
            val vibrator: Vibrator? = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
                val manager = context.getSystemService(VibratorManager::class.java)
                manager?.defaultVibrator
            } else {
                @Suppress("DEPRECATION")
                context.getSystemService(Context.VIBRATOR_SERVICE) as? Vibrator
            }
            if (vibrator == null || !vibrator.hasVibrator()) return
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                vibrator.vibrate(VibrationEffect.createOneShot(ms, VibrationEffect.DEFAULT_AMPLITUDE))
            } else {
                @Suppress("DEPRECATION")
                vibrator.vibrate(ms)
            }
        } catch (_: Exception) {
            // Abaikan.
        }
    }
}
