package com.fcl.warehouse.ui.pettycash

import android.content.Context
import android.content.Intent
import android.net.Uri
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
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
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.ArrowDownward
import androidx.compose.material.icons.filled.ArrowUpward
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material.icons.filled.Edit
import androidx.compose.material.icons.filled.Image
import androidx.compose.material.icons.filled.Lock
import androidx.compose.material.icons.filled.LockOpen
import androidx.compose.material.icons.filled.Person
import androidx.compose.material.icons.filled.ReceiptLong
import androidx.compose.material.icons.filled.Search
import androidx.compose.material.icons.filled.UploadFile
import androidx.compose.material.icons.filled.Visibility
import androidx.compose.material.icons.filled.Wallet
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
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.viewmodel.compose.viewModel
import com.fcl.warehouse.App
import com.fcl.warehouse.data.PcPeriod
import com.fcl.warehouse.data.PcTrx
import com.fcl.warehouse.data.fmtRp
import com.fcl.warehouse.data.fmtSignedRp
import com.fcl.warehouse.data.isAktif
import com.fcl.warehouse.data.isLunas
import com.fcl.warehouse.data.isMasuk
import com.fcl.warehouse.data.parseRupiah
import com.fcl.warehouse.data.shortDate
import com.fcl.warehouse.data.todayKey
import com.fcl.warehouse.ui.components.Badge
import com.fcl.warehouse.ui.components.BadgeTone
import com.fcl.warehouse.ui.components.Chip
import com.fcl.warehouse.ui.components.ConfirmDialog
import com.fcl.warehouse.ui.components.ConfirmRequest
import com.fcl.warehouse.ui.components.DateField
import com.fcl.warehouse.ui.components.DropdownField
import com.fcl.warehouse.ui.components.EmptyState
import com.fcl.warehouse.ui.components.LoadingRow
import com.fcl.warehouse.ui.components.ResultBanner
import com.fcl.warehouse.ui.components.SectionHead
import com.fcl.warehouse.ui.components.StatTile
import com.fcl.warehouse.ui.components.ViewHead
import com.fcl.warehouse.ui.theme.PdaColors

private const val MASKED_SALDO = "*********"

/** Saldo hanya ditampilkan bila Hak Akses terkait dimiliki (sama dengan web). */
private fun saldoAtauSensor(allowed: Boolean, value: String): String =
    if (allowed) value else MASKED_SALDO

