package com.fcl.warehouse.ui.asset

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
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
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Business
import androidx.compose.material.icons.filled.CalendarMonth
import androidx.compose.material.icons.filled.Check
import androidx.compose.material.icons.filled.ChevronRight
import androidx.compose.material.icons.filled.ListAlt
import androidx.compose.material.icons.filled.QrCodeScanner
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material.icons.filled.Restore
import androidx.compose.material.icons.filled.Undo
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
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
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.viewmodel.compose.viewModel
import com.fcl.warehouse.data.AssetRow
import com.fcl.warehouse.data.AssetTask
import com.fcl.warehouse.data.OpnameLog
import com.fcl.warehouse.data.fmtNum
import com.fcl.warehouse.data.norm
import kotlinx.coroutines.delay
import com.fcl.warehouse.ui.components.Badge
import com.fcl.warehouse.ui.components.BadgeTone
import com.fcl.warehouse.ui.components.ChipRow
import com.fcl.warehouse.ui.components.ConfirmDialog
import com.fcl.warehouse.ui.components.ConfirmRequest
import com.fcl.warehouse.ui.components.EmptyState
import com.fcl.warehouse.ui.components.LoadingRow
import com.fcl.warehouse.ui.components.MetaItem
import com.fcl.warehouse.ui.components.ProgressBar
import com.fcl.warehouse.ui.components.ProgressCard
import com.fcl.warehouse.ui.components.ResultBanner
import com.fcl.warehouse.ui.components.ScanField
import com.fcl.warehouse.ui.components.SectionHead
import com.fcl.warehouse.ui.components.SubHead
import com.fcl.warehouse.ui.components.ViewHead
import com.fcl.warehouse.ui.theme.PdaColors

@Composable
fun AssetSoScreen(vm: AssetSoViewModel = viewModel()) {
    LaunchedEffect(Unit) { vm.load() }

    BackHandler(enabled = vm.inScan) { vm.backToList() }

    var confirm by remember { mutableStateOf<ConfirmRequest?>(null) }
    confirm?.let { ConfirmDialog(it) { confirm = null } }

    if (vm.inScan) {
        ScanView(vm, onConfirm = { confirm = it })
    } else {
        ListView(vm)
    }
}

@Composable
private fun ListView(vm: AssetSoViewModel) {
    LazyColumn(
        modifier = Modifier.fillMaxWidth(),
        contentPadding = PaddingValues(start = 14.dp, end = 14.dp, top = 14.dp, bottom = 28.dp),
        verticalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        item {
            ViewHead(
                title = "Asset Warehouse",
                subtitle = "Stock Opname · ketuk tugas untuk langsung scan",
                onRefresh = { vm.load(silent = true) },
            )
        }
        item {
            ChipRow(vm.taskCounts, onSelect = { vm.filter = it })
        }

        if (vm.error.isNotBlank()) {
            item { ResultBanner(false, "Gagal memuat data", vm.error) }
        }

        if (vm.loading) {
            item { LoadingRow("Memuat tugas stock opname…") }
        } else {
            items(vm.filteredTasks, key = { it.id }) { task ->
                TaskCard(
                    task = task,
                    progress = vm.taskProgress(task),
                    scanned = vm.taskScanned(task),
                    total = vm.taskTotal(task),
                    onClick = { vm.startTask(task) },
                )
            }
            if (vm.filteredTasks.isEmpty()) {
                item {
                    EmptyState(
                        icon = Icons.Filled.ListAlt,
                        text = "Belum ada tugas stock opname pada filter ini.",
                    )
                }
            }
        }
    }
}

@Composable
private fun TaskCard(
    task: AssetTask,
    progress: Int,
    scanned: Int,
    total: Int,
    onClick: () -> Unit,
) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(14.dp))
            .background(Color.White)
            .border(1.dp, PdaColors.border, RoundedCornerShape(14.dp))
            .clickable { onClick() }
            .padding(12.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(
                task.nama.ifBlank { "Tugas Stock Opname" },
                fontSize = 13.sp,
                fontWeight = FontWeight.Bold,
                color = PdaColors.text,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                modifier = Modifier.weight(1f),
            )
            Badge(task.status.ifBlank { "Menunggu" }, taskTone(task.status))
        }
        Spacer(Modifier.height(6.dp))
        Row {
            MetaItem(Icons.Filled.CalendarMonth, task.tanggal.ifBlank { "-" })
            Spacer(Modifier.width(12.dp))
            MetaItem(Icons.Filled.Business, task.divisi.ifBlank { "Semua Divisi" })
        }
        Spacer(Modifier.height(8.dp))
        ProgressBar(progress)
        Spacer(Modifier.height(6.dp))
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(
                "$scanned / ${if (total > 0) total.toString() else "—"} aset",
                fontSize = 10.sp,
                color = PdaColors.muted,
                modifier = Modifier.weight(1f),
            )
            Text(
                when (norm(task.status)) {
                    "selesai" -> "Lihat hasil"
                    "berjalan" -> "Lanjutkan scan"
                    else -> "Mulai scan"
                },
                fontSize = 11.sp,
                fontWeight = FontWeight.Bold,
                color = PdaColors.primary,
            )
            Icon(
                Icons.Filled.ChevronRight,
                null,
                tint = PdaColors.primary,
                modifier = Modifier.size(14.dp),
            )
        }
    }
}

