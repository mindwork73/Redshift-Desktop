package com.redshift.desktop.ui.theme

import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp

object RedRadius {
    val Small: Dp = 12.dp
    val Medium: Dp = 16.dp
    val Large: Dp = 20.dp
    val XLarge: Dp = 28.dp
    val Pill: Dp = 999.dp
}

object RedSpace {
    val Xxs: Dp = 4.dp
    val Xs: Dp = 8.dp
    val S: Dp = 12.dp
    val M: Dp = 16.dp
    val L: Dp = 20.dp
    val Xl: Dp = 24.dp
    val Xxl: Dp = 32.dp
}

object RedSize {
    val PowerButton: Dp = 192.dp
    val ServerRow: Dp = 72.dp
    val ListRow: Dp = 64.dp
    val SectionGap: Dp = 32.dp
    val NavBar: Dp = 80.dp
    val Button: Dp = 56.dp
}

private val DarkColorScheme =
    darkColorScheme(
        primary = Accent,
        onPrimary = TextPrimary,
        primaryContainer = AccentSoft,
        onPrimaryContainer = TextPrimary,
        secondary = TextSecondary,
        onSecondary = Background,
        tertiary = Success,
        onTertiary = Background,
        background = Background,
        onBackground = TextPrimary,
        surface = GlassFill,
        onSurface = TextPrimary,
        surfaceVariant = GlassFillStrong,
        onSurfaceVariant = TextSecondary,
        outline = GlassBorder,
        outlineVariant = Divider,
        error = Danger,
        onError = TextPrimary,
        scrim = Background
    )

@Composable
fun RedshiftTheme(content: @Composable () -> Unit) {
    MaterialTheme(
        colorScheme = DarkColorScheme,
        typography = Typography,
        content = content
    )
}