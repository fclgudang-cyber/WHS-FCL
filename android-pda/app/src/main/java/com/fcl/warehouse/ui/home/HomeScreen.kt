package com.fcl.warehouse.ui.home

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
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.AccountBalanceWallet
import androidx.compose.material.icons.filled.ChevronRight
import androidx.compose.material.icons.filled.Inventory2
import androidx.compose.material.icons.filled.ListAlt
import androidx.compose.material.icons.filled.Login
import androidx.compose.material.icons.filled.Logout
import androidx.compose.material.icons.filled.Person
import androidx.compose.material.icons.filled.QrCodeScanner
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material.icons.filled.Schedule
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Icon
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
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
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.viewmodel.compose.viewModel
import com.fcl.warehouse.data.Karyawan
import com.fcl.warehouse.data.dateLongId
import com.fcl.warehouse.data.initials
import com.fcl.warehouse.data.norm
import com.fcl.warehouse.ui.PdaScreen
import com.fcl.warehouse.ui.components.Badge
import com.fcl.warehouse.ui.components.BadgeTone
import com.fcl.warehouse.ui.components.GhostIconButton
import com.fcl.warehouse.ui.components.ResultBanner
import com.fcl.warehouse.ui.components.SectionHead
import com.fcl.warehouse.ui.theme.PdaColors

@Composable
fun HomeScreen(onNavigate: (PdaScreen) -> Unit, vm: HomeViewModel = viewModel()) {
    var showPicker by remember { mutableStateOf(false) }

    if (showPicker) {
        KaryawanPickerDialog(
            employees = vm.employees,
            currentId = vm.me?.id ?: "",
            onDismiss = { showPicker = false },
            onPick = {
                vm.linkTo(it)
                showPicker = false
            },
        )
    }

    LazyColumn(
        modifier = Modifier.fillMaxWidth(),
        contentPadding = PaddingValues(start = 14.dp, end = 14.dp, top = 14.dp, bottom = 28.dp),
        verticalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        item {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Column(Modifier.weight(1f)) {
                    Text("Selamat datang,", color = PdaColors.muted, fontSize = 12.sp, fontWeight = FontWeight.SemiBold)
                    Text(
                        vm.myProfile.nama,
                        fontSize = 20.sp,
                        fontWeight = FontWeight.ExtraBold,
                        color = PdaColors.text,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                    )
                    Text(dateLongId(vm.tanggal), color = PdaColors.muted, fontSize = 11.sp)
                }
                Spacer(Modifier.width(8.dp))
                GhostIconButton(Icons.Filled.Refresh, onClick = { vm.load(silent = true) })
            }
        }

        item { HeroCard(vm.myProfile, onRelink = { showPicker = true }) }

        if (!vm.myProfile.connected) {
            item { LinkProfileCard(onClick = { showPicker = true }) }
        }

        item { SectionHead("Menu Cepat") }
        item {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                MenuCard(
                    title = "Asset SO",
                    subtitle = "Scan aset per divisi",
                    icon = Icons.Filled.QrCodeScanner,
                    iconBg = Brush.linearGradient(listOf(Color(0xFF0B1F3A), Color(0xFF1E3A8A))),
                    iconTint = Color(0xFFBFDBFE),
                    onClick = { onNavigate(PdaScreen.Asset) },
                )
                MenuCard(
                    title = "Cek Stock",
                    subtitle = "Lokasi / SKU / barcode",
                    icon = Icons.Filled.Inventory2,
                    iconBg = Brush.linearGradient(listOf(Color(0xFF1D4ED8), Color(0xFF3B82F6))),
                    iconTint = Color.White,
                    onClick = { onNavigate(PdaScreen.Stock) },
                )
                MenuCard(
                    title = "Stock Opname",
                    subtitle = "Hitung fisik barang",
                    icon = Icons.Filled.ListAlt,
                    iconBg = Brush.linearGradient(listOf(PdaColors.primarySoft, PdaColors.primarySoft)),
                    iconTint = PdaColors.primary,
                    onClick = { onNavigate(PdaScreen.Opname) },
                )
                MenuCard(
                    title = "Petty Cash",
                    subtitle = "Periode, transaksi & bukti transfer",
                    icon = Icons.Filled.AccountBalanceWallet,
                    iconBg = Brush.linearGradient(listOf(Color(0xFF065F46), Color(0xFF10B981))),
                    iconTint = Color.White,
                    onClick = { onNavigate(PdaScreen.Petty) },
                )
            }
        }

        if (vm.error.isNotBlank()) {
            item {
                ResultBanner(false, "Gagal memuat data", vm.error)
            }
        }
    }
}

