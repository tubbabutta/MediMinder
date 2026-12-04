package com.mediminder.app.notify

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import com.mediminder.app.data.SessionStore

/** Re-arm the gentle daily reminders after reboot when the patient is signed in. */
class BootReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent?) {
        if (intent?.action != Intent.ACTION_BOOT_COMPLETED) return
        if (SessionStore(context).token.isNullOrBlank()) return
        CheckInScheduler.ensureScheduled(context)
    }
}
