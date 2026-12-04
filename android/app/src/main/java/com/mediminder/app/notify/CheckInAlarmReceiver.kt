package com.mediminder.app.notify

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import com.mediminder.app.data.SessionStore

class CheckInAlarmReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent?) {
        if (intent?.action != ACTION_CHECK_IN) return
        val session = SessionStore(context)
        if (session.token.isNullOrBlank()) return
        val slot = intent.getIntExtra(EXTRA_SLOT, CheckInScheduler.SLOT_MORNING)
        CheckInNotifier.showGentlePrompt(context, slot)
    }

    companion object {
        const val ACTION_CHECK_IN = "com.mediminder.app.action.CHECK_IN_REMINDER"
        const val EXTRA_SLOT = "slot"
    }
}