@Composable
private fun HeroCard(profile: MyProfileInfo, onRelink: () -> Unit) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(20.dp))
            .background(
                Brush.linearGradient(
                    listOf(Color(0xFF0B1F3A), Color(0xFF12365F), Color(0xFF1E3A8A)),
                ),
            )
            .padding(16.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Box(
                modifier = Modifier
                    .size(46.dp)
                    .clip(RoundedCornerShape(14.dp))
                    .background(Color(0x29FFFFFF))
                    .border(1.dp, Color(0x59FFFFFF), RoundedCornerShape(14.dp)),
                contentAlignment = Alignment.Center,
            ) {
                Text(initials(profile.nama), color = Color.White, fontSize = 16.sp, fontWeight = FontWeight.ExtraBold)
            }
            Spacer(Modifier.width(11.dp))
            Column(Modifier.weight(1f)) {
                Text(
                    "PROFIL SAYA",
                    color = Color(0xE6BFDBFE),
                    fontSize = 9.sp,
                    fontWeight = FontWeight.ExtraBold,
                    letterSpacing = 1.sp,
                )
                Text(
                    profile.nama,
                    color = Color.White,
                    fontSize = 17.sp,
                    fontWeight = FontWeight.ExtraBold,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
                Text(
                    "${profile.jabatan} · ${profile.divisi}",
                    color = Color(0xB8FFFFFF),
                    fontSize = 10.sp,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
            Spacer(Modifier.width(6.dp))
            Badge(
                profile.status,
                when (profile.status) {
                    "Hadir" -> BadgeTone.Ok
                    "Terlambat" -> BadgeTone.Warn
                    "Belum Pulang", "Libur", "Tidak Dijadwalkan", "Cuti", "Sakit", "Izin" -> BadgeTone.Info
                    else -> BadgeTone.Danger
                },
                onDark = true,
            )
        }

        Spacer(Modifier.height(12.dp))
        Row(verticalAlignment = Alignment.CenterVertically) {
            Row(
                modifier = Modifier
                    .clip(RoundedCornerShape(999.dp))
                    .background(Color(0x1FFFFFFF))
                    .border(1.dp, Color(0x38FFFFFF), RoundedCornerShape(999.dp))
                    .padding(horizontal = 9.dp, vertical = 5.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Icon(Icons.Filled.Schedule, null, tint = Color.White, modifier = Modifier.size(12.dp))
                Spacer(Modifier.width(4.dp))
                Text(profile.shiftLabel, color = Color.White, fontSize = 10.sp, fontWeight = FontWeight.Bold)
            }
            if (profile.jamShift.isNotBlank()) {
                Spacer(Modifier.width(7.dp))
                Text(profile.jamShift, color = Color(0xD1FFFFFF), fontSize = 10.sp, fontWeight = FontWeight.Bold)
            }
            Spacer(Modifier.weight(1f))
            Row(
                modifier = Modifier
                    .clip(RoundedCornerShape(999.dp))
                    .border(1.dp, Color(0x4DFFFFFF), RoundedCornerShape(999.dp))
                    .clickable { onRelink() }
                    .padding(horizontal = 9.dp, vertical = 5.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Icon(Icons.Filled.Person, null, tint = Color(0xFFBFDBFE), modifier = Modifier.size(11.dp))
                Spacer(Modifier.width(4.dp))
                Text("Ganti profil", color = Color(0xFFBFDBFE), fontSize = 9.sp, fontWeight = FontWeight.Bold)
            }
        }

        Spacer(Modifier.height(12.dp))
        Box(
            Modifier
                .fillMaxWidth()
                .height(1.dp)
                .background(Color(0x26FFFFFF)),
        )
        Spacer(Modifier.height(10.dp))

        Row(verticalAlignment = Alignment.CenterVertically) {
            TimeBlock(
                label = "JAM MASUK",
                icon = Icons.Filled.Login,
                value = profile.jamMasuk,
                modifier = Modifier.weight(1f),
            )
            Box(
                Modifier
                    .width(1.dp)
                    .height(34.dp)
                    .background(Color(0x29FFFFFF)),
            )
            TimeBlock(
                label = "JAM PULANG",
                icon = Icons.Filled.Logout,
                value = profile.jamPulang,
                modifier = Modifier.weight(1f),
                alignEnd = true,
            )
        }
    }
}

@Composable
private fun TimeBlock(
    label: String,
    icon: ImageVector,
    value: String,
    modifier: Modifier = Modifier,
    alignEnd: Boolean = false,
) {
    Column(
        modifier = modifier,
        horizontalAlignment = if (alignEnd) Alignment.End else Alignment.Start,
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Icon(icon, null, tint = Color(0xD9BFDBFE), modifier = Modifier.size(12.dp))
            Spacer(Modifier.width(4.dp))
            Text(label, color = Color(0xD9BFDBFE), fontSize = 9.sp, fontWeight = FontWeight.Bold)
        }
        Spacer(Modifier.height(1.dp))
        Text(
            value.ifBlank { "-" },
            color = if (value.isBlank()) Color(0x80FFFFFF) else Color.White,
            fontSize = 23.sp,
            fontWeight = FontWeight.ExtraBold,
        )
    }
}

@Composable
private fun LinkProfileCard(onClick: () -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(16.dp))
            .background(Color(0xFFFFFBEB))
            .border(1.dp, Color(0xFFFDE68A), RoundedCornerShape(16.dp))
            .clickable { onClick() }
            .padding(horizontal = 14.dp, vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(
            modifier = Modifier
                .size(38.dp)
                .clip(RoundedCornerShape(12.dp))
                .background(Color(0xFFFEF3C7)),
            contentAlignment = Alignment.Center,
        ) {
            Icon(Icons.Filled.Person, null, tint = Color(0xFFB45309), modifier = Modifier.size(19.dp))
        }
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(
                "Hubungkan profil karyawan",
                fontSize = 12.sp,
                fontWeight = FontWeight.Bold,
                color = PdaColors.text,
            )
            Text(
                "Pilih data karyawan Anda agar shift & data profil tersinkron.",
                fontSize = 10.sp,
                color = PdaColors.muted,
            )
        }
        Icon(Icons.Filled.ChevronRight, null, tint = Color(0xFFB45309), modifier = Modifier.size(18.dp))
    }
}

