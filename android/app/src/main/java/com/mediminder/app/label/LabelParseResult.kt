package com.mediminder.app.label

/**
 * Structured fields extracted from a prescription label OCR pass.
 * Empty strings mean the field was not confidently found.
 */
data class LabelParseResult(
    val name: String = "",
    val dose: String = "",
    val schedule: String = "",
    val purpose: String = "",
    val refillDate: String = "",
    val rawText: String = "",
    val confidence: Double = 0.0
) {
    val hasName: Boolean get() = name.isNotBlank()
}
