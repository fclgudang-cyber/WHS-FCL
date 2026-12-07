package com.fcl.warehouse.ui.opname

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.fcl.warehouse.App
import com.fcl.warehouse.data.Filter
import com.fcl.warehouse.data.StockOpnameRow
import com.fcl.warehouse.data.StockRow
import com.fcl.warehouse.data.fmtNum
import com.fcl.warehouse.data.json
import com.fcl.warehouse.data.norm
import com.fcl.warehouse.data.nowStamp
import com.fcl.warehouse.ui.components.ScanResult
import com.fcl.warehouse.ui.components.qtyText
import com.fcl.warehouse.util.Feedback
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.launch
import org.json.JSONObject
import kotlin.math.min
import kotlin.math.roundToInt

data class SoSession(
    val id: String,
    val tanggal: String,
    val jenis: String,
    val lokasi: String,
    val status: String,
    val catatan: String,
    val detailCount: Int,
    val createdAt: String,
)

data class WorkItem(
    val key: String,
    val sku: String,
    val nama: String,
    val lokasi: String,
    val batch: String,
    val barcode: String,
    val expDate: String,
    val satuan: String,
    val stokSistem: Double,
    val fisik: Double,
    val rowId: String,
    val saved: Boolean,
)

data class SoCounts(val total: Int, val menunggu: Int, val selesai: Int, val final: Int)

data class WorkStats(val total: Int, val saved: Int, val remaining: Int, val pct: Int)

class StockOpnameViewModel : ViewModel() {

    private val repo = App.container.repo
    private val api = App.container.api
    private val context = App.container.context

    var loading by mutableStateOf(true)
        private set
    var busy by mutableStateOf(false)
        private set
    var error by mutableStateOf("")
        private set

    var stock by mutableStateOf<List<StockRow>>(emptyList())
        private set
    var opnameRows by mutableStateOf<List<StockOpnameRow>>(emptyList())
        private set

    var inWork by mutableStateOf(false)
        private set
    var activeSessionId by mutableStateOf("")
        private set
    var workItems by mutableStateOf<List<WorkItem>>(emptyList())
        private set

    var scanQuery by mutableStateOf("")
    var searchTerm by mutableStateOf("")
        private set
    var fisik by mutableStateOf("")
    var selectedKey by mutableStateOf("")
        private set
    var locationFilter by mutableStateOf("")
    var lastResult by mutableStateOf<ScanResult?>(null)

    private suspend fun reload() {
        coroutineScope {
            val s = async { repo.loadStock() }
            val o = async { repo.loadStockOpname() }
            stock = s.await()
            opnameRows = o.await()
        }
    }

    fun load() {
        viewModelScope.launch {
            loading = true
            error = ""
            try {
                reload()
            } catch (e: Exception) {
                error = e.message ?: "Gagal memuat data stock opname"
            } finally {
                loading = false
            }
        }
    }

    // ── Turunan ─────────────────────────────────────────────────────────────
    val locations: List<String>
        get() = stock.map { it.lokasi.trim() }.filter { it.isNotEmpty() }.distinct()
            .sortedWith(compareBy { it.lowercase() })

    val sessions: List<SoSession>
        get() {
            val map = LinkedHashMap<String, MutableList<StockOpnameRow>>()
            for (r in opnameRows) {
                val key = r.sessionId.ifBlank { r.id }
                map.getOrPut(key) { ArrayList() }.add(r)
            }
            return map.map { (id, list) ->
                val marker = list.firstOrNull { it.sku.isBlank() } ?: list.first()
                val statuses = list.map { norm(it.status) }
                val status = when {
                    statuses.isNotEmpty() && statuses.all { it == "ditolak" } -> "Ditolak"
                    statuses.isNotEmpty() && statuses.all { it == "adjusted" } -> "Adjusted"
                    statuses.any { it == "selesai" } -> "Selesai"
                    else -> "Menunggu"
                }
                SoSession(
                    id = id,
                    tanggal = marker.tanggal,
                    jenis = marker.jenis.ifBlank { "Semua Lokasi" },
                    lokasi = marker.lokasiTarget.ifBlank { "Semua Lokasi" },
                    status = status,
                    catatan = marker.catatan,
                    detailCount = list.count { it.sku.isNotBlank() },
                    createdAt = marker.createdAt,
                )
            }.sortedWith(
                compareByDescending<SoSession> { it.tanggal }.thenByDescending { it.createdAt },
            )
        }

    val activeSession: SoSession?
        get() = sessions.firstOrNull { it.id == activeSessionId }

    val readOnly: Boolean
        get() = activeSession != null && norm(activeSession?.status) != "menunggu"

