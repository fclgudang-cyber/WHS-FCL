package com.fcl.warehouse.ui.stock

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Inventory2
import androidx.compose.material.icons.filled.LocationOn
import androidx.compose.material.icons.filled.SearchOff
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.viewmodel.compose.viewModel
import com.fcl.warehouse.data.StockGroup
import com.fcl.warehouse.data.StockRow
import com.fcl.warehouse.data.expClass
import com.fcl.warehouse.data.expLabel
import com.fcl.warehouse.data.fmtNum
import com.fcl.warehouse.ui.components.Badge
import com.fcl.warehouse.ui.components.BadgeTone
import com.fcl.warehouse.ui.components.Chip
import com.fcl.warehouse.ui.components.EmptyState
import com.fcl.warehouse.ui.components.LoadingRow
import com.fcl.warehouse.ui.components.ResultBanner
import com.fcl.warehouse.ui.components.ScanField
import com.fcl.warehouse.ui.components.SectionHead
import com.fcl.warehouse.ui.components.StatTile
import com.fcl.warehouse.ui.components.SubHead
import com.fcl.warehouse.ui.components.ViewHead
import com.fcl.warehouse.ui.theme.PdaColors

@OptIn(ExperimentalLayoutApi::class)
@Composable
fun StockCheckScreen(vm: StockCheckViewModel = viewModel()) {
    LaunchedEffect(Unit) { vm.load() }

    BackHandler(enabled = vm.mode != StockMode.Idle) { vm.back() }

    LazyColumn(
        modifier = Modifier.fillMaxWidth(),
        contentPadding = PaddingValues(start = 14.dp, end = 14.dp, top = 14.dp, bottom = 28.dp),
        verticalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        item {
            ViewHead(
                title = "Cek Stock Barang",
                subtitle = "Scan lokasi, SKU, atau barcode untuk melihat detail stok",
                onRefresh = { vm.load() },
            )
        }

        item {
            ScanField(
                value = vm.query,
                onValueChange = { vm.query = it },
                onSubmit = { vm.handleScan(it) },
                placeholder = "Scan / ketik lokasi, SKU, atau barcode",
                buttonText = "Cari",
            )
        }

        if (vm.error.isNotBlank()) {
            item { ResultBanner(false, "Gagal memuat data stok", vm.error) }
        }

        if (vm.loading) {
            item { LoadingRow("Memuat data stok…") }
        } else {
            when (vm.mode) {
                StockMode.Idle -> idleContent(vm)
                StockMode.Results -> resultsContent(vm)
                StockMode.Detail -> detailContent(vm)
                StockMode.Location -> locationContent(vm)
                StockMode.NotFound -> notFoundContent(vm)
            }
        }
    }
}

@OptIn(ExperimentalLayoutApi::class)
private fun androidx.compose.foundation.lazy.LazyListScope.idleContent(vm: StockCheckViewModel) {
    // Isi LazyColumn: setiap blok dibungkus item { } yang composable.
    val s = vm.summary

    item {
        Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
            Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                StatTile("Jenis SKU", s.jenis.toString(), Modifier.weight(1f))
                StatTile("Total Unit", fmtNum(s.unit), Modifier.weight(1f), PdaColors.ok)
            }
            Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                StatTile("Stok Rendah", s.rendah.toString(), Modifier.weight(1f), PdaColors.warn)
                StatTile("Segera Exp", s.exp.toString(), Modifier.weight(1f), PdaColors.danger)
            }
        }
    }

    item {
        Column {
            SectionHead("Lokasi", s.lokasi)
            Spacer(Modifier.height(8.dp))
            if (vm.locations.isEmpty()) {
                Text("Belum ada data lokasi.", fontSize = 11.sp, color = PdaColors.muted)
            } else {
                FlowRow(
                    horizontalArrangement = Arrangement.spacedBy(6.dp),
                    verticalArrangement = Arrangement.spacedBy(6.dp),
                ) {
                    vm.locations.take(30).forEach { loc ->
                        Row(
                            modifier = Modifier
                                .clip(RoundedCornerShape(999.dp))
                                .background(Color.White)
                                .border(1.dp, PdaColors.border, RoundedCornerShape(999.dp))
                                .clickable { vm.openLocation(loc) }
                                .padding(horizontal = 10.dp, vertical = 6.dp),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Icon(
                                Icons.Filled.LocationOn,
                                null,
                                tint = PdaColors.primary,
                                modifier = Modifier.size(12.dp),
                            )
                            Spacer(Modifier.width(4.dp))
                            Text(loc, fontSize = 11.sp, fontWeight = FontWeight.SemiBold, color = Color(0xFF334155))
                        }
                    }
                }
            }
        }
    }

    if (vm.lowGroups.isNotEmpty()) {
        item { SectionHead("Perlu restock", vm.lowGroups.size) }
        items(vm.lowGroups, key = { it.key }) { g ->
            StockResultRow(g) { vm.openGroup(g.key) }
        }
    }
}

