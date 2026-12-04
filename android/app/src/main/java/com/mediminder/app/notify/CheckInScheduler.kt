package com.mediminder.app.notify

import android.app.AlarmManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import java.util.Calendar

/**
 * Schedules at most two gentle local reminders per day (late morning + mid-afternoon).
 * Uses inexact alarms so the OS can batch them; no hard blocking if ignored.
 */
object CheckInScheduler {
    const val SLOT_MORNING = 1
    const val SLOT_AFTERNOON = 2

    private const val MORNING_HOUR = 10
    private const val AFTERNOON_HOUR = 16

    fun ensureScheduled(context: Context) {
        scheduleSlot(context, SLOT_MORNING, MORNING_HOUR)
        scheduleSlot(context, SLOT_AFTERNOON, AFTERNOON_HOUR)
    }

    fun cancelAll(context: Context) {
        val am = context.getSystemService(Context.ALARM_SERVICE) as AlarmManager
        am.cancel(pending(context, SLOT_MORNING))
        am.cancel(pending(context, SLOT_AFTERNOON))
    }

    /** Fire one soft notification immediately (emulator / Pixel smoke test). */
    fun fireNow(context: Context, slot: Int = SLOT_MORNING) {
        CheckInNotifier.showGentlePrompt(context, slot)
    }

    private fun scheduleSlot(context: Context, slot: Int, hour: Int) {
        val am = context.getSystemService(Context.ALARM_SERVICE) as AlarmManager
        val triggerAt = nextTriggerMillis(hour)
        am.setInexactRepeating(
            AlarmManager.RTC_WAKEUP,
            triggerAt,
            AlarmManager.INTERVAL_DAY,
            pending(context, slot)
        )
    }

    private fun pending(context: Context, slot: Int): PendingIntent {
        val intent = Intent(context, CheckInAlarmReceiver::class.java).apply {
            action = CheckInAlarmReceiver.ACTION_CHECK_IN
            putExtra(CheckInAlarmReceiver.EXTRA_SLOT, slot)
        }
        return PendingIntent.getBroadcast(
            context,
            slot,
            intent,
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        )
    }

    private fun nextTriggerMillis(hour: Int): Long {
        val cal = Calendar.getInstance().apply {
            set(Calendar.SECOND, 0)
            set(Calendar.MILLISECOND, 0)
            set(Calendar.MINUTE, 0)
            set(Calendar.HOUR_OF_DAY, hour)
            if (timeInMillis <= System.currentTimeMillis()) {
                add(Calendar.DAY_OF_YEAR, 1)
            }
        }
        return cal.timeInMillis
    }
}
