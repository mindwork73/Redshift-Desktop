package com.redshift.desktop.ui

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale

enum class AppLanguage(val code: String, val nativeName: String) {
    RU("ru", "Русский"),
    EN("en", "English");

    companion object {
        fun fromCode(raw: String?): AppLanguage =
            entries.firstOrNull { it.code.equals(raw, ignoreCase = true) } ?: RU
    }
}

/**
 * Compact desktop localization. All visible strings go through [t]; keys mirror the
 * mobile `Localization` dictionary so the port stays 1:1.
 */
object LocalizationState {

    var currentLanguage by mutableStateOf(AppLanguage.RU)
        private set

    fun setLanguage(language: AppLanguage) {
        currentLanguage = language
        System.setProperty("redshift.lang", language.code)
    }

    fun getString(key: String, lang: AppLanguage = currentLanguage): String =
        strings[lang]?.get(key) ?: strings[AppLanguage.RU]?.get(key) ?: key

    fun formatNumber(value: Double): String = when (currentLanguage) {
        AppLanguage.RU -> String.format(Locale.US, "%.1f", value)
        AppLanguage.EN -> String.format(Locale.US, "%.1f", value)
    }

    fun formatSpeed(value: Double): String = String.format(Locale.US, "%.0f", value)

    fun formatDate(timestampMillis: Long): String {
        if (timestampMillis <= 0) return t("never")
        val pattern = if (currentLanguage == AppLanguage.RU) "dd MMM yyyy" else "MMM dd, yyyy"
        return try {
            SimpleDateFormat(pattern, Locale.forLanguageTag(currentLanguage.code)).format(Date(timestampMillis))
        } catch (_: Exception) {
            timestampMillis.toString()
        }
    }

    fun getLayoutDirection(): androidx.compose.ui.unit.LayoutDirection =
        androidx.compose.ui.unit.LayoutDirection.Ltr
}

fun t(key: String): String = LocalizationState.getString(key)

