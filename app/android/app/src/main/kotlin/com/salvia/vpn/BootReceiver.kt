package com.salvia.vpn

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.util.Log

/**
 * Turns the VPN on when the phone finishes starting, or when a newer
 * version of this app replaced the installed one, if the user chose that in
 * the settings ([CoreService.autoConnect]). Android lets a boot receiver
 * start a foreground service; the VPN permission, given once, is checked
 * again in [CoreService.startTunnel], which turns the VPN back off without
 * it rather than leaving a half-open service behind.
 */
class BootReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        when (intent.action) {
            Intent.ACTION_BOOT_COMPLETED,
            Intent.ACTION_MY_PACKAGE_REPLACED,
            -> {}
            else -> return
        }
        if (!CoreService.autoConnect(context)) return
        try {
            CoreService.turnOn(context)
            Log.i(TAG, "the VPN was turned on by ${intent.action}")
        } catch (e: Exception) {
            // Android did not let the service start now: the user turns it
            // on by hand.
            Log.w(TAG, "the VPN did not start on its own", e)
        }
    }

    companion object {
        private const val TAG = "BootReceiver"
    }
}
