package com.redshift.desktop.ui.settings

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Cloud
import androidx.compose.material.icons.filled.DataUsage
import androidx.compose.material.icons.filled.Info
import androidx.compose.material.icons.filled.PowerSettingsNew
import androidx.compose.material.icons.filled.Public
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material.icons.filled.SdStorage
import androidx.compose.material.icons.filled.VerifiedUser
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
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
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.redshift.desktop.AppState
import com.redshift.desktop.ui.DASH
import com.redshift.desktop.ui.LocalizationState
import com.redshift.desktop.ui.RoutingModeLabel
import com.redshift.desktop.ui.UiText
import com.redshift.desktop.ui.shortenUrl
import com.redshift.desktop.ui.t
import com.redshift.desktop.ui.components.GlassSheet
import com.redshift.desktop.ui.components.GlassSurface
import com.redshift.desktop.ui.components.GradientButton
import com.redshift.desktop.ui.components.ImportSubscriptionSheet
import com.redshift.desktop.ui.components.LanguageSheet
import com.redshift.desktop.ui.components.ListItem
import com.redshift.desktop.ui.components.Screen
import com.redshift.desktop.ui.components.ScreenHeader
import com.redshift.desktop.ui.components.SectionTitle
import com.redshift.desktop.ui.components.SegmentedControl
import com.redshift.desktop.ui.components.ToggleRow
import com.redshift.desktop.ui.theme.RedRadius
import com.redshift.desktop.ui.theme.RedSpace
import com.redshift.desktop.ui.theme.RedType
import com.redshift.desktop.ui.theme.VpnColors
import java.awt.Desktop
import java.net.URI

/** Support bot handle — the same one the onboarding mentions. */
private const val SupportBot = "@redpillcloud_bot"

/** Opens the support bot in the browser. */
private fun openSupportBot() {
    try {
        Desktop.getDesktop().browse(URI("https://t.me/redpillcloud_bot"))
    } catch (_: Exception) {}
}

