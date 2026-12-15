package com.fcl.warehouse.data

import android.content.Context
import android.content.SharedPreferences
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue

/**
 * Penyimpanan sesi + alamat server. Memakai Compose state agar layar ikut
 * berubah otomatis saat login/logout atau server diganti.
 */
class SessionStore(context: Context) {

    private val prefs: SharedPreferences =
        context.applicationContext.getSharedPreferences("fcl_pda_session", Context.MODE_PRIVATE)

    var baseUrl by mutableStateOf(prefs.getString(KEY_BASE, "") ?: "")
        private set

    var token by mutableStateOf(prefs.getString(KEY_TOKEN, "") ?: "")
        private set

    var refreshToken by mutableStateOf(prefs.getString(KEY_REFRESH, "") ?: "")
        private set

    var tokenExpiresAt by mutableStateOf(prefs.getLong(KEY_TOKEN_EXP, 0L))
        private set

    var refreshExpiresAt by mutableStateOf(prefs.getLong(KEY_REFRESH_EXP, 0L))
        private set

    var username by mutableStateOf(prefs.getString(KEY_USER, "") ?: "")
        private set

    var realname by mutableStateOf(prefs.getString(KEY_REALNAME, "") ?: "")
        private set

    var linkedKaryawanId by mutableStateOf(prefs.getString(KEY_LINK_ID, "") ?: "")
        private set

    var linkedKaryawanName by mutableStateOf(prefs.getString(KEY_LINK_NAME, "") ?: "")
        private set

    var linkedKaryawanUser by mutableStateOf(prefs.getString(KEY_LINK_USER, "") ?: "")
        private set

    // ── Hak akses (disamakan dengan web) ────────────────────────────────────
    /** Kode fitur efektif (Position bila dibatasi, selain itu kode role). */
    var accessCodes by mutableStateOf<Set<String>>(emptySet())
        private set

    /** true bila akun punya Position dengan Hak Akses (mode ketat). */
    var positionAccessActive by mutableStateOf(false)
        private set

    /** false sampai hak akses berhasil dimuat dari server. */
    var accessLoaded by mutableStateOf(false)
        private set

    /** Akun tanpa Position tetap kompatibel (semua menu terbuka). */
    fun can(code: String): Boolean = !positionAccessActive || accessCodes.contains(code)

    fun setAccess(codes: Set<String>, strict: Boolean) {
        accessCodes = codes
        positionAccessActive = strict
        accessLoaded = true
    }

    val isLoggedIn: Boolean get() = token.isNotBlank() && baseUrl.isNotBlank()

    val operatorName: String
        get() = realname.ifBlank { username }.ifBlank { "operator" }

    fun setServer(url: String) {
        baseUrl = normalizeServer(url)
        prefs.edit().putString(KEY_BASE, baseUrl).apply()
    }

    fun saveSession(
        accessToken: String,
        refresh: String,
        accessExpiresIn: Long,
        refreshExpiresIn: Long,
        user: String,
        name: String,
    ) {
        val now = System.currentTimeMillis()
        token = accessToken
        refreshToken = refresh
        tokenExpiresAt = if (accessExpiresIn > 0) now + accessExpiresIn * 1000 else now + 90 * 60 * 1000
        refreshExpiresAt = if (refreshExpiresIn > 0) now + refreshExpiresIn * 1000 else now + 12 * 60 * 60 * 1000
        username = user
        realname = name
        prefs.edit()
            .putString(KEY_TOKEN, token)
            .putString(KEY_REFRESH, refreshToken)
            .putLong(KEY_TOKEN_EXP, tokenExpiresAt)
            .putLong(KEY_REFRESH_EXP, refreshExpiresAt)
            .putString(KEY_USER, username)
            .putString(KEY_REALNAME, realname)
            .apply()
    }

    fun updateTokens(accessToken: String, refresh: String, accessExpiresIn: Long, refreshExpiresIn: Long) {
        val now = System.currentTimeMillis()
        token = accessToken
        if (refresh.isNotBlank()) refreshToken = refresh
        tokenExpiresAt = if (accessExpiresIn > 0) now + accessExpiresIn * 1000 else tokenExpiresAt
        refreshExpiresAt = if (refreshExpiresIn > 0) now + refreshExpiresIn * 1000 else refreshExpiresAt
        prefs.edit()
            .putString(KEY_TOKEN, token)
            .putString(KEY_REFRESH, refreshToken)
            .putLong(KEY_TOKEN_EXP, tokenExpiresAt)
            .putLong(KEY_REFRESH_EXP, refreshExpiresAt)
            .apply()
    }

    fun clear() {
        token = ""
        refreshToken = ""
        tokenExpiresAt = 0L
        refreshExpiresAt = 0L
        username = ""
        realname = ""
        accessCodes = emptySet()
        positionAccessActive = false
        accessLoaded = false
        prefs.edit()
            .remove(KEY_TOKEN)
            .remove(KEY_REFRESH)
            .remove(KEY_TOKEN_EXP)
            .remove(KEY_REFRESH_EXP)
            .remove(KEY_USER)
            .remove(KEY_REALNAME)
            .apply()
    }

    /** Simpan tautan profil ke baris master karyawan (per akun login). */
    fun linkKaryawan(id: String, nama: String) {
        linkedKaryawanId = id
        linkedKaryawanName = nama
        linkedKaryawanUser = username
        prefs.edit()
            .putString(KEY_LINK_ID, linkedKaryawanId)
            .putString(KEY_LINK_NAME, linkedKaryawanName)
            .putString(KEY_LINK_USER, linkedKaryawanUser)
            .apply()
    }

    /** ID karyawan yang tertaut untuk akun yang sedang login (kosong bila belum). */
    fun linkedKaryawanIdFor(user: String): String {
        val same = norm(linkedKaryawanUser) == norm(user)
        return if (same && user.isNotBlank()) linkedKaryawanId else ""
    }

    companion object {
        private const val KEY_BASE = "baseUrl"
        private const val KEY_TOKEN = "token"
        private const val KEY_REFRESH = "refreshToken"
        private const val KEY_TOKEN_EXP = "tokenExpiresAt"
        private const val KEY_REFRESH_EXP = "refreshExpiresAt"
        private const val KEY_USER = "username"
        private const val KEY_REALNAME = "realname"
        private const val KEY_LINK_ID = "linkedKaryawanId"
        private const val KEY_LINK_NAME = "linkedKaryawanName"
        private const val KEY_LINK_USER = "linkedKaryawanUser"

        fun normalizeServer(raw: String): String {
            var v = raw.trim()
            if (v.isEmpty()) return ""
            if (!v.startsWith("http://") && !v.startsWith("https://")) {
                v = "http://$v"
            }
            return v.trimEnd('/')
        }
    }
}