@Composable
fun PettyCashScreen(vm: PettyCashViewModel = viewModel()) {
    LaunchedEffect(Unit) { vm.load() }

    val context = LocalContext.current
    var showPeriodDialog by remember { mutableStateOf(false) }
    var editingPeriod by remember { mutableStateOf<PcPeriod?>(null) }
    var showTrxDialog by remember { mutableStateOf(false) }
    var editingTrx by remember { mutableStateOf<PcTrx?>(null) }
    var confirm by remember { mutableStateOf<ConfirmRequest?>(null) }
    var buktiTarget by remember { mutableStateOf<PcTrx?>(null) }
    var uploadTarget by remember { mutableStateOf<PcTrx?>(null) }
    var trxActions by remember { mutableStateOf<PcTrx?>(null) }

    val picker = rememberLauncherForActivityResult(ActivityResultContracts.GetContent()) { uri ->
        val target = uploadTarget
        uploadTarget = null
        if (uri != null && target != null) vm.uploadBukti(target, uri)
    }

    fun pickBukti(t: PcTrx) {
        uploadTarget = t
        picker.launch("*/*")
    }

    confirm?.let { ConfirmDialog(it) { confirm = null } }

    trxActions?.let { t ->
        AlertDialog(
            onDismissRequest = { trxActions = null },
            containerColor = Color.White,
            title = { Text(t.keterangan.ifBlank { t.kategori.ifBlank { "Transaksi" } }, fontSize = 15.sp, fontWeight = FontWeight.Bold) },
            text = {
                Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                    TextButton(onClick = { trxActions = null; editingTrx = t; showTrxDialog = true }) {
                        Text("Edit transaksi", fontSize = 12.sp, color = PdaColors.primary)
                    }
                    if (!t.isLunas()) {
                        TextButton(onClick = {
                            trxActions = null
                            confirm = ConfirmRequest(
                                title = "Tandai lunas?",
                                message = "Transaksi ini akan ditandai Lunas.",
                                confirmText = "Lunas",
                                onConfirm = { vm.markLunas(t) },
                            )
                        }) { Text("Tandai Lunas", fontSize = 12.sp, color = PdaColors.ok) }
                    }
                    TextButton(onClick = {
                        trxActions = null
                        if (t.buktiUrl.isBlank()) pickBukti(t) else buktiTarget = t
                    }) { Text("Bukti transfer", fontSize = 12.sp, color = PdaColors.warn) }
                    TextButton(onClick = {
                        trxActions = null
                        confirm = ConfirmRequest(
                            title = "Hapus transaksi?",
                            message = "Transaksi ini akan dihapus.",
                            confirmText = "Hapus",
                            danger = true,
                            onConfirm = { vm.deleteTrx(t) },
                        )
                    }) { Text("Hapus transaksi", fontSize = 12.sp, color = PdaColors.danger) }
                }
            },
            confirmButton = { TextButton(onClick = { trxActions = null }) { Text("Tutup", fontSize = 12.sp) } },
        )
    }

    if (showPeriodDialog) {
        PeriodDialog(
            initial = editingPeriod,
            busy = vm.busy,
            onDismiss = { showPeriodDialog = false },
            onSave = { nama, mulai, selesai, saldo, status, ket ->
                vm.savePeriod(editingPeriod, nama, mulai, selesai, saldo, status, ket)
                showPeriodDialog = false
            },
        )
    }

    if (showTrxDialog) {
        TrxDialog(
            initial = editingTrx,
            kategoriOptions = vm.kategoriOptions,
            busy = vm.busy,
            onDismiss = { showTrxDialog = false },
            onSave = { tanggal, tipe, kategori, keterangan, nominal, statusBayar ->
                vm.saveTrx(editingTrx, tanggal, tipe, kategori, keterangan, nominal, statusBayar)
                showTrxDialog = false
            },
        )
    }

    buktiTarget?.let { tx ->
        BuktiDialog(
            tx = tx,
            busy = vm.busy,
            onDismiss = { buktiTarget = null },
            onView = { openUrl(context, tx.buktiUrl) },
            onReplace = {
                buktiTarget = null
                pickBukti(tx)
            },
            onRemove = {
                vm.removeBukti(tx)
                buktiTarget = null
            },
        )
    }

    LazyColumn(
        modifier = Modifier.fillMaxWidth(),
        contentPadding = PaddingValues(start = 14.dp, end = 14.dp, top = 14.dp, bottom = 28.dp),
        verticalArrangement = Arrangement.spacedBy(9.dp),
    ) {
        item {
            ViewHead(
                title = "Petty Cash",
                subtitle = "Sinkron dengan web · kas kecil",
                onRefresh = { vm.load() },
            )
        }

        item { BalanceCard(vm) }

        item {
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                OutlinedButton(
                    onClick = {
                        editingPeriod = null
                        showPeriodDialog = true
                    },
                    modifier = Modifier.weight(1f).height(44.dp),
                    shape = RoundedCornerShape(12.dp),
                    enabled = !vm.busy,
                ) {
                    Icon(Icons.Filled.Add, null, modifier = Modifier.size(15.dp))
                    Spacer(Modifier.width(5.dp))
                    Text("Periode", fontSize = 12.sp, fontWeight = FontWeight.Bold)
                }
                Button(
                    onClick = {
                        editingTrx = null
                        showTrxDialog = true
                    },
                    modifier = Modifier.weight(1f).height(44.dp),
                    shape = RoundedCornerShape(12.dp),
                    colors = ButtonDefaults.buttonColors(containerColor = PdaColors.primary),
                    enabled = !vm.busy && vm.canAddTrx,
                ) {
                    Icon(Icons.Filled.Add, null, modifier = Modifier.size(15.dp))
                    Spacer(Modifier.width(5.dp))
                    Text("Transaksi", fontSize = 12.sp, fontWeight = FontWeight.Bold)
                }
            }
        }

        if (!vm.canAddTrx) {
            item {
                Text(
                    if (vm.activePeriod == null) "Buat / pilih periode dulu sebelum menambah transaksi."
                    else "Periode ini sudah ditutup. Buka kembali untuk menambah transaksi.",
                    fontSize = 10.sp,
                    color = PdaColors.warn,
                    modifier = Modifier.padding(horizontal = 4.dp),
                )
            }
        }

        vm.lastResult?.let { result ->
            item {
                Box(Modifier.clickable { vm.clearResult() }) {
                    ResultBanner(result.ok, result.title, result.detail)
                }
            }
        }

        if (vm.error.isNotBlank()) {
            item { ResultBanner(false, "Gagal memuat Petty Cash", vm.error) }
        }

        item { PcHead("Periode", vm.counts.total) }

        item {
            Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                Chip("Semua", vm.periodFilter == "Semua", vm.counts.total) { vm.setFilter("Semua") }
                Chip("Aktif", vm.periodFilter == "Aktif", vm.counts.aktif) { vm.setFilter("Aktif") }
                Chip("Selesai", vm.periodFilter == "Selesai", vm.counts.selesai) { vm.setFilter("Selesai") }
            }
        }

        if (vm.loading) {
            item { LoadingRow("Memuat Petty Cash…") }
        } else {
            item {
                LazyRow(
                    modifier = Modifier.fillMaxWidth(),
                    contentPadding = PaddingValues(horizontal = 4.dp),
                    horizontalArrangement = Arrangement.spacedBy(8.dp),
                ) {
                    items(vm.filteredPeriods, key = { it.id }) { p ->
                        PeriodCard(
                            period = p,
                            selected = p.id == vm.selectedPeriodId,
                            busy = vm.busy,
                            modifier = Modifier.width(290.dp),
                            onSelect = { vm.selectPeriod(p.id) },
                            onEdit = {
                                editingPeriod = p
                                showPeriodDialog = true
                            },
                            onToggle = {
                                if (p.isAktif()) {
                                    confirm = ConfirmRequest(
                                        title = "Tutup periode?",
                                        message = "Status periode \"${p.nama}\" akan menjadi Selesai dan transaksi tidak bisa ditambah lagi.",
                                        confirmText = "Tutup",
                                        danger = true,
                                        onConfirm = { vm.closePeriod(p) },
                                    )
                                } else {
                                    vm.reopenPeriod(p)
                                }
                            },
                            onDelete = {
                                confirm = ConfirmRequest(
                                    title = "Hapus periode?",
                                    message = "Hapus periode \"${p.nama}\" beserta transaksi di dalamnya? Data tidak bisa dikembalikan.",
                                    confirmText = "Hapus",
                                    danger = true,
                                    onConfirm = { vm.deletePeriod(p) },
                                )
                            },
                        )
                    }
                }
            }
            if (vm.filteredPeriods.isEmpty()) {
                item {
                    EmptyState(
                        icon = Icons.Filled.Wallet,
                        text = "Belum ada periode petty cash.",
                        action = {
                            Button(
                                onClick = {
                                    editingPeriod = null
                                    showPeriodDialog = true
                                },
                                shape = RoundedCornerShape(10.dp),
                                colors = ButtonDefaults.buttonColors(containerColor = PdaColors.primary),
                            ) {
                                Text("Buat periode pertama", fontSize = 12.sp, fontWeight = FontWeight.Bold)
                            }
                        },
                    )
                }
            }
        }

        item {
            PcHead("Transaksi: ${vm.activePeriod?.nama ?: "-"}", vm.visibleTxs.size)
        }

        item {
            OutlinedTextField(
                value = vm.search,
                onValueChange = { vm.search = it },
                modifier = Modifier.fillMaxWidth(),
                singleLine = true,
                placeholder = { Text("Cari keterangan / kategori / tipe", fontSize = 12.sp, color = Color(0xFF94A3B8)) },
                leadingIcon = { Icon(Icons.Filled.Search, null, tint = PdaColors.muted, modifier = Modifier.size(18.dp)) },
                shape = RoundedCornerShape(12.dp),
                colors = fieldColors(),
            )
        }

        item {
            Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                Chip("Semua Transaksi", !vm.onlyBelum) { vm.onlyBelum = false }
                Chip("Belum Lunas", vm.onlyBelum) { vm.onlyBelum = true }
            }
        }

        if (!vm.loading && vm.activePeriod == null) {
            item {
                EmptyState(
                    icon = Icons.Filled.ReceiptLong,
                    text = "Pilih periode untuk melihat transaksinya.",
                )
            }
        } else {
            items(vm.visibleTxs, key = { it.trx.id }) { row ->
                TrxCard(
                    running = row,
                    busy = vm.busy,
                    onOpen = { trxActions = row.trx },
                    onEdit = {
                        editingTrx = row.trx
                        showTrxDialog = true
                    },
                    onLunas = {
                        confirm = ConfirmRequest(
                            title = "Tandai lunas?",
                            message = "Transaksi \"${row.trx.keterangan.ifBlank { row.trx.kategori }}\" akan ditandai Lunas.",
                            confirmText = "Lunas",
                            onConfirm = { vm.markLunas(row.trx) },
                        )
                    },
                    onBukti = {
                        if (row.trx.buktiUrl.isBlank()) pickBukti(row.trx)
                        else buktiTarget = row.trx
                    },
                    onView = { openUrl(context, row.trx.buktiUrl) },
                    onDelete = {
                        confirm = ConfirmRequest(
                            title = "Hapus transaksi?",
                            message = "Hapus \"${row.trx.keterangan.ifBlank { row.trx.kategori }}\" sebesar ${fmtRp(row.trx.nominal)}?",
                            confirmText = "Hapus",
                            danger = true,
                            onConfirm = { vm.deleteTrx(row.trx) },
                        )
                    },
                )
            }
            if (!vm.loading && vm.visibleTxs.isEmpty() && vm.activePeriod != null) {
                item {
                    EmptyState(
                        icon = Icons.Filled.ReceiptLong,
                        text = "Belum ada transaksi pada periode ini.",
                    )
                }
            }
        }
    }
}

