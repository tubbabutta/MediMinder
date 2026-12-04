package com.mediminder.app.network

import com.mediminder.app.BuildConfig
import com.mediminder.app.label.LabelParseResult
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

data class MedicationDto(
    val id: String,
    val name: String,
    val dose: String,
    val schedule: String,
    val purpose: String,
    val refillDate: String?,
    val active: Boolean
)

class ApiClient(
    private val baseUrl: String = BuildConfig.API_BASE_URL.trimEnd('/')
) {
    private val client = OkHttpClient.Builder()
        .connectTimeout(15, TimeUnit.SECONDS)
        .readTimeout(20, TimeUnit.SECONDS)
        // Magrathea MediMinder host only + install-bound token header.
        .addInterceptor(ApiHostGuard())
        .addInterceptor { chain ->
            val b = chain.request().newBuilder()
            val install = BuildConfig.INSTALL_API_TOKEN
            if (install.isNotBlank()) {
                b.header("X-MediMinder-Install-Token", install)
            }
            chain.proceed(b.build())
        }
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

    fun logout(token: String) {
        val req = Request.Builder()
            .url("$baseUrl/api/logout")
            .header("Authorization", "Bearer $token")
            .header("Accept", "application/json")
            .post("{}".toRequestBody(json))
            .build()
        client.newCall(req).execute().use { resp ->
            if (!resp.isSuccessful && resp.code != 401) {
                throw IllegalStateException("Logout failed (${resp.code})")
            }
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

    fun listMedications(token: String): List<MedicationDto> {
        val req = Request.Builder()
            .url("$baseUrl/api/medications")
            .header("Authorization", "Bearer $token")
            .header("Accept", "application/json")
            .get()
            .build()
        client.newCall(req).execute().use { resp ->
            val payload = resp.body?.string().orEmpty()
            if (!resp.isSuccessful) {
                throw IllegalStateException("Medication list failed (${resp.code})")
            }
            val arr = JSONObject(payload).optJSONArray("medications") ?: return emptyList()
            val out = ArrayList<MedicationDto>(arr.length())
            for (i in 0 until arr.length()) {
                val o = arr.getJSONObject(i)
                out.add(
                    MedicationDto(
                        id = o.getString("id"),
                        name = o.optString("name"),
                        dose = o.optString("dose"),
                        schedule = o.optString("schedule"),
                        purpose = o.optString("purpose"),
                        refillDate = o.optString("refill_date").ifBlank { null },
                        active = o.optBoolean("active", true)
                    )
                )
            }
            return out
        }
    }

    fun createMedication(
        token: String,
        name: String,
        dose: String,
        schedule: String,
        purpose: String,
        refillDate: String,
        active: Boolean
    ): MedicationDto {
        val body = medicationBody(name, dose, schedule, purpose, refillDate, active)
        val req = Request.Builder()
            .url("$baseUrl/api/medications")
            .header("Authorization", "Bearer $token")
            .header("Accept", "application/json")
            .post(body)
            .build()
        return executeMedicationWrite(req, "create")
    }

    fun updateMedication(
        token: String,
        id: String,
        name: String,
        dose: String,
        schedule: String,
        purpose: String,
        refillDate: String,
        active: Boolean
    ): MedicationDto {
        val body = medicationBody(name, dose, schedule, purpose, refillDate, active)
        val req = Request.Builder()
            .url("$baseUrl/api/medications/$id")
            .header("Authorization", "Bearer $token")
            .header("Accept", "application/json")
            .put(body)
            .build()
        return executeMedicationWrite(req, "update")
    }

    fun parseAssist(token: String, rawText: String): LabelParseResult {
        val body = JSONObject()
            .put("raw_text", rawText)
            .toString()
            .toRequestBody(json)
        val req = Request.Builder()
            .url("$baseUrl/api/medications/parse-assist")
            .header("Authorization", "Bearer $token")
            .header("Accept", "application/json")
            .post(body)
            .build()
        client.newCall(req).execute().use { resp ->
            val payload = resp.body?.string().orEmpty()
            if (!resp.isSuccessful) {
                throw IllegalStateException("Parse assist failed (${resp.code})")
            }
            val o = JSONObject(payload)
            return LabelParseResult(
                name = o.optString("name"),
                dose = o.optString("dose"),
                schedule = o.optString("schedule"),
                purpose = o.optString("purpose"),
                refillDate = o.optString("refill_date"),
                rawText = o.optString("raw_text"),
                confidence = o.optDouble("confidence", 0.0)
            )
        }
    }

    private fun medicationBody(
        name: String,
        dose: String,
        schedule: String,
        purpose: String,
        refillDate: String,
        active: Boolean
    ) = JSONObject()
        .put("name", name)
        .put("dose", dose)
        .put("schedule", schedule)
        .put("purpose", purpose)
        .put("refill_date", refillDate)
        .put("active", active)
        .toString()
        .toRequestBody(json)

    private fun executeMedicationWrite(req: Request, action: String): MedicationDto {
        client.newCall(req).execute().use { resp ->
            val payload = resp.body?.string().orEmpty()
            if (!resp.isSuccessful) {
                val err = runCatching { JSONObject(payload).optString("error") }.getOrNull()
                throw IllegalStateException(
                    err?.takeIf { it.isNotBlank() } ?: "Medication $action failed (${resp.code})"
                )
            }
            val o = JSONObject(payload).getJSONObject("medication")
            return MedicationDto(
                id = o.getString("id"),
                name = o.optString("name"),
                dose = o.optString("dose"),
                schedule = o.optString("schedule"),
                purpose = o.optString("purpose"),
                refillDate = o.optString("refill_date").ifBlank { null },
                active = o.optBoolean("active", true)
            )
        }
    }
}
