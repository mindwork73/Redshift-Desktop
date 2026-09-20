package com.redshift.desktop.service

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import okhttp3.OkHttpClient
import okhttp3.Request
import org.json.JSONObject
import java.util.concurrent.TimeUnit

object UpdateChecker {

    const val REPO = "mindwork73/Redshift-Desktop"
    val API_URL = "https://api.github.com/repos/$REPO/releases/latest"

    data class UpdateInfo(
        val versionName: String,
        val tagName: String,
        val changelog: String,
        val assetUrl: String,
        val sizeBytes: Long
    )

    private val client = OkHttpClient.Builder()
        .connectTimeout(10, TimeUnit.SECONDS)
        .readTimeout(20, TimeUnit.SECONDS)
        .followRedirects(true)
        .build()

    fun isNewerVersion(latest: String, installed: String): Boolean {
        fun parts(v: String): List<Int> {
            val clean = v.trim().lowercase().removePrefix("v")
            val body = clean.substringBefore('-').substringBefore('+')
            return body.split('.').mapNotNull { it.toIntOrNull() }
        }
        val a = parts(latest)
        val b = parts(installed)
        val max = maxOf(a.size, b.size)
        for (i in 0 until max) {
            val av = a.getOrElse(i) { 0 }
            val bv = b.getOrElse(i) { 0 }
            if (av != bv) return av > bv
        }
        return false
    }

    suspend fun checkLatest(): UpdateInfo? = withContext(Dispatchers.IO) {
        try {
            val req = Request.Builder().url(API_URL)
                .header("User-Agent", "RedShift/0.1.0")
                .build()
            val resp = client.newCall(req).execute()
            if (!resp.isSuccessful) return@withContext null
            resp.use {
                val json = JSONObject(it.body!!.string())
                val tag = json.optString("tag_name", "").removePrefix("v")
                val assets = json.optJSONArray("assets")
                var assetUrl = ""
                var sizeBytes = 0L
                if (assets != null) {
                    for (i in 0 until assets.length()) {
                        val a = assets.getJSONObject(i)
                        val name = a.optString("name", "")
                        if (name.endsWith(".exe") || name.endsWith(".msi") || name.endsWith(".apk")) {
                            assetUrl = a.optString("browser_download_url", "")
                            sizeBytes = a.optLong("size", 0L)
                            break
                        }
                    }
                }
                if (assetUrl.isBlank()) return@withContext null
                UpdateInfo(
                    versionName = tag,
                    tagName = json.optString("tag_name", tag),
                    changelog = json.optString("body", ""),
                    assetUrl = assetUrl,
                    sizeBytes = sizeBytes
                )
            }
        } catch (_: Exception) {
            null
        }
    }
}