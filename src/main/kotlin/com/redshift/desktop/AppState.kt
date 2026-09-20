package com.redshift.desktop

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import com.redshift.desktop.service.RedPillApiClient
import com.redshift.desktop.service.ServerPinger
import com.redshift.desktop.service.SettingsStore
import com.redshift.desktop.service.SingBoxConfigGenerator
import com.redshift.desktop.service.SingBoxRunner
import com.redshift.desktop.service.SubServer
import com.redshift.desktop.service.SubscriptionClient
import com.redshift.desktop.service.SystemProxy
import com.redshift.desktop.service.TrafficMonitor
import com.redshift.desktop.service.UpdateChecker
import com.redshift.desktop.service.UserInfo
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.io.File

enum class ConnectionState {
    DISCONNECTED,
    CONNECTING,
    CONNECTED
}

enum class RoutingMode(val wireValue: String) {
    GLOBAL("global"),
    RULE("rule"),
    DIRECT("direct");

    companion object {
        fun fromWire(raw: String): RoutingMode = when (raw.lowercase()) {
            "global" -> GLOBAL
            "direct" -> DIRECT
            else -> RULE
        }
    }
}

data class Server(
    val id: String,
    val flag: String,
    val name: String,
    val protocol: String,
    val address: String,
    val port: Int,
    val latency: Int = 0,
    val isCustom: Boolean = false,
    val subscriptionUrl: String = "",
    val uuid: String = "",
    val password: String = "",
    val flow: String = "",
    val encryption: String = "none",
    val network: String = "tcp",
    val tls: Boolean = false,
    val sni: String = "",
    val publicKey: String = "",
    val shortId: String = "",
    val fingerprint: String = "chrome",
    val privateKey: String = "",
    val presharedKey: String = "",
    val serverPublicKey: String = "",
    val localAddress: String = "",
    val mtu: Int = 1420,
    val awgParams: String = "",
    val dns: String = "",
    val path: String = "",
    val host: String = "",
    val extra: String = "",
    val alpn: String = ""
)

object AppState {

    const val APP_VERSION = "0.1.0"
    const val STARTUP_REG_KEY = "HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Run"

    val localPort: Int
        get() = SingBoxConfigGenerator.SOCKS_PORT

    lateinit var store: SettingsStore
    lateinit var dataDir: File
    lateinit var runner: SingBoxRunner

    var connectionState by mutableStateOf(ConnectionState.DISCONNECTED)
    var selectedServerId by mutableStateOf("")
    var routingMode by mutableStateOf(RoutingMode.RULE)

    var downloadSpeed by mutableStateOf(0.0)
    var uploadSpeed by mutableStateOf(0.0)
    var sessionDurationSeconds by mutableStateOf(0L)
    var totalDataUsedMb by mutableStateOf(0.0)

    var autoReconnect by mutableStateOf(false)
    var startOnBoot by mutableStateOf(false)
    var autoRefresh by mutableStateOf(false)
    var autoRefreshInterval by mutableStateOf(6)
    var lastRefreshTime by mutableStateOf(0L)
    var cachedServerCount by mutableStateOf(0)
    var killSwitch by mutableStateOf(false)
    var bypassLocal by mutableStateOf(true)
    var bypassLan by mutableStateOf(true)
    var bypassChina by mutableStateOf(false)
    var bypassRussia by mutableStateOf(true)
    var blockAds by mutableStateOf(false)

    var splitTunnelEnabled by mutableStateOf(false)
    var splitTunnelOnly by mutableStateOf(false)
    var splitDomains by mutableStateOf<List<String>>(emptyList())

    var isImporting by mutableStateOf(false)
    var importError by mutableStateOf<String?>(null)
    var lastError by mutableStateOf<String?>(null)

    var subscriptionPlan by mutableStateOf("")
    var subscriptionExpiry by mutableStateOf("")
    var subscriptionUrl by mutableStateOf("")
    var telegramToken by mutableStateOf("")
    var isLoggedIn by mutableStateOf(false)
    var isLoadingUser by mutableStateOf(false)
    var userInfo by mutableStateOf<UserInfo?>(null)

