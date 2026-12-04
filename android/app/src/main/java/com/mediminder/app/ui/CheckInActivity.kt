package com.mediminder.app.ui

import android.os.Bundle
import android.view.View
import android.widget.Toast
import androidx.appcompat.app.AppCompatActivity
import androidx.lifecycle.lifecycleScope
import com.mediminder.app.data.SessionStore
import com.mediminder.app.databinding.ActivityCheckInBinding
import com.mediminder.app.network.ApiClient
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

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        session = SessionStore(this)
        binding = ActivityCheckInBinding.inflate(layoutInflater)
        setContentView(binding.root)

        binding.submitButton.setOnClickListener { submit("answered", binding.answerInput.text?.toString().orEmpty()) }
        binding.snoozeButton.setOnClickListener { submit("snoozed", "") }
        binding.skipButton.setOnClickListener { submit("skipped", "") }
        binding.refreshButton.setOnClickListener { loadPrompt() }

        loadPrompt()
    }

    private fun loadPrompt() {
        val token = session.token ?: return
        lifecycleScope.launch {
            try {
                val next = withContext(Dispatchers.IO) { api.nextCheckIn(token) }
                prompt = next
                if (next == null) {
                    binding.promptText.text = "Nothing needed right now. You are caught up."
                    binding.answerInput.visibility = View.GONE
                    binding.submitButton.isEnabled = false
                } else {
                    binding.promptText.text = next.getString("prompt")
                    binding.answerInput.setText(next.optString("current_value"))
                    binding.answerInput.visibility = View.VISIBLE
                    binding.submitButton.isEnabled = true
                }
            } catch (e: Exception) {
                Toast.makeText(this@CheckInActivity, e.message ?: "Could not load check-in", Toast.LENGTH_LONG).show()
            }
        }
    }

    private fun submit(status: String, response: String) {
        val token = session.token ?: return
        val current = prompt ?: return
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
                Toast.makeText(this@CheckInActivity, "Saved", Toast.LENGTH_SHORT).show()
                loadPrompt()
            } catch (e: Exception) {
                Toast.makeText(this@CheckInActivity, e.message ?: "Could not save", Toast.LENGTH_LONG).show()
            }
        }
    }
}
