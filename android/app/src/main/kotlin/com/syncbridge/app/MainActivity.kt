package com.syncbridge.app

import android.content.Intent
import android.net.Uri
import android.os.Bundle
import android.provider.Settings
import android.util.Log
import android.widget.Toast
import androidx.appcompat.app.AppCompatActivity
import com.journeyapps.barcodescanner.ScanContract
import com.journeyapps.barcodescanner.ScanOptions
import com.syncbridge.app.databinding.ActivityMainBinding

class MainActivity : AppCompatActivity() {

    private lateinit var binding: ActivityMainBinding
    private lateinit var prefs: PrefManager

    private val qrLauncher = registerForActivityResult(ScanContract()) { result ->
        result.contents?.let { parseAndConnect(it) }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        binding = ActivityMainBinding.inflate(layoutInflater)
        setContentView(binding.root)

        prefs = PrefManager(this)

        SyncManager.onConnected = {
            runOnUiThread { setStatus(connected = true) }
        }
        SyncManager.onDisconnected = {
            runOnUiThread { setStatus(connected = false) }
        }

        binding.btnScan.setOnClickListener {
            qrLauncher.launch(
                ScanOptions().apply {
                    setDesiredBarcodeFormats(ScanOptions.QR_CODE)
                    setPrompt("Scan the QR code shown on your desktop")
                    setBeepEnabled(false)
                    setOrientationLocked(false)
                }
            )
        }

        binding.btnNotifAccess.setOnClickListener {
            startActivity(Intent("android.settings.ACTION_NOTIFICATION_LISTENER_SETTINGS"))
        }

        binding.btnDisconnect.setOnClickListener {
            SyncManager.disconnect()
            prefs.clear()
            binding.connectionInfo.text = ""
            setStatus(connected = false)
        }

        // Reconnect on reopen if previously paired
        prefs.getConnection()?.let { c ->
            binding.connectionInfo.text = "${c.host}:${c.port}"
            SyncManager.connect(c.host, c.port, c.token)
        }
    }

    override fun onResume() {
        super.onResume()
        val granted = isNotificationAccessGranted()
        binding.btnNotifAccess.text = if (granted) "✓ Notification Access Granted" else "Grant Notification Access"
    }

    private fun parseAndConnect(content: String) {
        Log.d(TAG, "QR scanned: $content")
        try {
            val uri = Uri.parse(content)
            val host = uri.host ?: error("missing host")
            val port = uri.port.takeIf { it > 0 } ?: 5173
            val token = uri.getQueryParameter("token") ?: error("missing token")

            Log.i(TAG, "Parsed QR — host=$host port=$port")
            prefs.saveConnection(host, port, token)
            binding.connectionInfo.text = "$host:$port"
            SyncManager.connect(host, port, token)
        } catch (e: Exception) {
            Log.e(TAG, "QR parse failed: ${e.message}")
            Toast.makeText(this, "Invalid QR code: ${e.message}", Toast.LENGTH_SHORT).show()
        }
    }

    private fun setStatus(connected: Boolean) {
        if (connected) {
            binding.statusDot.setBackgroundResource(R.drawable.dot_green)
            binding.statusText.text = "Connected"
        } else {
            binding.statusDot.setBackgroundResource(R.drawable.dot_red)
            binding.statusText.text = "Disconnected"
        }
    }

    private fun isNotificationAccessGranted(): Boolean {
        val listeners = Settings.Secure.getString(contentResolver, "enabled_notification_listeners")
        return listeners?.contains(packageName) == true
    }

    companion object {
        private const val TAG = "SyncBridge.Main"
    }
}