    var isCheckingUpdate by mutableStateOf(false)
    var updateCheckError by mutableStateOf<String?>(null)
    var updateInfo by mutableStateOf<UpdateChecker.UpdateInfo?>(null)

    var autoSelectBestServer by mutableStateOf(false)
    var sortByPing by mutableStateOf(false)

    val servers = mutableStateListOf<Server>()
    val recentServers = mutableStateListOf<Server>()

    private val mainScope = CoroutineScope(SupervisorJob() + Dispatchers.Main)
    private val ioScope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private var timerJob: Job? = null
    private var autoRefreshJob: Job? = null
    private var monitor: TrafficMonitor? = null
    private var lastStreamUpdate = 0L
    private var lastConfig = ""

    private val apiClient = RedPillApiClient()

    fun init() {
        dataDir = File(System.getenv("APPDATA") ?: System.getProperty("user.home"), "RedShift").apply { mkdirs() }
        store = SettingsStore.forAppData(File(System.getenv("APPDATA") ?: System.getProperty("user.home")))
        runner = SingBoxRunner(dataDir)

        selectedServerId = store.selectedServerId.value
        subscriptionUrl = store.subscriptionUrl.value
        autoReconnect = store.autoReconnect.value
        autoRefresh = store.autoRefresh.value
        autoRefreshInterval = store.refreshIntervalHours.value
        lastRefreshTime = store.lastRefreshTime.value
        cachedServerCount = store.cachedServersCount.value
        startOnBoot = store.startOnBoot.value
        routingMode = RoutingMode.fromWire(store.routingMode.value)
        bypassRussia = store.bypassRussia.value
        bypassChina = store.bypassChina.value
        bypassLocal = store.bypassLocal.value
        bypassLan = store.bypassLan.value
        blockAds = store.blockAds.value
        autoSelectBestServer = store.autoSelectBest.value
        sortByPing = store.sortByPing.value
        splitTunnelEnabled = store.splitTunnelEnabled.value
        splitTunnelOnly = store.splitTunnelOnly.value
        splitDomains = store.splitDomainsRaw.value.split('\n').map { it.trim() }.filter { it.isNotBlank() }

        subscriptionPlan = store.tariffName.value
        subscriptionExpiry = store.subscriptionExpiry.value
        val uid = store.userId.value
        if (uid.toIntOrNull() != null) {
            telegramToken = uid
            isLoggedIn = true
            refreshUserData(uid.toInt())
        }

        loadCachedServers()

        mainScope.launch {
            delay(1500)
            if (subscriptionUrl.startsWith("http") && !isLoggedIn) {
                importSubscription(subscriptionUrl)
            } else if (subscriptionUrl.startsWith("http")) {
                importSubscription(subscriptionUrl)
            }
        }
        mainScope.launch {
            delay(3000)
            pingAllServers()
        }
        startAutoRefreshJob()
    }

    private fun loadCachedServers() {
        val json = store.cachedServersJson.value
        if (json.isBlank()) return
        try {
            val arr = org.json.JSONArray(json)
            for (i in 0 until arr.length()) {
                val candidate = serverFromCacheObject(arr.getJSONObject(i))
                if (servers.any { it.id == candidate.id || it.sameEndpoint(candidate) || it.sameName(candidate) }) continue
                servers.add(candidate)
            }
        } catch (_: Exception) {}

        val cachedSelected = store.selectedServerId.value
        if (cachedSelected.isNotEmpty() && servers.none { it.id == cachedSelected } && servers.isNotEmpty()) {
            selectedServerId = servers.first().id
            store.setSelectedServerId(selectedServerId)
        } else if (cachedSelected.isNotEmpty()) {
            selectedServerId = cachedSelected
        }
    }

    private fun Server.sameEndpoint(other: Server): Boolean {
        val proto = protocol.uppercase().filter { it.isLetterOrDigit() }
        val otherProto = other.protocol.uppercase().filter { it.isLetterOrDigit() }
        return address.isNotBlank() && port > 0 && address == other.address && port == other.port && proto == otherProto
    }