private val strings: Map<AppLanguage, Map<String, String>> = mapOf(
    AppLanguage.RU to mapOf(
        "app_title" to "RedShift",
        "connected" to "Подключено",
        "connecting" to "Подключение…",
        "disconnected" to "Отключено",
        "status_secured" to "Ваше соединение защищено",
        "home_vpn_starting" to "VPN запускается…",
        "home_not_protected" to "VPN выключен, трафик не защищён",
        "home_status_protected" to "Защита активна",
        "status_not_protected" to "Защита не активна",
        "home_vpn_active" to "VPN активен",
        "home_vpn_idle" to "VPN в режиме ожидания",
        "session_traffic" to "Трафик сессии",
        "no_server_selected" to "Сервер не выбран",
        "download" to "Загрузка",
        "upload" to "Отдача",
        "ping" to "Пинг",
        "nav_home" to "Главная",
        "nav_servers" to "Серверы",
        "nav_settings" to "Настройки",
        "nav_profile" to "Профиль",
        "add_server_btn" to "Добавить сервер",
        "all_servers" to "Все серверы",
        "whitelist_servers" to "Основные серверы",
        "delete_server" to "Удалить сервер",
        "delete_server_confirm" to "Удалить этот сервер из списка?",
        "delete" to "Удалить",
        "cancel" to "Отмена",
        "empty_servers" to "Пока нет серверов",
        "empty_servers_desc" to "Импортируйте подписку, чтобы получить список серверов.",
        "add_subscription" to "Добавить подписку",
        "main_server" to "Основной",
        "server_active" to "Активен",
        "import_title" to "Импорт подписки",
        "import_hint" to "https://…",
        "paste" to "Вставить",
        "importing" to "Импорт…",
        "import_action" to "Импортировать",
        "subscription" to "Подписка",
        "no_subscription" to "Нет подписки",
        "subscription_plan" to "Тариф",
        "subscription_expiry" to "Действует до",
        "subscription_url" to "Ссылка",
        "subscription_refresh" to "Обновить подписку",
        "subscription_remove" to "Удалить подписку",
        "section_connection" to "Подключение",
        "start_on_boot" to "Запуск при старте Windows",
        "start_on_boot_desc" to "Автозапуск приложения при входе в систему",
        "auto_reconnect" to "Автопереподключение",
        "auto_reconnect_desc" to "Автоматически восстанавливать VPN",
        "section_routing" to "Маршрутизация",
        "routing_hint" to "Режим определяет, какой трафик идёт через VPN.",
        "routing_global" to "Весь трафик",
        "routing_rule" to "Правила",
        "routing_direct" to "Напрямую",
        "routing_global_desc" to "Весь трафик идёт через VPN-сервер.",
        "routing_rule_desc" to "Российские сайты напрямую, остальное через VPN.",
        "routing_direct_desc" to "VPN-сервер не используется.",
        "block_ads" to "Блокировка рекламы",
        "block_ads_desc" to "Отсекать рекламные и трекинг-домены",
        "auto_select_best" to "Автовыбор лучшего",
        "auto_select_best_desc" to "Автоматически выбирать сервер с минимальным пингом",
        "section_split_tunnel" to "Split tunneling",
        "split_tunnel" to "Split tunneling",
        "split_tunnel_desc" to "Пропускать часть трафика мимо VPN",
        "split_by_apps" to "Приложения",
        "split_by_domains" to "Сайты",
        "split_only_selected" to "Только выбранные",
        "split_only_selected_desc" to "Через VPN идёт только выбранный трафик",
        "split_exclude_selected" to "Кроме выбранных",
        "split_exclude_selected_desc" to "Весь трафик через VPN, кроме выбранного",
        "split_mode_title" to "Что пропускать через VPN",
        "split_domains_title" to "Сайты",
        "split_add_domain" to "Добавить",
        "split_domain_hint" to "example.com",
        "split_empty" to "Список пуст. Добавьте домен, который пойдёт по правилам split.",
        "language" to "Язык",
        "section_auto_refresh" to "Автообновление",
        "auto_refresh" to "Автообновление подписки",
        "auto_refresh_desc" to "Периодически перечитывать подписку и серверы",
        "refresh_interval" to "Интервал обновления",
        "last_refresh" to "Последнее обновление",
        "never" to "Никогда",
        "cached_servers" to "Серверов в кеше",
        "every_n_hours" to "каждые %d ч.",
        "section_data" to "Данные",
        "reset_cache" to "Сбросить данные",
        "reset_cache_confirm" to "Удалить кеш серверов, подписку и настройки? Это необратимо.",
        "section_about" to "О приложении",
        "version" to "Версия",
        "check_updates" to "Проверить обновления",
        "checking_updates" to "Проверка…",
        "up_to_date" to "Установлена актуальная версия",
        "update_error" to "Не удалось проверить обновления",
        "local_port" to "Локальный порт",
        "support" to "Поддержка",
        "profile_title" to "Профиль",
        "cd_refresh" to "Обновить данные",
        "signed_in" to "Вы вошли",
        "not_signed_in" to "Не выполнен вход",
        "telegram_id" to "Telegram ID",
        "devices" to "Устройства",
        "device_count" to "%d / %d",
        "support_bot" to "Бот поддержки",
        "logout" to "Выйти",
        "logout_confirm" to "Выйти из аккаунта?",
        "update_available" to "Доступно обновление",
        "update_now" to "Скачать",
        "update_downloading" to "Скачивание…",
        "connection_status" to "Статус",
        "unit_mbps" to "МБ/с",
        "unit_kbps" to "КБ/с",
        "unit_gb" to "ГБ",
        "unit_mb" to "МБ",
        "unit_ms" to "мс"
    ),
    AppLanguage.EN to mapOf(
        "app_title" to "RedShift",
        "connected" to "Connected",
        "connecting" to "Connecting…",
        "disconnected" to "Disconnected",
        "status_secured" to "Your connection is secured",
        "home_vpn_starting" to "Starting VPN…",
        "home_not_protected" to "VPN is off, your traffic is not protected",
        "home_status_protected" to "Protection active",
        "status_not_protected" to "Protection inactive",
        "home_vpn_active" to "VPN is active",
        "home_vpn_idle" to "VPN is idle",
        "session_traffic" to "Session traffic",
        "no_server_selected" to "No server selected",
        "download" to "Download",
        "upload" to "Upload",
        "ping" to "Ping",
        "nav_home" to "Home",
        "nav_servers" to "Servers",
        "nav_settings" to "Settings",
        "nav_profile" to "Profile",
        "add_server_btn" to "Add server",
        "all_servers" to "All servers",
        "whitelist_servers" to "Main servers",
        "delete_server" to "Delete server",
        "delete_server_confirm" to "Remove this server from the list?",
        "delete" to "Delete",
        "cancel" to "Cancel",
        "empty_servers" to "No servers yet",
        "empty_servers_desc" to "Import a subscription to get the server list.",
        "add_subscription" to "Add subscription",
        "main_server" to "Main",
        "server_active" to "Active",
        "import_title" to "Import subscription",
        "import_hint" to "https://…",
        "paste" to "Paste",
        "importing" to "Importing…",
        "import_action" to "Import",
        "subscription" to "Subscription",
        "no_subscription" to "No subscription",
        "subscription_plan" to "Plan",
        "subscription_expiry" to "Expires",
        "subscription_url" to "Link",
        "subscription_refresh" to "Refresh subscription",
        "subscription_remove" to "Remove subscription",
        "section_connection" to "Connection",
        "start_on_boot" to "Start with Windows",
        "start_on_boot_desc" to "Launch the app at sign-in",
        "auto_reconnect" to "Auto reconnect",
        "auto_reconnect_desc" to "Reconnect VPN automatically",
        "section_routing" to "Routing",
        "routing_hint" to "The mode decides which traffic goes through the VPN.",
        "routing_global" to "All traffic",
        "routing_rule" to "Rules",
        "routing_direct" to "Direct",
        "routing_global_desc" to "All traffic goes through the VPN server.",
        "routing_rule_desc" to "Russian sites directly, everything else via VPN.",
        "routing_direct_desc" to "The VPN server is not used.",
        "block_ads" to "Block ads",
        "block_ads_desc" to "Cut advertising and tracking domains",
        "auto_select_best" to "Auto select best",
        "auto_select_best_desc" to "Automatically pick the server with the lowest ping",
        "section_split_tunnel" to "Split tunneling",
        "split_tunnel" to "Split tunneling",
        "split_tunnel_desc" to "Route part of the traffic outside the VPN",
        "split_by_apps" to "Apps",
        "split_by_domains" to "Sites",
        "split_only_selected" to "Selected only",
        "split_only_selected_desc" to "Only the selected traffic goes through the VPN",
        "split_exclude_selected" to "Except selected",
        "split_exclude_selected_desc" to "All traffic through the VPN except selected",
        "split_mode_title" to "What goes through the VPN",
        "split_domains_title" to "Sites",
        "split_add_domain" to "Add",
        "split_domain_hint" to "example.com",
        "split_empty" to "The list is empty. Add a domain to run under split rules.",
        "language" to "Language",
        "section_auto_refresh" to "Auto refresh",
        "auto_refresh" to "Auto refresh subscription",
        "auto_refresh_desc" to "Periodically re-read the subscription and servers",
        "refresh_interval" to "Refresh interval",
        "last_refresh" to "Last refresh",
        "never" to "Never",
        "cached_servers" to "Cached servers",
        "every_n_hours" to "every %d h",
        "section_data" to "Data",
        "reset_cache" to "Reset data",
        "reset_cache_confirm" to "Delete cached servers, subscription and settings? This cannot be undone.",
        "section_about" to "About",
        "version" to "Version",
        "check_updates" to "Check for updates",
        "checking_updates" to "Checking…",
        "up_to_date" to "You have the latest version",
        "update_error" to "Failed to check for updates",
        "local_port" to "Local port",
        "support" to "Support",
        "profile_title" to "Profile",
        "cd_refresh" to "Refresh data",
        "signed_in" to "Signed in",
        "not_signed_in" to "Not signed in",
        "telegram_id" to "Telegram ID",
        "devices" to "Devices",
        "device_count" to "%d / %d",
        "support_bot" to "Support bot",
        "logout" to "Sign out",
        "logout_confirm" to "Sign out of your account?",
        "update_available" to "Update available",
        "update_now" to "Download",
        "update_downloading" to "Downloading…",
        "connection_status" to "Status",
        "unit_mbps" to "MB/s",
        "unit_kbps" to "KB/s",
        "unit_gb" to "GB",
        "unit_mb" to "MB",
        "unit_ms" to "ms"
    )
)