    val canAdjust: Boolean get() = norm(activeSession?.status) == "selesai"
    val canReject: Boolean get() = norm(activeSession?.status) == "selesai"

    val sessionCounts: SoCounts
        get() {
            val list = sessions
            return SoCounts(
                total = list.size,
                menunggu = list.count { norm(it.status) == "menunggu" },
                selesai = list.count { norm(it.status) == "selesai" },
                final = list.count { norm(it.status) == "adjusted" || norm(it.status) == "ditolak" },
            )
        }

    val selectedItem: WorkItem?
        get() = workItems.firstOrNull { it.key == selectedKey }

    val workStats: WorkStats
        get() {
            val total = workItems.size
            val saved = workItems.count { it.saved }
            return WorkStats(
                total = total,
                saved = saved,
                remaining = total - saved,
                pct = if (total > 0) min(100, (saved * 100.0 / total).roundToInt()) else 0,
            )
        }

    val workLocations: List<String>
        get() = workItems.map { it.lokasi.trim() }.filter { it.isNotEmpty() }.distinct()
            .sortedWith(compareBy { it.lowercase() })

    val scanResults: List<WorkItem>
        get() {
            val q = norm(searchTerm)
            if (q.isEmpty()) return emptyList()
            return workItems.filter {
                norm(it.sku).contains(q) ||
                    norm(it.nama).contains(q) ||
                    norm(it.batch).contains(q) ||
                    norm(it.lokasi).contains(q) ||
                    (it.barcode.isNotBlank() && norm(it.barcode).contains(q))
            }.take(30)
        }

    val visibleItems: List<WorkItem>
        get() {
            val loc = norm(locationFilter)
            return workItems
                .filter { loc.isEmpty() || norm(it.lokasi) == loc }
                .sortedWith(compareBy<WorkItem> { it.saved }.thenBy { it.nama.lowercase() })
        }

    private fun itemKey(sku: String, batch: String, lokasi: String): String =
        "${norm(sku)}|${norm(batch)}|${norm(lokasi)}"

    private fun buildWorkItems(session: SoSession) {
        val details = opnameRows.filter { it.sessionId == session.id && it.sku.isNotBlank() }
        val existing = details.associateBy { itemKey(it.sku, it.batch, it.lokasi) }
        val scope = if (norm(session.jenis) == "lokasi tertentu") {
            stock.filter { norm(it.lokasi) == norm(session.lokasi) }
        } else {
            stock
        }

        val items = scope.map { r ->
            val key = itemKey(r.sku, r.batch, r.lokasi)
            val found = existing[key]
            WorkItem(
                key = key,
                sku = r.sku,
                nama = r.nama.ifBlank { "-" },
                lokasi = r.lokasi,
                batch = r.batch,
                barcode = r.barcode,
                expDate = r.expDate,
                satuan = r.satuan,
                stokSistem = found?.stokSistem ?: r.stok,
                fisik = found?.stokFisik ?: r.stok,
                rowId = found?.id ?: "",
                saved = found != null,
            )
        }.toMutableList()

        val scopeKeys = items.map { it.key }.toSet()
        for (d in details) {
            val key = itemKey(d.sku, d.batch, d.lokasi)
            if (key in scopeKeys) continue
            items.add(
                WorkItem(
                    key = key,
                    sku = d.sku,
                    nama = d.nama.ifBlank { "-" },
                    lokasi = d.lokasi,
                    batch = d.batch,
                    barcode = "",
                    expDate = d.expDate,
                    satuan = "",
                    stokSistem = d.stokSistem,
                    fisik = d.stokFisik,
                    rowId = d.id,
                    saved = true,
                ),
            )
        }

        items.sortWith(compareBy({ it.lokasi.lowercase() }, { it.nama.lowercase() }))
        workItems = items
    }

    // ── Navigasi ────────────────────────────────────────────────────────────
    fun openSession(session: SoSession) {
        activeSessionId = session.id
        locationFilter = if (norm(session.jenis) == "lokasi tertentu") session.lokasi else ""
        selectedKey = ""
        scanQuery = ""
        searchTerm = ""
        lastResult = null
        fisik = ""
        buildWorkItems(session)
        inWork = true
    }

    fun backToList() {
        inWork = false
        activeSessionId = ""
        workItems = emptyList()
        selectedKey = ""
        locationFilter = ""
        scanQuery = ""
        searchTerm = ""
        lastResult = null
        fisik = ""
    }

