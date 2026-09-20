package com.redshift.desktop.ui.components

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.compositionLocalOf
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Brush
import com.redshift.desktop.ui.theme.VpnColors

/**
 * True on screens that paint a photo backdrop. On desktop the world photo is not bundled,
 * so no screen uses it — kept for parity with the mobile `Backdrop` API.
 */
val LocalSceneHasImage = compositionLocalOf { false }

/**
 * Scene wrapper used by [Screen]. Desktop render: a vertical gradient sampled from the
 * mobile world-photo palette (darkened top/bottom thirds), so all tabs share the
 * Liquid Glass Dark palette without shipping a bitmap.
 */
@Composable
fun SceneBackdrop(
    imageBackground: Boolean,
    modifier: Modifier = Modifier,
    content: @Composable () -> Unit
) {
    CompositionLocalProvider(
        LocalSceneHasImage provides false
    ) {
        Box(
            modifier = modifier
                .fillMaxSize()
                .background(
                    Brush.verticalGradient(
                        colors = listOf(
                            VpnColors.BackgroundGradientTop,
                            VpnColors.BackgroundGradientBottom
                        )
                    )
                )
        ) {
            content()
        }
    }
}