@Composable
private fun KaryawanPickerDialog(
    employees: List<Karyawan>,
    currentId: String,
    onDismiss: () -> Unit,
    onPick: (Karyawan) -> Unit,
) {
    var q by remember { mutableStateOf("") }
    val filtered = remember(q, employees) {
        val key = norm(q)
        if (key.isEmpty()) {
            employees
        } else {
            employees.filter {
                norm(it.nama).contains(key) ||
                    norm(it.divisi).contains(key) ||
                    norm(it.jabatan).contains(key) ||
                    norm(it.fingerprintId).contains(key)
            }
        }
    }

    AlertDialog(
        onDismissRequest = onDismiss,
        containerColor = Color.White,
        title = { Text("Hubungkan Profil Karyawan", fontSize = 16.sp, fontWeight = FontWeight.Bold) },
        text = {
            Column {
                Text(
                    "Pilih baris master karyawan yang sesuai dengan akun login ini.",
                    fontSize = 11.sp,
                    color = PdaColors.muted,
                )
                Spacer(Modifier.height(8.dp))
                OutlinedTextField(
                    value = q,
                    onValueChange = { q = it },
                    modifier = Modifier.fillMaxWidth(),
                    singleLine = true,
                    placeholder = { Text("Cari nama / divisi / fingerprint", fontSize = 12.sp, color = Color(0xFF94A3B8)) },
                    shape = RoundedCornerShape(10.dp),
                    colors = OutlinedTextFieldDefaults.colors(
                        focusedBorderColor = PdaColors.primary,
                        unfocusedBorderColor = PdaColors.border,
                        focusedContainerColor = Color.White,
                        unfocusedContainerColor = Color.White,
                    ),
                )
                Spacer(Modifier.height(8.dp))
                LazyColumn(
                    modifier = Modifier.heightIn(max = 320.dp),
                    verticalArrangement = Arrangement.spacedBy(6.dp),
                ) {
                    items(filtered, key = { it.id }) { k ->
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .clip(RoundedCornerShape(10.dp))
                                .background(if (k.id == currentId) PdaColors.primarySoft else Color(0xFFF8FAFC))
                                .clickable { onPick(k) }
                                .padding(10.dp),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Column(Modifier.weight(1f)) {
                                Text(
                                    k.nama.ifBlank { "-" },
                                    fontSize = 12.sp,
                                    fontWeight = FontWeight.Bold,
                                    color = PdaColors.text,
                                    maxLines = 1,
                                    overflow = TextOverflow.Ellipsis,
                                )
                                Text(
                                    "${k.divisi.ifBlank { "-" }} · ${k.jabatan.ifBlank { "-" }}",
                                    fontSize = 10.sp,
                                    color = PdaColors.muted,
                                    maxLines = 1,
                                    overflow = TextOverflow.Ellipsis,
                                )
                            }
                            if (k.id == currentId) {
                                Badge("Tersambung", BadgeTone.Ok)
                            }
                        }
                    }
                    if (filtered.isEmpty()) {
                        item {
                            Text("Karyawan tidak ditemukan.", fontSize = 11.sp, color = PdaColors.muted)
                        }
                    }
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

@Composable
private fun MenuCard(
    title: String,
    subtitle: String,
    icon: ImageVector,
    iconBg: Brush,
    iconTint: Color,
    onClick: () -> Unit,
) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(16.dp))
            .background(Color.White)
            .border(1.dp, PdaColors.border, RoundedCornerShape(16.dp))
            .clickable { onClick() }
            .padding(horizontal = 14.dp, vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(
            modifier = Modifier
                .size(44.dp)
                .clip(RoundedCornerShape(14.dp))
                .background(iconBg),
            contentAlignment = Alignment.Center,
        ) {
            Icon(icon, null, tint = iconTint, modifier = Modifier.size(21.dp))
        }
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(title, fontSize = 13.sp, fontWeight = FontWeight.Bold, color = PdaColors.text)
            Text(subtitle, fontSize = 10.sp, color = PdaColors.muted, maxLines = 1, overflow = TextOverflow.Ellipsis)
        }
        Icon(Icons.Filled.ChevronRight, null, tint = Color(0xFFCBD5E1), modifier = Modifier.size(18.dp))
    }
}