    private fun Server.sameName(other: Server): Boolean {
        val protoFamily = protocol.uppercase().substringBefore('+').trim()
        val otherFamily = other.protocol.uppercase().substringBefore('+').trim()
        if (protoFamily != otherFamily) return false
        if (name.isBlank() || other.name.isBlank()) return false
        return name.uppercase().trim().filter { it.isLetterOrDigit() || it == ' ' }.trim() ==
            other.name.uppercase().trim().filter { it.isLetterOrDigit() || it == ' ' }.trim()
    }

    private fun serverFromCacheObject(obj: org.json.JSONObject): Server = Server(
        id = obj.getString("id"),
        name = obj.optString("name", ""),
        protocol = obj.optString("protocol", ""),
        address = obj.optString("address", ""),
        port = obj.optInt("port", 443),
        flag = obj.optString("flag", "\uD83C\uDF10"),
        subscriptionUrl = obj.optString("url", ""),
        uuid = obj.optString("uuid", ""),
        password = obj.optString("password", ""),
        flow = obj.optString("flow", ""),
        encryption = obj.optString("encryption", "none"),
        network = obj.optString("network", "tcp"),
        tls = obj.optBoolean("tls", false),
        sni = obj.optString("sni", ""),
        publicKey = obj.optString("publicKey", ""),
        shortId = obj.optString("shortId", ""),
        fingerprint = obj.optString("fingerprint", "chrome"),
        privateKey = obj.optString("privateKey", ""),
        presharedKey = obj.optString("presharedKey", ""),
        serverPublicKey = obj.optString("serverPublicKey", ""),
        localAddress = obj.optString("localAddress", ""),
        mtu = obj.optInt("mtu", 1420),
        awgParams = obj.optString("awgParams", ""),
        dns = obj.optString("dns", ""),
        path = obj.optString("path", ""),
        host = obj.optString("host", ""),
        extra = obj.optString("extra", ""),
        alpn = obj.optString("alpn", "")
    )

    fun getSelectedServer(): Server? = servers.find { it.id == selectedServerId }

    fun selectServer(id: String) {
        selectedServerId = id
        store.setSelectedServerId(id)
    }

    fun applyAutoReconnect(enabled: Boolean) {
        autoReconnect = enabled
        store.setAutoReconnect(enabled)
    }

    fun applyStartOnBoot(enabled: Boolean) {
        startOnBoot = enabled
        store.setStartOnBoot(enabled)
        applyRunAtStartup(enabled)
    }

    fun setAutoSelectBest(enabled: Boolean) {
        autoSelectBestServer = enabled
        store.setAutoSelectBest(enabled)
    }

    fun setAutoRefreshEnabled(enabled: Boolean, intervalHours: Int) {
        autoRefresh = enabled
        autoRefreshInterval = intervalHours.coerceIn(1, 168)
        store.setAutoRefresh(enabled)
        store.setRefreshIntervalHours(autoRefreshInterval)
        startAutoRefreshJob()
    }

    private fun startAutoRefreshJob() {
        autoRefreshJob?.cancel()
        autoRefreshJob = null
        if (!autoRefresh || autoRefreshInterval <= 0 || !subscriptionUrl.startsWith("http")) return
        autoRefreshJob = mainScope.launch {
            while (isActive) {
                val next = lastRefreshTime + autoRefreshInterval * 3_600_000L
                val wait = (next - System.currentTimeMillis()).coerceAtLeast(60_000L)
                delay(wait)
                if (isActive && subscriptionUrl.startsWith("http") && !isImporting) {
                    importSubscription(subscriptionUrl)
                }
            }
        }
    }

    private fun applyRunAtStartup(enabled: Boolean) {
        try {
            val command = if (enabled) {
                listOf(
                    "reg", "add", STARTUP_REG_KEY,
                    "/v", "RedShift", "/t", "REG_SZ",
                    "/d", "\"${currentExePath()}\"", "/f"
                )
            } else {
                listOf("reg", "delete", STARTUP_REG_KEY, "/v", "RedShift", "/f")
            }
            ProcessBuilder(command).redirectErrorStream(true).start()
        } catch (_: Exception) {}
    }

