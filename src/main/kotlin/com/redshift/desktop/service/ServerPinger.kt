package com.redshift.desktop.service

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import java.io.DataInputStream
import java.io.DataOutputStream
import java.net.InetSocketAddress
import java.net.Socket

object ServerPinger {

    data class PingResult(val latencyMs: Int, val method: String)

    fun isUdpBased(protocol: String): Boolean {
        val p = protocol.uppercase()
        return p.contains("HYSTERIA") || p.contains("HY2") ||
            p.contains("AMNEZIA") || p.contains("AWG") ||
            p.contains("WIREGUARD") || p == "WG"
    }

    suspend fun ping(server: SubServer): Int = ping(server.address, server.port, server.protocol)

    suspend fun ping(host: String, port: Int, protocol: String = ""): Int = withContext(Dispatchers.IO) {
        val isUdpProto = isUdpBased(protocol)
        if (isUdpProto) {
            icmpPing(host) ?: tcpPing(host, port) ?: -1
        } else {
            tcpPing(host, port) ?: icmpPing(host) ?: -1
        }
    }

    private fun icmpPing(host: String): Int? {
        return try {
            val proc = ProcessBuilder("ping.exe", "-n", "1", "-w", "2000", cleanedHost(host))
                .redirectErrorStream(true)
                .start()
            val output = proc.inputStream.bufferedReader().readText()
            proc.waitFor()
            val regex = Regex("time[=<]([0-9.]+)\\s*ms|time[=]([0-9]+)")
            regex.find(output)?.groupValues?.let { g ->
                val ms = if (g[1].isNotEmpty()) g[1].toDoubleOrNull() else g[2].toDoubleOrNull()
                ms?.toInt()?.coerceAtLeast(1)
            }
        } catch (_: Exception) {
            null
        }
    }

    private fun cleanedHost(host: String): String {
        var h = host.trim().lowercase().removePrefix("https://").removePrefix("http://")
        val slash = h.indexOf('/')
        if (slash > 0) h = h.substring(0, slash)
        return h
    }

    private fun tcpPing(host: String, port: Int): Int? {
        return try {
            val start = System.currentTimeMillis()
            val socket = Socket()
            socket.connect(InetSocketAddress(host, port), 3000)
            socket.close()
            val elapsed = System.currentTimeMillis() - start
            elapsed.toInt().coerceAtLeast(1)
        } catch (_: Exception) {
            null
        }
    }
}