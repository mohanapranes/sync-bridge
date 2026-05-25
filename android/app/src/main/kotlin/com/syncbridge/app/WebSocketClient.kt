package com.syncbridge.app

import android.util.Log
import com.google.gson.Gson
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import okio.ByteString
import okio.ByteString.Companion.toByteString
import java.util.concurrent.TimeUnit
import javax.crypto.spec.SecretKeySpec

class SyncWebSocketClient(
    private val host: String,
    private val port: Int,
    private val token: String
) {
    private val key: SecretKeySpec = Crypto.deriveKey(token)
    private val gson = Gson()
    private val httpClient = OkHttpClient.Builder()
        .pingInterval(30, TimeUnit.SECONDS)
        .connectTimeout(10, TimeUnit.SECONDS)
        .build()

    private var ws: WebSocket? = null

    var onConnected: (() -> Unit)? = null
    var onDisconnected: (() -> Unit)? = null
    var onMessage: ((Message) -> Unit)? = null

    fun connect() {
        val url = "ws://$host:$port/ws?token=$token"
        Log.i(TAG, "Connecting to $url")
        val request = Request.Builder().url(url).build()
        ws = httpClient.newWebSocket(request, object : WebSocketListener() {
            override fun onOpen(webSocket: WebSocket, response: Response) {
                Log.i(TAG, "WebSocket open")
                onConnected?.invoke()
            }

            override fun onMessage(webSocket: WebSocket, bytes: ByteString) {
                try {
                    val plain = Crypto.decrypt(key, bytes.toByteArray())
                    val msg = gson.fromJson(String(plain, Charsets.UTF_8), Message::class.java)
                    Log.d(TAG, "Received: ${msg.type}")
                    onMessage?.invoke(msg)
                } catch (e: Exception) {
                    Log.e(TAG, "Failed to decrypt/parse message: ${e.message}")
                }
            }

            override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
                Log.e(TAG, "WebSocket failure: ${t.message} (HTTP ${response?.code})")
                onDisconnected?.invoke()
            }

            override fun onClosed(webSocket: WebSocket, code: Int, reason: String) {
                Log.i(TAG, "WebSocket closed: $code $reason")
                onDisconnected?.invoke()
            }
        })
    }

    fun send(type: String, payload: Any) {
        if (ws == null) {
            Log.w(TAG, "send($type) called but socket is null")
            return
        }
        val msg = Message(type = type, payload = payload)
        val json = gson.toJson(msg).toByteArray(Charsets.UTF_8)
        val enc = Crypto.encrypt(key, json)
        ws?.send(enc.toByteString())
    }

    fun disconnect() {
        Log.i(TAG, "Closing WebSocket")
        ws?.close(1000, "disconnect")
        httpClient.dispatcher.executorService.shutdown()
    }

    companion object {
        private const val TAG = "SyncBridge.WS"
    }
}
