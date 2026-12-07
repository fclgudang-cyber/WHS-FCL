package com.fcl.warehouse.ui.opname

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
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
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.CalendarMonth
import androidx.compose.material.icons.filled.Check
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material.icons.filled.Inventory2
import androidx.compose.material.icons.filled.ListAlt
import androidx.compose.material.icons.filled.PlayArrow
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.viewmodel.compose.viewModel
import com.fcl.warehouse.data.fmtNum
import com.fcl.warehouse.data.norm
import com.fcl.warehouse.data.todayKey
import com.fcl.warehouse.ui.components.Badge
import com.fcl.warehouse.ui.components.BadgeTone
import com.fcl.warehouse.ui.components.Chip
import com.fcl.warehouse.ui.components.ConfirmDialog
import com.fcl.warehouse.ui.components.ConfirmRequest
import com.fcl.warehouse.ui.components.DateField
import com.fcl.warehouse.ui.components.DropdownField
import com.fcl.warehouse.ui.components.EmptyState
import com.fcl.warehouse.ui.components.FilterChipBar
import com.fcl.warehouse.ui.components.LoadingRow
import com.fcl.warehouse.ui.components.MetaItem
import com.fcl.warehouse.ui.components.ProgressCard
import com.fcl.warehouse.ui.components.ResultBanner
import com.fcl.warehouse.ui.components.ScanField
import com.fcl.warehouse.ui.components.SectionHead
import com.fcl.warehouse.ui.components.StatTile
import com.fcl.warehouse.ui.components.SubHead
import com.fcl.warehouse.ui.components.ViewHead
import com.fcl.warehouse.ui.components.qtyText
import com.fcl.warehouse.ui.theme.PdaColors

@Composable
fun StockOpnameScreen(vm: StockOpnameViewModel = viewModel()) {
    LaunchedEffect(Unit) { vm.load() }

    BackHandler(enabled = vm.inWork) { vm.backToList() }

    var confirm by remember { mutableStateOf<ConfirmRequest?>(null) }
    var showCreate by remember { mutableStateOf(false) }

    confirm?.let { ConfirmDialog(it) { confirm = null } }

    if (showCreate) {
        CreateSessionDialog(
            locations = vm.locations,
            busy = vm.busy,
            onDismiss = { showCreate = false },
            onCreate = { tanggal, semua, lokasi, catatan ->
                vm.createSession(tanggal, semua, lokasi, catatan) { showCreate = false }
            },
        )
    }

    if (vm.inWork) {
        WorkView(vm) { confirm = it }
    } else {
        SessionListView(vm, onCreate = { showCreate = true }) { confirm = it }
    }
}

