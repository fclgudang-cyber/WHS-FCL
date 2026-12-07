package com.fcl.warehouse.ui.asset

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.fcl.warehouse.App
import com.fcl.warehouse.data.AssetRow
import com.fcl.warehouse.data.AssetTask
import com.fcl.warehouse.data.OpnameLog
import com.fcl.warehouse.data.OpnameSession
import com.fcl.warehouse.data.json
import com.fcl.warehouse.data.norm
import com.fcl.warehouse.data.normDivisi
import com.fcl.warehouse.data.nowStamp
import com.fcl.warehouse.data.todayKey
import com.fcl.warehouse.ui.components.ScanResult
import com.fcl.warehouse.util.Feedback
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.launch
import org.json.JSONObject
import kotlin.math.min
import kotlin.math.roundToInt

class AssetSoViewModel : ViewModel() {

    private val repo = App.container.repo
    private val api = App.container.api
    private val store = App.container.store
    private val context = App.container.context

    var loading by mutableStateOf(true)
        private set
    var busy by mutableStateOf(false)
        private set
    var error by mutableStateOf("")
        private set

    var assets by mutableStateOf<List<AssetRow>>(emptyList())
        private set
    var tasks by mutableStateOf<List<AssetTask>>(emptyList())
        private set
    var sessions by mutableStateOf<List<OpnameSession>>(emptyList())
        private set
    var logs by mutableStateOf<List<OpnameLog>>(emptyList())
        private set

    var inScan by mutableStateOf(false)
        private set
    var activeTask by mutableStateOf<AssetTask?>(null)
        private set
    var scanCode by mutableStateOf("")
    var filter by mutableStateOf("Semua")
    var lastResult by mutableStateOf<ScanResult?>(null)

    private suspend fun reload() {
        coroutineScope {
            val a = async { repo.loadAssets() }
            val t = async { repo.loadAssetTasks() }
            val s = async { repo.loadOpnameSessions() }
            val l = async { repo.loadOpnameLogs() }
            assets = a.await()
            tasks = t.await()
            sessions = s.await()
            logs = l.await()
        }
    }

    fun load(silent: Boolean = false) {
        viewModelScope.launch {
            if (!silent) loading = true
            error = ""
            try {
                reload()
            } catch (e: Exception) {
                error = e.message ?: "Gagal memuat data asset"
            } finally {
                if (!silent) loading = false
            }
        }
    }

    // ── Turunan ─────────────────────────────────────────────────────────────
    fun sessionForTask(t: AssetTask): OpnameSession? {
        if (t.sessionId.isNotBlank()) {
            sessions.firstOrNull { it.id == t.sessionId }?.let { return it }
        }
        val list = sessions.filter {
            it.tanggal == t.tanggal && normDivisi(it.divisi) == normDivisi(t.divisi)
        }
        val done = norm(t.status) == "selesai"
        return if (done) {
            list.firstOrNull { norm(it.status) == "selesai" }
                ?: list.firstOrNull { norm(it.status) == "berjalan" }
                ?: list.firstOrNull()
        } else {
            list.firstOrNull { norm(it.status) == "berjalan" }
                ?: list.firstOrNull { norm(it.status) == "selesai" }
                ?: list.firstOrNull()
        }
    }

    val activeSession: OpnameSession?
        get() = activeTask?.let { sessionForTask(it) }

    val sessionLogs: List<OpnameLog>
        get() {
            val id = activeSession?.id ?: return emptyList()
            return logs.filter { it.sessionId == id }
        }

    private val scannedCodes: Set<String>
        get() = sessionLogs.map { norm(it.assetCode) }.toSet()

    val scopeAssets: List<AssetRow>
        get() {
            val div = normDivisi(activeSession?.divisi ?: activeTask?.divisi ?: "")
            return assets.filter { div.isEmpty() || normDivisi(it.divisi) == div }
        }

    val totalTarget: Int
        get() {
            val stored = activeSession?.totalAsset ?: 0.0
            return if (stored > 0) stored.toInt() else scopeAssets.size
        }

    val scannedCount: Int get() = sessionLogs.size

    val progressPct: Int
        get() = if (totalTarget > 0) {
            min(100, (scannedCount * 100.0 / totalTarget).roundToInt())
        } else 0

    val remainingAssets: List<AssetRow>
        get() {
            val codes = scannedCodes
            return scopeAssets.filter { norm(it.code) !in codes }
        }

