package com.fcl.warehouse.data

import android.content.Context
import android.util.Base64
import com.fcl.warehouse.R
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.MultipartBody
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONArray
import org.json.JSONObject
import java.net.URLEncoder
import java.security.KeyStore
import java.security.cert.CertificateException
import java.security.cert.CertificateFactory
import java.security.cert.X509Certificate
import java.util.UUID
import java.util.concurrent.TimeUnit
import javax.crypto.Cipher
import javax.crypto.spec.IvParameterSpec
import javax.crypto.spec.SecretKeySpec
import javax.net.ssl.SSLContext
import javax.net.ssl.TrustManagerFactory
import javax.net.ssl.X509TrustManager

class ApiException(val code: Int, override val message: String) : Exception(message)

data class Filter(val col: String, val op: String? = null, val value: Any? = null)

data class UserSession(val username: String, val realname: String)

/**
 * Klien REST untuk backend FCL (admin-service).
 * Kontrak sama dengan web: /admin/v1/... untuk auth, /api/tables/{t} untuk data.
 */
class ApiClient(private val store: SessionStore, context: Context) {

    // Android 5/6 tidak punya root CA Let's Encrypt (ISRG X1/X2) di trust store
    // bawaan, dan network_security_config hanya dipakai mulai API 24. Karena itu
    // root CA disertakan manual ke TrustManager OkHttp (berlaku di API 21+).
    private val trustManager = buildTrustManager(context)
    private val sslContext = SSLContext.getInstance("TLS").apply {
        init(null, arrayOf(trustManager), null)
    }

    private val client = OkHttpClient.Builder()
        .sslSocketFactory(sslContext.socketFactory, trustManager)
        .connectTimeout(20, TimeUnit.SECONDS)
        .readTimeout(60, TimeUnit.SECONDS)
        .writeTimeout(60, TimeUnit.SECONDS)
        .retryOnConnectionFailure(true)
        .build()

    private val jsonMedia = "application/json; charset=utf-8".toMediaType()
    private val refreshMutex = Mutex()

    private fun url(path: String): String = store.baseUrl.trimEnd('/') + path

    private suspend fun exec(method: String, path: String, body: String?): Pair<Int, String> =
        withContext(Dispatchers.IO) {
            val builder = Request.Builder().url(url(path))
            when (method) {
                "GET" -> builder.get()
                "POST" -> builder.post((body ?: "{}").toRequestBody(jsonMedia))
                "PUT" -> builder.put((body ?: "{}").toRequestBody(jsonMedia))
                "PATCH" -> builder.patch((body ?: "{}").toRequestBody(jsonMedia))
                "DELETE" -> builder.delete()
                else -> builder.get()
            }
            if (store.token.isNotBlank()) builder.header("Authorization", "Bearer ${store.token}")
            builder.header("Accept", "application/json")
            builder.header("X-Requested-With", "XMLHttpRequest")
            client.newCall(builder.build()).execute().use { resp ->
                resp.code to (resp.body?.string() ?: "")
            }
        }

    private suspend fun request(
        method: String,
        path: String,
        body: String? = null,
        allowRefresh: Boolean = true,
    ): String {
        if (store.baseUrl.isBlank()) throw ApiException(0, "Alamat server belum diatur")
        val (code, text) = exec(method, path, body)
        if (code == 401 && allowRefresh && store.refreshToken.isNotBlank()) {
            if (tryRefresh()) return request(method, path, body, allowRefresh = false)
        }
        if (code !in 200..299) throw ApiException(code, errorMessage(text, code))
        return text
    }

