package com.mediminder.app.ui

import android.content.Intent
import android.os.Bundle
import android.view.View
import androidx.appcompat.app.AppCompatActivity
import androidx.lifecycle.lifecycleScope
import com.mediminder.app.R
import com.mediminder.app.data.DebugSession
import com.mediminder.app.data.SessionStore
import com.mediminder.app.databinding.ActivityLoginBinding
import com.mediminder.app.network.ApiClient
import com.mediminder.app.notify.CheckInScheduler
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/**
 * Release (and any non-skip build) sign-in. Debug builds skip this screen
 * via [DebugSession] so testers land on check-in without email/password UI.
 */
class LoginActivity : AppCompatActivity() {
    private lateinit var binding: ActivityLoginBinding
    private val api = ApiClient()
    private lateinit var session: SessionStore

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        session = SessionStore(this)

        if (!session.token.isNullOrBlank() || DebugSession.enabled()) {
            goToCheckIn()
            return
        }

        binding = ActivityLoginBinding.inflate(layoutInflater)
        setContentView(binding.root)

        binding.signInButton.setOnClickListener {
            val email = binding.emailInput.text?.toString().orEmpty().trim()
            val password = binding.passwordInput.text?.toString().orEmpty()
            binding.loginStatus.visibility = View.GONE
            binding.signInButton.isEnabled = false
            lifecycleScope.launch {
                try {
                    val token = withContext(Dispatchers.IO) { api.login(email, password) }
                    session.token = token
                    CheckInScheduler.ensureScheduled(this@LoginActivity)
                    goToCheckIn()
                } catch (e: Exception) {
                    binding.loginStatus.visibility = View.VISIBLE
                    binding.loginStatus.text =
                        e.message ?: getString(R.string.error_connect)
                    binding.signInButton.isEnabled = true
                }
            }
        }
    }

    private fun goToCheckIn() {
        startActivity(Intent(this, CheckInActivity::class.java))
        finish()
    }
}
