package com.mediminder.app.data

import com.mediminder.app.BuildConfig

/**
 * Debug-only: no login UI. Uses the install-bound API token baked into BuildConfig
 * (Magrathea MediMinder only). Release keeps [BuildConfig.SKIP_LOGIN_UI] false.
 */
object DebugSession {
    fun enabled(): Boolean = BuildConfig.SKIP_LOGIN_UI

    fun ensureToken(session: SessionStore): String {
        session.token?.takeIf { it.isNotBlank() }?.let { return it }
        check(enabled()) { "Silent bootstrap is debug-only" }
        val installToken = BuildConfig.INSTALL_API_TOKEN
        require(installToken.isNotBlank()) {
            "INSTALL_API_TOKEN missing from debug BuildConfig"
        }
        session.token = installToken
        return installToken
    }
}
