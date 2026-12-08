package com.fcl.warehouse.ui.pettycash

import android.net.Uri
import android.provider.OpenableColumns
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.fcl.warehouse.App
import com.fcl.warehouse.data.ApiException
import com.fcl.warehouse.data.Filter
import com.fcl.warehouse.data.PcKategori
import com.fcl.warehouse.data.PcPeriod
import com.fcl.warehouse.data.PcTrx
import com.fcl.warehouse.data.isAktif
import com.fcl.warehouse.data.isLunas
import com.fcl.warehouse.data.isMasuk
import com.fcl.warehouse.data.json
import com.fcl.warehouse.data.norm
import com.fcl.warehouse.data.parseRupiah
import com.fcl.warehouse.data.s
import com.fcl.warehouse.ui.components.ScanResult
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.json.JSONArray
import org.json.JSONObject

/** Baris transaksi + saldo berjalan. */
data class PcRunning(val trx: PcTrx, val saldo: Double, val no: Int)

data class PcCounts(val total: Int, val aktif: Int, val selesai: Int)

class PettyCashViewModel : ViewModel() {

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
    var lastResult by mutableStateOf<ScanResult?>(null)

    var periods by mutableStateOf<List<PcPeriod>>(emptyList())
        private set
    var txs by mutableStateOf<List<PcTrx>>(emptyList())
        private set
    var categories by mutableStateOf<List<PcKategori>>(emptyList())
        private set

    var selectedPeriodId by mutableStateOf("")
        private set
    var periodFilter by mutableStateOf("Aktif")
        private set
    var search by mutableStateOf("")
    var onlyBelum by mutableStateOf(false)

    // Nama pembuat memakai NAMA LENGKAP dari master Karyawan, bukan username.
    private suspend fun actorName(): String {
        val akun = store.realname.ifBlank { store.username }
        val karyawan = try {
            repo.loadKaryawan()
        } catch (_: Exception) {
            emptyList()
        }
        val linked = store.linkedKaryawanIdFor(store.username)
        val cocok = karyawan.firstOrNull { it.id == linked }
            ?: karyawan.firstOrNull { norm(it.nama) == norm(akun) }
        return cocok?.nama?.takeIf { it.isNotBlank() }
            ?: store.realname.takeIf { it.isNotBlank() }
            ?: akun.ifBlank { "PDA" }
    }

    // ── Muat / muat ulang ───────────────────────────────────────────────────
    fun load() {
        viewModelScope.launch {
            loading = true
            error = ""
            try {
                reload()
            } catch (e: Exception) {
                error = e.message ?: "Gagal memuat Petty Cash"
            } finally {
                loading = false
            }
        }
    }

    private suspend fun reload() {
        coroutineScope {
            val p = async { repo.loadPcPeriods() }
            val t = async { repo.loadPcTrx() }
            val k = async { repo.loadPcKategori() }
            periods = p.await()
            txs = t.await()
            categories = k.await()
        }
        val stillValid = periods.any { it.id == selectedPeriodId }
        if (!stillValid) {
            val first = periods.firstOrNull { it.isAktif() } ?: periods.firstOrNull()
            selectedPeriodId = first?.id ?: ""
        }
    }

    fun selectPeriod(id: String) {
        selectedPeriodId = id
        search = ""
        onlyBelum = false
    }

    fun setFilter(filter: String) {
        periodFilter = filter
    }

    fun clearResult() {
        lastResult = null
    }

    // ── Turunan ─────────────────────────────────────────────────────────────
    val filteredPeriods: List<PcPeriod>
        get() {
            val list = when (periodFilter) {
                "Aktif" -> periods.filter { it.isAktif() }
                "Selesai" -> periods.filter { !it.isAktif() }
                else -> periods
            }
            return list.sortedWith(
                compareBy<PcPeriod> { if (it.isAktif()) 0 else 1 }
                    .thenByDescending { it.tanggalMulai },
            )
        }

    val counts: PcCounts
        get() = PcCounts(
            total = periods.size,
            aktif = periods.count { it.isAktif() },
            selesai = periods.count { !it.isAktif() },
        )

    val activePeriod: PcPeriod?
        get() = periods.firstOrNull { it.id == selectedPeriodId }

    val periodTxs: List<PcTrx>
        get() = txs.filter { it.periodId == selectedPeriodId }
            .sortedWith(compareBy({ it.tanggal }, { it.createdAt }))

    val totalMasuk: Double
        get() = periodTxs.filter { it.isMasuk() }.sumOf { it.nominal }

    val totalKeluar: Double
        get() = periodTxs.filter { !it.isMasuk() }.sumOf { it.nominal }

    val saldoAwal: Double
        get() = activePeriod?.saldoAwal ?: 0.0

    val sisaSaldo: Double
        get() = saldoAwal + totalMasuk - totalKeluar

