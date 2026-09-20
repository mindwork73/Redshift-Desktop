package com.redshift.desktop.service

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONObject
import java.util.concurrent.TimeUnit

data class SubInfo(
    val id: Int,
    val tariff: String,
    val status: String,
    val region: String,
    val devicesLimit: Int,
    val startsAt: String,
    val expiresAt: String,
    val devices: List<DeviceInfo> = emptyList()
)

data class DeviceInfo(
    val id: Int,
    val subscriptionId: Int,
    val userId: Int,
    val deviceIndex: Int,
    val deviceName: String,
    val region: String,
    val status: String
)

data class UserInfo(
    val userId: Int,
    val username: String,
    val createdAt: String,
    val subscription: SubInfo?,
    val deviceCount: Int
)

class RedPillApiClient(
    private val baseUrl: String = "https://api.redpillcloud.ru",
    private val adminToken: String = ""
) {
    private val client = OkHttpClient.Builder()
        .connectTimeout(10, TimeUnit.SECONDS)
        .readTimeout(15, TimeUnit.SECONDS)
        .build()

    suspend fun ping(): Boolean = withContext(Dispatchers.IO) {
        try {
            val req = Request.Builder().url("$baseUrl/api/v1/ping").build()
            val resp = client.newCall(req).execute()
            resp.use { it.isSuccessful }
        } catch (_: Exception) { false }
    }

    suspend fun getUser(tgId: Int): UserInfo? = withContext(Dispatchers.IO) {
        try {
            val req = Request.Builder().url("$baseUrl/api/v1/user/$tgId").build()
            val resp = client.newCall(req).execute()
            if (!resp.isSuccessful) return@withContext null
            resp.use {
                val json = JSONObject(it.body!!.string())
                val subJson = json.optJSONObject("subscription")
                UserInfo(
                    userId = json.getInt("user_id"),
                    username = json.optString("username", ""),
                    createdAt = json.optString("created_at", ""),
                    subscription = subJson?.let { parseSubInfo(it) },
                    deviceCount = json.optInt("device_count", 0)
                )
            }
        } catch (_: Exception) { null }
    }

    suspend fun getSubscription(tgId: Int): SubInfo? = withContext(Dispatchers.IO) {
        try {
            val req = Request.Builder().url("$baseUrl/api/v1/user/$tgId/subscription").build()
            val resp = client.newCall(req).execute()
            if (!resp.isSuccessful) return@withContext null
            resp.use {
                parseSubInfo(JSONObject(it.body!!.string()))
            }
        } catch (_: Exception) { null }
    }

    suspend fun adminGrant(userId: Int, tariff: String = "pro_1m", days: Int = 30, region: String = "nl"): JSONObject? =
        adminPost("/api/v1/admin/user/grant", JSONObject().apply {
            put("user_id", userId)
            put("tariff", tariff)
            put("days", days)
            put("region", region)
        })

    suspend fun adminExtend(userId: Int, days: Int = 30): JSONObject? = adminPost("/api/v1/admin/user/extend", JSONObject().apply {
        put("user_id", userId)
        put("days", days)
    })

    suspend fun adminRevoke(userId: Int): JSONObject? = adminPost("/api/v1/admin/user/revoke", JSONObject().apply {
        put("user_id", userId)
    })

    suspend fun adminReissue(userId: Int, deviceIndex: Int = 0, region: String = "nl"): JSONObject? =
        adminPost("/api/v1/admin/user/reissue", JSONObject().apply {
            put("user_id", userId)
            put("device_index", deviceIndex)
            put("region", region)
        })

    private suspend fun adminPost(path: String, body: JSONObject): JSONObject? = withContext(Dispatchers.IO) {
        try {
            val jsonType = "application/json; charset=utf-8".toMediaType()
            val req = Request.Builder()
                .url("$baseUrl$path")
                .header("token", adminToken)
                .post(body.toString().toRequestBody(jsonType))
                .build()
            val resp = client.newCall(req).execute()
            if (!resp.isSuccessful) return@withContext null
            resp.use { JSONObject(it.body!!.string()) }
        } catch (_: Exception) { null }
    }

    private fun parseSubInfo(json: JSONObject): SubInfo = SubInfo(
        id = json.getInt("id"),
        tariff = json.optString("tariff", ""),
        status = json.optString("status", ""),
        region = json.optString("region", ""),
        devicesLimit = json.optInt("devices_limit", 1),
        startsAt = json.optString("starts_at", ""),
        expiresAt = json.optString("expires_at", "")
    )
}