package com.mediminder.app.notify

import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import com.mediminder.app.R
import com.mediminder.app.ui.CheckInActivity

/**
 * Soft, low-pressure notifications for one daily check-in question.
 * Never uses alarm-style urgency; snooze/skip remain available in-app.
 */
object CheckInNotifier {
    const val CHANNEL_ID = "gentle_check_ins"
    private const val NOTIFICATION_ID = 1001

    fun ensureChannel(context: Context) {
        val manager = context.getSystemService(NotificationManager::class.java) ?: return
        val channel = NotificationChannel(
            CHANNEL_ID,
            context.getString(R.string.notification_channel_name),
            NotificationManager.IMPORTANCE_DEFAULT
        ).apply {
            description = context.getString(R.string.notification_channel_desc)
            setShowBadge(false)
            enableVibration(false)
        }
        manager.createNotificationChannel(channel)
    }

    fun showGentlePrompt(context: Context, slot: Int) {
        ensureChannel(context)
        val open = Intent(context, CheckInActivity::class.java).apply {
            flags = Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TOP
            putExtra(CheckInActivity.EXTRA_FROM_NOTIFICATION, true)
            putExtra(CheckInActivity.EXTRA_SLOT, slot)
        }
        val pending = PendingIntent.getActivity(
            context,
            slot,
            open,
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        )
        val title = if (slot == CheckInScheduler.SLOT_AFTERNOON) {
            context.getString(R.string.notification_title_afternoon)
        } else {
            context.getString(R.string.notification_title_morning)
        }
        val body = context.getString(R.string.notification_body)
        val notification = NotificationCompat.Builder(context, CHANNEL_ID)
            .setSmallIcon(android.R.drawable.ic_dialog_info)
            .setContentTitle(title)
            .setContentText(body)
            .setStyle(NotificationCompat.BigTextStyle().bigText(body))
            .setPriority(NotificationCompat.PRIORITY_DEFAULT)
            .setCategory(NotificationCompat.CATEGORY_REMINDER)
            .setContentIntent(pending)
            .setAutoCancel(true)
            .setOnlyAlertOnce(true)
            .build()
        NotificationManagerCompat.from(context).notify(NOTIFICATION_ID + slot, notification)
    }
}