// ── Kartu periode ───────────────────────────────────────────────────────────
@Composable
private fun PeriodCard(
    period: PcPeriod,
    selected: Boolean,
    busy: Boolean,
    modifier: Modifier = Modifier,
    onSelect: () -> Unit,
    onEdit: () -> Unit,
    onToggle: () -> Unit,
    onDelete: () -> Unit,
) {
    Column(
        modifier = modifier
            .clip(RoundedCornerShape(14.dp))
            .background(if (selected) PdaColors.primarySoft else Color.White)
            .border(
                1.dp,
                if (selected) PdaColors.primary else PdaColors.border,
                RoundedCornerShape(14.dp),
            )
            .clickable { onSelect() }
            .padding(12.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Column(Modifier.weight(1f)) {
                Text(
                    period.nama.ifBlank { "Periode" },
                    fontSize = 13.sp,
                    fontWeight = FontWeight.Bold,
                    color = PdaColors.text,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
                Text(
                    "${shortDate(period.tanggalMulai)} – ${shortDate(period.tanggalSelesai)}",
                    fontSize = 10.sp,
                    color = PdaColors.muted,
                )
            }
            Badge(
                if (period.isAktif()) "Aktif" else "Selesai",
                if (period.isAktif()) BadgeTone.Ok else BadgeTone.Neutral,
            )
        }
        Spacer(Modifier.height(9.dp))
        Box(
            modifier = Modifier
                .fillMaxWidth()
                .clip(RoundedCornerShape(10.dp))
                .background(Color(0xFFF1F5F9))
                .padding(horizontal = 12.dp, vertical = 9.dp),
        ) {
            Text(
                "Saldo awal: ${
                    saldoAtauSensor(
                        App.container.store.can("warehouse:pettyCash:lihatSaldoPeriode"),
                        fmtRp(period.saldoAwal),
                    )
                }",
                fontSize = 11.sp,
                fontWeight = FontWeight.SemiBold,
                color = PdaColors.text,
            )
        }
        if (period.keterangan.isNotBlank()) {
            Text(
                period.keterangan,
                fontSize = 10.sp,
                color = PdaColors.muted,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
            )
        }
        if (selected) {
            Spacer(Modifier.height(8.dp))
            Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                SmallAction(Icons.Filled.Edit, "Edit", PdaColors.primary, busy) { onEdit() }
                SmallAction(
                    if (period.isAktif()) Icons.Filled.Lock else Icons.Filled.LockOpen,
                    if (period.isAktif()) "Tutup" else "Buka",
                    if (period.isAktif()) PdaColors.warn else PdaColors.ok,
                    busy,
                ) { onToggle() }
                SmallAction(Icons.Filled.Delete, "Hapus", PdaColors.danger, busy) { onDelete() }
            }
        }
    }
}