    private fun currentExePath(): String {
        return try {
            val javaHome = File(System.getProperty("java.home"))
            val candidates = buildList {
                add(javaHome.parentFile.resolve("RedShift.exe"))
                add(File(System.getProperty("user.dir")).resolve("RedShift.exe"))
                val command = ProcessHandle.current().info().command().orElse("")
                if (command.isNotBlank()) add(File(command))
            }
            (candidates.firstOrNull { it.exists() } ?: javaHome.resolve("bin/java.exe")).absolutePath
        } catch (_: Exception) {
            "java"
        }
    }

    fun removeServer(id: String) {
        servers.removeAll { it.id == id }
        if (selectedServerId == id) {
            selectedServerId = servers.firstOrNull()?.id ?: ""
            store.setSelectedServerId(selectedServerId)
        }
        store.setCachedServersJson(buildCacheJson(servers.map { it.toSubServer() }))
        store.setCachedServersCount(servers.size)
        cachedServerCount = servers.size
    }

    fun resetDefaultData() {
        if (connectionState != ConnectionState.DISCONNECTED) {
            runner.stop()
            SystemProxy.disable()
            stopSessionTimer()
            connectionState = ConnectionState.DISCONNECTED
        }
        subscriptionUrl = ""
        store.setSubscriptionUrl("")
        telegramToken = ""
        isLoggedIn = false
        userInfo = null
        store.setUserId("")
        subscriptionPlan = ""
        subscriptionExpiry = ""
        store.setTariffName("")
        store.setSubscriptionExpiry("")
        servers.clear()
        store.setCachedServersJson("")
        store.setCachedServersCount(0)
        cachedServerCount = 0
        lastRefreshTime = 0L
        store.setLastRefreshTime(0L)
        selectedServerId = ""
        store.setSelectedServerId("")
        applyRoutingMode(RoutingMode.RULE)
        applyBlockAds(false)
        applyBypassChina(false)
        applySplitEnabled(false)
        applySplitOnly(false)
        splitDomains = emptyList()
        store.setSplitDomains("")
        startAutoRefreshJob()
    }

    fun logout() {
        telegramToken = ""
        isLoggedIn = false
        userInfo = null
        store.setUserId("")
    }

    fun checkForUpdates() {
        if (isCheckingUpdate) return
        isCheckingUpdate = true
        updateCheckError = null
        mainScope.launch {
            val info = withContext(Dispatchers.IO) { UpdateChecker.checkLatest() }
            isCheckingUpdate = false
            when {
                info != null && UpdateChecker.isNewerVersion(info.versionName, APP_VERSION) -> updateInfo = info
                info != null -> updateCheckError = "up_to_date"
                else -> updateCheckError = "error"
            }
        }
    }

    fun clearUpdateDialog() {
        updateInfo = null
        updateCheckError = null
    }

    fun shutdown() {
        if (connectionState != ConnectionState.DISCONNECTED) {
            runner.stop()
            SystemProxy.disable()
        }
        autoRefreshJob?.cancel()
        autoRefreshJob = null
        timerJob?.cancel()
        timerJob = null
        monitor?.stop()
        monitor = null
    }

    fun isAmneziaServer(server: Server?): Boolean {
        val p = server?.protocol?.uppercase() ?: return false
        return p.contains("AMNEZIA") || p.contains("AWG") || p.contains("WIREGUARD") || p == "WG"
    }

    private fun Server.toSubServer(): SubServer = SubServer(
        id = id,
        name = name,
        protocol = protocol,
        address = address,
        port = port,
        flag = flag,
        uuid = uuid,
        password = password,
        flow = flow,
        encryption = encryption,
        network = network,
        tls = tls,
        sni = sni,
        publicKey = publicKey,
        shortId = shortId,
        fingerprint = fingerprint,
        privateKey = privateKey,
        presharedKey = presharedKey,
        serverPublicKey = serverPublicKey,
        localAddress = localAddress,
        mtu = mtu,
        awgParams = awgParams,
        dns = dns,
        path = path,
        host = host,
        extra = extra,
        alpn = alpn
    )