// ── Daftar sesi ─────────────────────────────────────────────────────────────
@Composable
private fun SessionListView(
    vm: StockOpnameViewModel,
    onCreate: () -> Unit,
    onConfirm: (ConfirmRequest) -> Unit,
) {
    val counts = vm.sessionCounts

    LazyColumn(
        modifier = Modifier.fillMaxWidth(),
        contentPadding = PaddingValues(start = 14.dp, end = 14.dp, top = 14.dp, bottom = 28.dp),
        verticalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        item {
            ViewHead(
                title = "Stock Opname Barang",
                subtitle = "Hitung fisik per lokasi dengan scan",
                onRefresh = { vm.load() },
            )
        }

        item {
            Button(
                onClick = onCreate,
                modifier = Modifier.fillMaxWidth().height(46.dp),
                shape = RoundedCornerShape(12.dp),
                colors = ButtonDefaults.buttonColors(containerColor = PdaColors.primary),
            ) {
                Icon(Icons.Filled.Add, null, modifier = Modifier.size(16.dp))
                Spacer(Modifier.width(6.dp))
                Text("Sesi Opname Baru", fontSize = 13.sp, fontWeight = FontWeight.Bold)
            }
        }

        item {
            Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
                Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                    StatTile("Total Sesi", counts.total.toString(), Modifier.weight(1f))
                    StatTile("Menunggu", counts.menunggu.toString(), Modifier.weight(1f), PdaColors.warn)
                }
                Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                    StatTile("Selesai", counts.selesai.toString(), Modifier.weight(1f), PdaColors.ok)
                    StatTile("Final", counts.final.toString(), Modifier.weight(1f))
                }
            }
        }

        if (vm.error.isNotBlank()) {
            item { ResultBanner(false, "Stock Opname", vm.error) }
        }

        if (vm.loading) {
            item { LoadingRow("Memuat sesi stock opname…") }
        } else {
            items(vm.sessions, key = { it.id }) { session ->
                SessionCard(
                    session = session,
                    busy = vm.busy,
                    onOpen = { vm.openSession(session) },
                    onAdjust = {
                        onConfirm(
                            ConfirmRequest(
                                title = "Terapkan adjustment?",
                                message = "Stok sistem akan diubah sesuai stok fisik sesi ${session.tanggal} (${session.lokasi}).",
                                confirmText = "Adjustment",
                                onConfirm = { vm.adjustment(session) },
                            ),
                        )
                    },
                    onReject = {
                        onConfirm(
                            ConfirmRequest(
                                title = "Tolak sesi opname?",
                                message = "Stok tidak akan diubah. Sesi ditandai sebagai Ditolak.",
                                confirmText = "Tolak",
                                danger = true,
                                onConfirm = { vm.rejectSession(session) },
                            ),
                        )
                    },
                    onDelete = {
                        onConfirm(
                            ConfirmRequest(
                                title = "Hapus sesi opname?",
                                message = "Sesi ${session.tanggal} (${session.lokasi}) beserta seluruh hasilnya akan dihapus.",
                                confirmText = "Hapus",
                                danger = true,
                                onConfirm = { vm.deleteSession(session) },
                            ),
                        )
                    },
                )
            }
            if (vm.sessions.isEmpty()) {
                item {
                    EmptyState(
                        icon = Icons.Filled.ListAlt,
                        text = "Belum ada sesi stock opname.",
                        action = {
                            Button(
                                onClick = onCreate,
                                shape = RoundedCornerShape(10.dp),
                                colors = ButtonDefaults.buttonColors(containerColor = PdaColors.primary),
                            ) {
                                Text("Buat sesi pertama", fontSize = 12.sp, fontWeight = FontWeight.Bold)
                            }
                        },
                    )
                }
            }
        }
    }
}

@Composable
private fun SessionCard(
    session: SoSession,
    busy: Boolean,
    onOpen: () -> Unit,
    onAdjust: () -> Unit,
    onReject: () -> Unit,
    onDelete: () -> Unit,
) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(14.dp))
            .background(Color.White)
            .border(1.dp, PdaColors.border, RoundedCornerShape(14.dp))
            .clickable { onOpen() }
            .padding(12.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(
                session.lokasi,
                fontSize = 13.sp,
                fontWeight = FontWeight.Bold,
                color = PdaColors.text,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                modifier = Modifier.weight(1f),
            )
            Badge(session.status, sessionTone(session.status))
        }
        Spacer(Modifier.height(6.dp))
        Row {
            MetaItem(Icons.Filled.CalendarMonth, session.tanggal.ifBlank { "-" })
            Spacer(Modifier.width(12.dp))
            MetaItem(Icons.Filled.Inventory2, "${session.detailCount} item")
        }
        if (session.catatan.isNotBlank()) {
            Spacer(Modifier.height(6.dp))
            Text(
                session.catatan,
                fontSize = 10.sp,
                color = PdaColors.muted,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
            )
        }
        Spacer(Modifier.height(9.dp))
        Row(verticalAlignment = Alignment.CenterVertically) {
            if (norm(session.status) == "menunggu") {
                ActionChip("Kerjakan", primary = true, icon = Icons.Filled.PlayArrow, onClick = onOpen)
            }
            if (norm(session.status) == "selesai") {
                ActionChip("Adjustment", primary = true, onClick = onAdjust)
                Spacer(Modifier.width(6.dp))
                ActionChip("Tolak", danger = true, onClick = onReject)
            }
            Spacer(Modifier.weight(1f))
            Box(
                modifier = Modifier
                    .size(30.dp)
                    .clip(RoundedCornerShape(8.dp))
                    .clickable(enabled = !busy) { onDelete() },
                contentAlignment = Alignment.Center,
            ) {
                Icon(Icons.Filled.Delete, null, tint = PdaColors.danger, modifier = Modifier.size(16.dp))
            }
        }
    }
}

