package com.mediminder.app.network

import com.mediminder.app.BuildConfig
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONObject
import java.util.concurrent.TimeUnit

data class NextCheckInResult(
    val prompt: JSONObject?,
    val remainingToday: Int
)

class ApiClient(
    private val baseUrl: String = BuildConfig.API_BASE_URL.trimEnd('/')
) {
    private val client = OkHttpClient.Builder()
        .connectTimeout(15, TimeUnit.SECONDS)
        .readTimeout(20, TimeUnit.SECONDS)
        .build()

    private val json = "application/json; charset=utf-8".toMediaType()

    fun login(email: String, password: String): String {
        val body = JSONObject()
            .put("email", email)
            .put("password", password)
            .toString()
            .toRequestBody(json)
        val req = Request.Builder()
            .url("$baseUrl/api/login")
            .post(body)
            .build()
        client.newCall(req).execute().use { resp ->
            val payload = resp.body?.string().orEmpty()
            if (!resp.isSuccessful) {
                throw IllegalStateException("Login failed (${resp.code})")
            }
            return JSONObject(payload).getString("token")
        }
    }

    fun nextCheckIn(token: String): NextCheckInResult {
        val req = Request.Builder()
            .url("$baseUrl/api/check-ins/next")
            .header("Authorization", "Bearer $token")
            .header("Accept", "application/json")
            .get()
            .build()
        client.newCall(req).execute().use { resp ->
            val payload = resp.body?.string().orEmpty()
            if (!resp.isSuccessful) {
                throw IllegalStateException("Check-in fetch failed (${resp.code})")
            }
            val root = JSONObject(payload)
            val prompt = if (root.isNull("prompt")) null else root.getJSONObject("prompt")
            val remaining = root.optInt("remaining_today", prompt?.optInt("remaining_today", 0) ?: 0)
            return NextCheckInResult(prompt = prompt, remainingToday = remaining)
        }
    }

    fun submitCheckIn(
        token: String,
        medicationId: String,
        questionType: String,
        response: String,
        status: String
    ) {
        val body = JSONObject()
            .put("medication_id", medicationId)
            .put("question_type", questionType)
            .put("response", response)
            .put("status", status)
            .toString()
            .toRequestBody(json)
        val req = Request.Builder()
            .url("$baseUrl/api/check-ins")
            .header("Authorization", "Bearer $token")
            .header("Accept", "application/json")
            .post(body)
            .build()
        client.newCall(req).execute().use { resp ->
            if (!resp.isSuccessful) {
                throw IllegalStateException("Check-in submit failed (${resp.code})")
            }
        }
    }
}
