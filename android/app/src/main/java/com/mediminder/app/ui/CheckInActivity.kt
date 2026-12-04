package com.mediminder.app.ui

import android.Manifest
import android.content.Intent
import android.content.pm.PackageManager
import android.os.Build
import android.os.Bundle
import android.view.View
import androidx.activity.result.contract.ActivityResultContracts
import androidx.appcompat.app.AppCompatActivity
import androidx.core.content.ContextCompat
import androidx.lifecycle.lifecycleScope
import com.mediminder.app.BuildConfig
import com.mediminder.app.R
import com.mediminder.app.data.DebugSession
import com.mediminder.app.data.SessionStore
import com.mediminder.app.databinding.ActivityCheckInBinding
import com.mediminder.app.network.ApiClient
import com.mediminder.app.notify.CheckInScheduler
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.json.JSONObject

/**
 * Patient check-in: one single-question prompt at a time.
 * Label scan and sign-out live only in the caught-up hub.
 * Debug builds open here with a silent bootstrap session (no login form).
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
        binding = ActivityCheckInBinding.inflate(layoutInflater)
        setContentView(binding.root)

        CheckInScheduler.ensureScheduled(this)
        maybeRequestNotificationPermission()

        binding.submitButton.setOnClickListener {
            submit("answered", binding.answerInput.text?.toString().orEmpty())
        }
        binding.yesButton.setOnClickListener { submit("answered", "yes") }
        binding.noButton.setOnClickListener { submit("answered", "no") }
        binding.notNowButton.setOnClickListener { submit("snoozed", "") }
        binding.refreshButton.setOnClickListener { loadPrompt() }
        binding.scanLabelButton.setOnClickListener {
            startActivity(Intent(this, LabelScanActivity::class.java))
        }
        binding.signOutButton.setOnClickListener { signOut() }

        if (BuildConfig.DEBUG) {
            binding.testReminderButton.visibility = View.VISIBLE
            binding.testReminderButton.setOnClickListener {
                CheckInScheduler.fireNow(this)
                binding.statusText.text = getString(R.string.test_reminder_sent)
            }
        }

        ensureSessionThenLoad()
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

    private fun ensureSessionThenLoad() {
        if (!session.token.isNullOrBlank()) {
            loadPrompt()
            return
        }
        if (!DebugSession.enabled()) {
            startActivity(Intent(this, LoginActivity::class.java))
            finish()
            return
        }
        setConnecting(true)
        lifecycleScope.launch {
            try {
                withContext(Dispatchers.IO) { DebugSession.ensureToken(session, api) }
                setConnecting(false)
                loadPrompt()
            } catch (e: Exception) {
                setConnecting(false)
                showConnectError(e.message)
            }
        }
    }

    private fun setConnecting(busy: Boolean) {
        binding.connectingProgress.visibility = if (busy) View.VISIBLE else View.GONE
        if (busy) {
            binding.screenTitle.text = getString(R.string.app_name)
            binding.promptText.text = ""
            binding.statusText.text = getString(R.string.connecting)
            binding.yesNoRow.visibility = View.GONE
            binding.answerLayout.visibility = View.GONE
            binding.submitButton.visibility = View.GONE
            binding.notNowButton.visibility = View.GONE
            binding.caughtUpActions.visibility = View.GONE
        }
    }

    private fun showConnectError(detail: String?) {
        binding.screenTitle.text = getString(R.string.app_name)
        binding.promptText.text = getString(R.string.error_connect)
        binding.statusText.text = detail?.takeIf { it.isNotBlank() }
            ?: getString(R.string.error_connect)
        binding.notNowButton.visibility = View.GONE
        binding.caughtUpActions.visibility = View.VISIBLE
        binding.scanLabelButton.visibility = View.GONE
        binding.signOutButton.visibility = View.GONE
        binding.testReminderButton.visibility = View.GONE
        binding.refreshButton.visibility = View.VISIBLE
        binding.refreshButton.text = getString(R.string.reconnect)
        binding.refreshButton.setOnClickListener {
            binding.refreshButton.text = getString(R.string.refresh)
            binding.scanLabelButton.visibility = View.VISIBLE
            binding.signOutButton.visibility = View.VISIBLE
            if (BuildConfig.DEBUG) {
                binding.testReminderButton.visibility = View.VISIBLE
            }
            ensureSessionThenLoad()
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
                binding.statusText.text =
                    e.message ?: getString(R.string.error_load_check_in)
            }
        }
    }

    private fun renderPrompt(next: JSONObject?) {
        binding.refreshButton.setOnClickListener { loadPrompt() }
        binding.refreshButton.text = getString(R.string.refresh)
        binding.scanLabelButton.visibility = View.VISIBLE
        binding.signOutButton.visibility = View.VISIBLE
        if (BuildConfig.DEBUG) {
            binding.testReminderButton.visibility = View.VISIBLE
        }

        if (next == null) {
            binding.screenTitle.text = getString(R.string.check_in_hub_title)
            binding.promptText.text = getString(R.string.caught_up)
            binding.statusText.text = getString(R.string.check_in_reassurance)
            binding.yesNoRow.visibility = View.GONE
            binding.answerLayout.visibility = View.GONE
            binding.submitButton.visibility = View.GONE
            binding.notNowButton.visibility = View.GONE
            binding.caughtUpActions.visibility = View.VISIBLE
            return
        }

        binding.screenTitle.text = getString(R.string.check_in_title)
        binding.caughtUpActions.visibility = View.GONE
        binding.notNowButton.visibility = View.VISIBLE
        binding.notNowButton.isEnabled = true
        binding.promptText.text = next.getString("prompt")
        val left = next.optInt("remaining_today", remainingToday)
        remainingToday = left
        binding.statusText.text = getString(R.string.one_question_now)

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
            binding.statusText.text = getString(R.string.answer_required)
            return
        }
        binding.notNowButton.isEnabled = false
        binding.yesButton.isEnabled = false
        binding.noButton.isEnabled = false
        binding.submitButton.isEnabled = false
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
                    else -> getString(R.string.saved_answer)
                }
                binding.statusText.text = message
                loadPrompt()
            } catch (e: Exception) {
                binding.statusText.text =
                    e.message ?: getString(R.string.error_save_check_in)
            } finally {
                binding.notNowButton.isEnabled = true
                binding.yesButton.isEnabled = true
                binding.noButton.isEnabled = true
                binding.submitButton.isEnabled = true
            }
        }
    }

    private fun signOut() {
        val token = session.token
        lifecycleScope.launch {
            try {
                if (!token.isNullOrBlank()) {
                    withContext(Dispatchers.IO) { api.logout(token) }
                }
            } catch (_: Exception) {
                // Always clear local session even if revoke fails.
            } finally {
                session.clear()
                if (DebugSession.enabled()) {
                    // Stay on check-in with a reconnect affordance; no credential form.
                    showConnectError(getString(R.string.signed_out_debug))
                } else {
                    startActivity(Intent(this@CheckInActivity, LoginActivity::class.java))
                    finish()
                }
            }
        }
    }

    companion object {
        const val EXTRA_FROM_NOTIFICATION = "from_notification"
        const val EXTRA_SLOT = "slot"
    }
}