// ── Kartu transaksi ─────────────────────────────────────────────────────────
@Composable
private fun PcHead(title: String, count: Int) {
    Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.fillMaxWidth()) {
        Text(title, fontSize = 18.sp, fontWeight = FontWeight.ExtraBold, color = PdaColors.text)
        Spacer(Modifier.weight(1f))
        Text(
            count.toString(),
            fontSize = 11.sp,
            fontWeight = FontWeight.Bold,
            color = PdaColors.muted,
            modifier = Modifier
                .clip(RoundedCornerShape(999.dp))
                .background(Color(0xFFE2E8F0))
                .padding(horizontal = 9.dp, vertical = 3.dp),
        )
    }
}

@Composable
private fun BalanceCard(vm: PettyCashViewModel) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(20.dp))
            .background(
                Brush.linearGradient(listOf(Color(0xFF0B1F3A), Color(0xFF12365F), Color(0xFF1E3A8A))),
            )
            .padding(18.dp),
    ) {
        val canSisa = App.container.store.can("warehouse:pettyCash:sisaSaldo")
        val canPeriode = App.container.store.can("warehouse:pettyCash:lihatSaldoPeriode")
        Text("SISA SALDO", color = Color(0xB9FFFFFF), fontSize = 10.sp, fontWeight = FontWeight.Bold)
        Spacer(Modifier.height(4.dp))
        Text(
            saldoAtauSensor(canSisa, fmtRp(vm.sisaSaldo)),
            color = Color.White,
            fontSize = 30.sp,
            fontWeight = FontWeight.ExtraBold,
        )
        Spacer(Modifier.height(14.dp))
        Box(Modifier.fillMaxWidth().height(1.dp).background(Color(0x26FFFFFF)))
        Spacer(Modifier.height(12.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            BalanceMini(
                "SALDO AWAL",
                saldoAtauSensor(canPeriode, fmtRp(vm.saldoAwal)),
                Color.White,
                Modifier.weight(1f),
            )
            BalanceMini("PEMASUKAN", fmtRp(vm.totalMasuk), Color(0xFF86EFAC), Modifier.weight(1f))
            BalanceMini("KELUAR", fmtRp(vm.totalKeluar), Color(0xFFFCA5A5), Modifier.weight(1f))
        }
    }
}

