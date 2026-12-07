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
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.CalendarMonth
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.ChevronRight
import androidx.compose.material.icons.filled.Info
import androidx.compose.material.icons.filled.Inventory2
import androidx.compose.material.icons.filled.ListAlt
import androidx.compose.material.icons.filled.Login
import androidx.compose.material.icons.filled.Logout
import androidx.compose.material.icons.filled.Person
import androidx.compose.material.icons.filled.QrCodeScanner
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material.icons.filled.Schedule
import androidx.compose.material3.Icon
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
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
import com.fcl.warehouse.data.dateLongId
import com.fcl.warehouse.data.initials
import com.fcl.warehouse.ui.PdaScreen
import com.fcl.warehouse.ui.components.Badge
import com.fcl.warehouse.ui.components.BadgeTone
import com.fcl.warehouse.ui.components.DateField
import com.fcl.warehouse.ui.components.DropdownField
import com.fcl.warehouse.ui.components.EmptyState
import com.fcl.warehouse.ui.components.GhostIconButton
import com.fcl.warehouse.ui.components.LoadingRow
import com.fcl.warehouse.ui.components.PdaCard
import com.fcl.warehouse.ui.components.ResultBanner
import com.fcl.warehouse.ui.components.SectionHead
import com.fcl.warehouse.ui.components.StatTile
import com.fcl.warehouse.ui.theme.PdaColors

@Composable
fun HomeScreen(onNavigate: (PdaScreen) -> Unit, vm: HomeViewModel = viewModel()) {
    LazyColumn(
        modifier = Modifier.fillMaxWidth(),
        contentPadding = PaddingValues(start = 14.dp, end = 14.dp, top = 14.dp, bottom = 28.dp),
        verticalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        item {
            Row(verticalAlignment = Alignment.Top) {
                Column(Modifier.weight(1f)) {
                    Text("Selamat datang,", color = PdaColors.muted, fontSize = 12.sp, fontWeight = FontWeight.SemiBold)
                    Text(
                        vm.myProfile.nama,
                        fontSize = 21.sp,
                        fontWeight = FontWeight.ExtraBold,
                        color = PdaColors.text,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                    )
                    Text(dateLongId(vm.tanggal), color = PdaColors.muted, fontSize = 11.sp)
                }
                Spacer(Modifier.height(2.dp))
                GhostIconButton(Icons.Filled.Refresh, onClick = { vm.load(silent = true) })
            }
        }

        item { HeroCard(vm.myProfile) }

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
            }
        }

        item {
            val s = vm.summary
            Column {
                SectionHead("Ringkasan Absensi", vm.filtered.size)
                Spacer(Modifier.height(8.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                    StatTile("Total", s[0].toString(), Modifier.weight(1f))
                    StatTile("Hadir", s[1].toString(), Modifier.weight(1f), PdaColors.ok)
                    StatTile("Belum Pulang", s[2].toString(), Modifier.weight(1f), PdaColors.warn)
                    StatTile("Belum Absen", s[3].toString(), Modifier.weight(1f), PdaColors.danger)
                }
            }
        }

        item {
            Column {
                SectionHead("Absensi Karyawan", vm.filtered.size)
                Spacer(Modifier.height(8.dp))
                PdaCard {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        DateField(vm.tanggal, onChange = { vm.tanggal = it })
                        Spacer(Modifier.width(8.dp))
                        OutlinedTextField(
                            value = vm.search,
                            onValueChange = { vm.search = it },
                            modifier = Modifier.weight(1f),
                            singleLine = true,
                            placeholder = { Text("Cari nama / divisi", fontSize = 12.sp, color = Color(0xFF94A3B8)) },
                            leadingIcon = {
                                Icon(
                                    androidx.compose.material.icons.Icons.Filled.Person,
                                    null,
                                    tint = PdaColors.muted,
                                    modifier = Modifier.size(16.dp),
                                )
                            },
                            shape = RoundedCornerShape(11.dp),
                            colors = OutlinedTextFieldDefaults.colors(
                                focusedBorderColor = PdaColors.primary,
                                unfocusedBorderColor = PdaColors.border,
                                focusedContainerColor = Color.White,
                                unfocusedContainerColor = Color.White,
                            ),
                        )
                    }
                    Spacer(Modifier.height(8.dp))
                    DropdownField(
                        selected = vm.divisiFilter,
                        placeholder = "Semua divisi",
                        options = vm.divisiOptions,
                        onSelect = { vm.divisiFilter = it },
                    )
                }
            }
        }

        if (vm.error.isNotBlank()) {
            item {
                ResultBanner(false, "Gagal memuat data", vm.error)
            }
        }

        if (vm.loading) {
            item { LoadingRow("Memuat data absensi…") }
        } else {
            items(vm.filtered, key = { it.id }) { row ->
                PersonCard(row)
            }
            if (vm.filtered.isEmpty()) {
                item {
                    EmptyState(
                        icon = Icons.Filled.Person,
                        text = "Tidak ada karyawan yang cocok dengan filter.",
                    )
                }
            }
        }
    }
}

