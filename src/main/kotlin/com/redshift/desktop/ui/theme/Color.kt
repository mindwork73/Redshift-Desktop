package com.redshift.desktop.ui.theme

import androidx.compose.ui.graphics.Color

// ─── Scene background ───
val Background = Color(0xFF050507)
val BackgroundGradientTop = Color(0xFF0D1117)
val BackgroundGradientBottom = Color(0xFF050507)

// ─── Glass surfaces ───
val GlassFill = Color(0x12FFFFFF)
val GlassFillStrong = Color(0x1CFFFFFF)
val GlassBorder = Color(0x29FFFFFF)
val GlassBorderTop = Color(0x47FFFFFF)

// ─── Text ───
val TextPrimary = Color(0xFFFFFFFF)
val TextSecondary = Color(0xFFA2A2AF)
val TextTertiary = Color(0xFF6E6E78)

// ─── Accent ("red pill") ───
val Accent = Color(0xFFFF3B30)
val AccentSoft = Color(0x24FF3B30)
val AccentDark = Color(0xFFC42B22)

// ─── Semantic status ───
val Success = Color(0xFF30D158)
val SuccessSoft = Color(0x2430D158)
val Warning = Color(0xFFFFD60A)
val WarningSoft = Color(0x24FFD60A)
val Danger = Color(0xFFFF453A)
val DangerSoft = Color(0x24FF453A)

// ─── Chrome ───
val NavBarFill = Color(0xB30A0A0C)
val Divider = Color(0x14FFFFFF)

object VpnColors {
    val Background = com.redshift.desktop.ui.theme.Background
    val BackgroundGradientTop = com.redshift.desktop.ui.theme.BackgroundGradientTop
    val BackgroundGradientBottom = com.redshift.desktop.ui.theme.BackgroundGradientBottom

    val GlassFill = com.redshift.desktop.ui.theme.GlassFill
    val GlassFillStrong = com.redshift.desktop.ui.theme.GlassFillStrong
    val GlassBorder = com.redshift.desktop.ui.theme.GlassBorder
    val GlassBorderTop = com.redshift.desktop.ui.theme.GlassBorderTop

    val TextPrimary = com.redshift.desktop.ui.theme.TextPrimary
    val TextSecondary = com.redshift.desktop.ui.theme.TextSecondary
    val TextTertiary = com.redshift.desktop.ui.theme.TextTertiary

    val Accent = com.redshift.desktop.ui.theme.Accent
    val AccentSoft = com.redshift.desktop.ui.theme.AccentSoft
    val AccentDark = com.redshift.desktop.ui.theme.AccentDark

    val Success = com.redshift.desktop.ui.theme.Success
    val SuccessSoft = com.redshift.desktop.ui.theme.SuccessSoft
    val Warning = com.redshift.desktop.ui.theme.Warning
    val WarningSoft = com.redshift.desktop.ui.theme.WarningSoft
    val Danger = com.redshift.desktop.ui.theme.Danger
    val DangerSoft = com.redshift.desktop.ui.theme.DangerSoft

    val NavBarFill = com.redshift.desktop.ui.theme.NavBarFill
    val Divider = com.redshift.desktop.ui.theme.Divider

    val GlassGlint = Color(0x38FFFFFF)
}

fun pingColor(latencyMs: Int): Color = when {
    latencyMs <= 0 -> VpnColors.TextTertiary
    latencyMs < 100 -> VpnColors.Success
    latencyMs <= 250 -> VpnColors.Warning
    else -> VpnColors.Danger
}