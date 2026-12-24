package com.abaev.network

import java.net.InetSocketAddress
import java.net.Socket
import java.net.InetAddress

data class DiagnosticResult(
    val internetAvailable: Boolean,
    val dnsMs: Long?,
    val tcpMs: Long?,
    val note: String
)

object NetworkDiagnostics {
    fun run(): DiagnosticResult {
        val dnsStart = System.nanoTime()
        val dns = runCatching { InetAddress.getByName("one.one.one.one") }.getOrNull()
        val dnsMs = dns?.let { (System.nanoTime() - dnsStart) / 1_000_000 }
        val tcpStart = System.nanoTime()
        val tcpMs = runCatching {
            Socket().use { socket ->
                socket.tcpNoDelay = true
                socket.connect(InetSocketAddress("1.1.1.1", 443), 3500)
            }
            (System.nanoTime() - tcpStart) / 1_000_000
        }.getOrNull()
        val ok = dns != null && tcpMs != null
        return DiagnosticResult(
            internetAvailable = ok,
            dnsMs = dnsMs,
            tcpMs = tcpMs,
            note = "Это время DNS-разрешения и установки TCP-соединения, а не измерение полной скорости тарифа."
        )
    }
}