@Composable
private fun HeroCard(profile: MyProfileInfo) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(22.dp))
            .background(
                Brush.linearGradient(
                    listOf(Color(0xFF0B1F3A), Color(0xFF12365F), Color(0xFF1E3A8A)),
                ),
            )
            .padding(18.dp),
    ) {
        Row(verticalAlignment = Alignment.Top) {
            Box(
                modifier = Modifier
                    .size(50.dp)
                    .clip(RoundedCornerShape(16.dp))
                    .background(Color(0x29FFFFFF))
                    .border(1.dp, Color(0x59FFFFFF), RoundedCornerShape(16.dp)),
                contentAlignment = Alignment.Center,
            ) {
                Text(initials(profile.nama), color = Color.White, fontSize = 17.sp, fontWeight = FontWeight.ExtraBold)
            }
            Spacer(Modifier.width(12.dp))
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
                    fontSize = 18.sp,
                    fontWeight = FontWeight.ExtraBold,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
                Text(
                    "${profile.jabatan} · ${profile.divisi}",
                    color = Color(0xB8FFFFFF),
                    fontSize = 11.sp,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
            Spacer(Modifier.width(8.dp))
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

        Spacer(Modifier.height(14.dp))
        Row(verticalAlignment = Alignment.CenterVertically) {
            Row(
                modifier = Modifier
                    .clip(RoundedCornerShape(999.dp))
                    .background(Color(0x1FFFFFFF))
                    .border(1.dp, Color(0x38FFFFFF), RoundedCornerShape(999.dp))
                    .padding(horizontal = 10.dp, vertical = 5.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Icon(Icons.Filled.Schedule, null, tint = Color.White, modifier = Modifier.size(13.dp))
                Spacer(Modifier.width(5.dp))
                Text(profile.shiftLabel, color = Color.White, fontSize = 11.sp, fontWeight = FontWeight.Bold)
            }
            if (profile.jamShift.isNotBlank()) {
                Spacer(Modifier.width(8.dp))
                Text(profile.jamShift, color = Color(0xD1FFFFFF), fontSize = 11.sp, fontWeight = FontWeight.Bold)
            }
        }

        Spacer(Modifier.height(14.dp))
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .border(1.dp, Color(0x24FFFFFF), RoundedCornerShape(0.dp))
                .padding(vertical = 12.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Column(Modifier.weight(1f)) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Icon(Icons.Filled.Login, null, tint = Color(0xD9BFDBFE), modifier = Modifier.size(12.dp))
                    Spacer(Modifier.width(4.dp))
                    Text("JAM MASUK", color = Color(0xD9BFDBFE), fontSize = 9.sp, fontWeight = FontWeight.Bold)
                }
                Text(
                    profile.jamMasuk.ifBlank { "—" },
                    color = Color.White,
                    fontSize = 22.sp,
                    fontWeight = FontWeight.ExtraBold,
                )
            }
            Box(
                Modifier
                    .width(1.dp)
                    .height(34.dp)
                    .background(Color(0x29FFFFFF)),
            )
            Column(Modifier.weight(1f), horizontalAlignment = Alignment.End) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Icon(Icons.Filled.Logout, null, tint = Color(0xD9BFDBFE), modifier = Modifier.size(12.dp))
                    Spacer(Modifier.width(4.dp))
                    Text("JAM PULANG", color = Color(0xD9BFDBFE), fontSize = 9.sp, fontWeight = FontWeight.Bold)
                }
                Text(
                    profile.jamPulang.ifBlank { "—" },
                    color = Color.White,
                    fontSize = 22.sp,
                    fontWeight = FontWeight.ExtraBold,
                )
            }
        }

        Spacer(Modifier.height(12.dp))
        Row(verticalAlignment = Alignment.CenterVertically) {
            Icon(Icons.Filled.CalendarMonth, null, tint = Color(0x9EFFFFFF), modifier = Modifier.size(13.dp))
            Spacer(Modifier.width(5.dp))
            Text("Absensi hari ini", color = Color(0x9EFFFFFF), fontSize = 10.sp)
        }

        if (!profile.connected) {
            Spacer(Modifier.height(10.dp))
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .clip(RoundedCornerShape(10.dp))
                    .background(Color(0x29FBBF24))
                    .padding(horizontal = 10.dp, vertical = 8.dp),
                verticalAlignment = Alignment.Top,
            ) {
                Icon(Icons.Filled.Info, null, tint = Color(0xFFFDE68A), modifier = Modifier.size(14.dp))
                Spacer(Modifier.width(6.dp))
                Text(
                    "Profil belum terhubung ke master Karyawan.",
                    color = Color(0xFFFDE68A),
                    fontSize = 10.sp,
                )
            }
        }
    }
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

