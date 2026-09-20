package com.redshift.desktop.ui.servers

import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.background
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.Check
import androidx.compose.material.icons.filled.Cloud
import androidx.compose.material.icons.filled.Star
import androidx.compose.material3.AlertDialog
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
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.redshift.desktop.AppState
import com.redshift.desktop.ConnectionState
import com.redshift.desktop.Server
import com.redshift.desktop.ui.DASH
import com.redshift.desktop.ui.t
import com.redshift.desktop.ui.components.GlassSurface
import com.redshift.desktop.ui.components.GlassIconButton
import com.redshift.desktop.ui.components.GradientButton
import com.redshift.desktop.ui.components.ImportSubscriptionSheet
import com.redshift.desktop.ui.components.PingPill
import com.redshift.desktop.ui.components.ProtocolPill
import com.redshift.desktop.ui.components.Screen
import com.redshift.desktop.ui.components.ScreenHeader
import com.redshift.desktop.ui.components.SectionTitle
import com.redshift.desktop.ui.theme.RedRadius
import com.redshift.desktop.ui.theme.RedSize
import com.redshift.desktop.ui.theme.RedSpace
import com.redshift.desktop.ui.theme.RedType
import com.redshift.desktop.ui.theme.VpnColors
import java.util.Locale

/**
 * The app itself decides which server is the "main" one — no manual pinning.
 * olcRTC is the primary protocol: it lands in whitelists, at the very top, starred.
 * Check both the name and the protocol (kept for parity with mobile).
 */
private fun isMainServer(server: Server): Boolean {
    val marker = server.name.uppercase(Locale.US) + " " + server.protocol.uppercase(Locale.US)
    return marker.contains("OLCRTC")
}

/** Servers whose name marks them as a whitelist ("БС"/"BS") or the auto main server. */
private fun isWhitelistServer(server: Server): Boolean {
    val name = server.name.uppercase(Locale.US)
    return name.contains("БС") || name.contains("BS") || isMainServer(server)
}

/** Servers tab: the real [AppState.servers] list — no invented counts. */
@Composable
fun ServersScreen() {
    var showImportSheet by remember { mutableStateOf(false) }
    var serverToDelete by remember { mutableStateOf<Server?>(null) }

    val servers = AppState.servers.toList()
    val selectedId = AppState.selectedServerId
    val sortByPing = AppState.sortByPing

    val whitelistedServers = servers.filter { isWhitelistServer(it) }
    val regularServers = servers.filterNot { isWhitelistServer(it) }

    // Order: Amnezia -> Hysteria -> Trojan/SS -> other protocols; active first, then latency, then name.
    fun protocolGroup(server: Server): Int {
        val p = server.protocol.uppercase(Locale.US)
        return when {
            p.contains("AMNEZIA") -> 0
            p.contains("HYSTERIA") -> 1
            p.contains("TROJAN") || p.contains("SHADOWSOCKS") || p == "SS" -> 2
            p.contains("OLCRTC") -> 3
            else -> 4
        }
    }

    val ordered = regularServers.sortedWith(
        compareBy<Server> { protocolGroup(it) }
            .thenBy { if (sortByPing && it.latency > 0) it.latency else Int.MAX_VALUE }
            .thenBy { it.name }
    )

    val whitelistOrdered = whitelistedServers.sortedWith(
        compareBy<Server> { !isMainServer(it) }
            .thenBy { if (sortByPing && it.latency > 0) it.latency else Int.MAX_VALUE }
            .thenBy { it.name }
    )

    Screen(scrollable = true) {
        ScreenHeader(
            title = t("nav_servers"),
            actions = {
                GlassIconButton(
                    icon = Icons.Filled.Add,
                    contentDescription = t("add_server_btn"),
                    onClick = { showImportSheet = true }
                )
            }
        )

        Spacer(Modifier.height(RedSpace.L))

        if (servers.isEmpty()) {
            EmptyServers(onAddSubscription = { showImportSheet = true })
        } else {
            SectionTitle(text = "${t("all_servers")} (${ordered.size})")
            Spacer(Modifier.height(RedSpace.Xs))

            GlassSurface(
                modifier = Modifier.fillMaxWidth(),
                contentPadding = PaddingValues(horizontal = 0.dp, vertical = RedSpace.Xs)
            ) {
                ordered.forEachIndexed { index, server ->
                    ServerRow(
                        server = server,
                        isActive = server.id == selectedId,
                        isMain = isMainServer(server),
                        showDivider = index != ordered.lastIndex,
                        onClick = {
                            AppState.selectServer(server.id)
                            if (AppState.connectionState != ConnectionState.CONNECTED) {
                                AppState.toggleVpn()
                            }
                        },
                        onLongClick = { if (server.isCustom) serverToDelete = server }
                    )
                }
            }

            if (whitelistOrdered.isNotEmpty()) {
                Spacer(Modifier.height(RedSpace.M))
                SectionTitle(text = t("whitelist_servers"))
                Spacer(Modifier.height(RedSpace.Xs))

                GlassSurface(
                    modifier = Modifier.fillMaxWidth(),
                    contentPadding = PaddingValues(horizontal = 0.dp, vertical = RedSpace.Xs)
                ) {
                    whitelistOrdered.forEachIndexed { index, server ->
                        ServerRow(
                            server = server,
                            isActive = server.id == selectedId,
                            isMain = isMainServer(server),
                            showDivider = index != whitelistOrdered.lastIndex,
                            onClick = {
                                AppState.selectServer(server.id)
                                if (AppState.connectionState != ConnectionState.CONNECTED) {
                                    AppState.toggleVpn()
                                }
                            },
                            onLongClick = { if (server.isCustom) serverToDelete = server }
                        )
                    }
                }
            }
        }

        Spacer(Modifier.height(RedSpace.M))
    }

    if (showImportSheet) {
        ImportSubscriptionSheet(onDismissRequest = { showImportSheet = false })
    }

    serverToDelete?.let { server ->
        AlertDialog(
            onDismissRequest = { serverToDelete = null },
            title = { Text(text = t("delete_server")) },
            text = { Text(text = t("delete_server_confirm")) },
            containerColor = VpnColors.Background,
            titleContentColor = VpnColors.TextPrimary,
            textContentColor = VpnColors.TextSecondary,
            confirmButton = {
                TextButton(onClick = {
                    AppState.removeServer(server.id)
                    serverToDelete = null
                }) {
                    Text(text = t("delete"), color = VpnColors.Danger)
                }
            },
            dismissButton = {
                TextButton(onClick = { serverToDelete = null }) {
                    Text(text = t("cancel"), color = VpnColors.TextSecondary)
                }
            }
        )
    }
}

