package com.redshift.desktop.ui

import java.util.Locale

/** Neutral placeholder for "no value" — never a fake number. */
const val DASH = "—"

/** `HH:MM:SS` above one hour, otherwise `MM:SS`. */
fun formatDuration(totalSeconds: Long): String {
    val safe = if (totalSeconds < 0) 0L else totalSeconds
    val hours = safe / 3600
    val minutes = (safe % 3600) / 60
    val seconds = safe % 60
    return if (hours > 0) {
        String.format(Locale.US, "%02d:%02d:%02d", hours, minutes, seconds)
    } else {
        String.format(Locale.US, "%02d:%02d", minutes, seconds)
    }
}

/** `downloadSpeed` / `uploadSpeed` are kilobytes per second. */
fun formatSpeedLabel(kiloBytesPerSecond: Double): String {
    val value = if (kiloBytesPerSecond < 0.0) 0.0 else kiloBytesPerSecond
    return if (value >= 1024.0) {
        "${LocalizationState.formatSpeed(value / 1024.0)} ${t("unit_mbps")}"
    } else {
        "${LocalizationState.formatSpeed(value)} ${t("unit_kbps")}"
    }
}

/** `totalDataUsedMb` → whole MB, whole GB above 1024 MB. */
fun formatTraffic(megaBytes: Double): String {
    val value = if (megaBytes < 0.0) 0.0 else megaBytes
    return if (value >= 1024.0) {
        "${formatTrafficInt(value / 1024.0)} ${t("unit_gb")}"
    } else {
        "${formatTrafficInt(value)} ${t("unit_mb")}"
    }
}

/** Whole number (no decimals) — used for traffic figures. */
fun formatTrafficInt(value: Double): String {
    return try {
        java.text.DecimalFormat("#,##0").format(value)
    } catch (_: Exception) {
        value.toLong().toString()
    }
}

/** Latency: 0 means "not measured yet" → dash, never a fake number. */
fun formatPing(latencyMs: Int): String {
    if (latencyMs <= 0) return DASH
    return "$latencyMs ${t("unit_ms")}"
}

/** A tariff counts as premium only when the real subscription says so. */
fun isPremiumPlan(plan: String?): Boolean {
    val value = plan?.trim().orEmpty()
    if (value.isEmpty()) return false
    val lowered = value.lowercase(Locale.US)
    return lowered.contains("premium") || lowered.contains("redpill premium")
}

/** Non-empty value or a dash — for ids, names, dates we may not have yet. */
fun valueOrDash(value: String?): String {
    val trimmed = value?.trim().orEmpty()
    return if (trimmed.isEmpty()) DASH else trimmed
}

/** Shortens a subscription URL for one-line display (keeps host + path head). */
fun shortenUrl(url: String, maxLength: Int = 42): String {
    val trimmed = url.trim()
    if (trimmed.isEmpty()) return DASH
    return if (trimmed.length <= maxLength) trimmed else trimmed.take(maxLength - 1) + "…"
}

object UiText {
    fun format(key: String, vararg args: Any?): String {
        return String.format(Locale.US, t(key), *args)
    }
}

/** Display label or description for a [com.redshift.desktop.RoutingMode]. */
fun RoutingModeLabel(mode: com.redshift.desktop.RoutingMode, desc: Boolean = false): String {
    return when (mode) {
        com.redshift.desktop.RoutingMode.GLOBAL -> if (desc) t("routing_global_desc") else t("routing_global")
        com.redshift.desktop.RoutingMode.RULE -> if (desc) t("routing_rule_desc") else t("routing_rule")
        com.redshift.desktop.RoutingMode.DIRECT -> if (desc) t("routing_direct_desc") else t("routing_direct")
    }
}