private fun androidx.compose.foundation.lazy.LazyListScope.resultsContent(vm: StockCheckViewModel) {
    item {
        SubHead(
            title = "Hasil pencarian",
            subtitle = "\"${vm.lastQuery}\" · ${vm.searchGroups.size} hasil",
            onBack = { vm.back() },
        )
    }
    items(vm.searchGroups, key = { it.key }) { g ->
        StockResultRow(g) { vm.openGroup(g.key) }
    }
}

private fun androidx.compose.foundation.lazy.LazyListScope.detailContent(vm: StockCheckViewModel) {
    val group = vm.selectedGroup ?: return
    item {
        SubHead(
            title = "Detail Barang",
            subtitle = group.sku,
            onBack = { vm.back() },
        )
    }
    item {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .clip(RoundedCornerShape(14.dp))
                .background(Color.White)
                .border(1.dp, PdaColors.border, RoundedCornerShape(14.dp))
                .padding(13.dp),
        ) {
            Text(
                group.nama,
                fontSize = 16.sp,
                fontWeight = FontWeight.ExtraBold,
                color = PdaColors.text,
            )
            Spacer(Modifier.height(7.dp))
            Row(verticalAlignment = Alignment.CenterVertically) {
                Badge(group.status, statusTone(group.status))
                Spacer(Modifier.width(6.dp))
                TagText(group.kategori)
                Spacer(Modifier.width(6.dp))
                TagText(group.satuan.ifBlank { "-" })
            }
            Spacer(Modifier.height(10.dp))
            Row {
                Column(Modifier.weight(1f)) {
                    Text("SKU", fontSize = 9.sp, color = PdaColors.muted, fontWeight = FontWeight.Bold)
                    Text(group.sku, fontSize = 12.sp, fontWeight = FontWeight.Bold, color = PdaColors.text)
                }
                Column(Modifier.weight(1f)) {
                    Text("Barcode", fontSize = 9.sp, color = PdaColors.muted, fontWeight = FontWeight.Bold)
                    Text(
                        group.barcode.ifBlank { "-" },
                        fontSize = 12.sp,
                        fontWeight = FontWeight.Bold,
                        color = PdaColors.text,
                    )
                }
            }
        }
    }
    item {
        Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            StatTile("Total Stok", fmtNum(group.total), Modifier.weight(1f), PdaColors.ok)
            StatTile("Stok Min", fmtNum(group.minRef), Modifier.weight(1f))
            StatTile("Batch", group.rows.size.toString(), Modifier.weight(1f))
        }
    }
    item { SectionHead("Rincian batch & lokasi", group.rows.size) }
    items(group.rows) { row ->
        BatchCard(row, group.satuan)
    }
}

private fun androidx.compose.foundation.lazy.LazyListScope.locationContent(vm: StockCheckViewModel) {
    item {
        SubHead(
            title = "Lokasi ${vm.selectedLocation}",
            subtitle = "${vm.locationGroups.size} jenis · ${fmtNum(vm.locationUnit)} unit",
            onBack = { vm.back() },
        )
    }
    items(vm.locationGroups, key = { it.key }) { g ->
        StockResultRow(g) { vm.openGroup(g.key) }
    }
    if (vm.locationGroups.isEmpty()) {
        item {
            EmptyState(Icons.Filled.Inventory2, "Tidak ada barang pada lokasi ini.")
        }
    }
}

