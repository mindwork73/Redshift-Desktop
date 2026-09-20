package com.redshift.desktop.service

import kotlinx.coroutines.flow.MutableStateFlow
import org.json.JSONObject
import java.io.File

class SettingsStore private constructor(private val file: File) {

    companion object {
        fun forAppData(rootDir: File = File(System.getenv("APPDATA") ?: System.getProperty("user.home"))): SettingsStore {
            val dir = File(rootDir, "RedShift")
            return SettingsStore(File(dir, "settings.json"))
        }
    }

    private var data: JSONObject

    val selectedServerId = MutableStateFlow("nl_reality")
    val subscriptionUrl = MutableStateFlow("")
    val autoReconnect = MutableStateFlow(true)
    val startOnBoot = MutableStateFlow(false)
    val autoRefresh = MutableStateFlow(false)
    val refreshIntervalHours = MutableStateFlow(6)
    val routingMode = MutableStateFlow("rule")
    val bypassRussia = MutableStateFlow(true)
    val bypassChina = MutableStateFlow(false)
    val bypassLocal = MutableStateFlow(true)
    val bypassLan = MutableStateFlow(true)
    val blockAds = MutableStateFlow(false)
    val autoSelectBest = MutableStateFlow(false)
    val sortByPing = MutableStateFlow(false)
    val splitTunnelEnabled = MutableStateFlow(false)
    val splitTunnelOnly = MutableStateFlow(false)
    val splitDomainsRaw = MutableStateFlow("")
    val tariffName = MutableStateFlow("")
    val subscriptionExpiry = MutableStateFlow("")
    val subscriptionExpiryTs = MutableStateFlow(0L)
    val userId = MutableStateFlow("")
    val cachedServersJson = MutableStateFlow("")
    val cachedServersCount = MutableStateFlow(0)
    val lastRefreshTime = MutableStateFlow(0L)

    init {
        file.parentFile?.mkdirs()
        data = if (file.exists()) {
            try { JSONObject(file.readText()) } catch (_: Exception) { JSONObject() }
        } else JSONObject()

        selectedServerId.value = data.optString("selected_server_id", "nl_reality")
        subscriptionUrl.value = data.optString("subscription_url", "")
        autoReconnect.value = data.optBoolean("auto_reconnect", true)
        startOnBoot.value = data.optBoolean("start_on_boot", false)
        autoRefresh.value = data.optBoolean("auto_refresh", false)
        refreshIntervalHours.value = data.optInt("refresh_interval_hours", 6)
        routingMode.value = data.optString("routing_mode", "rule")
        bypassRussia.value = data.optBoolean("bypass_russia", true)
        bypassChina.value = data.optBoolean("bypass_china", false)
        bypassLocal.value = data.optBoolean("bypass_local", true)
        bypassLan.value = data.optBoolean("bypass_lan", true)
        blockAds.value = data.optBoolean("block_ads", false)
        autoSelectBest.value = data.optBoolean("auto_select_best", false)
        sortByPing.value = data.optBoolean("sort_by_ping", false)
        splitTunnelEnabled.value = data.optBoolean("split_tunnel_enabled", false)
        splitTunnelOnly.value = data.optBoolean("split_tunnel_only", false)
        splitDomainsRaw.value = data.optString("split_domains", "")
        tariffName.value = data.optString("tariff_name", "")
        subscriptionExpiry.value = data.optString("subscription_expiry", "")
        subscriptionExpiryTs.value = data.optLong("subscription_expiry_ts", 0)
        userId.value = data.optString("user_id", "")
        cachedServersJson.value = data.optString("cached_servers_json", "")
        cachedServersCount.value = data.optInt("cached_servers_count", 0)
        lastRefreshTime.value = data.optLong("last_refresh_time", 0)
    }

    fun setSelectedServerId(v: String) = set("selected_server_id", selectedServerId, v)
    fun setSubscriptionUrl(v: String) = set("subscription_url", subscriptionUrl, v)
    fun setAutoReconnect(v: Boolean) = set("auto_reconnect", autoReconnect, v)
    fun setStartOnBoot(v: Boolean) = set("start_on_boot", startOnBoot, v)
    fun setAutoRefresh(v: Boolean) = set("auto_refresh", autoRefresh, v)
    fun setRefreshIntervalHours(v: Int) = set("refresh_interval_hours", refreshIntervalHours, v)
    fun setRoutingMode(v: String) = set("routing_mode", routingMode, v)
    fun setBypassRussia(v: Boolean) = set("bypass_russia", bypassRussia, v)
    fun setBypassChina(v: Boolean) = set("bypass_china", bypassChina, v)
    fun setBypassLocal(v: Boolean) = set("bypass_local", bypassLocal, v)
    fun setBypassLan(v: Boolean) = set("bypass_lan", bypassLan, v)
    fun setBlockAds(v: Boolean) = set("block_ads", blockAds, v)
    fun setAutoSelectBest(v: Boolean) = set("auto_select_best", autoSelectBest, v)
    fun setSortByPing(v: Boolean) = set("sort_by_ping", sortByPing, v)
    fun setSplitTunnelEnabled(v: Boolean) = set("split_tunnel_enabled", splitTunnelEnabled, v)
    fun setSplitTunnelOnly(v: Boolean) = set("split_tunnel_only", splitTunnelOnly, v)
    fun setSplitDomains(v: String) = set("split_domains", splitDomainsRaw, v)
    fun setTariffName(v: String) = set("tariff_name", tariffName, v)
    fun setSubscriptionExpiry(v: String) = set("subscription_expiry", subscriptionExpiry, v)
    fun setSubscriptionExpiryTs(v: Long) = set("subscription_expiry_ts", subscriptionExpiryTs, v)
    fun setUserId(v: String) = set("user_id", userId, v)
    fun setCachedServersJson(v: String) = set("cached_servers_json", cachedServersJson, v)
    fun setCachedServersCount(v: Int) = set("cached_servers_count", cachedServersCount, v)
    fun setLastRefreshTime(v: Long) = set("last_refresh_time", lastRefreshTime, v)

    private fun <T> set(key: String, flow: MutableStateFlow<T>, value: T) {
        flow.value = value
        data.put(key, when (value) {
            is String -> value
            is Boolean -> value
            is Int -> value
            is Long -> value
            else -> value.toString()
        })
        save()
    }

    private fun save() {
        try {
            file.writeText(data.toString(2))
        } catch (_: Exception) {}
    }
}