/** Placeholder shown when there is not a single server yet. */
@Composable
private fun EmptyServers(onAddSubscription: () -> Unit) {
    GlassSurface(
        modifier = Modifier.fillMaxWidth(),
        horizontalAlignment = Alignment.CenterHorizontally,
        contentPadding = PaddingValues(RedSpace.Xl)
    ) {
        Box(
            modifier = Modifier
                .size(64.dp)
                .clip(CircleShape)
                .background(VpnColors.GlassFillStrong),
            contentAlignment = Alignment.Center
        ) {
            Icon(
                imageVector = Icons.Filled.Cloud,
                contentDescription = null,
                tint = VpnColors.TextTertiary,
                modifier = Modifier.size(28.dp)
            )
        }

        Spacer(Modifier.height(RedSpace.M))

        Text(
            text = t("empty_servers"),
            style = RedType.Title,
            color = VpnColors.TextPrimary
        )

        Spacer(Modifier.height(RedSpace.Xs))

        Text(
            text = t("empty_servers_desc"),
            style = RedType.Caption,
            color = VpnColors.TextSecondary
        )

        Spacer(Modifier.height(RedSpace.L))

        GradientButton(
            text = t("add_subscription"),
            onClick = onAddSubscription
        )
    }
}

@OptIn(ExperimentalFoundationApi::class)
@Composable
private fun ServerRow(
    server: Server,
    isActive: Boolean,
    showDivider: Boolean,
    isMain: Boolean = false,
    onClick: () -> Unit,
    onLongClick: () -> Unit
) {
    Column(modifier = Modifier.fillMaxWidth()) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .heightIn(min = RedSize.ServerRow)
                .clip(RoundedCornerShape(RedRadius.Small))
                .background(if (isActive) VpnColors.SuccessSoft else Color.Transparent)
                .combinedClickable(
                    onClick = onClick,
                    onLongClick = onLongClick
                )
                .padding(horizontal = RedSpace.M, vertical = RedSpace.S),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Box(
                modifier = Modifier
                    .size(40.dp)
                    .clip(CircleShape)
                    .background(VpnColors.GlassFillStrong),
                contentAlignment = Alignment.Center
            ) {
                Text(
                    text = server.flag.takeIf { it.isNotBlank() } ?: DASH,
                    fontSize = 20.sp
                )
            }

            Spacer(Modifier.width(RedSpace.S))

            Column(modifier = Modifier.weight(1f)) {
                Row(
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(RedSpace.Xxs)
                ) {
                    Text(
                        text = server.name,
                        style = RedType.Body,
                        color = VpnColors.TextPrimary,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis
                    )
                    if (isMain) {
                        Icon(
                            imageVector = Icons.Filled.Star,
                            contentDescription = t("main_server"),
                            tint = VpnColors.Accent,
                            modifier = Modifier.size(14.dp)
                        )
                    }
                }
                Text(
                    text = server.address,
                    style = RedType.Caption,
                    color = VpnColors.TextTertiary,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis
                )
                if (isMain) {
                    Text(
                        text = t("main_server"),
                        style = RedType.CaptionMedium,
                        color = VpnColors.Accent
                    )
                }
            }

            Spacer(Modifier.width(RedSpace.Xs))

            Column(
                horizontalAlignment = Alignment.End,
                verticalArrangement = Arrangement.spacedBy(RedSpace.Xxs)
            ) {
                ProtocolPill(protocol = server.protocol)
                if (isActive) {
                    Row(
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.spacedBy(RedSpace.Xxs)
                    ) {
                        Icon(
                            imageVector = Icons.Filled.Check,
                            contentDescription = t("server_active"),
                            tint = VpnColors.Success,
                            modifier = Modifier.size(14.dp)
                        )
                        Text(
                            text = t("server_active"),
                            style = RedType.CaptionMedium,
                            color = VpnColors.Success
                        )
                    }
                } else if (!isMainServer(server)) {
                    PingPill(latencyMs = server.latency)
                }
            }
        }

        if (showDivider) {
            Box(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(start = 68.dp)
                    .height(0.5.dp)
                    .background(VpnColors.Divider)
            )
        }
    }
}