@Composable
private fun BalanceMini(label: String, value: String, valueColor: Color, modifier: Modifier = Modifier) {
    Column(modifier = modifier) {
        Text(label, color = Color(0xB9FFFFFF), fontSize = 9.sp, fontWeight = FontWeight.Bold, maxLines = 1)
        Spacer(Modifier.height(3.dp))
        Text(value, color = valueColor, fontSize = 11.sp, fontWeight = FontWeight.ExtraBold, maxLines = 1, overflow = TextOverflow.Ellipsis)
    }
}

@Composable
private fun TrxCard(
    running: PcRunning,
    busy: Boolean,
    onOpen: () -> Unit,
    onEdit: () -> Unit,
    onLunas: () -> Unit,
    onBukti: () -> Unit,
    onView: () -> Unit,
    onDelete: () -> Unit,
) {
    val t = running.trx
    val masuk = t.isMasuk()
    val lunas = t.isLunas()

    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(16.dp))
            .background(Color.White)
            .border(1.dp, PdaColors.border, RoundedCornerShape(16.dp))
            .clickable(enabled = !busy) { onOpen() }
            .padding(13.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(
            modifier = Modifier
                .size(46.dp)
                .clip(RoundedCornerShape(13.dp))
                .background(if (masuk) PdaColors.primarySoft else Color(0xFFFEE2E2)),
            contentAlignment = Alignment.Center,
        ) {
            Icon(
                if (masuk) Icons.Filled.ArrowUpward else Icons.Filled.ArrowDownward,
                null,
                tint = if (masuk) PdaColors.ok else PdaColors.danger,
                modifier = Modifier.size(22.dp),
            )
        }
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(
                if (masuk) "Pemasukan" else "Pengeluaran",
                fontSize = 14.sp,
                fontWeight = FontWeight.ExtraBold,
                color = PdaColors.text,
            )
            Spacer(Modifier.height(3.dp))
            Text(
                "${t.keterangan.ifBlank { "[KETERANGAN]" }} · ${t.kategori.ifBlank { "[KATEGORI]" }}",
                fontSize = 11.sp,
                color = PdaColors.muted,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
            )
            Spacer(Modifier.height(6.dp))
            val adaBukti = t.buktiUrl.isNotBlank()
            Badge(
                if (adaBukti) "Selesai Upload Bukti" else "Belum Upload Bukti",
                if (adaBukti) BadgeTone.Ok else BadgeTone.Warn,
            )
            Spacer(Modifier.height(5.dp))
            Row(verticalAlignment = Alignment.CenterVertically) {
                Icon(
                    Icons.Filled.Person,
                    null,
                    tint = PdaColors.muted,
                    modifier = Modifier.size(11.dp),
                )
                Spacer(Modifier.width(4.dp))
                Text(
                    "Oleh: ${t.createdBy.ifBlank { "-" }}",
                    fontSize = 10.sp,
                    color = PdaColors.muted,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
        }
        Spacer(Modifier.width(8.dp))
        Column(horizontalAlignment = Alignment.End) {
            Text(
                fmtSignedRp(if (masuk) t.nominal else -t.nominal),
                fontSize = 13.sp,
                fontWeight = FontWeight.ExtraBold,
                color = if (masuk) PdaColors.ok else PdaColors.danger,
            )
            Spacer(Modifier.height(3.dp))
            Text(
                if (lunas) "Lunas" else "Belum Lunas",
                fontSize = 10.sp,
                color = if (lunas) PdaColors.ok else PdaColors.muted,
            )
        }
    }
}

