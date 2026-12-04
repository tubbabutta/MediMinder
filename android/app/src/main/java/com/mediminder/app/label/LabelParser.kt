package com.mediminder.app.label

import java.util.Locale
import kotlin.math.min

/**
 * On-device heuristic extractor for common US Rx label fields.
 * Prefer ML Kit OCR text as input; optional server assist can refine weak results.
 */
object LabelParser {
    private val noiseLine = Regex(
        """^(?:.*\b(?:pharmacy|pharmacist|drugstore)\b.*|(?:rx\s*#|rx\b|ndc|dea|store|phone|tel|fax|qty|quantity|filled|dispense|prescriber|dr\.|doctor|address|http|www\.|patient|dob|birth|insurance|copay|member|bin\b|pcn\b|group\b|cardholder).*)$""",
        RegexOption.IGNORE_CASE
    )
    private val doseRe = Regex(
        """\b(\d+(?:\.\d+)?\s*(?:mg|mcg|µg|ug|g|ml|units?|iu)\b(?:\s*/\s*(?:ml|tablet|tab|capsule|cap))?|\d+\s*(?:tablet|tab|capsule|cap|puff|drop)s?\b)""",
        RegexOption.IGNORE_CASE
    )
    private val takeDose = Regex(
        """\btake\s+(\d+(?:\.\d+)?)\s*(tablet|tab|capsule|cap|puff|drop|ml|mg)?s?\b""",
        RegexOption.IGNORE_CASE
    )
    private val scheduleRe = Regex(
        """\b((?:once|twice|three times|1|2|3)\s*(?:daily|a day|per day)|every\s+\d+\s*(?:hours?|hrs?|days?)|q\d+h|bid|tid|qid|qd|prn|as needed|with (?:food|meals?|breakfast|dinner|lunch)|at bedtime|morning|evening|nightly)\b""",
        RegexOption.IGNORE_CASE
    )
    private val sigLine = Regex("""^\s*(?:sig[:\s]+|take\s+.+)$""", RegexOption.IGNORE_CASE)
    private val purposeRe = Regex("""\b(?:for|to treat|used for|indication)[:\s]+(.+)$""", RegexOption.IGNORE_CASE)
    private val refillDateRe = Regex(
        """\b(?:refill(?:\s+(?:by|before|until))?|discard(?:\s+after)?|exp(?:iry|ires)?|use by)[:\s]*(\d{1,2}[/-]\d{1,2}[/-]\d{2,4}|\d{4}-\d{2}-\d{2})\b""",
        RegexOption.IGNORE_CASE
    )
    private val anyDateRe = Regex("""\b(\d{1,2}[/-]\d{1,2}[/-]\d{2,4}|\d{4}-\d{2}-\d{2})\b""")
    private val drugHint = Regex(
        """\b(tablet|capsule|solution|suspension|cream|ointment|inhaler|patch|injection|oral)\b""",
        RegexOption.IGNORE_CASE
    )

    fun parse(raw: String): LabelParseResult {
        val lines = raw
            .replace("\r\n", "\n")
            .replace('\r', '\n')
            .split('\n')
            .map { it.trim().replace(Regex("""\s+"""), " ") }
            .filter { it.isNotEmpty() }

        val clean = lines.filterNot { noiseLine.containsMatchIn(it) }.ifEmpty { lines }
        val joined = clean.joinToString("\n")

        var dose = clean.firstNotNullOfOrNull { doseRe.find(it)?.value?.trim() }.orEmpty()
        if (dose.isEmpty()) {
            takeDose.find(joined)?.let { m ->
                dose = m.groupValues.drop(1).joinToString(" ").trim()
            }
        }
        val schedule = extractSchedule(clean)
        val purpose = clean.firstNotNullOfOrNull { purposeRe.find(it)?.groupValues?.getOrNull(1)?.trim() }.orEmpty()
        val refillDate = normalizeDate(refillDateRe.find(joined)?.groupValues?.getOrNull(1).orEmpty())
        val draft = LabelParseResult(dose = dose, schedule = schedule, purpose = purpose, refillDate = refillDate)
        val name = extractName(clean, draft)
        val result = draft.copy(name = name, rawText = raw.trim())
        return result.copy(confidence = score(result))
    }

