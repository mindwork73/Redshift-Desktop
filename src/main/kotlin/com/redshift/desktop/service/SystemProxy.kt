package com.redshift.desktop.service

import com.sun.jna.Library
import com.sun.jna.Native
import com.sun.jna.Pointer
import com.sun.jna.platform.win32.Advapi32Util
import com.sun.jna.platform.win32.WinReg

/**
 * System proxy control for Windows via WinINET.
 *
 * The OS "proxy" is a per-user flag in the WinINET registry key plus a
 * WinInet refresh notification. No admin rights needed (HKCU only).
 * Apps that read WinINET settings (IE, Edge legacy, most system-proxy-aware
 * software) will then route their traffic through the local sing-box port.
 */
object SystemProxy {

    private const val INTERNET_SETTINGS_KEY = "Software\\Microsoft\\Windows\\CurrentVersion\\Internet Settings"

    interface Wininet : Library {
        fun InternetSetOption(hInternet: Pointer?, dwOption: Int, lpBuffer: Pointer?, dwBufferLength: Int): Boolean

        companion object {
            val INSTANCE: Wininet = Native.load("wininet", Wininet::class.java)
            const val INTERNET_OPTION_SETTINGS_CHANGED = 39
            const val INTERNET_OPTION_REFRESH = 37
        }
    }

    fun enable(host: String = "127.0.0.1", port: Int = SingBoxConfigGenerator.SOCKS_PORT): Boolean {
        return try {
            Advapi32Util.registrySetIntValue(WinReg.HKEY_CURRENT_USER, INTERNET_SETTINGS_KEY, "ProxyEnable", 1)
            Advapi32Util.registrySetStringValue(WinReg.HKEY_CURRENT_USER, INTERNET_SETTINGS_KEY, "ProxyServer", "$host:$port")
            notifySettingsChanged()
            true
        } catch (_: Exception) {
            false
        }
    }

    fun disable(): Boolean {
        return try {
            Advapi32Util.registrySetIntValue(WinReg.HKEY_CURRENT_USER, INTERNET_SETTINGS_KEY, "ProxyEnable", 0)
            notifySettingsChanged()
            true
        } catch (_: Exception) {
            false
        }
    }

    fun isEnabled(): Boolean {
        return try {
            Advapi32Util.registryGetIntValue(WinReg.HKEY_CURRENT_USER, INTERNET_SETTINGS_KEY, "ProxyEnable") == 1
        } catch (_: Exception) {
            false
        }
    }

    private fun notifySettingsChanged() {
        try {
            Wininet.INSTANCE.InternetSetOption(null, Wininet.INTERNET_OPTION_SETTINGS_CHANGED, null, 0)
            Wininet.INSTANCE.InternetSetOption(null, Wininet.INTERNET_OPTION_REFRESH, null, 0)
        } catch (_: Exception) {}
    }
}