// ── Kerjakan sesi ───────────────────────────────────────────────────────────
@Composable
private fun WorkView(vm: StockOpnameViewModel, onConfirm: (ConfirmRequest) -> Unit) {
    val session = vm.activeSession
    val stats = vm.workStats

    LazyColumn(
        modifier = Modifier.fillMaxWidth(),
        contentPadding = PaddingValues(start = 14.dp, end = 14.dp, top = 14.dp, bottom = 28.dp),
        verticalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        item {
            SubHead(
                title = session?.lokasi ?: "Stock Opname",
                subtitle = "${session?.tanggal ?: "-"} · ${session?.jenis ?: "-"}",
                onBack = { vm.backToList() },
                badge = { Badge(session?.status ?: "-", sessionTone(session?.status)) },
            )
        }

        item {
            ProgressCard(
                percent = stats.pct,
                valueText = "${stats.pct}%",
                labelText = "${stats.saved} / ${stats.total} item dihitung",
                restValue = stats.remaining.toString(),
                restLabel = "belum",
            )
        }

        if (!vm.readOnly) {
            item {
                ScanField(
                    value = vm.scanQuery,
                    onValueChange = { vm.scanQuery = it },
                    onSubmit = { vm.handleScan(it) },
                    placeholder = "Scan lokasi atau SKU",
                    enabled = !vm.busy,
                )
            }
        } else {
            item {
                ResultBanner(
                    true,
                    "Sesi ${session?.status ?: ""}",
                    "Hitungan tidak bisa diubah.",
                )
            }
        }

        if (vm.locationFilter.isNotBlank()) {
            item {
                FilterChipBar("Lokasi ${vm.locationFilter}") { vm.locationFilter = "" }
            }
        }

        vm.lastResult?.let { r ->
            item { ResultBanner(r.ok, r.title, r.detail) }
        }
        if (vm.error.isNotBlank()) {
            item { ResultBanner(false, "Terjadi kesalahan", vm.error) }
        }

        vm.selectedItem?.let { selected ->
            if (!vm.readOnly) {
                item {
                    EditorCard(
                        item = selected,
                        fisik = vm.fisik,
                        onFisikChange = { vm.fisik = it },
                        busy = vm.busy,
                        onMatch = { vm.matchSystem() },
                        onSave = { vm.saveSelected() },
                    )
                }
            }
        }

        if (vm.searchTerm.isNotBlank() && vm.selectedItem == null) {
            item { SectionHead("Hasil pencarian", vm.scanResults.size) }
            items(vm.scanResults) { item ->
                ResultItemRow(item, enabled = !vm.readOnly) { vm.selectItem(item) }
            }
        }

        if (!vm.readOnly) {
            item {
                Button(
                    onClick = {
                        val belum = vm.workStats.remaining
                        onConfirm(
                            ConfirmRequest(
                                title = "Selesaikan stock opname?",
                                message = (if (belum > 0) {
                                    "$belum barang belum dihitung akan memakai stok sistem sebagai fisik. "
                                } else "") + "Hasil akan disimpan sebagai status Selesai.",
                                confirmText = "Selesaikan",
                                onConfirm = { vm.finishOpname() },
                            ),
                        )
                    },
                    modifier = Modifier.fillMaxWidth().height(44.dp),
                    shape = RoundedCornerShape(12.dp),
                    colors = ButtonDefaults.buttonColors(containerColor = PdaColors.primary),
                ) {
                    Icon(Icons.Filled.Check, null, modifier = Modifier.size(15.dp))
                    Spacer(Modifier.width(5.dp))
                    Text("Selesaikan Opname", fontSize = 12.sp, fontWeight = FontWeight.Bold)
                }
            }
        }

        if (vm.canAdjust || vm.canReject) {
            item {
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    if (vm.canReject) {
                        OutlinedButton(
                            onClick = {
                                val s = vm.activeSession ?: return@OutlinedButton
                                onConfirm(
                                    ConfirmRequest(
                                        title = "Tolak sesi opname?",
                                        message = "Stok tidak akan diubah. Sesi ditandai sebagai Ditolak.",
                                        confirmText = "Tolak",
                                        danger = true,
                                        onConfirm = { vm.rejectSession(s) },
                                    ),
                                )
                            },
                            modifier = Modifier.weight(1f).height(42.dp),
                            shape = RoundedCornerShape(12.dp),
                            colors = ButtonDefaults.outlinedButtonColors(contentColor = PdaColors.danger),
                        ) {
                            Text("Tolak", fontSize = 12.sp, fontWeight = FontWeight.Bold)
                        }
                    }
                    if (vm.canAdjust) {
                        Button(
                            onClick = {
                                val s = vm.activeSession ?: return@Button
                                onConfirm(
                                    ConfirmRequest(
                                        title = "Terapkan adjustment?",
                                        message = "Stok sistem akan diubah sesuai stok fisik sesi ${s.tanggal} (${s.lokasi}).",
                                        confirmText = "Adjustment",
                                        onConfirm = { vm.adjustment(s) },
                                    ),
                                )
                            },
                            modifier = Modifier.weight(1f).height(42.dp),
                            shape = RoundedCornerShape(12.dp),
                            colors = ButtonDefaults.buttonColors(containerColor = PdaColors.primary),
                        ) {
                            Text("Adjustment", fontSize = 12.sp, fontWeight = FontWeight.Bold)
                        }
                    }
                }
            }
        }

        item { SectionHead("Daftar barang", vm.visibleItems.size) }
        items(vm.visibleItems.take(200)) { item ->
            CountRow(item, enabled = !vm.readOnly) { vm.selectItem(item) }
        }
        if (vm.visibleItems.size > 200) {
            item {
                Text(
                    "Menampilkan 200 dari ${vm.visibleItems.size} item. Gunakan scan untuk mempercepat.",
                    fontSize = 10.sp,
                    color = PdaColors.muted,
                    modifier = Modifier.fillMaxWidth(),
                )
            }
        }
    }
}