@Composable
private fun SmallAction(
    icon: ImageVector,
    label: String,
    color: Color,
    busy: Boolean,
    onClick: () -> Unit,
) {
    Row(
        modifier = Modifier
            .clip(RoundedCornerShape(999.dp))
            .background(color.copy(alpha = 0.09f))
            .clickable(enabled = !busy) { onClick() }
            .padding(horizontal = 9.dp, vertical = 5.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Icon(icon, null, tint = color, modifier = Modifier.size(12.dp))
        Spacer(Modifier.width(4.dp))
        Text(label, fontSize = 10.sp, fontWeight = FontWeight.Bold, color = color)
    }
}

// ── Dialog periode ──────────────────────────────────────────────────────────
@Composable
private fun PeriodDialog(
    initial: PcPeriod?,
    busy: Boolean,
    onDismiss: () -> Unit,
    onSave: (nama: String, mulai: String, selesai: String, saldo: String, status: String, ket: String) -> Unit,
) {
    var nama by remember { mutableStateOf(initial?.nama ?: "") }
    var mulai by remember { mutableStateOf(initial?.tanggalMulai?.take(10) ?: todayKey()) }
    var selesai by remember { mutableStateOf(initial?.tanggalSelesai?.take(10) ?: "") }
    var saldo by remember {
        mutableStateOf(initial?.let { if (it.saldoAwal == 0.0) "" else it.saldoAwal.toLong().toString() } ?: "")
    }
    var status by remember { mutableStateOf(if (initial != null && !initial.isAktif()) "Selesai" else "Aktif") }
    var keterangan by remember { mutableStateOf(initial?.keterangan ?: "") }
    var error by remember { mutableStateOf("") }

    AlertDialog(
        onDismissRequest = onDismiss,
        containerColor = Color.White,
        title = { Text(if (initial == null) "Tambah Periode" else "Edit Periode", fontSize = 16.sp, fontWeight = FontWeight.Bold) },
        text = {
            Column(
                modifier = Modifier
                    .heightIn(max = 430.dp)
                    .verticalScroll(rememberScrollState()),
                verticalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                DialogLabel("Nama periode *")
                DialogTextField(nama, { nama = it }, "mis. Kas Kecil Desember")

                Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                    Column(Modifier.weight(1f)) {
                        DialogLabel("Mulai")
                        DateField(mulai, { mulai = it }, Modifier.fillMaxWidth())
                    }
                    Column(Modifier.weight(1f)) {
                        DialogLabel("Selesai")
                        DateField(selesai, { selesai = it }, Modifier.fillMaxWidth())
                    }
                }

                DialogLabel("Saldo awal *")
                DialogTextField(
                    saldo,
                    { saldo = it.filter { c -> c.isDigit() || c == '.' || c == ',' } },
                    "0",
                    number = true,
                )

                DialogLabel("Status")
                DropdownField(status, "Pilih status", listOf("Aktif", "Selesai"), { status = it }, Modifier.fillMaxWidth())

                DialogLabel("Keterangan")
                DialogTextField(keterangan, { keterangan = it }, "Opsional")

                if (error.isNotBlank()) {
                    Text(error, color = PdaColors.danger, fontSize = 11.sp)
                }
            }
        },
        confirmButton = {
            Button(
                onClick = {
                    if (nama.isBlank()) {
                        error = "Nama periode wajib diisi."
                        return@Button
                    }
                    if (saldo.isBlank()) {
                        error = "Saldo awal wajib diisi."
                        return@Button
                    }
                    onSave(nama, mulai, selesai, saldo, status, keterangan)
                },
                enabled = !busy,
                colors = ButtonDefaults.buttonColors(containerColor = PdaColors.primary),
            ) {
                Text(if (busy) "Menyimpan…" else "Simpan", fontSize = 12.sp, fontWeight = FontWeight.Bold)
            }
        },
        dismissButton = {
            TextButton(onClick = onDismiss) {
                Text("Batal", fontSize = 12.sp, color = PdaColors.muted)
            }
        },
    )
}