/** Settings tab. Every row is bound to a real [AppState] field. */
@Composable
fun SettingsScreen() {
    var showSubscriptionSheet by remember { mutableStateOf(false) }
    var showImportSheet by remember { mutableStateOf(false) }
    var showLanguageSheet by remember { mutableStateOf(false) }
    var showResetDialog by remember { mutableStateOf(false) }
    var showDomainSheet by remember { mutableStateOf(false) }
    var splitModeExpanded by remember { mutableStateOf(false) }

    Screen(scrollable = true) {
        ScreenHeader(title = t("nav_settings"))
        Spacer(Modifier.height(RedSpace.L))

        // 1. Subscription.
        SectionTitle(text = t("subscription"))
        Spacer(Modifier.height(RedSpace.Xs))
        GlassSurface(
            modifier = Modifier.fillMaxWidth(),
            contentPadding = PaddingValues(horizontal = RedSpace.M, vertical = RedSpace.Xs)
        ) {
            ListItem(
                title = t("subscription"),
                subtitle = if (AppState.subscriptionPlan.isBlank()) {
                    t("no_subscription")
                } else {
                    AppState.subscriptionPlan
                },
                leadingIcon = Icons.Filled.Cloud,
                showChevron = true,
                showDivider = true,
                onClick = { showSubscriptionSheet = true }
            )
            ListItem(
                title = t("import_title"),
                subtitle = t("import_hint"),
                leadingIcon = Icons.Filled.SdStorage,
                showChevron = true,
                onClick = { showImportSheet = true }
            )
        }

        SectionSpacer()

        // 2. Connection.
        SectionTitle(text = t("section_connection"))
        Spacer(Modifier.height(RedSpace.Xs))
        GlassSurface(
            modifier = Modifier.fillMaxWidth(),
            contentPadding = PaddingValues(horizontal = RedSpace.M, vertical = RedSpace.Xs)
        ) {
            ToggleRow(
                title = t("start_on_boot"),
                subtitle = t("start_on_boot_desc"),
                checked = AppState.startOnBoot,
                onCheckedChange = { AppState.applyStartOnBoot(it) },
                leadingIcon = Icons.Filled.PowerSettingsNew,
                showDivider = true
            )
            ToggleRow(
                title = t("auto_reconnect"),
                subtitle = t("auto_reconnect_desc"),
                checked = AppState.autoReconnect,
                onCheckedChange = { AppState.applyAutoReconnect(it) },
                leadingIcon = Icons.Filled.Refresh
            )
        }

        SectionSpacer()

        // 3. Routing.
        SectionTitle(text = t("section_routing"))
        Spacer(Modifier.height(RedSpace.Xs))
        GlassSurface(
            modifier = Modifier.fillMaxWidth(),
            contentPadding = PaddingValues(horizontal = RedSpace.M, vertical = RedSpace.S)
        ) {
            Text(
                text = t("routing_hint"),
                style = RedType.Caption,
                color = VpnColors.TextTertiary
            )
            Spacer(Modifier.height(RedSpace.S))
            SegmentedControl(
                options = listOf(
                    com.redshift.desktop.RoutingMode.GLOBAL,
                    com.redshift.desktop.RoutingMode.RULE,
                    com.redshift.desktop.RoutingMode.DIRECT
                ),
                selected = AppState.routingMode,
                onSelect = { AppState.applyRoutingMode(it) },
                label = { RoutingModeLabel(it) }
            )
            Spacer(Modifier.height(RedSpace.S))
            Text(
                text = RoutingModeLabel(AppState.routingMode, desc = true),
                style = RedType.Caption,
                color = VpnColors.TextSecondary
            )
            Spacer(Modifier.height(RedSpace.S))
            ToggleRow(
                title = t("block_ads"),
                subtitle = t("block_ads_desc"),
                checked = AppState.blockAds,
                onCheckedChange = { AppState.applyBlockAds(it) },
                leadingIcon = Icons.Filled.Public
            )
            ToggleRow(
                title = t("auto_select_best"),
                subtitle = t("auto_select_best_desc"),
                checked = AppState.autoSelectBestServer,
                onCheckedChange = { AppState.setAutoSelectBest(it) },
                leadingIcon = Icons.Filled.Refresh,
                showDivider = false
            )
        }

        SectionSpacer()

        // 3.5. Split tunneling (desktop: by domains).
        SectionTitle(text = t("section_split_tunnel"))
        Spacer(Modifier.height(RedSpace.Xs))
        GlassSurface(
            modifier = Modifier.fillMaxWidth(),
            contentPadding = PaddingValues(horizontal = RedSpace.M, vertical = RedSpace.S)
        ) {
            ToggleRow(
                title = t("split_tunnel"),
                subtitle = t("split_tunnel_desc"),
                checked = AppState.splitTunnelEnabled,
                onCheckedChange = { AppState.applySplitEnabled(it) },
                leadingIcon = Icons.Filled.SdStorage,
                checkedTrackColor = VpnColors.Success,
                showDivider = AppState.splitTunnelEnabled
            )
            if (AppState.splitTunnelEnabled) {
                val only = AppState.splitTunnelOnly
                val modeTitle = if (only) t("split_only_selected") else t("split_exclude_selected")
                val modeDesc = if (only) t("split_only_selected_desc") else t("split_exclude_selected_desc")
                ListItem(
                    title = t("split_mode_title"),
                    subtitle = modeTitle,
                    leadingIcon = Icons.Filled.SdStorage,
                    showChevron = true,
                    showDivider = true,
                    onClick = { splitModeExpanded = !splitModeExpanded }
                )
                if (splitModeExpanded) {
                    SplitModeOption(
                        title = t("split_only_selected"),
                        desc = t("split_only_selected_desc"),
                        selected = only,
                        onClick = { AppState.applySplitOnly(true) }
                    )
                    SplitModeOption(
                        title = t("split_exclude_selected"),
                        desc = t("split_exclude_selected_desc"),
                        selected = !only,
                        onClick = { AppState.applySplitOnly(false) }
                    )
                }

                Spacer(Modifier.height(RedSpace.S))
                ListItem(
                    title = t("split_domains_title"),
                    trailingText = AppState.splitDomains.size.toString(),
                    showChevron = true,
                    showDivider = true,
                    onClick = { showDomainSheet = true }
                )
            }
        }

        SectionSpacer()

        // 4. Language.
        SectionTitle(text = t("language"))
        Spacer(Modifier.height(RedSpace.Xs))
        GlassSurface(
            modifier = Modifier.fillMaxWidth(),
            contentPadding = PaddingValues(horizontal = RedSpace.M, vertical = RedSpace.Xs)
        ) {
            ListItem(
                title = t("language"),
                subtitle = LocalizationState.currentLanguage.nativeName,
                leadingIcon = Icons.Filled.Public,
                showChevron = true,
                onClick = { showLanguageSheet = true }
            )
        }

        SectionSpacer()

        // 5. Auto refresh.
        SectionTitle(text = t("section_auto_refresh"))
        Spacer(Modifier.height(RedSpace.Xs))
        GlassSurface(
            modifier = Modifier.fillMaxWidth(),
            contentPadding = PaddingValues(horizontal = RedSpace.M, vertical = RedSpace.S)
        ) {
            ToggleRow(
                title = t("auto_refresh"),
                subtitle = t("auto_refresh_desc"),
                checked = AppState.autoRefresh,
                onCheckedChange = { enabled ->
                    AppState.setAutoRefreshEnabled(enabled, AppState.autoRefreshInterval)
                }
            )
            Spacer(Modifier.height(RedSpace.S))
            Text(
                text = t("refresh_interval"),
                style = RedType.Caption,
                color = VpnColors.TextTertiary
            )
            Spacer(Modifier.height(RedSpace.Xs))
            SegmentedControl(
                options = listOf(6, 12, 24),
                selected = AppState.autoRefreshInterval,
                onSelect = { hours ->
                    AppState.setAutoRefreshEnabled(AppState.autoRefresh, hours)
                },
                label = { hours -> UiText.format("every_n_hours", hours) }
            )
            Spacer(Modifier.height(RedSpace.S))
            ListItem(
                title = t("last_refresh"),
                trailingText = if (AppState.lastRefreshTime > 0L) {
                    LocalizationState.formatDate(AppState.lastRefreshTime)
                } else {
                    t("never")
                },
                leadingIcon = Icons.Filled.Refresh,
                showDivider = true
            )
            ListItem(
                title = t("cached_servers"),
                trailingText = AppState.cachedServerCount.toString(),
                leadingIcon = Icons.Filled.SdStorage
            )
        }

        SectionSpacer()

        // 6. Data.
        SectionTitle(text = t("section_data"))
        Spacer(Modifier.height(RedSpace.Xs))
        GlassSurface(
            modifier = Modifier.fillMaxWidth(),
            contentPadding = PaddingValues(horizontal = RedSpace.M, vertical = RedSpace.Xs)
        ) {
            ListItem(
                title = t("reset_cache"),
                leadingIcon = Icons.Filled.DataUsage,
                titleColor = VpnColors.Danger,
                onClick = { showResetDialog = true }
            )
        }

        SectionSpacer()

        // 7. About.
        SectionTitle(text = t("section_about"))
        Spacer(Modifier.height(RedSpace.Xs))
        GlassSurface(
            modifier = Modifier.fillMaxWidth(),
            contentPadding = PaddingValues(horizontal = RedSpace.M, vertical = RedSpace.Xs)
        ) {
            ListItem(
                title = t("version"),
                trailingText = AppState.APP_VERSION,
                leadingIcon = Icons.Filled.Info,
                showDivider = true
            )
            ListItem(
                title = t("check_updates"),
                subtitle = when {
                    AppState.isCheckingUpdate -> t("checking_updates")
                    AppState.updateCheckError == "up_to_date" -> t("up_to_date")
                    else -> ""
                },
                leadingIcon = Icons.Filled.Refresh,
                showDivider = true,
                onClick = {
                    if (!AppState.isCheckingUpdate) {
                        AppState.checkForUpdates()
                    }
                }
            )
            ListItem(
                title = t("local_port"),
                trailingText = AppState.localPort.toString(),
                leadingIcon = Icons.Filled.Public,
                showDivider = true
            )
            ListItem(
                title = t("support"),
                subtitle = SupportBot,
                leadingIcon = Icons.Filled.VerifiedUser,
                showChevron = true,
                onClick = { openSupportBot() }
            )
        }

        Spacer(Modifier.height(RedSpace.M))
    }

    if (showSubscriptionSheet) {
        SubscriptionSheet(onDismissRequest = { showSubscriptionSheet = false })
    }
    if (showImportSheet) {
        ImportSubscriptionSheet(onDismissRequest = { showImportSheet = false })
    }
    if (showLanguageSheet) {
        LanguageSheet(onDismissRequest = { showLanguageSheet = false })
    }
    if (showDomainSheet) {
        SplitDomainsSheet(onDismissRequest = { showDomainSheet = false })
    }
    if (showResetDialog) {
        AlertDialog(
            onDismissRequest = { showResetDialog = false },
            title = { Text(text = t("reset_cache")) },
            text = { Text(text = t("reset_cache_confirm")) },
            containerColor = VpnColors.Background,
            titleContentColor = VpnColors.TextPrimary,
            textContentColor = VpnColors.TextSecondary,
            confirmButton = {
                TextButton(onClick = {
                    AppState.resetDefaultData()
                    showResetDialog = false
                }) {
                    Text(text = t("reset_cache"), color = VpnColors.Danger)
                }
            },
            dismissButton = {
                TextButton(onClick = { showResetDialog = false }) {
                    Text(text = t("cancel"), color = VpnColors.TextSecondary)
                }
            }
        )
    }
}

