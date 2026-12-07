package com.fcl.warehouse.ui.home

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.fcl.warehouse.App
import com.fcl.warehouse.data.Absen
import com.fcl.warehouse.data.DEFAULT_SHIFT_SETTINGS
import com.fcl.warehouse.data.Karyawan
import com.fcl.warehouse.data.RosterRow
import com.fcl.warehouse.data.ShiftSetting
import com.fcl.warehouse.data.isOffShift
import com.fcl.warehouse.data.norm
import com.fcl.warehouse.data.normShift
import com.fcl.warehouse.data.shiftSettingFor
import com.fcl.warehouse.data.timeOnly
import com.fcl.warehouse.data.toMinutes
import com.fcl.warehouse.data.todayKey
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.launch

data class HomeRow(
    val id: String,
    val nama: String,
    val divisi: String,
    val jabatan: String,
    val fingerprintId: String,
    val jamMasuk: String,
    val jamPulang: String,
    val status: String,
)

data class MyProfileInfo(
    val nama: String,
    val divisi: String,
    val jabatan: String,
    val shift: String,
    val shiftLabel: String,
    val jamShift: String,
    val jamMasuk: String,
    val jamPulang: String,
    val status: String,
    val connected: Boolean,
)

class HomeViewModel : ViewModel() {

    private val repo = App.container.repo
    private val store = App.container.store

    var loading by mutableStateOf(true)
        private set
    var error by mutableStateOf("")
        private set
    var karyawan by mutableStateOf<List<Karyawan>>(emptyList())
        private set
    var absen by mutableStateOf<List<Absen>>(emptyList())
        private set
    var shiftSettings by mutableStateOf<List<ShiftSetting>>(emptyList())
        private set
    var roster by mutableStateOf<List<RosterRow>>(emptyList())
        private set

    var tanggal by mutableStateOf(todayKey())
    var search by mutableStateOf("")
    var divisiFilter by mutableStateOf("")

    init {
        load()
    }

    fun load(silent: Boolean = false) {
        viewModelScope.launch {
            if (!silent) loading = true
            error = ""
            try {
                coroutineScope {
                    val k = async { repo.loadKaryawan() }
                    val a = async { repo.loadAbsen() }
                    val s = async { repo.loadShiftSettings() }
                    val r = async { repo.loadRoster() }
                    karyawan = k.await()
                    absen = a.await()
                    shiftSettings = s.await()
                    roster = r.await()
                }
            } catch (e: Exception) {
                error = e.message ?: "Gagal memuat data absensi"
            } finally {
                if (!silent) loading = false
            }
        }
    }

    val activeKaryawan: List<Karyawan>
        get() = karyawan.filter { !Regex("resign", RegexOption.IGNORE_CASE).containsMatchIn(it.status) }

    val divisiOptions: List<String>
        get() = activeKaryawan.map { it.divisi.trim() }.filter { it.isNotEmpty() }.distinct()
            .sortedWith(compareBy { it.lowercase() })

    private fun absenOf(k: Karyawan): List<Absen> {
        val tgl = tanggal
        return absen.filter { a ->
            val samePerson = a.karyawanId == k.id ||
                (norm(a.fingerprintId).isNotEmpty() && norm(a.fingerprintId) == norm(k.fingerprintId)) ||
                norm(a.nama) == norm(k.nama)
            samePerson && a.tanggal.take(10) == tgl
        }.sortedBy { it.jam }
    }

    val rows: List<HomeRow>
        get() = activeKaryawan.map { k ->
            val list = absenOf(k)
            val masuk = list.firstOrNull { it.tipe.uppercase() == "IN" }
            val pulang = list.lastOrNull { it.tipe.uppercase() == "OUT" }
            val status = when {
                masuk != null && pulang != null -> "Hadir"
                masuk != null -> "Belum Pulang"
                else -> "Belum Absen"
            }
            HomeRow(
                id = k.id,
                nama = k.nama.ifBlank { "-" },
                divisi = k.divisi.ifBlank { "-" },
                jabatan = k.jabatan.ifBlank { "-" },
                fingerprintId = k.fingerprintId,
                jamMasuk = timeOnly(masuk?.jam),
                jamPulang = timeOnly(pulang?.jam),
                status = status,
            )
        }

