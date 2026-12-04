package com.mediminder.app.ui

import android.content.Intent
import android.net.Uri
import android.os.Bundle
import android.view.View
import androidx.activity.result.contract.ActivityResultContracts
import androidx.appcompat.app.AppCompatActivity
import androidx.core.content.FileProvider
import androidx.lifecycle.lifecycleScope
import com.mediminder.app.R
import com.mediminder.app.data.SessionStore
import com.mediminder.app.databinding.ActivityLabelScanBinding
import com.mediminder.app.label.LabelOcr
import com.mediminder.app.label.LabelParseResult
import com.mediminder.app.label.LabelParser
import com.mediminder.app.network.ApiClient
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.io.File

/**
 * Capture or pick a prescription label photo, run on-device OCR + parse,
 * then open the confirm screen. Never saves a medication from this activity.
 */
class LabelScanActivity : AppCompatActivity() {
    private lateinit var binding: ActivityLabelScanBinding
    private val api = ApiClient()
    private lateinit var session: SessionStore
    private var captureUri: Uri? = null

    private val takePicture = registerForActivityResult(ActivityResultContracts.TakePicture()) { ok ->
        val uri = captureUri
        if (ok && uri != null) {
            processImage(uri)
        } else {
            setBusy(false, null)
        }
    }

    private val pickImage = registerForActivityResult(ActivityResultContracts.GetContent()) { uri ->
        if (uri != null) {
            processImage(uri)
        } else {
            setBusy(false, null)
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        session = SessionStore(this)
        if (session.token.isNullOrBlank()) {
            // Scan is only opened from an authenticated check-in hub.
            startActivity(Intent(this, CheckInActivity::class.java))
            finish()
            return
        }
        binding = ActivityLabelScanBinding.inflate(layoutInflater)
        setContentView(binding.root)

        binding.takePhotoButton.setOnClickListener { launchCamera() }
        binding.pickPhotoButton.setOnClickListener {
            setBusy(true, getString(R.string.label_reading))
            pickImage.launch("image/*")
        }
        binding.cancelButton.setOnClickListener { finish() }
    }

    private fun launchCamera() {
        try {
            val dir = File(cacheDir, "label_captures").apply { mkdirs() }
            val file = File(dir, "capture_${System.currentTimeMillis()}.jpg")
            val uri = FileProvider.getUriForFile(this, "$packageName.fileprovider", file)
            captureUri = uri
            setBusy(true, getString(R.string.label_reading))
            takePicture.launch(uri)
        } catch (e: Exception) {
            setBusy(false, e.message ?: getString(R.string.label_ocr_failed))
        }
    }

    private fun processImage(uri: Uri) {
        val token = session.token ?: return
        lifecycleScope.launch {
            try {
                setBusy(true, getString(R.string.label_reading))
                val raw = withContext(Dispatchers.IO) { LabelOcr.recognize(this@LabelScanActivity, uri) }
                if (raw.isBlank()) {
                    setBusy(false, getString(R.string.label_ocr_empty))
                    return@launch
                }
                var parsed = withContext(Dispatchers.Default) { LabelParser.parse(raw) }
                if (!parsed.hasName || parsed.confidence < 0.45) {
                    setBusy(true, getString(R.string.label_assist_hint))
                    parsed = withContext(Dispatchers.IO) {
                        try {
                            api.parseAssist(token, raw)
                        } catch (_: Exception) {
                            parsed
                        }
                    }.let { assist ->
                        mergePreferAssist(parsed, assist)
                    }
                }
                openConfirm(parsed)
            } catch (e: Exception) {
                setBusy(false, e.message ?: getString(R.string.label_ocr_failed))
            } finally {
                setBusy(false, null)
            }
        }
    }

    private fun mergePreferAssist(local: LabelParseResult, assist: LabelParseResult): LabelParseResult {
        fun pick(a: String, b: String) = a.ifBlank { b }
        return LabelParseResult(
            name = pick(assist.name, local.name),
            dose = pick(assist.dose, local.dose),
            schedule = pick(assist.schedule, local.schedule),
            purpose = pick(assist.purpose, local.purpose),
            refillDate = pick(assist.refillDate, local.refillDate),
            rawText = local.rawText.ifBlank { assist.rawText },
            confidence = maxOf(local.confidence, assist.confidence)
        )
    }

    private fun openConfirm(parsed: LabelParseResult) {
        startActivity(
            Intent(this, ConfirmLabelActivity::class.java).apply {
                putExtra(ConfirmLabelActivity.EXTRA_NAME, parsed.name)
                putExtra(ConfirmLabelActivity.EXTRA_DOSE, parsed.dose)
                putExtra(ConfirmLabelActivity.EXTRA_SCHEDULE, parsed.schedule)
                putExtra(ConfirmLabelActivity.EXTRA_PURPOSE, parsed.purpose)
                putExtra(ConfirmLabelActivity.EXTRA_REFILL, parsed.refillDate)
                putExtra(ConfirmLabelActivity.EXTRA_RAW, parsed.rawText)
            }
        )
    }

    private fun setBusy(busy: Boolean, message: String?) {
        binding.progress.visibility = if (busy) View.VISIBLE else View.GONE
        binding.takePhotoButton.isEnabled = !busy
        binding.pickPhotoButton.isEnabled = !busy
        if (message.isNullOrBlank()) {
            if (!busy) binding.statusText.visibility = View.GONE
        } else {
            binding.statusText.visibility = View.VISIBLE
            binding.statusText.text = message
        }
    }
}
