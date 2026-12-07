package com.fcl.warehouse.data

import org.json.JSONObject
import java.text.SimpleDateFormat
import java.util.Calendar
import java.util.Date
import java.util.Locale

// ── Master / absensi ────────────────────────────────────────────────────────
data class Karyawan(
    val id: String,
    val nama: String,
    val divisi: String,
    val jabatan: String,
    val fingerprintId: String,
    val status: String,
)

data class Absen(
    val id: String,
    val tanggal: String,
    val jam: String,
    val karyawanId: String,
    val nama: String,
    val divisi: String,
    val jabatan: String,
    val tipe: String,
    val fingerprintId: String,
    val status: String,
)

data class ShiftSetting(
    val id: String,
    val namaJadwal: String,
    val shiftType: String,
    val divisi: String,
    val jamMasuk: String,
    val jamPulang: String,
    val toleransiMenit: Int,
)

data class RosterRow(
    val bulan: String,
    val nama: String,
    val days: Map<Int, String>,
)

// ── Stok ────────────────────────────────────────────────────────────────────
data class StockRow(
    val id: String,
    val sku: String,
    val nama: String,
    val barcode: String,
    val kategori: String,
    val satuan: String,
    val stok: Double,
    val stokMin: Double,
    val lokasi: String,
    val batch: String,
    val expDate: String,
)

data class StockGroup(
    val key: String,
    val sku: String,
    val nama: String,
    val barcode: String,
    val satuan: String,
    val kategori: String,
    val rows: List<StockRow>,
    val total: Double,
    val minRef: Double,
    val hint: String,
) {
    val status: String
        get() = when {
            total <= 0.0 -> "Habis"
            minRef > 0 && total <= minRef -> "Rendah"
            else -> "Aman"
        }
}

// ── Asset SO ────────────────────────────────────────────────────────────────
data class AssetRow(
    val id: String,
    val code: String,
    val barcode: String,
    val nama: String,
    val kategori: String,
    val divisi: String,
    val qty: Double,
    val status: String,
)

data class AssetTask(
    val id: String,
    val nama: String,
    val divisi: String,
    val tanggal: String,
    val status: String,
    val operator: String,
    val sessionId: String,
    val createdAt: String,
)

data class OpnameSession(
    val id: String,
    val tanggal: String,
    val divisi: String,
    val status: String,
    val totalAsset: Double,
    val terscan: Double,
    val createdBy: String,
    val createdAt: String,
)

data class OpnameLog(
    val id: String,
    val sessionId: String,
    val assetId: String,
    val assetCode: String,
    val assetNama: String,
    val divisi: String,
    val qtyFisik: Double,
    val qtySistem: Double,
    val kondisi: String,
    val scannedBy: String,
    val scannedAt: String,
)

// ── Stock opname ────────────────────────────────────────────────────────────
data class StockOpnameRow(
    val id: String,
    val sessionId: String,
    val tanggal: String,
    val sku: String,
    val nama: String,
    val lokasi: String,
    val batch: String,
    val expDate: String,
    val stokSistem: Double,
    val stokFisik: Double,
    val selisih: Double,
    val status: String,
    val jenis: String,
    val lokasiTarget: String,
    val catatan: String,
    val adjustedAt: String,
    val createdAt: String,
)

// ── Parser ──────────────────────────────────────────────────────────────────
fun JSONObject.toKaryawan() = Karyawan(
    id = s("id"), nama = s("nama"), divisi = s("divisi"), jabatan = s("jabatan"),
    fingerprintId = s("fingerprintId"), status = s("status"),
)

fun JSONObject.toAbsen() = Absen(
    id = s("id"), tanggal = s("tanggal"), jam = s("jam"), karyawanId = s("karyawanId"),
    nama = s("nama"), divisi = s("divisi"), jabatan = s("jabatan"), tipe = s("tipe"),
    fingerprintId = s("fingerprintId"), status = s("status"),
)

fun JSONObject.toShiftSetting() = ShiftSetting(
    id = s("id"), namaJadwal = s("namaJadwal"), shiftType = s("shiftType"), divisi = s("divisi"),
    jamMasuk = s("jamMasuk"), jamPulang = s("jamPulang"), toleransiMenit = i("toleransiMenit"),
)

fun JSONObject.toRoster(): RosterRow {
    val days = LinkedHashMap<Int, String>()
    keys().forEach { k ->
        val day = k.toIntOrNull()
        if (day != null) days[day] = s(k)
    }
    return RosterRow(bulan = s("Bulan"), nama = s("Nama"), days = days)
}

