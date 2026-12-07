package com.fcl.warehouse.data

import org.json.JSONArray
import org.json.JSONObject

/** Membuat objek JSON dengan cepat. Nilai null dikirim sebagai JSON null. */
fun json(vararg pairs: Pair<String, Any?>): JSONObject {
    val o = JSONObject()
    for ((k, v) in pairs) {
        if (v == null) o.put(k, JSONObject.NULL) else o.put(k, v)
    }
    return o
}

/** Pembantu kecil untuk membaca JSON dari REST FCL yang tipenya longgar. */
fun JSONObject.s(key: String): String {
    val v = opt(key)
    if (v == null || v == JSONObject.NULL) return ""
    return v.toString()
}

fun JSONObject.d(key: String): Double {
    val v = opt(key) ?: return 0.0
    if (v == JSONObject.NULL) return 0.0
    if (v is Number) return v.toDouble()
    return v.toString().trim().replace(",", ".").toDoubleOrNull() ?: 0.0
}

fun JSONObject.i(key: String): Int = d(key).toInt()

fun JSONObject.bool(key: String): Boolean {
    val v = opt(key) ?: return false
    if (v == JSONObject.NULL) return false
    if (v is Boolean) return v
    val s = v.toString()
    return s.equals("true", true) || s == "1"
}

fun JSONObject.obj(key: String): JSONObject? = optJSONObject(key)

fun JSONObject.arr(key: String): JSONArray? = optJSONArray(key)

fun JSONArray.objects(): List<JSONObject> {
    val list = ArrayList<JSONObject>(length())
    for (i in 0 until length()) {
        optJSONObject(i)?.let { list.add(it) }
    }
    return list
}

/** Ambil pesan error dari body JSON backend (message/error) atau teks mentah. */
fun errorMessage(body: String, code: Int): String {
    if (body.isBlank()) return "HTTP $code"
    return try {
        val o = JSONObject(body)
        o.s("message").ifBlank { o.s("error").ifBlank { o.s("detail") } }
            .ifBlank { "HTTP $code" }
    } catch (_: Exception) {
        body.take(200)
    }
}

fun norm(v: Any?): String = (v?.toString() ?: "").trim().lowercase()

fun normDivisi(v: Any?): String {
    val s = norm(v)
    return if (s == "semua divisi") "" else s
}

fun num(v: Any?): Double {
    if (v == null) return 0.0
    if (v is Number) return v.toDouble()
    return v.toString().trim().replace(",", ".").toDoubleOrNull() ?: 0.0
}
