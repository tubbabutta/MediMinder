package com.mediminder.app.ui

import android.Manifest
import android.content.pm.PackageManager
import android.os.Build
import android.os.Bundle
import android.view.View
import android.widget.Toast
import androidx.activity.result.contract.ActivityResultContracts
import androidx.appcompat.app.AppCompatActivity
import androidx.core.content.ContextCompat
import androidx.lifecycle.lifecycleScope
import com.mediminder.app.BuildConfig
import com.mediminder.app.R
import com.mediminder.app.data.SessionStore
import com.mediminder.app.databinding.ActivityCheckInBinding
import com.mediminder.app.network.ApiClient
import com.mediminder.app.notify.CheckInScheduler
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.json.JSONObject

/**
 * Patient Pixel check-in: one gentle single-question prompt at a time.
 * Supports answer, snooze, and skip. Monthly rotation is enforced server-side.
 */
class CheckInActivity : AppCompatActivity() {
    private lateinit var binding: ActivityCheckInBinding
    private val api = ApiClient()
    private lateinit var session: SessionStore
    private var prompt: JSONObject? = null
    private var remainingToday: Int = 0

    private val notificationPermission = registerForActivityResult(
        ActivityResultContracts.RequestPermission()
    ) { /* optional; app still works without posting notifications */ }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        session = SessionStore(this)
        if (session.token.isNullOrBlank()) {
            startActivity(android.content.Intent(this, LoginActivity::class.java))
            finish()
            return
        }

        binding = ActivityCheckInBinding.inflate(layoutInflater)
        setContentView(binding.root)

        CheckInScheduler.ensureScheduled(this)
        maybeRequestNotificationPermission()

        binding.submitButton.setOnClickListener {
            submit("answered", binding.answerInput.text?.toString().orEmpty())
        }
        binding.yesButton.setOnClickListener { submit("answered", "yes") }
        binding.noButton.setOnClickListener { submit("answered", "no") }
        binding.snoozeButton.setOnClickListener { submit("snoozed", "") }
        binding.skipButton.setOnClickListener { submit("skipped", "") }
        binding.refreshButton.setOnClickListener { loadPrompt() }
        binding.scanLabelButton.setOnClickListener {
            startActivity(android.content.Intent(this, LabelScanActivity::class.java))
        }

        if (BuildConfig.DEBUG) {
            binding.testReminderButton.visibility = View.VISIBLE
            binding.testReminderButton.setOnClickListener {
                CheckInScheduler.fireNow(this)
                Toast.makeText(this, R.string.test_reminder_sent, Toast.LENGTH_SHORT).show()
            }
        }

        loadPrompt()
    }

    private fun maybeRequestNotificationPermission() {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) return
        val granted = ContextCompat.checkSelfPermission(
            this,
            Manifest.permission.POST_NOTIFICATIONS
        ) == PackageManager.PERMISSION_GRANTED
        if (!granted) {
            notificationPermission.launch(Manifest.permission.POST_NOTIFICATIONS)
        }
    }

    private fun loadPrompt() {
        val token = session.token ?: return
        lifecycleScope.launch {
            try {
                val result = withContext(Dispatchers.IO) { api.nextCheckIn(token) }
                prompt = result.prompt
                remainingToday = result.remainingToday
                renderPrompt(result.prompt)
            } catch (e: Exception) {
                Toast.makeText(
                    this@CheckInActivity,
                    e.message ?: getString(R.string.error_load_check_in),
                    Toast.LENGTH_LONG
                ).show()
            }
        }
    }

    private fun renderPrompt(next: JSONObject?) {
        if (next == null) {
            binding.promptText.text = getString(R.string.caught_up)
            binding.statusText.text = getString(R.string.check_in_reassurance)
            binding.yesNoRow.visibility = View.GONE
            binding.answerLayout.visibility = View.GONE
            binding.submitButton.visibility = View.GONE
            binding.snoozeButton.isEnabled = false
            binding.skipButton.isEnabled = false
            return
        }

        binding.snoozeButton.isEnabled = true
        binding.skipButton.isEnabled = true
        binding.promptText.text = next.getString("prompt")
        val left = next.optInt("remaining_today", remainingToday)
        remainingToday = left
        binding.statusText.text = getString(R.string.remaining_today, left.coerceAtLeast(1))

        val questionType = next.optString("question_type")
        if (questionType == "still_taking") {
            binding.yesNoRow.visibility = View.VISIBLE
            binding.answerLayout.visibility = View.GONE
            binding.submitButton.visibility = View.GONE
        } else {
            binding.yesNoRow.visibility = View.GONE
            binding.answerLayout.visibility = View.VISIBLE
            binding.submitButton.visibility = View.VISIBLE
            binding.answerInput.setText(next.optString("current_value"))
            binding.answerInput.hint = when (questionType) {
                "when" -> getString(R.string.hint_when)
                "how_much" -> getString(R.string.hint_how_much)
                else -> getString(R.string.answer_hint)
            }
        }
    }

    private fun submit(status: String, response: String) {
        val token = session.token ?: return
        val current = prompt ?: return
        if (status == "answered" &&
            current.optString("question_type") != "still_taking" &&
            response.isBlank()
        ) {
            Toast.makeText(this, R.string.answer_required, Toast.LENGTH_SHORT).show()
            return
        }
        lifecycleScope.launch {
            try {
                withContext(Dispatchers.IO) {
                    api.submitCheckIn(
                        token = token,
                        medicationId = current.getString("medication_id"),
                        questionType = current.getString("question_type"),
                        response = response,
                        status = status
                    )
                }
                val message = when (status) {
                    "snoozed" -> getString(R.string.saved_snooze)
                    "skipped" -> getString(R.string.saved_skip)
                    else -> getString(R.string.saved_answer)
                }
                Toast.makeText(this@CheckInActivity, message, Toast.LENGTH_SHORT).show()
                loadPrompt()
            } catch (e: Exception) {
                Toast.makeText(
                    this@CheckInActivity,
                    e.message ?: getString(R.string.error_save_check_in),
                    Toast.LENGTH_LONG
                ).show()
            }
        }
    }

    companion object {
        const val EXTRA_FROM_NOTIFICATION = "from_notification"
        const val EXTRA_SLOT = "slot"
    }
}