@Composable
private fun EditorCard(
    item: WorkItem,
    fisik: String,
    onFisikChange: (String) -> Unit,
    busy: Boolean,
    onMatch: () -> Unit,
    onSave: () -> Unit,
) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(14.dp))
            .background(Color.White)
            .border(1.dp, PdaColors.primary, RoundedCornerShape(14.dp))
            .padding(12.dp),
    ) {
        Text(item.nama, fontSize = 14.sp, fontWeight = FontWeight.Bold, color = PdaColors.text)
        Text(
            "${item.sku} · ${item.lokasi.ifBlank { "Tanpa lokasi" }}" +
                if (item.batch.isNotBlank()) " · batch ${item.batch}" else "",
            fontSize = 10.sp,
            color = PdaColors.muted,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
        )
        Spacer(Modifier.height(10.dp))
        Row(verticalAlignment = Alignment.CenterVertically) {
            Column(Modifier.weight(1f)) {
                Text("Stok sistem", fontSize = 10.sp, color = PdaColors.muted)
                Text(
                    fmtNum(item.stokSistem),
                    fontSize = 18.sp,
                    fontWeight = FontWeight.ExtraBold,
                    color = PdaColors.text,
                )
            }
            Column(Modifier.width(120.dp)) {
                Text("Stok fisik", fontSize = 10.sp, color = PdaColors.muted)
                OutlinedTextField(
                    value = fisik,
                    onValueChange = onFisikChange,
                    singleLine = true,
                    textStyle = androidx.compose.ui.text.TextStyle(
                        fontSize = 16.sp,
                        fontWeight = FontWeight.Bold,
                    ),
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number),
                    shape = RoundedCornerShape(10.dp),
                    colors = OutlinedTextFieldDefaults.colors(
                        focusedBorderColor = PdaColors.primary,
                        unfocusedBorderColor = PdaColors.border,
                        focusedContainerColor = Color.White,
                        unfocusedContainerColor = Color.White,
                    ),
                )
            }
        }
        Spacer(Modifier.height(9.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            OutlinedButton(
                onClick = onMatch,
                modifier = Modifier.weight(1f).height(38.dp),
                shape = RoundedCornerShape(10.dp),
            ) {
                Text("Samakan sistem", fontSize = 11.sp, fontWeight = FontWeight.SemiBold)
            }
            Button(
                onClick = onSave,
                enabled = !busy,
                modifier = Modifier.weight(1f).height(38.dp),
                shape = RoundedCornerShape(10.dp),
                colors = ButtonDefaults.buttonColors(containerColor = PdaColors.primary),
            ) {
                Icon(Icons.Filled.Check, null, modifier = Modifier.size(14.dp))
                Spacer(Modifier.width(4.dp))
                Text("Simpan", fontSize = 11.sp, fontWeight = FontWeight.Bold)
            }
        }
    }
}