// ── Dialog transaksi ────────────────────────────────────────────────────────
@Composable
private fun TrxDialog(
    initial: PcTrx?,
    kategoriOptions: List<String>,
    busy: Boolean,
    onDismiss: () -> Unit,
    onSave: (tanggal: String, tipe: String, kategori: String, keterangan: String, nominal: String, statusBayar: String) -> Unit,
) {
    val lainnya = "Lainnya…"
    val options = (kategoriOptions + lainnya).distinct()
    val initialKategori = initial?.kategori ?: ""
    var tanggal by remember { mutableStateOf(initial?.tanggal?.take(10) ?: todayKey()) }
    var tipe by remember { mutableStateOf(if (initial != null && initial.isMasuk()) "Masuk" else "Keluar") }
    var kategori by remember {
        mutableStateOf(
            when {
                initialKategori.isBlank() -> ""
                kategoriOptions.contains(initialKategori) -> initialKategori
                else -> lainnya
            },
        )
    }
    var kategoriCustom by remember {
        mutableStateOf(if (initialKategori.isNotBlank() && !kategoriOptions.contains(initialKategori)) initialKategori else "")
    }
    var keterangan by remember { mutableStateOf(initial?.keterangan ?: "") }
    var nominal by remember {
        mutableStateOf(initial?.let { if (it.nominal == 0.0) "" else it.nominal.toLong().toString() } ?: "")
    }
    var statusBayar by remember { mutableStateOf(if (initial?.isLunas() == true) "Lunas" else "Belum Bayar") }
    var error by remember { mutableStateOf("") }

    AlertDialog(
        onDismissRequest = onDismiss,
        containerColor = Color.White,
        title = { Text(if (initial == null) "Tambah Transaksi" else "Edit Transaksi", fontSize = 16.sp, fontWeight = FontWeight.Bold) },
        text = {
            Column(
                modifier = Modifier
                    .heightIn(max = 450.dp)
                    .verticalScroll(rememberScrollState()),
                verticalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                DialogLabel("Tanggal *")
                DateField(tanggal, { tanggal = it }, Modifier.fillMaxWidth())

                Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                    Column(Modifier.weight(1f)) {
                        DialogLabel("Tipe")
                        DropdownField(tipe, "Pilih tipe", listOf("Keluar", "Masuk"), { tipe = it }, Modifier.fillMaxWidth())
                    }
                    Column(Modifier.weight(1f)) {
                        DialogLabel("Status bayar")
                        DropdownField(
                            statusBayar,
                            "Pilih status",
                            listOf("Belum Bayar", "Lunas"),
                            { statusBayar = it },
                            Modifier.fillMaxWidth(),
                        )
                    }
                }

                DialogLabel("Kategori *")
                DropdownField(kategori, "Pilih kategori", options, { kategori = it }, Modifier.fillMaxWidth())
                if (kategori == lainnya) {
                    DialogTextField(kategoriCustom, { kategoriCustom = it }, "Nama kategori baru")
                }

                DialogLabel("Nominal *")
                DialogTextField(
                    nominal,
                    { nominal = it.filter { c -> c.isDigit() || c == '.' || c == ',' } },
                    "0",
                    number = true,
                )
                if (nominal.isNotBlank()) {
                    Text(
                        fmtRp(parseRupiah(nominal)),
                        fontSize = 10.sp,
                        color = PdaColors.muted,
                    )
                }

                DialogLabel("Keterangan")
                DialogTextField(keterangan, { keterangan = it }, "mis. beli ATK / isi kas")

                if (error.isNotBlank()) {
                    Text(error, color = PdaColors.danger, fontSize = 11.sp)
                }
            }
        },
        confirmButton = {
            Button(
                onClick = {
                    val kat = if (kategori == lainnya) kategoriCustom.trim() else kategori.trim()
                    if (tanggal.isBlank()) {
                        error = "Tanggal wajib diisi."
                        return@Button
                    }
                    if (nominal.isBlank() || parseRupiah(nominal) <= 0.0) {
                        error = "Nominal wajib diisi."
                        return@Button
                    }
                    if (kat.isBlank()) {
                        error = "Pilih kategori transaksi."
                        return@Button
                    }
                    onSave(tanggal, tipe, kat, keterangan, nominal, statusBayar)
                },
                enabled = !busy,
                colors = ButtonDefaults.buttonColors(containerColor = PdaColors.primary),
            ) {
                Text(if (busy) "Menyimpan…" else "Simpan", fontSize = 12.sp, fontWeight = FontWeight.Bold)
            }
        },
        dismissButton = {
            TextButton(onClick = onDismiss) {
                Text("Batal", fontSize = 12.sp, color = PdaColors.muted)
            }
        },
    )
}