    private fun extractSchedule(lines: List<String>): String {
        val joined = lines.joinToString("\n")
        val hit = scheduleRe.find(joined)?.value?.trim().orEmpty()
        if (hit.isNotEmpty()) {
            lines.firstOrNull { sigLine.containsMatchIn(it) && scheduleRe.containsMatchIn(it) }?.let {
                return it.trim()
            }
            return hit
        }
        return lines.firstOrNull { sigLine.containsMatchIn(it) }?.trim().orEmpty()
    }

    private fun extractName(lines: List<String>, partial: LabelParseResult): String {
        val ranked = lines.mapNotNull { line ->
            val lower = line.lowercase(Locale.US)
            when {
                lower.startsWith("take ") || lower.startsWith("sig") || lower.startsWith("for ") -> null
                doseRe.containsMatchIn(line) && !drugHint.containsMatchIn(line) && line.split(' ').size <= 3 -> null
                anyDateRe.containsMatchIn(line) && !drugHint.containsMatchIn(line) -> null
                !looksLikeDrugName(line) -> null
                else -> line
            }
        }.sortedByDescending { nameScore(it) }

        for (line in ranked) {
            val name = stripTrailingDose(line)
            if (name.length >= 3) return name
        }
        for (line in lines) {
            if (line == partial.dose || line == partial.schedule) continue
            val lower = line.lowercase(Locale.US)
            if (lower.startsWith("for ") || lower.startsWith("take ")) continue
            if (scheduleRe.containsMatchIn(line) && line.split(' ').size <= 4) continue
            if (looksLikeDrugName(line) || (line.length >= 4 && line.any { it.isLetter() })) {
                val name = stripTrailingDose(line)
                if (name.length >= 3) return name
            }
        }
        return ""
    }

    private fun nameScore(line: String): Int {
        var score = 0
        if (drugHint.containsMatchIn(line)) score += 3
        if (doseRe.containsMatchIn(line)) score += 2
        val letters = line.count { it.isLetter() }
        val upper = line.count { it.isLetter() && it.isUpperCase() }
        if (letters > 0 && upper.toDouble() / letters >= 0.7) score += 1
        return score
    }

    private fun stripTrailingDose(line: String): String {
        val m = doseRe.find(line)
        val name = if (m != null && m.range.first > 0) {
            line.substring(0, m.range.first)
        } else {
            line
        }
        return name.trim().trim('-', ':', '|')
    }

    private fun looksLikeDrugName(line: String): Boolean {
        val letters = line.count { it.isLetter() }
        if (letters < 3) return false
        if (drugHint.containsMatchIn(line)) return true
        val upper = line.count { it.isLetter() && it.isUpperCase() }
        if (upper >= 3 && upper.toDouble() / letters >= 0.7) return true
        val words = line.split(' ')
        return words.size in 1..5 && !line.lowercase(Locale.US).contains("take ") && letters >= 4
    }

    private fun normalizeDate(raw: String): String {
        if (raw.isBlank()) return ""
        val parts = raw.split('/', '-')
        return try {
            when {
                raw.matches(Regex("""\d{4}-\d{2}-\d{2}""")) -> raw
                parts.size == 3 -> {
                    val a = parts[0].toInt()
                    val b = parts[1].toInt()
                    var c = parts[2].toInt()
                    if (c < 100) c += 2000
                    // Assume US M/D/Y when first value is a month-like number.
                    val (month, day, year) = if (a > 12) Triple(b, a, c) else Triple(a, b, c)
                    String.format(Locale.US, "%04d-%02d-%02d", year, month, day)
                }
                else -> ""
            }
        } catch (_: Exception) {
            ""
        }
    }

    private fun score(res: LabelParseResult): Double {
        var s = 0.0
        if (res.name.isNotBlank()) s += 0.45
        if (res.dose.isNotBlank()) s += 0.2
        if (res.schedule.isNotBlank()) s += 0.2
        if (res.purpose.isNotBlank()) s += 0.05
        if (res.refillDate.isNotBlank()) s += 0.1
        return min(1.0, s)
    }
}