@Composable
private fun SectionSpacer() {
    Spacer(Modifier.height(RedSpace.Xxl))
}

/** Subscription details sheet: tariff, expiry, link, refresh and remove. */
@Composable
private fun SubscriptionSheet(onDismissRequest: () -> Unit) {
    val plan = AppState.subscriptionPlan
    val expiry = AppState.subscriptionExpiry
    val url = AppState.subscriptionUrl
    val importing = AppState.isImporting

    GlassSheet(onDismissRequest = onDismissRequest, title = t("subscription")) {
        DetailRow(label = t("subscription_plan"), value = plan.ifBlank { DASH })
        DetailRow(label = t("subscription_expiry"), value = expiry.ifBlank { DASH })
        DetailRow(label = t("subscription_url"), value = shortenUrl(url))

        Spacer(Modifier.height(RedSpace.L))

        if (importing) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.Center
            ) {
                CircularProgressIndicator(
                    modifier = Modifier.size(18.dp),
                    color = VpnColors.Accent,
                    strokeWidth = 2.dp
                )
            }
        } else {
            GradientButton(
                text = t("subscription_refresh"),
                enabled = url.isNotBlank(),
                onClick = { AppState.importSubscription(url) }
            )
            Spacer(Modifier.height(RedSpace.Xs))
            GradientButton(
                text = t("subscription_remove"),
                enabled = url.isNotBlank(),
                onClick = { AppState.subscriptionUrl = "" }
            )
        }
    }
}