    private suspend fun tryRefresh(): Boolean = refreshMutex.withLock {
        val rt = store.refreshToken
        if (rt.isBlank()) return false
        val body = JSONObject()
            .put("grant_type", "refresh_token")
            .put("refresh_token", rt)
            .toString()
        val (code, text) = exec("POST", "/admin/v1/refresh-token", body)
        if (code !in 200..299) {
            store.clear()
            return false
        }
        return try {
            val o = JSONObject(text)
            val access = o.s("access_token")
            if (access.isBlank()) {
                store.clear()
                false
            } else {
                store.updateTokens(
                    accessToken = access,
                    refresh = o.s("refresh_token"),
                    accessExpiresIn = o.s("expires_in").toLongOrNull() ?: 0L,
                    refreshExpiresIn = o.s("refresh_expires_in").toLongOrNull() ?: 0L,
                )
                true
            }
        } catch (_: Exception) {
            store.clear()
            false
        }
    }

    // ── Auth ────────────────────────────────────────────────────────────────
    suspend fun login(server: String, username: String, password: String): UserSession {
        store.setServer(server)
        if (store.baseUrl.isBlank()) throw ApiException(0, "Alamat server belum diisi")
        val body = JSONObject()
            .put("username", username.trim())
            .put("password", Aes.encrypt(password))
            .put("grant_type", "password")
            .toString()
        val (code, text) = exec("POST", "/admin/v1/login", body)
        if (code !in 200..299) throw ApiException(code, errorMessage(text, code))
        val o = try {
            JSONObject(text)
        } catch (_: Exception) {
            throw ApiException(code, "Respons login tidak valid")
        }
        val access = o.s("access_token")
        if (access.isBlank()) throw ApiException(code, "Access token tidak diterima")
        store.saveSession(
            accessToken = access,
            refresh = o.s("refresh_token"),
            accessExpiresIn = o.s("expires_in").toLongOrNull() ?: 0L,
            refreshExpiresIn = o.s("refresh_expires_in").toLongOrNull() ?: 0L,
            user = username.trim(),
            name = "",
        )
        var realname = ""
        try {
            val me = me()
            realname = me.s("realname").ifBlank { me.s("nickname") }
            store.saveSession(
                accessToken = store.token,
                refresh = store.refreshToken,
                accessExpiresIn = 0,
                refreshExpiresIn = 0,
                user = me.s("username").ifBlank { username.trim() },
                name = realname,
            )
        } catch (_: Exception) {
            // Profil gagal diambil tidak menggagalkan login.
        }
        try {
            loadMyAccess()
        } catch (_: Exception) {
            // Hak akses gagal dimuat tidak menggagalkan login.
        }
        return UserSession(store.username, store.realname)
    }

    suspend fun me(): JSONObject = JSONObject(request("GET", "/admin/v1/me"))

    /**
     * Muat hak akses akun, sama seperti web:
     * - tanpa Position / Position tanpa Hak Akses → kode role
     * - Position berisi Hak Akses → kode Position + sys:access_backend
     */
    suspend fun loadMyAccess() {
        val roleCodes = mutableSetOf<String>()
        try {
            val o = JSONObject(request("GET", "/admin/v1/perm-codes"))
            val arr = o.optJSONArray("codes")
            if (arr != null) {
                for (i in 0 until arr.length()) {
                    val c = arr.optString(i)
                    if (c.isNotBlank()) roleCodes.add(c)
                }
            }
        } catch (_: Exception) {
            // Biarkan kosong; mode kompatibel tetap jalan.
        }

        var strict = false
        var granted: MutableSet<String>? = null
        try {
            val me = me()
            val ids = mutableSetOf<Long>()
            me.optJSONArray("positionIds")?.let { arr ->
                for (i in 0 until arr.length()) {
                    val id = arr.optLong(i)
                    if (id > 0) ids.add(id)
                }
            }
            if (me.has("positionId") && !me.isNull("positionId")) {
                val id = me.optLong("positionId")
                if (id > 0) ids.add(id)
            }
            if (ids.isNotEmpty()) {
                val positions = query("sys_positions", select = "id,permissions", limit = 5000)
                val codes = mutableSetOf<String>()
                for (i in 0 until positions.length()) {
                    val p = positions.optJSONObject(i) ?: continue
                    if (!ids.contains(p.optLong("id"))) continue
                    val raw = p.optString("permissions")
                    if (raw.isBlank()) continue
                    try {
                        val arr = JSONArray(raw)
                        for (j in 0 until arr.length()) {
                            val c = arr.optString(j)
                            if (c.isNotBlank()) codes.add(c)
                        }
                    } catch (_: Exception) {
                        // permissions bukan JSON valid → abaikan.
                    }
                }
                if (codes.isNotEmpty()) {
                    codes.add("sys:access_backend")
                    granted = codes
                    strict = true
                }
            }
        } catch (_: Exception) {
            // Gagal memuat Position → pakai kode role.
        }

        store.setAccess(granted ?: roleCodes, strict)
    }

