package com.mediminder.app

import android.app.Application
import com.mediminder.app.notify.CheckInNotifier
import com.mediminder.app.notify.CheckInScheduler

class MediMinderApp : Application() {
    override fun onCreate() {
        super.onCreate()
        CheckInNotifier.ensureChannel(this)
        CheckInScheduler.ensureScheduled(this)
    }
}