    // ── Buat sesi ───────────────────────────────────────────────────────────
    fun createSession(
        tanggal: String,
        semua: Boolean,
        lokasi: String,
        catatan: String,
        onCreated: () -> Unit,
    ) {
        if (!semua && lokasi.isBlank()) {
            error = "Lokasi belum dipilih. Pilih lokasi yang akan dihitung terlebih dahulu."
            return
        }
        viewModelScope.launch {
            busy = true
            error = ""
            try {
                val id = "SO-PDA-${System.currentTimeMillis()}"
                val lokasiTarget = if (semua) "Semua Lokasi" else lokasi
                api.insert(
                    "stockopname",
                    listOf(
                        json(
                            "id" to id,
                            "sessionId" to id,
                            "tanggal" to tanggal,
                            "jenis" to if (semua) "Semua Lokasi" else "Lokasi Tertentu",
                            "lokasiTarget" to lokasiTarget,
                            "status" to "Menunggu",
                            "catatan" to catatan.trim(),
                            "createdAt" to nowStamp(),
                        ),
                    ),
                )
                opnameRows = repo.loadStockOpname()
                sessions.firstOrNull { it.id == id }?.let { openSession(it) }
                Feedback.ok(context)
                onCreated()
            } catch (e: Exception) {
                error = e.message ?: "Gagal membuat sesi stock opname"
            } finally {
                busy = false
            }
        }
    }

    // ── Hitung fisik ────────────────────────────────────────────────────────
    fun selectItem(item: WorkItem) {
        selectedKey = item.key
        fisik = qtyText(item.fisik)
        scanQuery = ""
        searchTerm = ""
        lastResult = null
    }

    fun matchSystem() {
        selectedItem?.let { fisik = qtyText(it.stokSistem) }
    }

    fun handleScan(raw: String) {
        val code = raw.trim()
        if (code.isEmpty()) return
        val key = norm(code)
        scanQuery = ""
        searchTerm = code

        workLocations.firstOrNull { norm(it) == key }?.let { loc ->
            locationFilter = loc
            selectedKey = ""
            searchTerm = ""
            lastResult = ScanResult(true, "Lokasi dipilih", "Menampilkan barang di lokasi $loc.")
            Feedback.ok(context)
            return
        }

        val exact = workItems.filter {
            norm(it.sku) == key || (it.barcode.isNotBlank() && norm(it.barcode) == key)
        }
        val match = exact.firstOrNull { !it.saved } ?: exact.firstOrNull()
        if (match != null) {
            locationFilter = ""
            selectItem(match)
            lastResult = ScanResult(true, "Barang ditemukan", "${match.sku} · ${match.nama}")
            Feedback.ok(context)
            return
        }

        val results = scanResults
        if (results.size == 1) {
            locationFilter = ""
            selectItem(results[0])
            Feedback.ok(context)
            return
        }
        if (results.size > 1) {
            selectedKey = ""
            lastResult = ScanResult(
                true,
                "Beberapa barang cocok",
                "Pilih salah satu barang pada daftar di bawah.",
            )
            Feedback.ok(context)
            return
        }

        lastResult = ScanResult(
            false,
            "Barang tidak ditemukan",
            "\"$code\" tidak ada dalam cakupan sesi ini.",
        )
        searchTerm = ""
        Feedback.fail(context)
    }

    fun saveSelected() {
        val item = selectedItem ?: return
        val session = activeSession ?: return
        val fisikValue = com.fcl.warehouse.data.num(fisik)
        viewModelScope.launch {
            busy = true
            try {
                val selisih = fisikValue - item.stokSistem
                var rowId = item.rowId
                if (rowId.isNotBlank()) {
                    api.patch(
                        "stockopname",
                        rowId,
                        json(
                            "stokFisik" to fisikValue.toString(),
                            "selisih" to selisih.toString(),
                            "status" to "Menunggu",
                        ),
                    )
                } else {
                    rowId = "${session.id}-${System.currentTimeMillis()}"
                    api.insert(
                        "stockopname",
                        listOf(
                            json(
                                "id" to rowId,
                                "sessionId" to session.id,
                                "tanggal" to session.tanggal,
                                "sku" to item.sku,
                                "nama" to item.nama,
                                "lokasi" to item.lokasi,
                                "batch" to item.batch,
                                "expDate" to item.expDate,
                                "stokSistem" to item.stokSistem.toString(),
                                "stokFisik" to fisikValue.toString(),
                                "selisih" to selisih.toString(),
                                "status" to "Menunggu",
                                "createdAt" to nowStamp(),
                            ),
                        ),
                    )
                }
                workItems = workItems.map {
                    if (it.key == item.key) {
                        it.copy(fisik = fisikValue, saved = true, rowId = rowId)
                    } else {
                        it
                    }
                }
                lastResult = ScanResult(
                    true,
                    "Hitungan disimpan",
                    "${item.sku} · sistem ${fmtNum(item.stokSistem)} · fisik ${fmtNum(fisikValue)}" +
                        " · selisih ${fmtNum(selisih)}",
                )
                Feedback.ok(context)
                selectedKey = ""
                scanQuery = ""
                searchTerm = ""
                fisik = ""
                opnameRows = repo.loadStockOpname()
            } catch (e: Exception) {
                error = e.message ?: "Gagal menyimpan hasil hitung"
            } finally {
                busy = false
            }
        }
    }

