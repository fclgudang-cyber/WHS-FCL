package com.fcl.warehouse.ui.theme

import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Typography
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color

object PdaColors {
    val bg = Color(0xFFF4F7FC)
    val card = Color(0xFFFFFFFF)
    val border = Color(0xFFE3EAF3)
    val navy = Color(0xFF0B1F3A)
    val navy2 = Color(0xFF12365F)
    val primary = Color(0xFF1D4ED8)
    val primarySoft = Color(0xFFE0ECFF)
    val accent = Color(0xFF7DD3FC)
    val text = Color(0xFF0F172A)
    val muted = Color(0xFF64748B)
    val ok = Color(0xFF15803D)
    val okBg = Color(0xFFDCFCE7)
    val warn = Color(0xFFB45309)
    val warnBg = Color(0xFFFEF3C7)
    val danger = Color(0xFFB91C1C)
    val dangerBg = Color(0xFFFEE2E2)
    val infoBg = Color(0xFFE0ECFF)
    val slate = Color(0xFF475569)
    val slateBg = Color(0xFFF1F5F9)
}

private val Scheme = lightColorScheme(
    primary = PdaColors.primary,
    onPrimary = Color.White,
    background = PdaColors.bg,
    onBackground = PdaColors.text,
    surface = PdaColors.card,
    onSurface = PdaColors.text,
    outline = PdaColors.border,
    error = PdaColors.danger,
    onError = Color.White,
)

@Composable
fun FclTheme(content: @Composable () -> Unit) {
    MaterialTheme(
        colorScheme = Scheme,
        typography = Typography(),
        content = content,
    )
}