    val visibleTxs: List<PcRunning>
        get() {
            val q = norm(search)
            var running = saldoAwal
            var no = 0
            val out = ArrayList<PcRunning>()
            for (t in periodTxs) {
                if (q.isNotEmpty() && listOf(t.keterangan, t.kategori, t.createdBy, t.tipe)
                        .none { norm(it).contains(q) }
                ) continue
                if (onlyBelum && t.isLunas()) continue
                if (t.isMasuk()) running += t.nominal else running -= t.nominal
                out.add(PcRunning(t, running, ++no))
            }
            return out
        }

    /** Nama kategori aktif dari master web + opsi "Lainnya". */
    val kategoriOptions: List<String>
        get() = categories
            .filter { norm(it.aktif.ifBlank { "Ya" }) != "tidak" }
            .map { it.nama.trim() }
            .filter { it.isNotEmpty() }
            .distinct()

    val canAddTrx: Boolean
        get() = selectedPeriodId.isNotBlank() && activePeriod?.isAktif() == true

    // ── Periode ─────────────────────────────────────────────────────────────
    fun savePeriod(
        existing: PcPeriod?,
        nama: String,
        tanggalMulai: String,
        tanggalSelesai: String,
        saldoAwal: String,
        status: String,
        keterangan: String,
    ) {
        if (nama.isBlank()) {
            lastResult = ScanResult(false, "Nama periode wajib diisi")
            return
        }
        if (saldoAwal.isBlank()) {
            lastResult = ScanResult(false, "Saldo awal wajib diisi")
            return
        }
        viewModelScope.launch {
            busy = true
            try {
                val payload = json(
                    "nama" to nama.trim(),
                    "tanggalMulai" to tanggalMulai.ifBlank { null },
                    "tanggalSelesai" to tanggalSelesai.ifBlank { null },
                    "saldoAwal" to parseRupiah(saldoAwal).toLong().toString(),
                    "status" to status,
                    "keterangan" to keterangan,
                )
                if (existing != null) {
                    api.patch("pettycashperiod", existing.id, payload)
                    lastResult = ScanResult(true, "Periode diperbarui", existing.nama)
                } else {
                    payload.put("createdBy", actorName())
                    val text = api.insert("pettycashperiod", listOf(payload))
                    val newId = createdId(text)
                    if (newId.isNotBlank()) {
                        selectedPeriodId = newId
                        periodFilter = "Semua"
                    }
                    lastResult = ScanResult(true, "Periode ditambahkan", nama.trim())
                }
                reload()
            } catch (e: Exception) {
                lastResult = ScanResult(false, "Gagal menyimpan periode", e.message ?: "")
            } finally {
                busy = false
            }
        }
    }

    fun closePeriod(p: PcPeriod) {
        patchPeriodStatus(p, "Selesai", "Periode ditutup")
    }

    fun reopenPeriod(p: PcPeriod) {
        patchPeriodStatus(p, "Aktif", "Periode dibuka kembali")
    }

    private fun patchPeriodStatus(p: PcPeriod, status: String, message: String) {
        viewModelScope.launch {
            busy = true
            try {
                api.patch("pettycashperiod", p.id, json("status" to status))
                reload()
                lastResult = ScanResult(true, message, p.nama)
            } catch (e: Exception) {
                lastResult = ScanResult(false, "Gagal mengubah periode", e.message ?: "")
            } finally {
                busy = false
            }
        }
    }

    fun deletePeriod(p: PcPeriod) {
        viewModelScope.launch {
            busy = true
            try {
                api.delete("pettycashperiod", p.id)
                // Hapus transaksi milik periode agar tidak menjadi data yatim.
                try {
                    api.deleteWhere("pettycash", listOf(Filter("periodId", value = p.id)))
                } catch (_: Exception) {
                    // Sebagian backend memblokir filter; transaksi yatim tetap aman diabaikan.
                }
                if (selectedPeriodId == p.id) selectedPeriodId = ""
                reload()
                lastResult = ScanResult(true, "Periode dihapus", p.nama)
            } catch (e: Exception) {
                lastResult = ScanResult(false, "Gagal menghapus periode", e.message ?: "")
            } finally {
                busy = false
            }
        }
    }

