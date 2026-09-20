package com.redshift.desktop.service

import java.io.File
import java.net.InetSocketAddress
import java.net.Socket

class SingBoxRunner(private val dataDir: File) {

    private var process: Process? = null
    private var configPath: File? = null

    companion object {
        const val LISTEN_HOST = "127.0.0.1"
        const val LISTEN_PORT = SingBoxConfigGenerator.SOCKS_PORT

        fun resolveEngine(): File {
            val candidates = listOf(
                File(System.getProperty("user.dir"), "engine/sing-box.exe"),
                File(System.getProperty("user.dir"), "sing-box.exe"),
                File(System.getenv("APPDATA") ?: "", "RedShift/engine/sing-box.exe"),
                File(System.getProperty("java.home"), "../../bin/sing-box.exe")
            )
            return candidates.firstOrNull { it.exists() } ?: candidates[0]
        }
    }

    val engineFile: File by lazy { resolveEngine() }

    fun engineExists(): Boolean = engineFile.exists()

    fun isRunning(): Boolean {
        val p = process
        val alive = p != null && p.isAlive
        return alive && portListening(LISTEN_PORT)
    }

    fun portListening(port: Int): Boolean {
        return try {
            Socket().use { it.connect(InetSocketAddress(LISTEN_HOST, port), 300); true }
        } catch (_: Exception) {
            false
        }
    }

    /** Writes the config then boots the engine; returns true once mixed-in listens. */
    fun start(config: String): Boolean {
        stop()
        try {
            val dir = File(dataDir, "singbox").apply { mkdirs() }
            val cfg = File(dir, "config.json")
            cfg.writeText(config)
            configPath = cfg

            val logFile = File(dir, "engine.log")
            val pb = ProcessBuilder(engineFile.absolutePath, "run", "-c", cfg.absolutePath, "-D", dataDir.absolutePath)
            pb.redirectErrorStream(true)
            pb.redirectOutput(ProcessBuilder.Redirect.appendTo(logFile))
            process = pb.start()

            val deadline = System.currentTimeMillis() + 15000
            while (System.currentTimeMillis() < deadline) {
                if (process?.isAlive != true) return false
                if (portListening(LISTEN_PORT)) return true
                Thread.sleep(200)
            }
            return false
        } catch (_: Exception) {
            stop()
            return false
        }
    }

    fun stop() {
        val p = process ?: return
        process = null
        try { p.destroy() } catch (_: Exception) {}
        try {
            if (p.isAlive) {
                val deadline = System.currentTimeMillis() + 3000
                while (System.currentTimeMillis() < deadline && p.isAlive) Thread.sleep(100)
            }
        } catch (_: Exception) {}
        if (p.isAlive) {
            try { p.destroyForcibly() } catch (_: Exception) {}
        }
    }

    fun engineLog(): String {
        val cfg = configPath ?: return ""
        return try {
            val f = File(File(dataDir, "singbox"), "engine.log")
            if (f.exists()) f.readText().takeLast(4000) else "no log"
        } catch (_: Exception) { "" }
    }
}