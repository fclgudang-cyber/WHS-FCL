package com.fcl.warehouse.ui.stock

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.fcl.warehouse.App
import com.fcl.warehouse.data.StockGroup
import com.fcl.warehouse.data.StockRow
import com.fcl.warehouse.data.groupStockBySku
import com.fcl.warehouse.data.norm
import com.fcl.warehouse.data.stockExpiringCount
import com.fcl.warehouse.data.stockLowCount
import com.fcl.warehouse.ui.components.ScanResult
import com.fcl.warehouse.util.Feedback
import kotlinx.coroutines.launch

enum class StockMode { Idle, Results, Detail, Location, NotFound }

data class StockSummary(
    val jenis: Int,
    val unit: Double,
    val rendah: Int,
    val exp: Int,
    val lokasi: Int,
)

class StockCheckViewModel : ViewModel() {

    private val repo = App.container.repo
    private val context = App.container.context

    var loading by mutableStateOf(true)
        private set
    var error by mutableStateOf("")
        private set
    var rows by mutableStateOf<List<StockRow>>(emptyList())
        private set

    var query by mutableStateOf("")
    var lastQuery by mutableStateOf("")
        private set
    var mode by mutableStateOf(StockMode.Idle)
        private set
    var selectedKey by mutableStateOf("")
        private set
    var selectedLocation by mutableStateOf("")
        private set

    fun load() {
        viewModelScope.launch {
            loading = true
            error = ""
            try {
                rows = repo.loadStock()
            } catch (e: Exception) {
                error = e.message ?: "Gagal memuat data stok"
            } finally {
                loading = false
            }
        }
    }

    val groups: List<StockGroup>
        get() = groupStockBySku(rows)

    val locations: List<String>
        get() = rows.map { it.lokasi.trim() }.filter { it.isNotEmpty() }.distinct()
            .sortedWith(compareBy { it.lowercase() })

    val summary: StockSummary
        get() {
            val g = groups
            return StockSummary(
                jenis = g.size,
                unit = g.sumOf { it.total },
                rendah = stockLowCount(g),
                exp = stockExpiringCount(g, 30),
                lokasi = locations.size,
            )
        }

    val selectedGroup: StockGroup?
        get() = groups.firstOrNull { it.key == selectedKey }

    val locationGroups: List<StockGroup>
        get() = groups.filter { g -> g.rows.any { norm(it.lokasi) == norm(selectedLocation) } }

    val locationUnit: Double
        get() = locationGroups.sumOf { g ->
            g.rows.filter { norm(it.lokasi) == norm(selectedLocation) }.sumOf { it.stok }
        }

    val searchGroups: List<StockGroup>
        get() {
            val q = norm(lastQuery)
            if (q.isEmpty()) return emptyList()
            return groups.filter { g ->
                norm(g.sku).contains(q) ||
                    norm(g.nama).contains(q) ||
                    norm(g.barcode).contains(q) ||
                    norm(g.kategori).contains(q) ||
                    g.rows.any { norm(it.lokasi).contains(q) || norm(it.batch).contains(q) }
            }.take(40)
        }

    val lowGroups: List<StockGroup>
        get() = groups.filter { it.minRef > 0 && it.total <= it.minRef }
            .sortedBy { it.total }
            .take(8)

    fun openGroup(key: String) {
        selectedKey = key
        mode = StockMode.Detail
        Feedback.ok(context)
    }

    fun openLocation(location: String) {
        selectedLocation = location
        mode = StockMode.Location
        Feedback.ok(context)
    }

    fun back() {
        mode = StockMode.Idle
        selectedKey = ""
        selectedLocation = ""
        query = ""
        lastQuery = ""
    }

    fun handleScan(value: String) {
        val raw = value.trim()
        if (raw.isEmpty()) return
        val key = norm(raw)
        lastQuery = raw
        query = ""

        groups.firstOrNull { norm(it.sku) == key }?.let {
            openGroup(it.key)
            return
        }
        groups.firstOrNull { g ->
            norm(g.barcode) == key || g.rows.any { norm(it.barcode) == key }
        }?.let {
            openGroup(it.key)
            return
        }
        locations.firstOrNull { norm(it) == key }?.let {
            openLocation(it)
            return
        }

        val results = searchGroups
        if (results.size == 1) {
            openGroup(results[0].key)
            return
        }
        mode = if (results.isNotEmpty()) StockMode.Results else StockMode.NotFound
        if (results.isNotEmpty()) Feedback.ok(context) else Feedback.fail(context)
    }

    fun clearResult() {
        mode = StockMode.Idle
        lastQuery = ""
        selectedKey = ""
        selectedLocation = ""
    }
}