fun JSONObject.toStockRow() = StockRow(
    id = s("id"), sku = s("sku"), nama = s("nama"), barcode = s("barcode"),
    kategori = s("kategori"), satuan = s("satuan"), stok = d("stok"), stokMin = d("stokMin"),
    lokasi = s("lokasi"), batch = s("batch"), expDate = s("expDate"),
)

fun JSONObject.toAssetRow() = AssetRow(
    id = s("id"), code = s("code"), barcode = s("barcode"), nama = s("nama"),
    kategori = s("kategori"), divisi = s("divisi"), qty = d("qty"), status = s("status"),
)

fun JSONObject.toAssetTask() = AssetTask(
    id = s("id"), nama = s("nama"), divisi = s("divisi"), tanggal = s("tanggal"),
    status = s("status"), operator = s("operator"), sessionId = s("sessionId"),
    createdAt = s("createdAt"),
)

fun JSONObject.toOpnameSession() = OpnameSession(
    id = s("id"), tanggal = s("tanggal"), divisi = s("divisi"), status = s("status"),
    totalAsset = d("totalAsset"), terscan = d("terscan"), createdBy = s("createdBy"),
    createdAt = s("createdAt"),
)

fun JSONObject.toOpnameLog() = OpnameLog(
    id = s("id"), sessionId = s("sessionId"), assetId = s("assetId"), assetCode = s("assetCode"),
    assetNama = s("assetNama"), divisi = s("divisi"), qtyFisik = d("qtyFisik"),
    qtySistem = d("qtySistem"), kondisi = s("kondisi"), scannedBy = s("scannedBy"),
    scannedAt = s("scannedAt"),
)

fun JSONObject.toStockOpnameRow() = StockOpnameRow(
    id = s("id"), sessionId = s("sessionId"), tanggal = s("tanggal"), sku = s("sku"),
    nama = s("nama"), lokasi = s("lokasi"), batch = s("batch"), expDate = s("expDate"),
    stokSistem = d("stokSistem"), stokFisik = d("stokFisik"), selisih = d("selisih"),
    status = s("status"), jenis = s("jenis"), lokasiTarget = s("lokasiTarget"),
    catatan = s("catatan"), adjustedAt = s("adjustedAt"), createdAt = s("createdAt"),
)

// ── Utilitas ────────────────────────────────────────────────────────────────
fun groupStockBySku(data: List<StockRow>): List<StockGroup> {
    val map = LinkedHashMap<String, MutableStockGroup>()
    for (d in data) {
        val skuRaw = d.sku.trim()
        val key = if (skuRaw.isNotEmpty()) skuRaw.lowercase() else "__tanpa_sku__${d.id}"
        val g = map.getOrPut(key) {
            MutableStockGroup(
                key = key,
                sku = skuRaw.ifBlank { "-" },
                nama = d.nama.ifBlank { "-" },
                barcode = d.barcode,
                satuan = d.satuan,
                kategori = d.kategori.ifBlank { "-" },
            )
        }
        if (g.nama == "-" && d.nama.isNotBlank()) g.nama = d.nama
        if (g.barcode.isBlank() && d.barcode.isNotBlank()) g.barcode = d.barcode
        if (g.satuan.isBlank() && d.satuan.isNotBlank()) g.satuan = d.satuan
        if (g.kategori == "-" && d.kategori.isNotBlank()) g.kategori = d.kategori
        g.rows.add(d)
        g.total += d.stok
        g.minRef = maxOf(g.minRef, d.stokMin)
    }
    return map.values.map { g ->
        val sorted = g.rows.sortedWith(compareBy({ it.lokasi }, { it.batch }))
        val locCount = sorted.map { it.lokasi.trim().lowercase() }.toSet().size
        StockGroup(
            key = g.key, sku = g.sku, nama = g.nama, barcode = g.barcode, satuan = g.satuan,
            kategori = g.kategori, rows = sorted, total = g.total, minRef = g.minRef,
            hint = "${sorted.size} batch - $locCount lokasi",
        )
    }.sortedBy { it.sku.lowercase() }
}

private class MutableStockGroup(
    val key: String,
    val sku: String,
    var nama: String,
    var barcode: String,
    var satuan: String,
    var kategori: String,
) {
    val rows = ArrayList<StockRow>()
    var total = 0.0
    var minRef = 0.0
}

fun stockLowCount(groups: List<StockGroup>): Int =
    groups.count { it.minRef > 0 && it.total <= it.minRef }