@Composable
private fun PersonCard(row: HomeRow) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(14.dp))
            .background(Color.White)
            .border(1.dp, PdaColors.border, RoundedCornerShape(14.dp))
            .padding(12.dp),
        verticalAlignment = Alignment.Top,
    ) {
        Box(
            modifier = Modifier
                .size(42.dp)
                .clip(CircleShape)
                .background(Brush.linearGradient(listOf(Color(0xFFDBEAFE), Color(0xFFBFDBFE)))),
            contentAlignment = Alignment.Center,
        ) {
            Text(initials(row.nama), color = PdaColors.primary, fontSize = 13.sp, fontWeight = FontWeight.ExtraBold)
        }
        Spacer(Modifier.width(10.dp))
        Column(Modifier.weight(1f)) {
            Text(
                row.nama,
                fontSize = 14.sp,
                fontWeight = FontWeight.Bold,
                color = PdaColors.text,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            Text(
                "${row.jabatan} · ${row.divisi}",
                fontSize = 10.sp,
                color = PdaColors.muted,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            Spacer(Modifier.height(5.dp))
            Row {
                TimeChip(Icons.Filled.Login, row.jamMasuk.ifBlank { "—" })
                Spacer(Modifier.width(10.dp))
                TimeChip(Icons.Filled.Logout, row.jamPulang.ifBlank { "—" })
            }
        }
        Spacer(Modifier.width(8.dp))
        Badge(
            row.status,
            when (row.status) {
                "Hadir" -> BadgeTone.Ok
                "Belum Pulang" -> BadgeTone.Warn
                else -> BadgeTone.Danger
            },
        )
    }
}

@Composable
private fun TimeChip(icon: ImageVector, text: String) {
    Row(verticalAlignment = Alignment.CenterVertically) {
        Icon(icon, null, tint = PdaColors.muted, modifier = Modifier.size(12.dp))
        Spacer(Modifier.width(3.dp))
        Text(text, fontSize = 11.sp, fontWeight = FontWeight.SemiBold, color = Color(0xFF334155))
    }
}