@Composable
private fun DetailRow(label: String, value: String) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .padding(vertical = RedSpace.Xs),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Text(
            text = label,
            style = RedType.Caption,
            color = VpnColors.TextTertiary,
            modifier = Modifier.width(120.dp)
        )
        Text(
            text = value,
            style = RedType.BodyMedium,
            color = VpnColors.TextPrimary,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
            modifier = Modifier.weight(1f)
        )
    }
}

/** Domain list editor for split tunneling by sites: add a domain, remove with a tap. */
@Composable
private fun SplitDomainsSheet(onDismissRequest: () -> Unit) {
    var input by remember { mutableStateOf("") }

    GlassSheet(onDismissRequest = onDismissRequest, title = t("split_domains_title")) {
        Row(modifier = Modifier.fillMaxWidth()) {
            Box(modifier = Modifier.weight(1f)) {
                OutlinedTextField(
                    value = input,
                    onValueChange = { input = it },
                    placeholder = { Text(text = t("split_domain_hint"), style = RedType.Caption) },
                    textStyle = RedType.BodyMedium,
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth(),
                    colors = OutlinedTextFieldDefaults.colors(
                        focusedBorderColor = VpnColors.Accent,
                        unfocusedBorderColor = VpnColors.GlassBorder,
                        focusedTextColor = VpnColors.TextPrimary,
                        unfocusedTextColor = VpnColors.TextPrimary,
                        cursorColor = VpnColors.Accent
                    )
                )
            }
            Spacer(Modifier.width(RedSpace.S))
            GradientButton(
                text = t("split_add_domain"),
                fillMaxWidth = false,
                modifier = Modifier.width(120.dp),
                onClick = {
                    if (input.isNotBlank()) {
                        AppState.addSplitDomain(input)
                        input = ""
                    }
                }
            )
        }

        Spacer(Modifier.height(RedSpace.M))

        if (AppState.splitDomains.isEmpty()) {
            Text(
                text = t("split_empty"),
                style = RedType.Caption,
                color = VpnColors.TextTertiary
            )
        } else {
            AppState.splitDomains.forEach { domain ->
                ListItem(
                    title = domain,
                    trailingText = "✕",
                    trailingColor = VpnColors.TextTertiary,
                    onClick = { AppState.removeSplitDomain(domain) }
                )
            }
        }
    }
}

/** A selectable option inside the collapsible "what goes through the VPN" menu. */
@Composable
private fun SplitModeOption(
    title: String,
    desc: String,
    selected: Boolean,
    onClick: () -> Unit
) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(RedRadius.Small))
            .background(if (selected) VpnColors.SuccessSoft else Color.Transparent)
            .clickable(onClick = onClick)
            .padding(horizontal = RedSpace.Xs, vertical = RedSpace.S)
    ) {
        Row(
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(RedSpace.Xs)
        ) {
            Box(
                modifier = Modifier
                    .size(20.dp)
                    .clip(CircleShape)
                    .background(if (selected) VpnColors.Accent else VpnColors.GlassFillStrong),
                contentAlignment = Alignment.Center
            ) {
                if (selected) {
                    Box(
                        modifier = Modifier
                            .size(8.dp)
                            .clip(CircleShape)
                            .background(Color.White)
                    )
                }
            }
            Text(
                text = title,
                style = RedType.BodyMedium,
                color = VpnColors.TextPrimary
            )
        }
        Spacer(Modifier.height(2.dp))
        Text(
            text = desc,
            style = RedType.Caption,
            color = VpnColors.TextTertiary
        )
    }
}