@Composable
private fun ScanView(vm: AssetSoViewModel, onConfirm: (ConfirmRequest) -> Unit) {
    val task = vm.activeTask
    val session = vm.activeSession

    // PDA keyboard-wedge mengetik kode lalu mengirim Enter. Beberapa mesin hanya
    // mengetik tanpa Enter / tombol OK. Begitu kode cocok persis dengan master
    // Asset, langsung jalankan scan (tanpa klik tombol dan tanpa Enter).
    LaunchedEffect(vm.scanCode, vm.busy) {
        val code = vm.scanCode.trim()
        if (!vm.canScan || vm.busy || code.length < 3) return@LaunchedEffect
        if (vm.assets.none { norm(it.code) == norm(code) }) return@LaunchedEffect
        delay(120)
        if (code == vm.scanCode.trim() && vm.canScan && !vm.busy) vm.recordScan(code)
    }

    LazyColumn(
        modifier = Modifier.fillMaxWidth(),
        contentPadding = PaddingValues(start = 14.dp, end = 14.dp, top = 14.dp, bottom = 28.dp),
        verticalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        item {
            SubHead(
                title = task?.nama?.ifBlank { "Scan Asset" } ?: "Scan Asset",
                subtitle = "${task?.tanggal ?: "-"} · " +
                    (session?.divisi ?: task?.divisi ?: "Semua Divisi"),
                onBack = { vm.backToList() },
                badge = { Badge(session?.status ?: "Tanpa Sesi", sessionTone(session?.status)) },
            )
        }

        item {
            ProgressCard(
                percent = vm.progressPct,
                valueText = "${vm.progressPct}%",
                labelText = "${vm.scannedCount} / ${vm.totalTarget} aset terscan",
                restValue = vm.remainingAssets.size.toString(),
                restLabel = "belum terscan",
            )
        }

        if (vm.canScan) {
            item {
                ScanField(
                    value = vm.scanCode,
                    onValueChange = { vm.scanCode = it },
                    onSubmit = { vm.recordScan(it) },
                    placeholder = "Scan kode asset (langsung terscan)",
                    enabled = !vm.busy,
                    refocusKey = vm.recentScans.size,
                )
            }
        } else {
            item {
                ResultBanner(
                    true,
                    "Sesi sudah selesai",
                    "Data hanya bisa dilihat, tidak bisa menambah scan.",
                )
            }
        }

        vm.lastResult?.let { r ->
            item { ResultBanner(r.ok, r.title, r.detail) }
        }
        if (vm.error.isNotBlank()) {
            item { ResultBanner(false, "Terjadi kesalahan", vm.error) }
        }

        if (vm.canScan) {
            item {
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    OutlinedButton(
                        onClick = {
                            onConfirm(
                                ConfirmRequest(
                                    title = "Reset sesi SO?",
                                    message = "Semua scan pada sesi ini akan dihapus dan tugas dikembalikan ke Menunggu.",
                                    confirmText = "Reset",
                                    danger = true,
                                    onConfirm = { vm.resetSession() },
                                ),
                            )
                        },
                        shape = RoundedCornerShape(12.dp),
                        modifier = Modifier.weight(1f).height(44.dp),
                        colors = ButtonDefaults.outlinedButtonColors(contentColor = PdaColors.danger),
                    ) {
                        Icon(Icons.Filled.Restore, null, modifier = Modifier.size(15.dp))
                        Spacer(Modifier.width(5.dp))
                        Text("Reset", fontSize = 12.sp, fontWeight = FontWeight.Bold)
                    }
                    Button(
                        onClick = {
                            val belum = maxOf(0, vm.totalTarget - vm.scannedCount)
                            onConfirm(
                                ConfirmRequest(
                                    title = "Selesaikan Stock Opname?",
                                    message = "Terscan ${vm.scannedCount} dari ${vm.totalTarget} aset. " +
                                        if (belum > 0) {
                                            "$belum aset belum terscan akan tercatat sebagai selisih."
                                        } else {
                                            "Semua aset sudah terscan."
                                        },
                                    confirmText = "Selesaikan",
                                    onConfirm = { vm.finishSession() },
                                ),
                            )
                        },
                        shape = RoundedCornerShape(12.dp),
                        modifier = Modifier.weight(1f).height(44.dp),
                        colors = ButtonDefaults.buttonColors(containerColor = PdaColors.primary),
                    ) {
                        Icon(Icons.Filled.Check, null, modifier = Modifier.size(15.dp))
                        Spacer(Modifier.width(5.dp))
                        Text("Selesaikan", fontSize = 12.sp, fontWeight = FontWeight.Bold)
                    }
                }
            }
        }

        item {
            SectionHead("Scan terakhir", vm.recentScans.size)
        }
        if (vm.recentScans.isEmpty()) {
            item {
                EmptyState(Icons.Filled.QrCodeScanner, "Belum ada aset yang terscan.")
            }
        } else {
            items(vm.recentScans.take(50), key = { it.id }) { log ->
                ScanLogRow(log, canUndo = vm.canScan, onUndo = {
                    onConfirm(
                        ConfirmRequest(
                            title = "Batalkan scan ini?",
                            message = "${log.assetCode.ifBlank { "-" }} · ${log.assetNama.ifBlank { "-" }}",
                            confirmText = "Batalkan",
                            danger = true,
                            onConfirm = { vm.undoScan(log) },
                        ),
                    )
                })
            }
        }

        if (vm.canScan && vm.remainingAssets.isNotEmpty()) {
            item {
                SectionHead("Belum terscan", vm.remainingAssets.size)
            }
            items(vm.remainingAssets.take(40), key = { it.id }) { asset ->
                RemainingRow(asset) { vm.recordScan(asset.code) }
            }
            if (vm.remainingAssets.size > 40) {
                item {
                    Text(
                        "Menampilkan 40 dari ${vm.remainingAssets.size} aset. Gunakan scanner untuk mempercepat.",
                        fontSize = 10.sp,
                        color = PdaColors.muted,
                        modifier = Modifier.fillMaxWidth(),
                    )
                }
            }
        }
    }
}

