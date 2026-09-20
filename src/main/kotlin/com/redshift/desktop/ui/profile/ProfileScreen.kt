package com.redshift.desktop.ui.profile

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Logout
import androidx.compose.material.icons.filled.Person
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material.icons.filled.Shield
import androidx.compose.material.icons.filled.VerifiedUser
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.redshift.desktop.AppState
import com.redshift.desktop.ui.DASH
import com.redshift.desktop.ui.UiText
import com.redshift.desktop.ui.isPremiumPlan
import com.redshift.desktop.ui.t
import com.redshift.desktop.ui.components.GlassSurface
import com.redshift.desktop.ui.components.GlassIconButton
import com.redshift.desktop.ui.components.GradientButton
import com.redshift.desktop.ui.components.ListItem
import com.redshift.desktop.ui.components.PlanPill
import com.redshift.desktop.ui.components.Screen
import com.redshift.desktop.ui.components.ScreenHeader
import com.redshift.desktop.ui.theme.RedSpace
import com.redshift.desktop.ui.theme.RedType
import com.redshift.desktop.ui.theme.VpnColors
import java.awt.Desktop
import java.net.URI

/** Support bot handle — the one the user reaches for real. */
private const val SupportBot = "@redpillcloud_bot"

/** Profile tab: account identity, the real subscription and logout. */
@Composable
fun ProfileScreen() {
    var showLogoutDialog by remember { mutableStateOf(false) }

    val userInfo = AppState.userInfo
    val telegramId = AppState.telegramToken
    val isLoadingUser = AppState.isLoadingUser
    val plan = AppState.subscriptionPlan
    val expiry = AppState.subscriptionExpiry

    val username = userInfo?.username?.takeIf { it.isNotBlank() }
    val deviceLimit = userInfo?.subscription?.devicesLimit ?: 0
    val devicesUsed = userInfo?.let {
        if (it.deviceCount > 0) it.deviceCount else it.subscription?.devices?.size ?: 0
    } ?: 0

    Screen(scrollable = true) {
        ScreenHeader(
            title = t("profile_title"),
            actions = {
                if (isLoadingUser) {
                    CircularProgressIndicator(
                        modifier = Modifier.size(20.dp),
                        color = VpnColors.Accent,
                        strokeWidth = 2.dp
                    )
                } else {
                    GlassIconButton(
                        icon = Icons.Filled.Refresh,
                        contentDescription = t("cd_refresh"),
                        enabled = AppState.isLoggedIn,
                        onClick = {
                            telegramId.toIntOrNull()?.let { id ->
                                AppState.refreshUserData(id)
                            }
                        }
                    )
                }
            }
        )

        Spacer(Modifier.height(RedSpace.L))

        // Account.
        GlassSurface(modifier = Modifier.fillMaxWidth()) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Box(
                    modifier = Modifier
                        .size(56.dp)
                        .clip(CircleShape)
                        .background(VpnColors.GlassFillStrong),
                    contentAlignment = Alignment.Center
                ) {
                    Icon(
                        imageVector = Icons.Filled.Person,
                        contentDescription = null,
                        tint = VpnColors.TextSecondary,
                        modifier = Modifier.size(28.dp)
                    )
                }

                Spacer(Modifier.width(RedSpace.M))

                Column(modifier = Modifier.weight(1f)) {
                    Text(
                        text = if (AppState.isLoggedIn) {
                            username ?: t("signed_in")
                        } else {
                            t("not_signed_in")
                        },
                        style = RedType.Title,
                        color = VpnColors.TextPrimary,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis
                    )
                    Spacer(Modifier.height(2.dp))
                    Text(
                        text = buildString {
                            append(t("telegram_id"))
                            append(": ")
                            append(telegramId.ifBlank { DASH })
                        },
                        style = RedType.Caption,
                        color = VpnColors.TextTertiary,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis
                    )
                }

                if (isPremiumPlan(plan)) {
                    Spacer(Modifier.width(RedSpace.S))
                    PlanPill(plan = plan)
                }
            }
        }

        Spacer(Modifier.height(RedSpace.M))

        // Subscription.
        GlassSurface(
            modifier = Modifier.fillMaxWidth(),
            contentPadding = PaddingValues(horizontal = RedSpace.M, vertical = RedSpace.Xs)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Icon(
                    imageVector = if (isPremiumPlan(plan)) {
                        Icons.Filled.VerifiedUser
                    } else {
                        Icons.Filled.Shield
                    },
                    contentDescription = null,
                    tint = if (isPremiumPlan(plan)) {
                        VpnColors.Accent
                    } else {
                        VpnColors.TextTertiary
                    },
                    modifier = Modifier.size(20.dp)
                )
                Spacer(Modifier.width(RedSpace.S))
                Text(
                    text = t("subscription"),
                    style = RedType.BodyMedium,
                    color = VpnColors.TextPrimary,
                    modifier = Modifier.weight(1f)
                )
            }

            Spacer(Modifier.height(RedSpace.Xs))

            ListItem(
                title = t("subscription_plan"),
                trailingText = plan.ifBlank { DASH },
                showDivider = true
            )
            ListItem(
                title = t("subscription_expiry"),
                trailingText = expiry.ifBlank { DASH },
                showDivider = deviceLimit > 0
            )
            if (deviceLimit > 0) {
                ListItem(
                    title = t("devices"),
                    trailingText = UiText.format("device_count", devicesUsed, deviceLimit)
                )
            }
        }

        Spacer(Modifier.height(RedSpace.M))

        // Support.
        GlassSurface(
            modifier = Modifier.fillMaxWidth(),
            contentPadding = PaddingValues(horizontal = RedSpace.M, vertical = RedSpace.Xs)
        ) {
            ListItem(
                title = t("support_bot"),
                subtitle = SupportBot,
                leadingIcon = Icons.Filled.Shield,
                showChevron = true,
                onClick = {
                    try {
                        Desktop.getDesktop().browse(URI("https://t.me/redpillcloud_bot"))
                    } catch (_: Exception) {}
                }
            )
        }

        Spacer(Modifier.height(RedSpace.Xl))

        GradientButton(
            text = t("logout"),
            icon = Icons.Filled.Logout,
            enabled = AppState.isLoggedIn,
            onClick = { showLogoutDialog = true }
        )

        Spacer(Modifier.height(RedSpace.M))
    }

    if (showLogoutDialog) {
        AlertDialog(
            onDismissRequest = { showLogoutDialog = false },
            title = { Text(text = t("logout")) },
            text = { Text(text = t("logout_confirm")) },
            containerColor = VpnColors.Background,
            titleContentColor = VpnColors.TextPrimary,
            textContentColor = VpnColors.TextSecondary,
            confirmButton = {
                TextButton(onClick = {
                    AppState.logout()
                    showLogoutDialog = false
                }) {
                    Text(text = t("logout"), color = VpnColors.Danger)
                }
            },
            dismissButton = {
                TextButton(onClick = { showLogoutDialog = false }) {
                    Text(text = t("cancel"), color = VpnColors.TextSecondary)
                }
            }
        )
    }
}