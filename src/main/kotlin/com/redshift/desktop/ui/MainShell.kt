package com.redshift.desktop.ui

import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import com.redshift.desktop.AppState
import com.redshift.desktop.ui.components.NavBar
import com.redshift.desktop.ui.home.HomeScreen
import com.redshift.desktop.ui.profile.ProfileScreen
import com.redshift.desktop.ui.servers.ServersScreen
import com.redshift.desktop.ui.settings.SettingsScreen
import com.redshift.desktop.ui.theme.VpnColors
import java.awt.Desktop
import java.net.URI

/** Root composable: a [Scaffold] with the four-tab [NavBar] and a 250ms cross-fade between tabs. */
@Composable
fun MainShell() {
    var currentTab by remember { mutableStateOf(MainTab.Home) }

    Scaffold(
        bottomBar = { NavBar(selected = currentTab, onSelect = { currentTab = it }) },
        containerColor = VpnColors.Background,
        contentWindowInsets = WindowInsets(0, 0, 0, 0)
    ) { paddingValues ->
        Box(
            modifier = Modifier
                .fillMaxSize()
                .padding(paddingValues)
        ) {
            AnimatedContent(
                targetState = currentTab,
                transitionSpec = {
                    fadeIn(tween(durationMillis = 250)) togetherWith
                        fadeOut(tween(durationMillis = 250))
                },
                label = "tab_switch"
            ) { tab ->
                when (tab) {
                    MainTab.Home -> HomeScreen(onOpenServers = { currentTab = MainTab.Servers })
                    MainTab.Servers -> ServersScreen()
                    MainTab.Settings -> SettingsScreen()
                    MainTab.Profile -> ProfileScreen()
                }
            }
        }
    }

    UpdateDialog()
}

@Composable
private fun UpdateDialog() {
    val update = AppState.updateInfo ?: return
    var installing by remember { mutableStateOf(false) }

    AlertDialog(
        onDismissRequest = { AppState.clearUpdateDialog() },
        title = { Text(text = t("update_available")) },
        text = {
            Text(
                text = "${update.versionName}\n\n${update.changelog.take(1500)}",
                color = VpnColors.TextSecondary
            )
        },
        containerColor = VpnColors.Background,
        titleContentColor = VpnColors.TextPrimary,
        textContentColor = VpnColors.TextSecondary,
        confirmButton = {
            TextButton(
                enabled = !installing,
                onClick = {
                    installing = true
                    try {
                        Desktop.getDesktop().browse(URI(update.assetUrl))
                    } catch (_: Exception) {}
                    installing = false
                    AppState.clearUpdateDialog()
                }
            ) {
                Text(text = if (installing) t("update_downloading") else t("update_now"), color = VpnColors.Accent)
            }
        },
        dismissButton = {
            TextButton(onClick = { AppState.clearUpdateDialog() }) {
                Text(text = t("cancel"), color = VpnColors.TextSecondary)
            }
        }
    )
}