// ── Dialog bukti transfer ───────────────────────────────────────────────────
@Composable
private fun BuktiDialog(
    tx: PcTrx,
    busy: Boolean,
    onDismiss: () -> Unit,
    onView: () -> Unit,
    onReplace: () -> Unit,
    onRemove: () -> Unit,
) {
    AlertDialog(
        onDismissRequest = onDismiss,
        containerColor = Color.White,
        title = { Text("Bukti Transfer", fontSize = 16.sp, fontWeight = FontWeight.Bold) },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Box(
                        modifier = Modifier
                            .size(38.dp)
                            .clip(RoundedCornerShape(12.dp))
                            .background(PdaColors.primarySoft),
                        contentAlignment = Alignment.Center,
                    ) {
                        Icon(Icons.Filled.Image, null, tint = PdaColors.primary, modifier = Modifier.size(19.dp))
                    }
                    Spacer(Modifier.width(10.dp))
                    Column(Modifier.weight(1f)) {
                        Text(
                            tx.keterangan.ifBlank { tx.kategori.ifBlank { "Transaksi" } },
                            fontSize = 12.sp,
                            fontWeight = FontWeight.Bold,
                            color = PdaColors.text,
                            maxLines = 2,
                            overflow = TextOverflow.Ellipsis,
                        )
                        Text(fmtRp(tx.nominal), fontSize = 11.sp, color = PdaColors.muted)
                    }
                }
                Text(
                    tx.buktiUrl,
                    fontSize = 10.sp,
                    color = PdaColors.muted,
                    maxLines = 3,
                    overflow = TextOverflow.Ellipsis,
                )
                Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                    SmallAction(Icons.Filled.Visibility, "Lihat", PdaColors.primary, busy) { onView() }
                    SmallAction(Icons.Filled.UploadFile, "Ganti", PdaColors.warn, busy) { onReplace() }
                    SmallAction(Icons.Filled.Delete, "Hapus", PdaColors.danger, busy) { onRemove() }
                }
            }
        },
        confirmButton = {
            TextButton(onClick = onDismiss) {
                Text("Tutup", fontSize = 12.sp, color = PdaColors.muted)
            }
        },
    )
}

// ── Komponen kecil dialog ───────────────────────────────────────────────────
@Composable
private fun DialogLabel(text: String) {
    Text(text, fontSize = 10.sp, fontWeight = FontWeight.Bold, color = PdaColors.muted)
}

@Composable
private fun DialogTextField(
    value: String,
    onChange: (String) -> Unit,
    placeholder: String,
    number: Boolean = false,
) {
    OutlinedTextField(
        value = value,
        onValueChange = onChange,
        modifier = Modifier.fillMaxWidth(),
        singleLine = true,
        placeholder = { Text(placeholder, fontSize = 12.sp, color = Color(0xFF94A3B8)) },
        shape = RoundedCornerShape(11.dp),
        keyboardOptions = if (number) {
            KeyboardOptions(keyboardType = KeyboardType.Number)
        } else {
            KeyboardOptions.Default
        },
        colors = fieldColors(),
    )
}

@Composable
private fun fieldColors() = OutlinedTextFieldDefaults.colors(
    focusedBorderColor = PdaColors.primary,
    unfocusedBorderColor = PdaColors.border,
    focusedContainerColor = Color.White,
    unfocusedContainerColor = Color.White,
)

private fun openUrl(context: Context, url: String) {
    if (url.isBlank()) return
    try {
        context.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(url)))
    } catch (_: Exception) {
        // Tidak ada aplikasi pembuka — abaikan.
    }
}
