package com.mediminder.app.data

import com.mediminder.app.BuildConfig
import com.mediminder.app.network.ApiClient

/**
 * Debug-only silent bootstrap. Credentials live in BuildConfig, never in UI.
 * Release builds set [BuildConfig.SKIP_LOGIN_UI] false and omit bootstrap fields.
 */
object DebugSession {
    fun enabled(): Boolean = BuildConfig.SKIP_LOGIN_UI

    fun ensureToken(session: SessionStore, api: ApiClient = ApiClient()): String {
        session.token?.takeIf { it.isNotBlank() }?.let { return it }
        check(enabled()) { "Silent bootstrap is debug-only" }
        val email = BuildConfig.DEBUG_BOOTSTRAP_EMAIL
        val password = BuildConfig.DEBUG_BOOTSTRAP_PASSWORD
        require(email.isNotBlank() && password.isNotBlank()) {
            "Debug bootstrap credentials are not configured"
        }
        val token = api.login(email, password)
        session.token = token
        return token
    }
}