    // ── Transaksi ───────────────────────────────────────────────────────────
    fun saveTrx(
        existing: PcTrx?,
        tanggal: String,
        tipe: String,
        kategori: String,
        keterangan: String,
        nominal: String,
        statusBayar: String,
    ) {
        val periodId = existing?.periodId?.ifBlank { selectedPeriodId } ?: selectedPeriodId
        if (periodId.isBlank()) {
            lastResult = ScanResult(false, "Pilih periode dulu")
            return
        }
        if (tanggal.isBlank()) {
            lastResult = ScanResult(false, "Tanggal wajib diisi")
            return
        }
        if (nominal.isBlank() || parseRupiah(nominal) <= 0.0) {
            lastResult = ScanResult(false, "Nominal wajib diisi")
            return
        }
        if (kategori.isBlank()) {
            lastResult = ScanResult(false, "Pilih kategori transaksi")
            return
        }
        viewModelScope.launch {
            busy = true
            try {
                val payload = json(
                    "periodId" to periodId,
                    "tanggal" to tanggal,
                    "tipe" to tipe,
                    "kategori" to kategori.trim(),
                    "keterangan" to keterangan,
                    "nominal" to parseRupiah(nominal).toLong().toString(),
                    "statusBayar" to statusBayar,
                    "buktiUrl" to (existing?.buktiUrl ?: ""),
                )
                if (existing != null) {
                    api.patch("pettycash", existing.id, payload)
                    lastResult = ScanResult(true, "Transaksi diperbarui", kategori)
                } else {
                    payload.put("createdBy", actorName())
                    api.insert("pettycash", listOf(payload))
                    lastResult = ScanResult(true, "Transaksi ditambahkan", kategori)
                }
                selectedPeriodId = periodId
                reload()
            } catch (e: Exception) {
                lastResult = ScanResult(false, "Gagal menyimpan transaksi", e.message ?: "")
            } finally {
                busy = false
            }
        }
    }

    fun markLunas(t: PcTrx) {
        viewModelScope.launch {
            busy = true
            try {
                api.patch("pettycash", t.id, json("statusBayar" to "Lunas"))
                reload()
                lastResult = ScanResult(true, "Transaksi ditandai Lunas", t.keterangan.ifBlank { t.kategori })
            } catch (e: Exception) {
                lastResult = ScanResult(false, "Gagal menandai lunas", e.message ?: "")
            } finally {
                busy = false
            }
        }
    }

    fun deleteTrx(t: PcTrx) {
        viewModelScope.launch {
            busy = true
            try {
                api.delete("pettycash", t.id)
                reload()
                lastResult = ScanResult(true, "Transaksi dihapus", t.keterangan.ifBlank { t.kategori })
            } catch (e: Exception) {
                lastResult = ScanResult(false, "Gagal menghapus transaksi", e.message ?: "")
            } finally {
                busy = false
            }
        }
    }

    // ── Bukti transfer ──────────────────────────────────────────────────────
    fun uploadBukti(t: PcTrx, uri: Uri) {
        viewModelScope.launch {
            busy = true
            try {
                val file = withContext(Dispatchers.IO) { readPicked(uri) }
                    ?: throw ApiException(0, "File tidak bisa dibaca")
                if (file.bytes.size > 12 * 1024 * 1024) {
                    throw ApiException(0, "Ukuran file maksimal 12 MB")
                }
                val periodName = periods.firstOrNull { it.id == t.periodId }?.nama
                    ?: activePeriod?.nama ?: "Tanpa Periode"
                val link = api.uploadFile(file.name, file.mime, file.bytes, periodName)
                api.patch("pettycash", t.id, json("buktiUrl" to link))
                reload()
                lastResult = ScanResult(true, "Bukti transfer tersimpan", t.keterangan.ifBlank { t.kategori })
            } catch (e: Exception) {
                lastResult = ScanResult(false, "Upload bukti gagal", e.message ?: "")
            } finally {
                busy = false
            }
        }
    }

    fun removeBukti(t: PcTrx) {
        viewModelScope.launch {
            busy = true
            try {
                api.patch("pettycash", t.id, json("buktiUrl" to ""))
                reload()
                lastResult = ScanResult(true, "Bukti dihapus", t.keterangan.ifBlank { t.kategori })
            } catch (e: Exception) {
                lastResult = ScanResult(false, "Gagal menghapus bukti", e.message ?: "")
            } finally {
                busy = false
            }
        }
    }

    private data class PickedFile(val name: String, val mime: String, val bytes: ByteArray)

    private fun readPicked(uri: Uri): PickedFile? {
        val resolver = context.contentResolver
        var name = "bukti"
        try {
            resolver.query(uri, null, null, null, null)?.use { c ->
                val idx = c.getColumnIndex(OpenableColumns.DISPLAY_NAME)
                if (idx >= 0 && c.moveToFirst()) {
                    name = c.getString(idx)?.takeIf { it.isNotBlank() } ?: name
                }
            }
        } catch (_: Exception) {
            // Nama file opsional.
        }
        val mime = resolver.getType(uri) ?: "application/octet-stream"
        val bytes = resolver.openInputStream(uri)?.use { it.readBytes() } ?: return null
        return PickedFile(name, mime, bytes)
    }

    // ── Pembantu JSON ───────────────────────────────────────────────────────
    private fun createdId(text: String): String {
        if (text.isBlank()) return ""
        return try {
            val arr = JSONArray(text)
            arr.optJSONObject(0)?.s("id") ?: ""
        } catch (_: Exception) {
            try {
                JSONObject(text).s("id")
            } catch (_: Exception) {
                ""
            }
        }
    }
}
