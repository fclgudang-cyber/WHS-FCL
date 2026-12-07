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

    private fun absenOf(k: Karyawan): List<Absen> {
        val tgl = tanggal
        return absen.filter { a ->
            val samePerson = a.karyawanId == k.id ||
                (norm(a.fingerprintId).isNotEmpty() && norm(a.fingerprintId) == norm(k.fingerprintId)) ||
                norm(a.nama) == norm(k.nama)
            samePerson && a.tanggal.take(10) == tgl
        }.sortedBy { it.jam }
    }

    val employees: List<Karyawan>
        get() = activeKaryawan

    private val linkedId: String
        get() = store.linkedKaryawanIdFor(store.username)

    /** Kunci pembanding nama: huruf/angka saja, tanpa spasi & tanda baca. */
    private fun nameKeys(value: String?): List<String> {
        val n = norm(value)
        if (n.isBlank()) return emptyList()
        val compact = n.replace(Regex("[^a-z0-9]"), "")
        val tokens = n.split(Regex("[^a-z0-9]+")).filter { it.length > 1 }
        return listOf(n, compact, tokens.joinToString("")).filter { it.isNotBlank() }.distinct()
    }

    val me: Karyawan?
        get() {
            // 1) Tautan manual yang tersimpan untuk akun ini.
            linkedId.takeIf { it.isNotBlank() }?.let { id ->
                activeKaryawan.firstOrNull { it.id == id }?.let { return it }
            }

            val names = listOf(store.realname, store.username).filter { it.isNotBlank() }
            if (names.isEmpty()) return null

            // 2) Cocokkan username ke ID / fingerprint karyawan.
            val user = norm(store.username)
            activeKaryawan.firstOrNull {
                user.isNotBlank() &&
                    (norm(it.id) == user ||
                        (it.fingerprintId.isNotBlank() && norm(it.fingerprintId) == user))
            }?.let { return it }

            // 3) Nama sama (abaikan spasi, titik, gelar tanda baca).
            val loginKeys = names.flatMap { nameKeys(it) }.toSet()
            activeKaryawan.firstOrNull { k ->
                nameKeys(k.nama).any { it in loginKeys }
            }?.let { return it }

            // 4) Nama karyawan mengandung / termuat dalam nama akun.
            val compactLogin = names.map { norm(it).replace(Regex("[^a-z0-9]"), "") }
                .filter { it.length >= 4 }
            return activeKaryawan.firstOrNull { k ->
                val ck = norm(k.nama).replace(Regex("[^a-z0-9]"), "")
                ck.length >= 4 && compactLogin.any { ck == it || ck.contains(it) || it.contains(ck) }
            }
        }

    fun linkTo(k: Karyawan) {
        store.linkKaryawan(k.id, k.nama)
    }

    fun unlink() {
        store.linkKaryawan("", "")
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