    val recentScans: List<OpnameLog>
        get() = sessionLogs.sortedByDescending { it.scannedAt }

    val canScan: Boolean
        get() = activeSession != null &&
            norm(activeSession?.status) == "berjalan" &&
            norm(activeTask?.status) != "selesai"

    val taskCounts: List<Triple<String, Int, Boolean>>
        get() = listOf(
            Triple("Semua", tasks.size, filter == "Semua"),
            Triple("Menunggu", tasks.count { norm(it.status) == "menunggu" }, filter == "Menunggu"),
            Triple("Berjalan", tasks.count { norm(it.status) == "berjalan" }, filter == "Berjalan"),
            Triple("Selesai", tasks.count { norm(it.status) == "selesai" }, filter == "Selesai"),
        )

    val filteredTasks: List<AssetTask>
        get() = tasks.filter { filter == "Semua" || norm(it.status) == norm(filter) }

    fun taskProgress(t: AssetTask): Int {
        val sess = sessionForTask(t) ?: return 0
        val total = sess.totalAsset
        if (total <= 0) return 0
        val scanned = logs.count { it.sessionId == sess.id }
        return min(100, (scanned * 100.0 / total).roundToInt())
    }

    fun taskScanned(t: AssetTask): Int {
        val sess = sessionForTask(t) ?: return 0
        return logs.count { it.sessionId == sess.id }
    }

    fun taskTotal(t: AssetTask): Int {
        val sess = sessionForTask(t) ?: return 0
        return sess.totalAsset.toInt()
    }

    // ── Aksi ────────────────────────────────────────────────────────────────
    fun startTask(task: AssetTask) {
        if (busy) return
        viewModelScope.launch {
            busy = true
            error = ""
            try {
                activeTask = task
                val done = norm(task.status) == "selesai"
                var session = sessionForTask(task)

                if (session == null && !done) {
                    val div = normDivisi(task.divisi)
                    val total = assets.count { div.isEmpty() || normDivisi(it.divisi) == div }
                    api.insert(
                        "assetopnamesession",
                        listOf(
                            json(
                                "tanggal" to task.tanggal.ifBlank { todayKey() },
                                "divisi" to task.divisi.ifBlank { "Semua Divisi" },
                                "status" to "Berjalan",
                                "totalAsset" to total.toString(),
                                "terscan" to "0",
                                "createdBy" to store.operatorName,
                                "createdAt" to nowStamp(),
                            ),
                        ),
                    )
                    reload()
                    val effTanggal = task.tanggal.ifBlank { todayKey() }
                    session = sessions.firstOrNull {
                        it.tanggal == effTanggal &&
                            normDivisi(it.divisi) == normDivisi(task.divisi.ifBlank { "Semua Divisi" })
                    } ?: sessionForTask(task)
                }

                if (session == null) {
                    lastResult = ScanResult(
                        false,
                        "Sesi tidak ditemukan",
                        "Tugas ini sudah selesai dan data sesinya tidak tersedia.",
                    )
                    activeTask = null
                    inScan = false
                    return@launch
                }

                if (!done) {
                    val changes = JSONObject()
                    if (norm(task.status) != "berjalan") changes.put("status", "Berjalan")
                    if (task.sessionId != session.id) changes.put("sessionId", session.id)
                    if (task.operator.isBlank()) changes.put("operator", store.operatorName)
                    if (changes.length() > 0) api.patch("assettask", task.id, changes)
                    reload()
                }

                inScan = true
                lastResult = null
                scanCode = ""
            } catch (e: Exception) {
                error = e.message ?: "Gagal memulai tugas stock opname"
            } finally {
                busy = false
            }
        }
    }

    fun backToList() {
        inScan = false
        activeTask = null
        lastResult = null
        scanCode = ""
    }