    fun refreshUserData(tgId: Int) {
        isLoadingUser = true
        ioScope.launch {
            val user = apiClient.getUser(tgId)
            withContext(Dispatchers.Main) {
                isLoadingUser = false
            }
            if (user != null) {
                withContext(Dispatchers.Main) {
                    userInfo = user
                    telegramToken = tgId.toString()
                    isLoggedIn = true
                    user.subscription?.tariff?.let { subscriptionPlan = it; store.setTariffName(it) }
                    user.subscription?.expiresAt?.let {
                        val exp = it.take(10)
                        if (exp.isNotBlank() && exp != "N/A") {
                            subscriptionExpiry = exp
                            store.setSubscriptionExpiry(exp)
                        }
                    }
                }
            }
        }
    }

    fun applyRoutingMode(mode: RoutingMode) {
        routingMode = mode
        store.setRoutingMode(mode.wireValue)
    }

    fun applyBlockAds(enabled: Boolean) {
        blockAds = enabled
        store.setBlockAds(enabled)
    }

    fun applyBypassChina(enabled: Boolean) {
        bypassChina = enabled
        store.setBypassChina(enabled)
    }

    fun applySplitEnabled(enabled: Boolean) {
        splitTunnelEnabled = enabled
        store.setSplitTunnelEnabled(enabled)
    }

    fun applySplitOnly(only: Boolean) {
        splitTunnelOnly = only
        store.setSplitTunnelOnly(only)
    }

    fun addSplitDomain(domain: String) {
        val d = domain.trim().lowercase().removePrefix("*.").removePrefix("http://").removePrefix("https://")
        if (d.isBlank() || splitDomains.contains(d)) return
        splitDomains = splitDomains + d
        store.setSplitDomains(splitDomains.joinToString("\n"))
    }

    fun removeSplitDomain(domain: String) {
        splitDomains = splitDomains - domain
        store.setSplitDomains(splitDomains.joinToString("\n"))
    }

    fun importSubscription(url: String) {
        if (url.isBlank() || isImporting) return
        isImporting = true
        importError = null

        mainScope.launch {
            val result = SubscriptionClient().fetchSubscription(url)
            if (result.error.isNotEmpty()) {
                importError = result.error
            } else if (result.servers.isNotEmpty()) {
                servers.removeAll { it.subscriptionUrl == url }
                addServersFromSubResult(result.servers, url)
                val first = result.servers.first()
                if (servers.any { it.id == first.id }) {
                    selectedServerId = first.id
                    store.setSelectedServerId(first.id)
                }
                cacheServersToStore(result.servers, url)
                subscriptionUrl = url
                store.setSubscriptionUrl(url)

                val profile = result.profileInfo
                if (profile != null) {
                    processProfile(profile)
                }
                resolveAccount(url, profile)
                pingAllServers()
            } else {
                importError = "No servers found in subscription"
            }
            isImporting = false
        }
    }

    private fun processProfile(profile: com.redshift.desktop.service.ProfileInfo) {
        if (profile.expiry > 0) {
            val sdf = java.text.SimpleDateFormat("dd MMM yyyy", java.util.Locale.forLanguageTag("ru-RU"))
            subscriptionExpiry = sdf.format(java.util.Date(profile.expiry * 1000))
            store.setSubscriptionExpiry(subscriptionExpiry)
            store.setSubscriptionExpiryTs(profile.expiry * 1000)
        }
        if (profile.total > 0) {
            val usedMb = (profile.download + profile.upload) / (1024.0 * 1024.0)
            val totalMb = profile.total / (1024.0 * 1024.0)
            totalDataUsedMb = usedMb
            if (subscriptionPlan.isBlank()) {
                subscriptionPlan = "Data: %.1f / %.1f GB".format(usedMb / 1024.0, totalMb / 1024.0)
                store.setTariffName(subscriptionPlan)
            }
        }
        if (subscriptionPlan.isBlank() && profile.plan.isNotBlank()) {
            subscriptionPlan = profile.plan
            store.setTariffName(subscriptionPlan)
        }
        if ((subscriptionExpiry.isBlank() || subscriptionExpiry == "N/A") && profile.expiresAt.isNotBlank()) {
            val exp = profile.expiresAt.take(10)
            if (exp != "N/A") {
                subscriptionExpiry = exp
                store.setSubscriptionExpiry(exp)
            }
        }
    }

