package com.syncbridge.app

import android.util.Log

object SyncManager {
    private const val TAG = "SyncBridge.Sync"

    private var client: SyncWebSocketClient? = null

    var onConnected: (() -> Unit)? = null
    var onDisconnected: (() -> Unit)? = null

    val isConnected: Boolean get() = client != null

    fun connect(host: String, port: Int, token: String) {
        Log.i(TAG, "Connecting to $host:$port")
        client?.disconnect()
        client = SyncWebSocketClient(host, port, token).also {
            it.onConnected = {
                Log.i(TAG, "Connected to desktop")
                onConnected?.invoke()
            }
            it.onDisconnected = {
                Log.w(TAG, "Disconnected from desktop")
                onDisconnected?.invoke()
                client = null
            }
            it.onMessage = { msg -> handleIncoming(msg) }
            it.connect()
        }
    }

    fun sendNotification(payload: NotificationPayload) {
        Log.d(TAG, "Sending notification: [${payload.app_name}] ${payload.title}")
        client?.send("notification", payload)
    }

    fun sendBattery(level: Int, charging: Boolean) {
        Log.d(TAG, "Sending battery: $level% charging=$charging")
        client?.send("battery", BatteryPayload(level, charging))
    }

    fun sendDND(enabled: Boolean) {
        Log.d(TAG, "Sending DND: $enabled")
        client?.send("dnd_status", DNDPayload(enabled))
    }

    fun sendClipboard(text: String) {
        Log.d(TAG, "Sending clipboard: ${text.take(40)}…")
        client?.send("clipboard", ClipboardPayload(text))
    }

    fun disconnect() {
        Log.i(TAG, "Disconnecting")
        client?.disconnect()
        client = null
    }

    private fun handleIncoming(msg: Message) {
        Log.d(TAG, "Received from desktop: ${msg.type}")
        // Desktop → phone messages (clipboard_push, dismiss, reply, ring_phone)
        // Expand here as features are added
    }
}