@Composable
private fun ResultItemRow(item: WorkItem, enabled: Boolean, onClick: () -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(12.dp))
            .background(Color.White)
            .border(1.dp, PdaColors.border, RoundedCornerShape(12.dp))
            .clickable(enabled = enabled) { onClick() }
            .padding(11.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Column(Modifier.weight(1f)) {
            Text(
                item.nama,
                fontSize = 12.sp,
                fontWeight = FontWeight.Bold,
                color = PdaColors.text,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            Text(
                "${item.sku} · ${item.lokasi.ifBlank { "-" }}" +
                    if (item.batch.isNotBlank()) " · ${item.batch}" else "",
                fontSize = 10.sp,
                color = PdaColors.muted,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
        }
        if (item.saved) {
            Badge("Tersimpan", BadgeTone.Ok)
            Spacer(Modifier.width(6.dp))
        }
        Text(
            fmtNum(item.stokSistem),
            fontSize = 12.sp,
            fontWeight = FontWeight.Bold,
            color = PdaColors.text,
        )
    }
}

@Composable
private fun CountRow(item: WorkItem, enabled: Boolean, onClick: () -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(12.dp))
            .background(if (item.saved) Color(0xFFF7FDF9) else Color.White)
            .border(1.dp, if (item.saved) Color(0xFFBBF7D0) else PdaColors.border, RoundedCornerShape(12.dp))
            .clickable(enabled = enabled) { onClick() }
            .padding(11.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Column(Modifier.weight(1f)) {
            Text(
                item.nama,
                fontSize = 12.sp,
                fontWeight = FontWeight.Bold,
                color = PdaColors.text,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            Text(
                "${item.sku} · ${item.lokasi.ifBlank { "-" }}" +
                    if (item.batch.isNotBlank()) " · ${item.batch}" else "",
                fontSize = 10.sp,
                color = PdaColors.muted,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
        }
        Spacer(Modifier.width(8.dp))
        Column(horizontalAlignment = Alignment.End) {
            Text("Sistem ${fmtNum(item.stokSistem)}", fontSize = 9.sp, color = PdaColors.muted)
            Text(
                "Fisik ${qtyText(item.fisik)}",
                fontSize = 11.sp,
                fontWeight = FontWeight.ExtraBold,
                color = PdaColors.text,
            )
            Spacer(Modifier.height(3.dp))
            Badge(
                if (item.saved) "Tersimpan" else "Belum",
                if (item.saved) BadgeTone.Ok else BadgeTone.Warn,
            )
        }
    }
}

// ── Dialog buat sesi ────────────────────────────────────────────────────────
@Composable
private fun CreateSessionDialog(
    locations: List<String>,
    busy: Boolean,
    onDismiss: () -> Unit,
    onCreate: (String, Boolean, String, String) -> Unit,
) {
    var tanggal by remember { mutableStateOf(todayKey()) }
    var semua by remember { mutableStateOf(true) }
    var lokasi by remember { mutableStateOf("") }
    var catatan by remember { mutableStateOf("") }

    AlertDialog(
        onDismissRequest = onDismiss,
        containerColor = Color.White,
        title = {
            Text("Sesi Stock Opname Baru", fontSize = 16.sp, fontWeight = FontWeight.Bold)
        },
        text = {
            Column(
                modifier = Modifier.verticalScroll(rememberScrollState()),
            ) {
                Text("Tanggal", fontSize = 10.sp, fontWeight = FontWeight.Bold, color = PdaColors.muted)
                Spacer(Modifier.height(5.dp))
                DateField(tanggal, onChange = { tanggal = it })

                Spacer(Modifier.height(12.dp))
                Text("Cakupan", fontSize = 10.sp, fontWeight = FontWeight.Bold, color = PdaColors.muted)
                Spacer(Modifier.height(6.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                    Chip("Semua Lokasi", active = semua) { semua = true }
                    Chip("Lokasi Tertentu", active = !semua) { semua = false }
                }

                if (!semua) {
                    Spacer(Modifier.height(10.dp))
                    Text("Lokasi", fontSize = 10.sp, fontWeight = FontWeight.Bold, color = PdaColors.muted)
                    Spacer(Modifier.height(5.dp))
                    DropdownField(
                        selected = lokasi,
                        placeholder = "Pilih lokasi",
                        options = locations,
                        onSelect = { lokasi = it },
                    )
                }

                Spacer(Modifier.height(12.dp))
                Text(
                    "Catatan (opsional)",
                    fontSize = 10.sp,
                    fontWeight = FontWeight.Bold,
                    color = PdaColors.muted,
                )
                Spacer(Modifier.height(5.dp))
                OutlinedTextField(
                    value = catatan,
                    onValueChange = { catatan = it },
                    modifier = Modifier.fillMaxWidth(),
                    minLines = 2,
                    placeholder = {
                        Text("Contoh: opname akhir bulan", fontSize = 12.sp, color = Color(0xFF94A3B8))
                    },
                    shape = RoundedCornerShape(10.dp),
                    colors = OutlinedTextFieldDefaults.colors(
                        focusedBorderColor = PdaColors.primary,
                        unfocusedBorderColor = PdaColors.border,
                        focusedContainerColor = Color.White,
                        unfocusedContainerColor = Color.White,
                    ),
                )
            }
        },
        confirmButton = {
            Button(
                onClick = { onCreate(tanggal, semua, lokasi, catatan) },
                enabled = !busy,
                shape = RoundedCornerShape(10.dp),
                colors = ButtonDefaults.buttonColors(containerColor = PdaColors.primary),
            ) {
                Text(if (busy) "Menyimpan…" else "Buat Sesi", fontSize = 12.sp, fontWeight = FontWeight.Bold)
            }
        },
        dismissButton = {
            TextButton(onClick = onDismiss) {
                Text("Batal", fontSize = 12.sp, color = PdaColors.muted)
            }
        },
    )
}

@Composable
private fun ActionChip(
    text: String,
    primary: Boolean = false,
    danger: Boolean = false,
    icon: androidx.compose.ui.graphics.vector.ImageVector? = null,
    onClick: () -> Unit,
) {
    if (primary) {
        Button(
            onClick = onClick,
            modifier = Modifier.height(30.dp),
            contentPadding = PaddingValues(horizontal = 12.dp),
            shape = RoundedCornerShape(8.dp),
            colors = ButtonDefaults.buttonColors(containerColor = PdaColors.primary),
        ) {
            if (icon != null) {
                Icon(icon, null, modifier = Modifier.size(13.dp))
                Spacer(Modifier.width(4.dp))
            }
            Text(text, fontSize = 11.sp, fontWeight = FontWeight.Bold)
        }
    } else {
        OutlinedButton(
            onClick = onClick,
            modifier = Modifier.height(30.dp),
            contentPadding = PaddingValues(horizontal = 12.dp),
            shape = RoundedCornerShape(8.dp),
            colors = ButtonDefaults.outlinedButtonColors(
                contentColor = if (danger) PdaColors.danger else Color(0xFF334155),
            ),
        ) {
            if (icon != null) {
                Icon(icon, null, modifier = Modifier.size(13.dp))
                Spacer(Modifier.width(4.dp))
            }
            Text(text, fontSize = 11.sp, fontWeight = FontWeight.SemiBold)
        }
    }
}

private fun sessionTone(status: String?): BadgeTone = when (norm(status)) {
    "selesai" -> BadgeTone.Ok
    "adjusted" -> BadgeTone.Info
    "ditolak" -> BadgeTone.Danger
    else -> BadgeTone.Warn
}
