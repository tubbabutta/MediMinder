package com.mediminder.app.ui

import android.content.Intent
import android.os.Bundle
import android.widget.Toast
import androidx.appcompat.app.AppCompatActivity
import androidx.lifecycle.lifecycleScope
import com.mediminder.app.data.SessionStore
import com.mediminder.app.databinding.ActivityLoginBinding
import com.mediminder.app.network.ApiClient
import com.mediminder.app.notify.CheckInScheduler
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

class LoginActivity : AppCompatActivity() {
    private lateinit var binding: ActivityLoginBinding
    private val api = ApiClient()
    private lateinit var session: SessionStore

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        session = SessionStore(this)
        if (!session.token.isNullOrBlank()) {
            goToCheckIn()
            return
        }
        binding = ActivityLoginBinding.inflate(layoutInflater)
        setContentView(binding.root)

        binding.signInButton.setOnClickListener {
            val email = binding.emailInput.text?.toString().orEmpty().trim()
            val password = binding.passwordInput.text?.toString().orEmpty()
            lifecycleScope.launch {
                try {
                    val token = withContext(Dispatchers.IO) { api.login(email, password) }
                    session.token = token
                    CheckInScheduler.ensureScheduled(this@LoginActivity)
                    goToCheckIn()
                } catch (e: Exception) {
                    Toast.makeText(this@LoginActivity, e.message ?: "Login failed", Toast.LENGTH_LONG).show()
                }
            }
        }
    }

    private fun goToCheckIn() {
        startActivity(Intent(this, CheckInActivity::class.java))
        finish()
    }
}