    private fun resolveAccount(url: String, profile: com.redshift.desktop.service.ProfileInfo?) {
        val userIdFromUrl = url.substringAfterLast("/").substringBefore("?").trim().toIntOrNull()
        val usernameId = profile?.username?.trim()?.toIntOrNull()
        val resolvedUserId = userIdFromUrl ?: usernameId ?: telegramToken.toIntOrNull()
        if (resolvedUserId != null) {
            telegramToken = resolvedUserId.toString()
            isLoggedIn = true
            store.setUserId(resolvedUserId.toString())
            if (userInfo == null || subscriptionPlan.isBlank()) {
                refreshUserData(resolvedUserId)
            }
        } else if (userIdFromUrl == null) {
            store.setUserId(url.substringAfterLast("/").substringBefore("?").trim())
        }
    }

    private fun addServersFromSubResult(subServers: List<SubServer>, subUrl: String) {
        val nameCount = HashMap<String, Int>()
        for (sub in subServers) {
            var name = sub.name
            val count = nameCount.getOrDefault(name, 0)
            nameCount[name] = count + 1
            if (count > 0) name = "$name (${SubscriptionClient.deriveRegionFromAddress(sub.address)})"
            val flag = sub.flag
            val id = if (count > 0) "${sub.id}_$count" else sub.id
            val candidate = Server(
                id = id,
                flag = flag,
                name = name,
                protocol = sub.protocol,
                address = sub.address,
                port = sub.port,
                subscriptionUrl = subUrl,
                uuid = sub.uuid,
                password = sub.password,
                flow = sub.flow,
                encryption = sub.encryption,
                network = sub.network,
                tls = sub.tls,
                sni = sub.sni,
                publicKey = sub.publicKey,
                shortId = sub.shortId,
                fingerprint = sub.fingerprint,
                privateKey = sub.privateKey,
                presharedKey = sub.presharedKey,
                serverPublicKey = sub.serverPublicKey,
                localAddress = sub.localAddress,
                mtu = sub.mtu,
                awgParams = sub.awgParams,
                dns = sub.dns,
                path = sub.path,
                host = sub.host,
                extra = sub.extra,
                alpn = sub.alpn
            )
            if (servers.none { it.id == id || it.sameEndpoint(candidate) || it.sameName(candidate) }) {
                servers.add(candidate)
            }
        }
    }

    private fun cacheServersToStore(serverList: List<SubServer>, subUrl: String) {
        store.setCachedServersJson(buildCacheJson(serverList, subUrl))
        store.setCachedServersCount(servers.size)
        store.setLastRefreshTime(System.currentTimeMillis())
        cachedServerCount = servers.size
        lastRefreshTime = System.currentTimeMillis()
    }

    private fun buildCacheJson(serverList: List<SubServer>, subUrl: String = ""): String {
        val arr = org.json.JSONArray()
        for (sub in serverList) {
            arr.put(org.json.JSONObject().apply {
                put("id", sub.id)
                put("name", sub.name)
                put("protocol", sub.protocol)
                put("address", sub.address)
                put("port", sub.port)
                put("flag", sub.flag)
                put("url", if (subUrl.isNotBlank()) subUrl else sub.id)
                put("uuid", sub.uuid)
                put("password", sub.password)
                put("flow", sub.flow)
                put("encryption", sub.encryption)
                put("network", sub.network)
                put("tls", sub.tls)
                put("sni", sub.sni)
                put("publicKey", sub.publicKey)
                put("shortId", sub.shortId)
                put("fingerprint", sub.fingerprint)
                put("privateKey", sub.privateKey)
                put("presharedKey", sub.presharedKey)
                put("serverPublicKey", sub.serverPublicKey)
                put("localAddress", sub.localAddress)
                put("mtu", sub.mtu)
                put("awgParams", sub.awgParams)
                put("dns", sub.dns)
                put("path", sub.path)
                put("host", sub.host)
                put("extra", sub.extra)
                put("alpn", sub.alpn)
            })
        }
        return arr.toString()
    }

