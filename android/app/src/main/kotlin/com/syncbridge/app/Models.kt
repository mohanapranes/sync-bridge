package com.syncbridge.app

data class Message(
    val type: String,
    val payload: Any? = null,
    val timestamp: Long = System.currentTimeMillis()
)

data class NotificationPayload(
    val app_name: String,
    val title: String,
    val body: String,
    val id: String
)

data class ClipboardPayload(val content: String)
data class BatteryPayload(val level: Int, val charging: Boolean)
data class DNDPayload(val enabled: Boolean)
data class MediaInfoPayload(val title: String, val artist: String, val album: String, val playing: Boolean)