    fun finishOpname() {
        val session = activeSession ?: return
        viewModelScope.launch {
            busy = true
            try {
                api.deleteWhere("stockopname", listOf(Filter("sessionId", value = session.id)))
                val rows = ArrayList<JSONObject>()
                rows.add(
                    json(
                        "id" to session.id,
                        "sessionId" to session.id,
                        "tanggal" to session.tanggal,
                        "jenis" to session.jenis,
                        "lokasiTarget" to session.lokasi,
                        "status" to "Selesai",
                        "catatan" to session.catatan,
                        "createdAt" to nowStamp(),
                    ),
                )
                workItems.forEach { i ->
                    rows.add(
                        json(
                            "sessionId" to session.id,
                            "tanggal" to session.tanggal,
                            "sku" to i.sku,
                            "nama" to i.nama,
                            "lokasi" to i.lokasi,
                            "batch" to i.batch,
                            "expDate" to i.expDate,
                            "stokSistem" to i.stokSistem.toString(),
                            "stokFisik" to i.fisik.toString(),
                            "selisih" to (i.fisik - i.stokSistem).toString(),
                            "status" to "Selesai",
                            "createdAt" to nowStamp(),
                        ),
                    )
                }
                api.insert("stockopname", rows)
                Feedback.ok(context)
                backToList()
                reload()
            } catch (e: Exception) {
                error = e.message ?: "Gagal menyimpan hasil opname"
            } finally {
                busy = false
            }
        }
    }

    fun adjustment(session: SoSession) {
        viewModelScope.launch {
            busy = true
            try {
                val details = opnameRows.filter { it.sessionId == session.id && it.sku.isNotBlank() }
                var updated = 0
                var dibuat = 0
                for (r in details) {
                    val found = stock.firstOrNull {
                        norm(it.sku) == norm(r.sku) &&
                            norm(it.batch) == norm(r.batch) &&
                            norm(it.lokasi) == norm(r.lokasi)
                    }
                    if (found != null) {
                        api.patch("stock", found.id, json("stok" to r.stokFisik.toString()))
                        updated++
                    } else {
                        api.insert(
                            "stock",
                            listOf(
                                json(
                                    "sku" to r.sku,
                                    "nama" to r.nama,
                                    "batch" to r.batch,
                                    "expDate" to r.expDate,
                                    "lokasi" to r.lokasi,
                                    "stok" to r.stokFisik.toString(),
                                    "stokAwal" to r.stokFisik,
                                    "satuan" to "",
                                    "createdAt" to nowStamp(),
                                    "createdBy" to "opname",
                                ),
                            ),
                        )
                        dibuat++
                    }
                }
                opnameRows.filter { it.sessionId == session.id }.forEach {
                    api.patch(
                        "stockopname",
                        it.id,
                        json("status" to "Adjusted", "adjustedAt" to nowStamp()),
                    )
                }
                lastResult = ScanResult(
                    true,
                    "Adjustment diterapkan",
                    "$updated stok diupdate, $dibuat dibuat.",
                )
                Feedback.ok(context)
                reload()
            } catch (e: Exception) {
                error = e.message ?: "Gagal menerapkan adjustment"
            } finally {
                busy = false
            }
        }
    }

    fun rejectSession(session: SoSession) {
        viewModelScope.launch {
            busy = true
            try {
                opnameRows.filter { it.sessionId == session.id }.forEach {
                    api.patch("stockopname", it.id, json("status" to "Ditolak"))
                }
                Feedback.ok(context)
                reload()
            } catch (e: Exception) {
                error = e.message ?: "Gagal menolak sesi"
            } finally {
                busy = false
            }
        }
    }

    fun deleteSession(session: SoSession) {
        viewModelScope.launch {
            busy = true
            try {
                api.deleteWhere("stockopname", listOf(Filter("sessionId", value = session.id)))
                if (activeSessionId == session.id) backToList()
                Feedback.ok(context)
                reload()
            } catch (e: Exception) {
                error = e.message ?: "Gagal menghapus sesi"
            } finally {
                busy = false
            }
        }
    }
}