    val filtered: List<HomeRow>
        get() {
            val q = norm(search)
            val div = norm(divisiFilter)
            return rows.filter { r ->
                if (div.isNotEmpty() && norm(r.divisi) != div) return@filter false
                if (q.isEmpty()) return@filter true
                listOf(r.nama, r.divisi, r.jabatan, r.fingerprintId).any { norm(it).contains(q) }
            }
        }

    val summary: List<Int>
        get() {
            val list = filtered
            return listOf(
                list.size,
                list.count { it.status == "Hadir" },
                list.count { it.status == "Belum Pulang" },
                list.count { it.status == "Belum Absen" },
            )
        }

    val me: Karyawan?
        get() {
            val names = listOf(store.realname, store.username).map { norm(it) }.filter { it.isNotEmpty() }
            if (names.isEmpty()) return null
            activeKaryawan.firstOrNull { names.contains(norm(it.nama)) }?.let { return it }
            val compact = names.map { it.replace(Regex("\\s+"), "") }
            return activeKaryawan.firstOrNull { k ->
                val key = norm(k.nama).replace(Regex("\\s+"), "")
                key.length >= 4 && compact.contains(key)
            }
        }

    val myProfile: MyProfileInfo
        get() {
            val k = me
            val date = tanggal
            val list = if (k != null) absenOf(k) else emptyList()
            val masuk = list.firstOrNull { it.tipe.uppercase() == "IN" }
            val pulang = list.lastOrNull { it.tipe.uppercase() == "OUT" }

            val bulan = date.take(7)
            val hari = date.drop(8).take(2).toIntOrNull() ?: 1
            val rosterRow = if (k != null) roster.firstOrNull {
                it.bulan.startsWith(bulan) && norm(it.nama) == norm(k.nama)
            } else null
            val shift = if (k != null) normShift(rosterRow?.days?.get(hari)) else ""
            val off = isOffShift(shift)
            val setting = shiftSettingFor(shiftSettings.ifEmpty { DEFAULT_SHIFT_SETTINGS }, shift, k?.divisi ?: "")

            val nonWork = setOf("ALFA", "CUTI", "IJIN", "LIBUR", "SAKIT")
            val labels = mapOf(
                "ALFA" to "Alfa", "CUTI" to "Cuti", "IJIN" to "Izin",
                "LIBUR" to "Libur", "SAKIT" to "Sakit",
            )

            var status = "Belum Absen"
            if (k == null) status = "Belum Terhubung"
            else if (off) status = "Libur"
            else if (shift.isEmpty()) status = "Tidak Dijadwalkan"
            else if (nonWork.contains(shift)) status = labels[shift] ?: shift
            else if (masuk != null && pulang != null) status = "Hadir"
            else if (masuk != null) status = "Belum Pulang"

            if (k != null && masuk != null && !off && !nonWork.contains(shift) && !setting?.jamMasuk.isNullOrBlank()) {
                val aktual = toMinutes(masuk.jam)
                val setelan = toMinutes(setting?.jamMasuk)
                val toleransi = setting?.toleransiMenit ?: 0
                if (aktual >= 0 && setelan >= 0 && aktual > setelan + toleransi) {
                    status = "Terlambat"
                }
            }

            val shiftLabel = when {
                shift.isEmpty() -> "Tanpa shift"
                off -> "Libur / OFF"
                !setting?.namaJadwal.isNullOrBlank() -> setting?.namaJadwal ?: shift
                labels.containsKey(shift) -> labels[shift] ?: shift
                shift == "PAGI" -> "Shift Pagi"
                shift == "MALAM" -> "Shift Malam"
                else -> shift
            }
            val jamShift = if (!setting?.jamMasuk.isNullOrBlank() && !setting?.jamPulang.isNullOrBlank()) {
                "${setting?.jamMasuk} – ${setting?.jamPulang}"
            } else ""

            return MyProfileInfo(
                nama = k?.nama?.ifBlank { null } ?: store.operatorName.ifBlank { "Pengguna" },
                divisi = k?.divisi?.ifBlank { "-" } ?: "-",
                jabatan = k?.jabatan?.ifBlank { "-" } ?: "-",
                shift = shift,
                shiftLabel = shiftLabel,
                jamShift = jamShift,
                jamMasuk = timeOnly(masuk?.jam),
                jamPulang = timeOnly(pulang?.jam),
                status = status,
                connected = k != null,
            )
        }
}