private fun androidx.compose.foundation.lazy.LazyListScope.notFoundContent(vm: StockCheckViewModel) {
    item {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .clip(RoundedCornerShape(14.dp))
                .background(Color(0xB3FFFFFF))
                .border(1.dp, Color(0xFFCBD5E1), RoundedCornerShape(14.dp))
                .padding(horizontal = 20.dp, vertical = 34.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            Icon(Icons.Filled.SearchOff, null, tint = PdaColors.muted, modifier = Modifier.size(34.dp))
            Spacer(Modifier.height(8.dp))
            Text(
                "Kode tidak ditemukan",
                fontSize = 14.sp,
                fontWeight = FontWeight.Bold,
                color = PdaColors.text,
            )
            Spacer(Modifier.height(4.dp))
            Text(
                "\"${vm.lastQuery}\" tidak cocok dengan lokasi, SKU, maupun barcode.",
                fontSize = 11.sp,
                color = PdaColors.muted,
            )
            Spacer(Modifier.height(12.dp))
            Button(
                onClick = { vm.clearResult() },
                shape = RoundedCornerShape(10.dp),
                colors = ButtonDefaults.buttonColors(containerColor = PdaColors.primary),
            ) {
                Text("Coba lagi", fontSize = 12.sp, fontWeight = FontWeight.Bold)
            }
        }
    }
}

@Composable
private fun StockResultRow(group: StockGroup, onClick: () -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(13.dp))
            .background(Color.White)
            .border(1.dp, PdaColors.border, RoundedCornerShape(13.dp))
            .clickable { onClick() }
            .padding(12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Column(Modifier.weight(1f)) {
            Text(
                group.nama,
                fontSize = 13.sp,
                fontWeight = FontWeight.Bold,
                color = PdaColors.text,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            Text(
                "${group.sku} · ${group.kategori} · ${group.hint}",
                fontSize = 10.sp,
                color = PdaColors.muted,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
        }
        Spacer(Modifier.width(8.dp))
        Column(horizontalAlignment = Alignment.End) {
            Badge(group.status, statusTone(group.status))
            Spacer(Modifier.height(4.dp))
            Text(
                "${fmtNum(group.total)} ${group.satuan}",
                fontSize = 11.sp,
                fontWeight = FontWeight.Bold,
                color = PdaColors.text,
            )
        }
    }
}

@Composable
private fun BatchCard(row: StockRow, fallbackSatuan: String) {
    val cls = expClass(row.expDate)
    val expColor = when (cls) {
        "expired" -> PdaColors.danger
        "soon" -> PdaColors.warn
        else -> PdaColors.muted
    }

    Column(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(13.dp))
            .background(Color.White)
            .border(1.dp, PdaColors.border, RoundedCornerShape(13.dp))
            .padding(12.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Row(Modifier.weight(1f), verticalAlignment = Alignment.CenterVertically) {
                Icon(Icons.Filled.LocationOn, null, tint = PdaColors.primary, modifier = Modifier.size(13.dp))
                Spacer(Modifier.width(4.dp))
                Text(
                    row.lokasi.ifBlank { "Tanpa lokasi" },
                    fontSize = 12.sp,
                    fontWeight = FontWeight.Bold,
                    color = PdaColors.text,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
            Text(
                "${fmtNum(row.stok)} ${row.satuan.ifBlank { fallbackSatuan }}",
                fontSize = 12.sp,
                fontWeight = FontWeight.ExtraBold,
                color = PdaColors.primary,
            )
        }
        Spacer(Modifier.height(5.dp))
        Row {
            Text(
                "Batch: ${row.batch.ifBlank { "-" }}",
                fontSize = 10.sp,
                color = PdaColors.muted,
            )
            Spacer(Modifier.width(10.dp))
            Text(
                "Min: ${fmtNum(row.stokMin)}",
                fontSize = 10.sp,
                color = PdaColors.muted,
            )
            if (row.expDate.isNotBlank()) {
                Spacer(Modifier.width(10.dp))
                Text(
                    "Exp: ${row.expDate.take(10)}" +
                        if (expLabel(row.expDate).isNotBlank()) " · ${expLabel(row.expDate)}" else "",
                    fontSize = 10.sp,
                    fontWeight = FontWeight.SemiBold,
                    color = expColor,
                )
            }
        }
    }
}

@Composable
private fun TagText(text: String) {
    Text(
        text,
        fontSize = 10.sp,
        color = Color(0xFF475569),
        modifier = Modifier
            .clip(RoundedCornerShape(999.dp))
            .background(Color(0xFFF1F5F9))
            .padding(horizontal = 8.dp, vertical = 3.dp),
    )
}

private fun statusTone(status: String): BadgeTone = when (status) {
    "Aman" -> BadgeTone.Ok
    "Rendah" -> BadgeTone.Warn
    else -> BadgeTone.Danger
}