    fun pingAllServers() {
        val snapshot = servers.toList()
        ioScope.launch {
            for (server in snapshot) {
                val ms = ServerPinger.ping(server.address, server.port, server.protocol)
                val index = servers.indexOfFirst { it.id == server.id }
                if (index >= 0) {
                    servers[index] = servers[index].copy(latency = ms)
                }
            }
            if (autoSelectBestServer && connectionState == ConnectionState.DISCONNECTED) {
                val best = servers.filter { it.latency > 0 }.minByOrNull { it.latency }
                if (best != null && !isConnecting()) {
                    selectServer(best.id)
                }
            }
        }
    }

    private fun isConnecting(): Boolean = connectionState == ConnectionState.CONNECTING

    fun toggleVpn() {
        when (connectionState) {
            ConnectionState.DISCONNECTED -> connect()
            ConnectionState.CONNECTED, ConnectionState.CONNECTING -> disconnect()
        }
    }

    private fun connect() {
        val server = getSelectedServer()
        if (server == null) {
            lastError = "Select a server first"
            return
        }
        connectionState = ConnectionState.CONNECTING
        lastError = null

        ioScope.launch {
            try {
                if (!runner.engineExists()) {
                    withContext(Dispatchers.Main) {
                        connectionState = ConnectionState.DISCONNECTED
                        lastError = "Engine not found: ${runner.engineFile.absolutePath}"
                    }
                    return@launch
                }

                val sub = server.toSubServer()
                val config = withContext(Dispatchers.IO) {
                    SingBoxConfigGenerator().generateDesktopConfig(
                        sub,
                        SingBoxConfigGenerator.SOCKS_PORT,
                        if (splitTunnelEnabled) splitDomains else emptyList(),
                        splitTunnelEnabled && splitTunnelOnly,
                        routingMode.wireValue,
                        bypassRussia = true,
                        bypassChina = false,
                        blockAds
                    )
                }
                if (!runner.start(config)) {
                    withContext(Dispatchers.Main) {
                        connectionState = ConnectionState.DISCONNECTED
                        lastError = "sing-box failed to start"
                    }
                    return@launch
                }
                SystemProxy.enable(port = SingBoxConfigGenerator.SOCKS_PORT)

                withContext(Dispatchers.Main) {
                    connectionState = ConnectionState.CONNECTED
                    totalDataUsedMb = 0.0
                    sessionDurationSeconds = 0L
                    startSessionTimer()
                }
            } catch (e: Exception) {
                withContext(Dispatchers.Main) {
                    connectionState = ConnectionState.DISCONNECTED
                    lastError = e.message
                }
            }
        }
    }

    private fun disconnect() {
        connectionState = ConnectionState.CONNECTING
        ioScope.launch {
            runner.stop()
            SystemProxy.disable()
            withContext(Dispatchers.Main) {
                stopSessionTimer()
                connectionState = ConnectionState.DISCONNECTED
                lastConfig = ""
            }
        }
    }

    private fun startSessionTimer() {
        stopSessionTimer()
        lastStreamUpdate = 0L
        val mon = monitor ?: TrafficMonitor().also { monitor = it }
        var streamUp = 0.0
        var streamDown = 0.0
        mon.start(object : TrafficMonitor.Listener {
            override fun onTrafficUpdate(upBps: Long, downBps: Long) {
                uploadSpeed = upBps / 1024.0
                downloadSpeed = downBps / 1024.0
                streamUp += upBps
                streamDown += downBps
                totalDataUsedMb = (streamUp + streamDown) / (1024.0 * 1024.0)
                lastStreamUpdate = System.currentTimeMillis()
            }
        })
        timerJob = mainScope.launch {
            while (connectionState == ConnectionState.CONNECTED && isActive) {
                delay(1000)
                sessionDurationSeconds++
                if (System.currentTimeMillis() - lastStreamUpdate > 3000) {
                    uploadSpeed = 0.0
                    downloadSpeed = 0.0
                }
            }
            mon.stop()
        }
    }

    private fun stopSessionTimer() {
        timerJob?.cancel()
        timerJob = null
        monitor?.stop()
        sessionDurationSeconds = 0L
    }
}