@Composable
private fun ScanLogRow(log: OpnameLog, canUndo: Boolean, onUndo: () -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(12.dp))
            .background(Color.White)
            .border(1.dp, PdaColors.border, RoundedCornerShape(12.dp))
            .padding(11.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Column(Modifier.weight(1f)) {
            Text(
                log.assetCode.ifBlank { "-" },
                fontSize = 12.sp,
                fontWeight = FontWeight.Bold,
                color = PdaColors.text,
            )
            Text(
                log.assetNama.ifBlank { "-" },
                fontSize = 11.sp,
                color = PdaColors.muted,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            Text(
                "${log.scannedAt.drop(11).take(5)} · qty ${fmtNum(log.qtyFisik)}",
                fontSize = 10.sp,
                color = PdaColors.muted,
            )
        }
        if (canUndo) {
            Icon(
                Icons.Filled.Undo,
                null,
                tint = PdaColors.muted,
                modifier = Modifier
                    .size(30.dp)
                    .clip(RoundedCornerShape(9.dp))
                    .background(Color(0xFFF1F5F9))
                    .clickable { onUndo() }
                    .padding(7.dp),
            )
        }
    }
}

@Composable
private fun RemainingRow(asset: AssetRow, onScan: () -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(12.dp))
            .background(Color.White)
            .border(1.dp, PdaColors.border, RoundedCornerShape(12.dp))
            .clickable { onScan() }
            .padding(11.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Column(Modifier.weight(1f)) {
            Text(
                asset.code.ifBlank { "-" },
                fontSize = 12.sp,
                fontWeight = FontWeight.Bold,
                color = PdaColors.text,
            )
            Text(
                asset.nama.ifBlank { "-" },
                fontSize = 11.sp,
                color = PdaColors.muted,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            Text(
                "${asset.kategori.ifBlank { "-" }} · qty ${fmtNum(asset.qty)}",
                fontSize = 10.sp,
                color = PdaColors.muted,
            )
        }
        Text(
            "Scan",
            fontSize = 10.sp,
            fontWeight = FontWeight.Bold,
            color = PdaColors.primary,
            modifier = Modifier
                .clip(RoundedCornerShape(8.dp))
                .background(PdaColors.primarySoft)
                .padding(horizontal = 9.dp, vertical = 5.dp),
        )
    }
}

private fun taskTone(status: String?): BadgeTone = when (norm(status)) {
    "selesai" -> BadgeTone.Ok
    "berjalan" -> BadgeTone.Info
    else -> BadgeTone.Warn
}

private fun sessionTone(status: String?): BadgeTone = when (norm(status)) {
    "selesai" -> BadgeTone.Ok
    "berjalan" -> BadgeTone.Info
    else -> BadgeTone.Warn
}
