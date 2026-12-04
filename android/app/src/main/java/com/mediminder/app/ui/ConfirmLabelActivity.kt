package com.mediminder.app.ui

import android.content.Intent
import android.os.Bundle
import android.view.View
import android.widget.Toast
import androidx.appcompat.app.AppCompatActivity
import androidx.lifecycle.lifecycleScope
import com.mediminder.app.R
import com.mediminder.app.data.SessionStore
import com.mediminder.app.databinding.ActivityConfirmLabelBinding
import com.mediminder.app.network.ApiClient
import com.mediminder.app.network.MedicationDto
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.util.Locale

/**
 * Editable confirmation of OCR-parsed label fields.
 * Saves only when the user taps create/update; never auto-saves.
 */
class ConfirmLabelActivity : AppCompatActivity() {
    private lateinit var binding: ActivityConfirmLabelBinding
    private val api = ApiClient()
    private lateinit var session: SessionStore
    private var matched: MedicationDto? = null

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        session = SessionStore(this)
        if (session.token.isNullOrBlank()) {
            startActivity(Intent(this, LoginActivity::class.java))
            finish()
            return
        }
        binding = ActivityConfirmLabelBinding.inflate(layoutInflater)
        setContentView(binding.root)

        binding.nameInput.setText(intent.getStringExtra(EXTRA_NAME).orEmpty())
        binding.doseInput.setText(intent.getStringExtra(EXTRA_DOSE).orEmpty())
        binding.scheduleInput.setText(intent.getStringExtra(EXTRA_SCHEDULE).orEmpty())
        binding.purposeInput.setText(intent.getStringExtra(EXTRA_PURPOSE).orEmpty())
        binding.refillInput.setText(intent.getStringExtra(EXTRA_REFILL).orEmpty())
        val raw = intent.getStringExtra(EXTRA_RAW).orEmpty()
        if (raw.isNotBlank()) {
            binding.rawTextPreview.text = getString(R.string.label_raw_preview, raw.take(400))
        } else {
            binding.rawTextPreview.visibility = View.GONE
        }

        binding.saveButton.setOnClickListener { saveConfirmed() }
        binding.retakeButton.setOnClickListener {
            startActivity(Intent(this, LabelScanActivity::class.java))
            finish()
        }
        binding.cancelButton.setOnClickListener { finish() }

        binding.nameInput.setOnFocusChangeListener { _, hasFocus ->
            if (!hasFocus) refreshMatch()
        }
        refreshMatch()
    }

    private fun refreshMatch() {
        val token = session.token ?: return
        val typed = binding.nameInput.text?.toString().orEmpty().trim()
        if (typed.length < 3) {
            matched = null
            binding.matchHint.visibility = View.GONE
            binding.saveButton.setText(R.string.label_save_create)
            return
        }
        lifecycleScope.launch {
            try {
                val meds = withContext(Dispatchers.IO) { api.listMedications(token) }
                matched = meds.firstOrNull {
                    it.name.equals(typed, ignoreCase = true) ||
                        normalize(it.name) == normalize(typed)
                }
                if (matched != null) {
                    binding.matchHint.visibility = View.VISIBLE
                    binding.matchHint.text = getString(R.string.label_match_existing, matched!!.name)
                    binding.saveButton.setText(R.string.label_save_update)
                    if (binding.doseInput.text.isNullOrBlank()) {
                        binding.doseInput.setText(matched!!.dose)
                    }
                    if (binding.scheduleInput.text.isNullOrBlank()) {
                        binding.scheduleInput.setText(matched!!.schedule)
                    }
                    if (binding.purposeInput.text.isNullOrBlank()) {
                        binding.purposeInput.setText(matched!!.purpose)
                    }
                } else {
                    binding.matchHint.visibility = View.GONE
                    binding.saveButton.setText(R.string.label_save_create)
                }
            } catch (_: Exception) {
                // Matching is optional; create still works.
                matched = null
                binding.saveButton.setText(R.string.label_save_create)
            }
        }
    }

    private fun saveConfirmed() {
        val token = session.token ?: return
        val name = binding.nameInput.text?.toString().orEmpty().trim()
        if (name.isEmpty()) {
            Toast.makeText(this, R.string.label_name_required, Toast.LENGTH_SHORT).show()
            return
        }
        val dose = binding.doseInput.text?.toString().orEmpty().trim()
        val schedule = binding.scheduleInput.text?.toString().orEmpty().trim()
        val purpose = binding.purposeInput.text?.toString().orEmpty().trim()
        val refill = binding.refillInput.text?.toString().orEmpty().trim()
        if (refill.isNotEmpty() && !refill.matches(Regex("""\d{4}-\d{2}-\d{2}"""))) {
            Toast.makeText(this, R.string.label_refill_format, Toast.LENGTH_SHORT).show()
            return
        }
        binding.saveButton.isEnabled = false
        lifecycleScope.launch {
            try {
                withContext(Dispatchers.IO) {
                    val existing = matched
                    if (existing != null) {
                        api.updateMedication(
                            token = token,
                            id = existing.id,
                            name = name,
                            dose = dose,
                            schedule = schedule,
                            purpose = purpose,
                            refillDate = refill,
                            active = existing.active
                        )
                    } else {
                        api.createMedication(
                            token = token,
                            name = name,
                            dose = dose,
                            schedule = schedule,
                            purpose = purpose,
                            refillDate = refill,
                            active = true
                        )
                    }
                }
                Toast.makeText(this@ConfirmLabelActivity, R.string.label_saved, Toast.LENGTH_SHORT).show()
                finish()
            } catch (e: Exception) {
                binding.saveButton.isEnabled = true
                Toast.makeText(
                    this@ConfirmLabelActivity,
                    e.message ?: getString(R.string.label_save_failed),
                    Toast.LENGTH_LONG
                ).show()
            }
        }
    }

    private fun normalize(value: String): String =
        value.lowercase(Locale.US).replace(Regex("""[^a-z0-9]+"""), "")

    companion object {
        const val EXTRA_NAME = "name"
        const val EXTRA_DOSE = "dose"
        const val EXTRA_SCHEDULE = "schedule"
        const val EXTRA_PURPOSE = "purpose"
        const val EXTRA_REFILL = "refill"
        const val EXTRA_RAW = "raw"
    }
}
