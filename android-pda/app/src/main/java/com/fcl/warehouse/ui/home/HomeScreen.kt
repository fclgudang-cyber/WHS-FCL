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
import com.fcl.warehouse.App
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

private data class MenuEntry(
    val screen: PdaScreen,
    val title: String,
    val subtitle: String,
    val icon: ImageVector,
    val iconBg: Color,
    val iconTint: Color,
    /** Kode Hak Akses dari Position (sama dengan web). */
    val code: String,
)

@Composable
fun HomeScreen(onNavigate: (PdaScreen) -> Unit, vm: HomeViewModel = viewModel()) {
    val store = App.container.store
    val menus = listOf(
        MenuEntry(PdaScreen.Asset, "Asset SO", "Scan aset per divisi", Icons.Filled.QrCodeScanner, Color(0xFF0B1F3A), Color(0xFFBFDBFE), "warehouse:assetWarehouse"),
        MenuEntry(PdaScreen.Stock, "Cek Stock", "Lokasi / SKU / barcode", Icons.Filled.Inventory2, Color(0xFF2563EB), Color.White, "warehouse:stock"),
        MenuEntry(PdaScreen.Opname, "Stock Opname", "Hitung fisik barang", Icons.Filled.ListAlt, PdaColors.primarySoft, PdaColors.primary, "warehouse:stockOpname"),
        MenuEntry(PdaScreen.Petty, "Petty Cash", "Periode, transaksi & bukti transfer", Icons.Filled.AccountBalanceWallet, Color(0xFF059669), Color.White, "warehouse:pettyCash"),
    ).filter { store.can(it.code) }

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
                        fontSize = 26.sp,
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

        item { HeroCard(vm.myProfile) }

        item {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text("Menu Cepat", fontSize = 19.sp, fontWeight = FontWeight.ExtraBold, color = PdaColors.text)
                Spacer(Modifier.weight(1f))
                Text("${menus.size} menu", fontSize = 12.sp, fontWeight = FontWeight.SemiBold, color = PdaColors.muted)
            }
        }

        items(menus.chunked(2)) { pair ->
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                pair.forEach { menu ->
                    MenuTile(
                        title = menu.title,
                        subtitle = menu.subtitle,
                        icon = menu.icon,
                        iconBg = menu.iconBg,
                        iconTint = menu.iconTint,
                        modifier = Modifier.weight(1f),
                        onClick = { onNavigate(menu.screen) },
                    )
                }
                // Jaga lebar kartu saat baris terakhir hanya berisi satu menu.
                if (pair.size == 1) Spacer(Modifier.weight(1f))
            }
        }

        if (menus.isEmpty()) {
            item {
                Text(
                    "Tidak ada menu yang diizinkan untuk akun ini. Hubungi admin untuk Hak Akses Position Anda.",
                    color = PdaColors.muted,
                    fontSize = 12.sp,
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
private fun HeroCard(profile: MyProfileInfo) {
    val statusWarn = profile.status in listOf(
        "Tidak Dijadwalkan", "Terlambat", "Cuti", "Sakit", "Izin", "Libur",
    )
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
        Row(verticalAlignment = Alignment.CenterVertically) {
            Box(
                modifier = Modifier
                    .size(52.dp)
                    .clip(RoundedCornerShape(15.dp))
                    .background(Color(0x29FFFFFF))
                    .border(1.dp, Color(0x59FFFFFF), RoundedCornerShape(15.dp)),
                contentAlignment = Alignment.Center,
            ) {
                Text(initials(profile.nama), color = Color.White, fontSize = 18.sp, fontWeight = FontWeight.ExtraBold)
            }
            Spacer(Modifier.width(13.dp))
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
                    color = Color(0xC4FFFFFF),
                    fontSize = 11.sp,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
        }

        Spacer(Modifier.height(14.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
            Row(
                modifier = Modifier
                    .clip(RoundedCornerShape(999.dp))
                    .background(Color(0x24FFFFFF))
                    .border(1.dp, Color(0x38FFFFFF), RoundedCornerShape(999.dp))
                    .padding(horizontal = 11.dp, vertical = 7.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Icon(Icons.Filled.Schedule, null, tint = Color.White, modifier = Modifier.size(13.dp))
                Spacer(Modifier.width(5.dp))
                Text(profile.shiftLabel, color = Color.White, fontSize = 11.sp, fontWeight = FontWeight.Bold)
            }
            Box(
                modifier = Modifier
                    .clip(RoundedCornerShape(999.dp))
                    .background(if (statusWarn) Color(0xFFFDE68A) else Color(0x24FFFFFF))
                    .border(
                        1.dp,
                        if (statusWarn) Color(0xFFFCD34D) else Color(0x38FFFFFF),
                        RoundedCornerShape(999.dp),
                    )
                    .padding(horizontal = 12.dp, vertical = 7.dp),
            ) {
                Text(
                    profile.status,
                    color = if (statusWarn) Color(0xFF92400E) else Color.White,
                    fontSize = 11.sp,
                    fontWeight = FontWeight.ExtraBold,
                )
            }
        }

        Spacer(Modifier.height(14.dp))
        Box(Modifier.fillMaxWidth().height(1.dp).background(Color(0x26FFFFFF)))
        Spacer(Modifier.height(14.dp))

        Row(verticalAlignment = Alignment.CenterVertically) {
            TimeBlock(label = "JAM MASUK", value = profile.jamMasuk, modifier = Modifier.weight(1f))
            Box(Modifier.width(1.dp).height(44.dp).background(Color(0x29FFFFFF)))
            TimeBlock(label = "JAM PULANG", value = profile.jamPulang, modifier = Modifier.weight(1f), alignEnd = true)
        }

    }
}

@Composable
private fun TimeBlock(
    label: String,
    value: String,
    modifier: Modifier = Modifier,
    alignEnd: Boolean = false,
) {
    Column(modifier = modifier, horizontalAlignment = if (alignEnd) Alignment.End else Alignment.Start) {
        Text(label, color = Color(0xD9BFDBFE), fontSize = 10.sp, fontWeight = FontWeight.Bold)
        Spacer(Modifier.height(4.dp))
        Text(
            value.ifBlank { "—" },
            color = if (value.isBlank()) Color(0x9CB4D8) else Color.White,
            fontSize = 28.sp,
            fontWeight = FontWeight.ExtraBold,
        )
    }
}

@Composable
private fun MenuTile(
    title: String,
    subtitle: String,
    icon: ImageVector,
    iconBg: Color,
    iconTint: Color,
    modifier: Modifier = Modifier,
    onClick: () -> Unit,
) {
    Column(
        modifier = modifier
            .clip(RoundedCornerShape(18.dp))
            .background(Color.White)
            .border(1.dp, PdaColors.border, RoundedCornerShape(18.dp))
            .clickable { onClick() }
            .padding(14.dp),
    ) {
        Box(
            modifier = Modifier
                .size(48.dp)
                .clip(RoundedCornerShape(14.dp))
                .background(iconBg),
            contentAlignment = Alignment.Center,
        ) {
            Icon(icon, null, tint = iconTint, modifier = Modifier.size(23.dp))
        }
        Spacer(Modifier.height(16.dp))
        Text(title, fontSize = 15.sp, fontWeight = FontWeight.ExtraBold, color = PdaColors.text, maxLines = 1)
        Spacer(Modifier.height(3.dp))
        Text(
            subtitle,
            fontSize = 11.sp,
            color = PdaColors.muted,
            maxLines = 2,
            overflow = TextOverflow.Ellipsis,
        )
    }
}
