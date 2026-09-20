package com.redshift.desktop

import androidx.compose.runtime.Composable
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.Window
import androidx.compose.ui.window.application
import androidx.compose.ui.window.rememberWindowState
import com.redshift.desktop.ui.MainShell
import com.redshift.desktop.ui.theme.RedshiftTheme

fun main() = application {
    AppState.init()

    Window(
        onCloseRequest = {
            AppState.shutdown()
            exitApplication()
        },
        title = "RedShift",
        state = rememberWindowState(width = 1280.dp, height = 800.dp)
    ) {
        RedshiftTheme {
            MainShell()
        }
    }
}