package com.mediminder.app.label

import org.junit.Assert.assertTrue
import org.junit.Test

class LabelParserTest {
    @Test
    fun parsesTypicalLabel() {
        val raw = """
            CVS Pharmacy
            Rx# 1234567
            LISINOPRIL 10 MG TABLET
            Take 1 tablet by mouth once daily
            Qty 90
            Refill by 03/15/2027
            For blood pressure
        """.trimIndent()

        val res = LabelParser.parse(raw)
        assertTrue(res.name.uppercase().contains("LISINOPRIL"))
        assertTrue(res.dose.contains("10"))
        assertTrue(res.schedule.lowercase().contains("daily"))
        assertTrue(res.refillDate == "2027-03-15")
        assertTrue(res.purpose.lowercase().contains("blood pressure"))
        assertTrue(res.confidence >= 0.7)
    }

    @Test
    fun parsesMinimalSig() {
        val res = LabelParser.parse("Metformin\nTake 500 mg twice daily with meals")
        assertTrue(res.name.lowercase().contains("metformin"))
        assertTrue(res.dose.isNotBlank())
        assertTrue(res.schedule.isNotBlank())
    }
}