fun stockExpiringCount(groups: List<StockGroup>, inDays: Int = 30): Int {
    val now = System.currentTimeMillis()
    val span = inDays * 86_400_000L
    return groups.count { g ->
        g.rows.any { r ->
            val t = parseDateMillis(r.expDate)
            t != null && t >= now && t - now <= span
        }
    }
}

fun parseDateMillis(v: String): Long? {
    if (v.isBlank()) return null
    val head = v.take(10)
    return try {
        SimpleDateFormat("yyyy-MM-dd", Locale.US).parse(head)?.time
    } catch (_: Exception) {
        null
    }
}

fun expClass(exp: String): String {
    val t = parseDateMillis(exp) ?: return ""
    val today = startOfToday()
    val diffDays = ((t - today) / 86_400_000L).toInt()
    return when {
        diffDays < 0 -> "expired"
        diffDays <= 30 -> "soon"
        else -> ""
    }
}

fun expLabel(exp: String): String {
    val t = parseDateMillis(exp) ?: return ""
    val today = startOfToday()
    val diffDays = ((t - today) / 86_400_000L).toInt()
    return when {
        diffDays < 0 -> "Expired"
        diffDays <= 30 -> "$diffDays hari"
        else -> ""
    }
}

private fun startOfToday(): Long {
    val c = Calendar.getInstance()
    c.set(Calendar.HOUR_OF_DAY, 0)
    c.set(Calendar.MINUTE, 0)
    c.set(Calendar.SECOND, 0)
    c.set(Calendar.MILLISECOND, 0)
    return c.timeInMillis
}

fun todayKey(): String = SimpleDateFormat("yyyy-MM-dd", Locale.US).format(Date())

fun nowStamp(): String = SimpleDateFormat("yyyy-MM-dd HH:mm:ss", Locale.US).format(Date())

fun timeOnly(v: String?): String {
    val m = Regex("(\\d{2}):(\\d{2})").find(v ?: "") ?: return ""
    return "${m.groupValues[1]}:${m.groupValues[2]}"
}

fun toMinutes(v: String?): Int {
    val m = Regex("^(\\d{1,2}):(\\d{2})").find(v ?: "") ?: return -1
    return m.groupValues[1].toInt() * 60 + m.groupValues[2].toInt()
}

fun fmtNum(v: Double, digits: Int = 0): String {
    val f = java.text.NumberFormat.getNumberInstance(Locale("id", "ID"))
    f.maximumFractionDigits = digits
    f.minimumFractionDigits = digits
    return f.format(v)
}

fun initials(name: String): String {
    val parts = name.trim().split(Regex("\\s+")).filter { it.isNotBlank() }
    if (parts.isEmpty()) return "?"
    if (parts.size == 1) return parts[0].take(2).uppercase()
    return (parts.first().first().toString() + parts.last().first().toString()).uppercase()
}

fun dateLongId(date: String): String {
    return try {
        val d = SimpleDateFormat("yyyy-MM-dd", Locale.US).parse(date)
        if (d == null) date else SimpleDateFormat("EEEE, dd MMMM yyyy", Locale("id", "ID")).format(d)
    } catch (_: Exception) {
        date
    }
}

// ── Shift ───────────────────────────────────────────────────────────────────
val DEFAULT_SHIFT_SETTINGS = listOf(
    ShiftSetting("default-pagi", "Shift Pagi", "Pagi", "", "08:00", "17:00", 15),
    ShiftSetting("default-malam", "Shift Malam", "Malam", "", "16:00", "00:00", 15),
)

fun normShift(v: String?): String {
    val s = (v ?: "").uppercase().trim()
    if (s.isEmpty()) return ""
    if (s.contains("MALAM")) return "MALAM"
    if (s.contains("PAGI")) return "PAGI"
    if (s.contains("OFF") || s.contains("LIBUR")) return "OFF"
    return s
}

fun isOffShift(shift: String): Boolean {
    val s = shift.uppercase().trim()
    return s == "OFF" || s == "LIBUR" || s.contains("OFF")
}

fun shiftSettingFor(list: List<ShiftSetting>, shift: String, divisi: String): ShiftSetting? {
    val source = if (list.isNotEmpty()) list else DEFAULT_SHIFT_SETTINGS
    val byDivisi = source.find {
        normShift(it.shiftType) == shift && it.divisi.trim() == divisi
    }
    return byDivisi ?: source.find {
        normShift(it.shiftType) == shift && it.divisi.trim().isEmpty()
    }
}