    fun recordScan(raw: String) {
        val code = raw.trim()
        if (code.isEmpty()) return
        scanCode = ""
        val key = norm(code)
        val session = activeSession
        if (session == null) {
            lastResult = ScanResult(
                false,
                "Sesi belum aktif",
                "Kembali ke daftar tugas lalu jalankan tugas terlebih dahulu.",
            )
            Feedback.fail(context)
            return
        }
        if (norm(session.status) != "berjalan") {
            lastResult = ScanResult(
                false,
                "Sesi sudah selesai",
                "Sesi ini hanya bisa dilihat, tidak bisa menambah scan.",
            )
            Feedback.fail(context)
            return
        }
        if (key in scannedCodes) {
            lastResult = ScanResult(false, "Sudah pernah terscan", code)
            Feedback.fail(context)
            return
        }
        val asset = assets.firstOrNull { norm(it.code) == key }
        if (asset == null) {
            lastResult = ScanResult(
                false,
                "Kode asset ditolak",
                "\"$code\" tidak terdaftar di master Asset Warehouse.",
            )
            Feedback.fail(context)
            return
        }

        viewModelScope.launch {
            busy = true
            try {
                val divSesi = session.divisi.trim()
                val divAset = asset.divisi.trim()
                var warning = ""
                if (divSesi.isNotEmpty() && norm(divSesi) != "semua divisi" &&
                    divAset.isNotEmpty() && norm(divAset) != norm(divSesi)
                ) {
                    warning = "Aset milik divisi $divAset, sesi untuk $divSesi."
                }

                api.insert(
                    "assetopnamelog",
                    listOf(
                        json(
                            "sessionId" to session.id,
                            "assetId" to asset.id,
                            "assetCode" to asset.code.trim(),
                            "assetNama" to asset.nama,
                            "divisi" to asset.divisi.ifBlank { session.divisi.ifBlank { "-" } },
                            "qtyFisik" to (if (asset.qty > 0) asset.qty else 1.0).toString(),
                            "qtySistem" to asset.qty.toString(),
                            "kondisi" to "Baik",
                            "catatan" to "",
                            "scannedBy" to store.operatorName,
                            "scannedAt" to nowStamp(),
                        ),
                    ),
                )
                val nextCount = sessionLogs.size + 1
                api.patch(
                    "assetopnamesession",
                    session.id,
                    json("terscan" to nextCount.toString()),
                )

                lastResult = ScanResult(
                    true,
                    "Aset terscan",
                    "${asset.code.ifBlank { "-" }} · ${asset.nama.ifBlank { "-" }}" +
                        if (warning.isNotEmpty()) " · $warning" else "",
                )
                Feedback.ok(context)
                reload()
            } catch (e: Exception) {
                lastResult = ScanResult(
                    false,
                    "Gagal menyimpan scan",
                    e.message ?: "Terjadi kesalahan saat menyimpan",
                )
                Feedback.fail(context)
            } finally {
                busy = false
            }
        }
    }

    fun undoScan(log: OpnameLog) {
        val session = activeSession ?: return
        if (!canScan) return
        viewModelScope.launch {
            try {
                api.delete("assetopnamelog", log.id)
                val next = maxOf(0, sessionLogs.size - 1)
                api.patch(
                    "assetopnamesession",
                    session.id,
                    json("terscan" to next.toString()),
                )
                reload()
                Feedback.ok(context)
            } catch (e: Exception) {
                error = e.message ?: "Gagal membatalkan scan"
            }
        }
    }

    fun finishSession() {
        val session = activeSession ?: return
        val task = activeTask ?: return
        viewModelScope.launch {
            busy = true
            try {
                api.patch(
                    "assetopnamesession",
                    session.id,
                    json(
                        "status" to "Selesai",
                        "totalAsset" to totalTarget.toString(),
                        "terscan" to scannedCount.toString(),
                        "approvedAt" to nowStamp(),
                    ),
                )
                api.patch("assettask", task.id, json("status" to "Selesai"))
                Feedback.ok(context)
                backToList()
                reload()
            } catch (e: Exception) {
                error = e.message ?: "Gagal menyelesaikan sesi"
            } finally {
                busy = false
            }
        }
    }

    fun resetSession() {
        val session = activeSession ?: return
        viewModelScope.launch {
            busy = true
            try {
                logs.filter { it.sessionId == session.id }.forEach { api.delete("assetopnamelog", it.id) }
                api.delete("assetopnamesession", session.id)
                tasks.filter {
                    it.sessionId == session.id ||
                        (it.tanggal == session.tanggal &&
                            normDivisi(it.divisi) == normDivisi(session.divisi))
                }.forEach {
                    api.patch("assettask", it.id, json("status" to "Menunggu", "sessionId" to ""))
                }
                backToList()
                reload()
            } catch (e: Exception) {
                error = e.message ?: "Gagal mereset sesi"
            } finally {
                busy = false
            }
        }
    }
}
