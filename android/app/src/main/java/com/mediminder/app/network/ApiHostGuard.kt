package com.mediminder.app.network

import com.mediminder.app.BuildConfig
import okhttp3.Interceptor
import okhttp3.Response
import java.net.URI

/**
 * Blocks any OkHttp request whose host is not the configured MediMinder API host.
 * Session calls use Bearer tokens; this guard is host allowlisting only.
 */
class ApiHostGuard(
    private val allowedHosts: Set<String> = allowedHostsFromBaseUrl(BuildConfig.API_BASE_URL)
) : Interceptor {
    override fun intercept(chain: Interceptor.Chain): Response {
        val host = chain.request().url.host.lowercase()
        if (host !in allowedHosts) {
            throw IllegalStateException("Blocked non-API host: $host")
        }
        return chain.proceed(chain.request())
    }

    companion object {
        fun allowedHostsFromBaseUrl(baseUrl: String): Set<String> {
            val host = runCatching { URI(baseUrl).host?.lowercase() }.getOrNull().orEmpty()
            require(host.isNotBlank()) { "API_BASE_URL host missing" }
            val aliases = linkedSetOf(host)
            // Tailscale MagicDNS + current A record for Magrathea.
            if (host.contains("magrathea")) {
                aliases += "magrathea.tail84381b.ts.net"
                aliases += "100.75.163.34"
            }
            return aliases
        }
    }
}
