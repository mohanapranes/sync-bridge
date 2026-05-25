package com.syncbridge.app

import android.content.Context

class PrefManager(context: Context) {
    private val prefs = context.getSharedPreferences("syncbridge", Context.MODE_PRIVATE)

    fun saveConnection(host: String, port: Int, token: String) {
        prefs.edit()
            .putString("host", host)
            .putInt("port", port)
            .putString("token", token)
            .apply()
    }

    data class Connection(val host: String, val port: Int, val token: String)

    fun getConnection(): Connection? {
        val host = prefs.getString("host", null) ?: return null
        val token = prefs.getString("token", null) ?: return null
        val port = prefs.getInt("port", 5173)
        return Connection(host, port, token)
    }

    fun clear() = prefs.edit().clear().apply()
}
