package com.fcl.warehouse.data

import org.json.JSONObject
import java.text.SimpleDateFormat
import java.util.Locale

// ── Petty Cash (sinkron dengan tabel web) ───────────────────────────────────
data class PcPeriod(
    val id: String,
    val nama: String,
    val tanggalMulai: String,
    val tanggalSelesai: String,
    val saldoAwal: Double,
    val keterangan: String,
    val status: String,
    val createdBy: String,
    val createdAt: String,
)

data class PcTrx(
    val id: String,
    val periodId: String,
    val tanggal: String,
    val kategori: String,
    val keterangan: String,
    val nominal: Double,
    val tipe: String,
    val buktiUrl: String,
    val statusBayar: String,
    val createdBy: String,
    val createdAt: String,
)

data class PcKategori(
    val id: String,
    val kode: String,
    val nama: String,
    val urutan: Int,
    val aktif: String,
)

// ── Parser ──────────────────────────────────────────────────────────────────
fun JSONObject.toPcPeriod() = PcPeriod(
    id = s("id"), nama = s("nama"), tanggalMulai = s("tanggalMulai"),
    tanggalSelesai = s("tanggalSelesai"), saldoAwal = parseRupiah(opt("saldoAwal")),
    keterangan = s("keterangan"), status = s("status"), createdBy = s("createdBy"),
    createdAt = s("createdAt"),
)

fun JSONObject.toPcTrx() = PcTrx(
    id = s("id"), periodId = s("periodId"), tanggal = s("tanggal"),
    kategori = s("kategori"), keterangan = s("keterangan"),
    nominal = parseRupiah(opt("nominal")), tipe = s("tipe"), buktiUrl = s("buktiUrl"),
    statusBayar = s("statusBayar"), createdBy = s("createdBy"), createdAt = s("createdAt"),
)

fun JSONObject.toPcKategori() = PcKategori(
    id = s("id"), kode = s("kode"), nama = s("nama"), urutan = i("urutan"), aktif = s("aktif"),
)

// ── Utilitas Petty Cash ─────────────────────────────────────────────────────
/** Angka rupiah dari JSON/teks (id-ID: titik ribuan, koma desimal). */
fun parseRupiah(v: Any?): Double {
    if (v == null) return 0.0
    if (v is Number) return v.toDouble()
    val s = v.toString().trim()
    if (s.isEmpty()) return 0.0
    return s.replace(".", "").replace(",", ".").toDoubleOrNull() ?: 0.0
}

fun PcTrx.isMasuk(): Boolean = norm(tipe) in setOf("in", "masuk", "pemasukan", "kredit")

fun PcTrx.isLunas(): Boolean = norm(statusBayar.ifBlank { "Belum Bayar" }) == "lunas"

fun PcPeriod.isAktif(): Boolean {
    val s = norm(status)
    return s.isEmpty() || s == "aktif"
}

fun fmtRp(v: Double): String = "Rp " + fmtNum(v, 0)

fun fmtSignedRp(v: Double): String =
    (if (v < 0) "-Rp " else "+Rp ") + fmtNum(kotlin.math.abs(v), 0)

fun shortDate(v: String): String {
    if (v.isBlank()) return "-"
    return try {
        val d = SimpleDateFormat("yyyy-MM-dd", Locale.US).parse(v.take(10))
        if (d == null) v.take(10) else SimpleDateFormat("dd MMM yyyy", Locale("id", "ID")).format(d)
    } catch (_: Exception) {
        v.take(10)
    }
}