    suspend fun logout() {
        try {
            request("POST", "/admin/v1/logout", "{}", allowRefresh = false)
        } catch (_: Exception) {
            // Abaikan; sesi lokal tetap dibersihkan.
        } finally {
            store.clear()
        }
    }

    // ── Tabel generik ───────────────────────────────────────────────────────
    suspend fun query(
        table: String,
        select: String = "*",
        order: String? = null,
        limit: Int? = null,
        offset: Int? = null,
        filters: List<Filter> = emptyList(),
    ): JSONArray {
        val q = StringBuilder("?select=").append(enc(select))
        for (f in filters) {
            if (f.value == null) continue
            val key = "f_" + f.col + if (!f.op.isNullOrBlank() && f.op != "eq") "__${f.op}" else ""
            q.append('&').append(enc(key)).append('=').append(enc(f.value.toString()))
        }
        if (!order.isNullOrBlank()) q.append("&order=").append(enc(order))
        if (limit != null) q.append("&limit=").append(limit)
        if (offset != null) q.append("&offset=").append(offset)
        val text = request("GET", "/api/tables/${enc(table)}$q")
        return try {
            JSONArray(text)
        } catch (_: Exception) {
            JSONArray()
        }
    }

    suspend fun insert(table: String, rows: List<JSONObject>): String {
        val arr = JSONArray()
        rows.forEach { arr.put(it) }
        return request("POST", "/api/tables/${enc(table)}", arr.toString())
    }

    suspend fun patch(table: String, id: String, changes: JSONObject): String =
        request("PATCH", "/api/tables/${enc(table)}?f_id=${enc(id)}", changes.toString())

    suspend fun delete(table: String, id: String): String =
        request("DELETE", "/api/tables/${enc(table)}?f_id=${enc(id)}")

    suspend fun deleteWhere(table: String, filters: List<Filter>): String {
        val q = StringBuilder()
        for (f in filters) {
            val key = "f_" + f.col + if (!f.op.isNullOrBlank() && f.op != "eq") "__${f.op}" else ""
            if (q.isNotEmpty()) q.append('&')
            q.append(enc(key)).append('=').append(enc(f.value.toString()))
        }
        return request("DELETE", "/api/tables/${enc(table)}?$q")
    }

    private fun enc(v: String): String = URLEncoder.encode(v, "UTF-8")

    // ── Upload bukti (Petty Cash) ───────────────────────────────────────────
    /** POST multipart ke /api/file/upload; mengembalikan URL bukti tersimpan. */
    suspend fun uploadFile(
        fileName: String,
        mimeType: String,
        bytes: ByteArray,
        period: String,
        allowRefresh: Boolean = true,
    ): String {
        if (store.baseUrl.isBlank()) throw ApiException(0, "Alamat server belum diatur")
        if (bytes.isEmpty()) throw ApiException(0, "File kosong")
        val safeName = fileName.ifBlank { "bukti.jpg" }
        val media = (mimeType.ifBlank { "application/octet-stream" }).toMediaType()
        val body = MultipartBody.Builder()
            .setType(MultipartBody.FORM)
            .addFormDataPart("file", safeName, bytes.toRequestBody(media))
            .addFormDataPart("period", period.ifBlank { "Tanpa Periode" })
            .build()
        val (code, text) = withContext(Dispatchers.IO) {
            val builder = Request.Builder()
                .url(url("/api/file/upload"))
                .post(body)
                .header("Accept", "application/json")
                .header("X-Requested-With", "XMLHttpRequest")
            if (store.token.isNotBlank()) builder.header("Authorization", "Bearer ${store.token}")
            client.newCall(builder.build()).execute().use { resp ->
                resp.code to (resp.body?.string() ?: "")
            }
        }
        if (code == 401 && allowRefresh && store.refreshToken.isNotBlank()) {
            if (tryRefresh()) return uploadFile(fileName, mimeType, bytes, period, allowRefresh = false)
        }
        if (code !in 200..299) throw ApiException(code, errorMessage(text, code))
        val o = try {
            JSONObject(text)
        } catch (_: Exception) {
            throw ApiException(code, "Respons upload tidak valid")
        }
        if (!o.bool("success")) throw ApiException(code, o.s("message").ifBlank { "Upload gagal" })
        val link = o.s("url")
        if (link.isBlank()) throw ApiException(code, "URL bukti tidak diterima")
        return link
    }

