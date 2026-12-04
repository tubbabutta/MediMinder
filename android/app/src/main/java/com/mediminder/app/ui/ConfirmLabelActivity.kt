package com.mediminder.app.ui

import android.app.DatePickerDialog
import android.content.Intent
import android.os.Bundle
import android.view.View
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
import java.util.Calendar
import java.util.Locale

/**
 * Editable confirmation of OCR-parsed label fields.
 * Saves only when the user taps Save; never auto-saves.
 */
class ConfirmLabelActivity : AppCompatActivity() {
    private lateinit var binding: ActivityConfirmLabelBinding
    private val api = ApiClient()
    private lateinit var session: SessionStore
    private var matched: MedicationDto? = null
    private var rawText: String = ""
    private var showingRaw = false

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        session = SessionStore(this)
        if (session.token.isNullOrBlank()) {
            startActivity(Intent(this, CheckInActivity::class.java))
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
        rawText = intent.getStringExtra(EXTRA_RAW).orEmpty()
        if (rawText.isNotBlank()) {
            binding.toggleRawButton.visibility = View.VISIBLE
            binding.rawTextPreview.text = getString(R.string.label_raw_preview, rawText.take(400))
            binding.toggleRawButton.setOnClickListener { toggleRaw() }
        }

        binding.refillInput.setOnClickListener { showDatePicker() }
        binding.saveButton.setOnClickListener { saveConfirmed() }
        binding.retakeButton.setOnClickListener {
            startActivity(Intent(this, LabelScanActivity::class.java))
            finish()
        }

        binding.nameInput.setOnFocusChangeListener { _, hasFocus ->
            if (!hasFocus) refreshMatch()
        }
        refreshMatch()
    }

    private fun toggleRaw() {
        showingRaw = !showingRaw
        binding.rawTextPreview.visibility = if (showingRaw) View.VISIBLE else View.GONE
        binding.toggleRawButton.setText(
            if (showingRaw) R.string.label_hide_ocr else R.string.label_show_ocr
        )
    }

    private fun showDatePicker() {
        val cal = Calendar.getInstance()
        val current = binding.refillInput.text?.toString().orEmpty()
        if (current.matches(Regex("""\d{4}-\d{2}-\d{2}"""))) {
            val parts = current.split("-")
            cal.set(parts[0].toInt(), parts[1].toInt() - 1, parts[2].toInt())
        }
        DatePickerDialog(
            this,
            { _, year, month, day ->
                binding.refillInput.setText(
                    String.format(Locale.US, "%04d-%02d-%02d", year, month + 1, day)
                )
            },
            cal.get(Calendar.YEAR),
            cal.get(Calendar.MONTH),
            cal.get(Calendar.DAY_OF_MONTH)
        ).show()
    }

    private fun refreshMatch() {
        val typed = binding.nameInput.text?.toString().orEmpty().trim()
        if (typed.length < 3) {
            matched = null
            binding.matchHint.visibility = View.VISIBLE
            binding.matchHint.text = getString(R.string.label_will_create)
            return
        }
        lifecycleScope.launch {
            try {
                val token = session.token ?: return@launch
                val meds = withContext(Dispatchers.IO) { api.listMedications(token) }
                matched = meds.firstOrNull {
                    it.name.equals(typed, ignoreCase = true) ||
                        normalize(it.name) == normalize(typed)
                }
                binding.matchHint.visibility = View.VISIBLE
                if (matched != null) {
                    binding.matchHint.text = getString(R.string.label_will_update, matched!!.name)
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
                    binding.matchHint.text = getString(R.string.label_will_create)
                }
            } catch (_: Exception) {
                matched = null
                binding.matchHint.visibility = View.VISIBLE
                binding.matchHint.text = getString(R.string.label_will_create)
            }
        }
    }

    private fun saveConfirmed() {
        val name = binding.nameInput.text?.toString().orEmpty().trim()
        if (name.isEmpty()) {
            showFormStatus(getString(R.string.label_name_required))
            return
        }
        val dose = binding.doseInput.text?.toString().orEmpty().trim()
        val schedule = binding.scheduleInput.text?.toString().orEmpty().trim()
        val purpose = binding.purposeInput.text?.toString().orEmpty().trim()
        val refill = binding.refillInput.text?.toString().orEmpty().trim()
        if (refill.isNotEmpty() && !refill.matches(Regex("""\d{4}-\d{2}-\d{2}"""))) {
            showFormStatus(getString(R.string.label_refill_format))
            return
        }
        binding.saveButton.isEnabled = false
        lifecycleScope.launch {
            try {
                val token = session.token
                if (token.isNullOrBlank()) {
                    showFormStatus(getString(R.string.error_connect))
                    binding.saveButton.isEnabled = true
                    return@launch
                }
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
                showFormStatus(getString(R.string.label_saved))
                finish()
            } catch (e: Exception) {
                binding.saveButton.isEnabled = true
                showFormStatus(e.message ?: getString(R.string.label_save_failed))
            }
        }
    }

    private fun showFormStatus(message: String) {
        binding.formStatus.visibility = View.VISIBLE
        binding.formStatus.text = message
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