    private object Aes {
        private const val KEY = "f51d66a73d8a0927"

        fun encrypt(plain: String): String {
            val keyBytes = KEY.toByteArray(Charsets.UTF_8)
            val cipher = Cipher.getInstance("AES/CBC/PKCS5Padding")
            cipher.init(
                Cipher.ENCRYPT_MODE,
                SecretKeySpec(keyBytes, "AES"),
                IvParameterSpec(keyBytes),
            )
            return Base64.encodeToString(cipher.doFinal(plain.toByteArray(Charsets.UTF_8)), Base64.NO_WRAP)
        }
    }
}

private fun buildTrustManager(context: Context): X509TrustManager {
    // Trust anchor bawaan sistem (untuk CA lain).
    val systemFactory = TrustManagerFactory.getInstance(TrustManagerFactory.getDefaultAlgorithm())
    systemFactory.init(null as KeyStore?)
    val system = systemFactory.trustManagers.filterIsInstance<X509TrustManager>()

    // Trust anchor tambahan: root CA Let's Encrypt yang dibundel.
    val keyStore = KeyStore.getInstance(KeyStore.getDefaultType())
    keyStore.load(null, null)
    val certFactory = CertificateFactory.getInstance("X.509")
    for (resId in intArrayOf(R.raw.isrg_root_x1, R.raw.isrg_root_x2)) {
        context.resources.openRawResource(resId).use { input ->
            certFactory.generateCertificates(input).forEach { cert ->
                keyStore.setCertificateEntry(UUID.randomUUID().toString(), cert)
            }
        }
    }
    val extraFactory = TrustManagerFactory.getInstance(TrustManagerFactory.getDefaultAlgorithm())
    extraFactory.init(keyStore)
    val extra = extraFactory.trustManagers.filterIsInstance<X509TrustManager>()
    return CompositeTrustManager(system + extra)
}

private class CompositeTrustManager(private val delegates: List<X509TrustManager>) : X509TrustManager {
    override fun checkClientTrusted(chain: Array<out X509Certificate>?, authType: String?) {
        var lastError: CertificateException? = null
        for (manager in delegates) {
            try {
                manager.checkClientTrusted(chain, authType)
                return
            } catch (e: CertificateException) {
                lastError = e
            }
        }
        throw lastError ?: CertificateException("Tidak ada trust anchor yang cocok")
    }

    override fun checkServerTrusted(chain: Array<out X509Certificate>?, authType: String?) {
        var lastError: CertificateException? = null
        for (manager in delegates) {
            try {
                manager.checkServerTrusted(chain, authType)
                return
            } catch (e: CertificateException) {
                lastError = e
            }
        }
        throw lastError ?: CertificateException("Tidak ada trust anchor yang cocok")
    }

    override fun getAcceptedIssuers(): Array<X509Certificate> =
        delegates.flatMap { it.acceptedIssuers.toList() }
            .distinctBy { it.subjectX500Principal }
            .toTypedArray()
}
