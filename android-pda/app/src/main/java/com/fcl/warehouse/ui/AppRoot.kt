package com.fcl.warehouse.ui

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.wrapContentSize
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.filled.AccountBalance
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.Lock
import androidx.compose.material.icons.filled.Person
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material.icons.filled.Visibility
import androidx.compose.material.icons.filled.VisibilityOff
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Checkbox
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.fcl.warehouse.App
import com.fcl.warehouse.BuildConfig
import com.fcl.warehouse.ui.asset.AssetSoScreen
import com.fcl.warehouse.ui.home.HomeScreen
import com.fcl.warehouse.ui.opname.StockOpnameScreen
import com.fcl.warehouse.ui.pettycash.PettyCashScreen
import com.fcl.warehouse.ui.stock.StockCheckScreen
import com.fcl.warehouse.ui.theme.PdaColors
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale

enum class PdaScreen(val label: String) {
    Home("Beranda"),
    Asset("Asset Stock Opname"),
    Stock("Cek Stock Barang"),
    Opname("Stock Opname Barang"),
    Petty("Petty Cash"),
}

@Composable
fun AppRoot() {
    val store = App.container.store
    // Muat hak akses saat aplikasi dibuka dalam keadaan sudah login.
    LaunchedEffect(store.isLoggedIn) {
        if (store.isLoggedIn && !store.accessLoaded) {
            try {
                App.container.api.loadMyAccess()
            } catch (_: Exception) {
                // Biarkan mode kompatibel (role) bila gagal.
            }
        }
    }
    if (!store.isLoggedIn) {
        LoginScreen()
    } else {
        PdaShell()
    }
}

// ── Login ───────────────────────────────────────────────────────────────────
@Composable
private fun LoginScreen() {
    val container = App.container
    val store = container.store
    val scope = rememberCoroutineScope()

    val server = BuildConfig.DEFAULT_SERVER
    var username by remember { mutableStateOf(store.username) }
    var password by remember { mutableStateOf("") }
    var passwordVisible by remember { mutableStateOf(false) }
    var ingatSaya by remember { mutableStateOf(true) }
    var loading by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }

    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(PdaColors.bg)
            .imePadding(),
    ) {
        Column(
            modifier = Modifier
                .fillMaxSize()
                .verticalScroll(rememberScrollState()),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            // ── Hero navy ────────────────────────────────────────────────────
            Box(
                modifier = Modifier
                    .fillMaxWidth()
                    .height(350.dp)
                    .clip(RoundedCornerShape(bottomStart = 36.dp, bottomEnd = 36.dp))
                    .background(Brush.linearGradient(listOf(PdaColors.navy, PdaColors.navy2))),
            ) {
                Column(
                    modifier = Modifier
                        .align(Alignment.TopStart)
                        .padding(start = 28.dp, top = 44.dp, end = 24.dp),
                ) {
                    Box(
                        modifier = Modifier
                            .size(58.dp)
                            .clip(RoundedCornerShape(16.dp))
                            .background(Color(0x24FFFFFF))
                            .border(1.dp, Color(0x40FFFFFF), RoundedCornerShape(18.dp)),
                        contentAlignment = Alignment.Center,
                    ) {
                        Icon(
                            Icons.Filled.AccountBalance,
                            null,
                            tint = Color(0xFFBFDBFE),
                            modifier = Modifier.size(30.dp),
                        )
                    }
                    Spacer(Modifier.height(20.dp))
                    Text("FCL Warehouse", color = Color.White, fontSize = 34.sp, fontWeight = FontWeight.ExtraBold)
                    Text("Mobile", color = Color(0xFF93C5FD), fontSize = 34.sp, fontWeight = FontWeight.ExtraBold)
                    Spacer(Modifier.height(8.dp))
                    Text(
                        "Stok, aset, dan kas kecil dalam satu aplikasi.",
                        color = Color(0xC9FFFFFF),
                        fontSize = 13.sp,
                    )
                }
            }

            // ── Kartu login ──────────────────────────────────────────────────
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(horizontal = 20.dp)
                    .offset(y = (-40).dp)
                    .shadow(14.dp, RoundedCornerShape(28.dp), ambientColor = Color(0x1A0B1F3A))
                    .clip(RoundedCornerShape(28.dp))
                    .background(Color.White)
                    .padding(24.dp),
            ) {
                Text("Masuk", fontSize = 26.sp, fontWeight = FontWeight.ExtraBold, color = PdaColors.text)
                Spacer(Modifier.height(4.dp))
                Text(
                    "Gunakan akun karyawan Anda untuk melanjutkan.",
                    fontSize = 13.sp,
                    color = PdaColors.muted,
                )

                Spacer(Modifier.height(20.dp))
                Text("Username / ID Karyawan", fontSize = 12.sp, fontWeight = FontWeight.Bold, color = PdaColors.text)
                Spacer(Modifier.height(7.dp))
                OutlinedTextField(
                    value = username,
                    onValueChange = { username = it },
                    modifier = Modifier.fillMaxWidth().height(56.dp),
                    singleLine = true,
                    leadingIcon = { Icon(Icons.Filled.Person, null, tint = PdaColors.muted, modifier = Modifier.size(20.dp)) },
                    placeholder = { Text("Masukkan username", fontSize = 13.sp, color = Color(0xFF94A3B8)) },
                    keyboardOptions = KeyboardOptions(imeAction = ImeAction.Next),
                    shape = RoundedCornerShape(14.dp),
                    colors = fieldColors(),
                )

                Spacer(Modifier.height(18.dp))
                Text("Kata sandi", fontSize = 12.sp, fontWeight = FontWeight.Bold, color = PdaColors.text)
                Spacer(Modifier.height(7.dp))
                OutlinedTextField(
                    value = password,
                    onValueChange = { password = it },
                    modifier = Modifier.fillMaxWidth().height(56.dp),
                    singleLine = true,
                    leadingIcon = { Icon(Icons.Filled.Lock, null, tint = PdaColors.muted, modifier = Modifier.size(20.dp)) },
                    trailingIcon = {
                        IconButton(onClick = { passwordVisible = !passwordVisible }) {
                            Icon(
                                if (passwordVisible) Icons.Filled.VisibilityOff else Icons.Filled.Visibility,
                                null,
                                tint = PdaColors.muted,
                                modifier = Modifier.size(20.dp),
                            )
                        }
                    },
                    placeholder = { Text("Masukkan kata sandi", fontSize = 13.sp, color = Color(0xFF94A3B8)) },
                    visualTransformation = if (passwordVisible) VisualTransformation.None else PasswordVisualTransformation(),
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password, imeAction = ImeAction.Done),
                    shape = RoundedCornerShape(14.dp),
                    colors = fieldColors(),
                )

                if (error.isNotBlank()) {
                    Spacer(Modifier.height(10.dp))
                    Text(error, color = PdaColors.danger, fontSize = 11.sp)
                }

                Spacer(Modifier.height(18.dp))
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Checkbox(checked = ingatSaya, onCheckedChange = { ingatSaya = it })
                    Text("Ingat saya", fontSize = 12.sp, color = PdaColors.text)
                    Spacer(Modifier.weight(1f))
                    Text(
                        "Lupa sandi?",
                        fontSize = 12.sp,
                        fontWeight = FontWeight.Bold,
                        color = PdaColors.primary,
                        modifier = Modifier.clickable {
                            error = "Hubungi administrator FCL untuk mereset kata sandi."
                        },
                    )
                }

                Spacer(Modifier.height(22.dp))
                Button(
                    onClick = {
                        if (loading) return@Button
                        error = ""
                        if (server.isBlank() || username.isBlank() || password.isBlank()) {
                            error = "Username dan password wajib diisi."
                            return@Button
                        }
                        loading = true
                        scope.launch {
                            try {
                                container.api.login(server, username, password)
                            } catch (e: Exception) {
                                error = e.message ?: "Gagal masuk"
                            } finally {
                                loading = false
                            }
                        }
                    },
                    modifier = Modifier.fillMaxWidth().height(56.dp),
                    shape = RoundedCornerShape(16.dp),
                    colors = ButtonDefaults.buttonColors(containerColor = PdaColors.primary),
                    enabled = !loading,
                ) {
                    if (loading) {
                        CircularProgressIndicator(color = Color.White, strokeWidth = 2.dp, modifier = Modifier.size(18.dp))
                        Spacer(Modifier.width(8.dp))
                    }
                    Text(if (loading) "Memproses…" else "Masuk  →", fontSize = 15.sp, fontWeight = FontWeight.Bold)
                }
            }

            Spacer(Modifier.weight(1f).height(56.dp))
            Column(horizontalAlignment = Alignment.CenterHorizontally, modifier = Modifier.padding(bottom = 24.dp)) {
                Text("Perangkat PDA · Terhubung ke sistem web FCL", fontSize = 11.sp, color = PdaColors.muted)
                Text("Versi 1.0", fontSize = 11.sp, color = PdaColors.muted)
            }
        }
    }
}

@Composable
private fun fieldColors() = OutlinedTextFieldDefaults.colors(
    focusedBorderColor = PdaColors.primary,
    unfocusedBorderColor = Color(0xFFCBD5E1),
    focusedContainerColor = Color.White,
    unfocusedContainerColor = Color.White,
)

// ── Shell ───────────────────────────────────────────────────────────────────
@Composable
private fun PdaShell() {
    val store = App.container.store
    var screen by remember { mutableStateOf(PdaScreen.Home) }
    var showSettings by remember { mutableStateOf(false) }

    BackHandler(enabled = screen != PdaScreen.Home) { screen = PdaScreen.Home }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(PdaColors.bg),
    ) {
        TopBar(
            screen = screen,
            onBack = { screen = PdaScreen.Home },
            onSettings = { showSettings = true },
        )

        Box(Modifier.weight(1f)) {
            when (screen) {
                PdaScreen.Home -> HomeScreen(onNavigate = { screen = it })
                PdaScreen.Asset -> AssetSoScreen()
                PdaScreen.Stock -> StockCheckScreen()
                PdaScreen.Opname -> StockOpnameScreen()
                PdaScreen.Petty -> PettyCashScreen()
            }
        }
    }

    if (showSettings) {
        SettingsDialog(
            onDismiss = { showSettings = false },
            onLogout = { showSettings = false },
        )
    }
}

@Composable
private fun TopBar(screen: PdaScreen, onBack: () -> Unit, onSettings: () -> Unit) {
    val store = App.container.store
    var clock by remember { mutableStateOf(SimpleDateFormat("HH:mm", Locale.US).format(Date())) }
    var day by remember { mutableStateOf(SimpleDateFormat("dd MMM yyyy", Locale("id", "ID")).format(Date())) }

    LaunchedEffect(Unit) {
        while (true) {
            delay(30_000)
            clock = SimpleDateFormat("HH:mm", Locale.US).format(Date())
            day = SimpleDateFormat("dd MMM yyyy", Locale("id", "ID")).format(Date())
        }
    }

    Column(
        modifier = Modifier
            .fillMaxWidth()
            .background(PdaColors.bg)
            .padding(start = 16.dp, end = 14.dp, top = 14.dp, bottom = 10.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            if (screen != PdaScreen.Home) {
                Box(
                    modifier = Modifier
                        .size(38.dp)
                        .clip(RoundedCornerShape(12.dp))
                        .background(Color.White)
                        .border(1.dp, PdaColors.border, RoundedCornerShape(12.dp))
                        .clickable { onBack() },
                    contentAlignment = Alignment.Center,
                ) {
                    Icon(
                        Icons.AutoMirrored.Filled.ArrowBack,
                        null,
                        tint = PdaColors.text,
                        modifier = Modifier.size(19.dp),
                    )
                }
                Spacer(Modifier.width(11.dp))
            }

            Box(
                modifier = Modifier
                    .size(40.dp)
                    .clip(RoundedCornerShape(12.dp))
                    .background(PdaColors.navy),
                contentAlignment = Alignment.Center,
            ) {
                Icon(
                    Icons.Filled.AccountBalance,
                    null,
                    tint = Color(0xFFBFDBFE),
                    modifier = Modifier.size(22.dp),
                )
            }
            Spacer(Modifier.width(11.dp))

            Column(Modifier.weight(1f)) {
                Row {
                    Text("FCL Warehouse", color = PdaColors.text, fontSize = 15.sp, fontWeight = FontWeight.ExtraBold)
                    Spacer(Modifier.width(4.dp))
                    Text("Mobile", color = Color(0xFF2563EB), fontSize = 15.sp, fontWeight = FontWeight.ExtraBold)
                }
                Text(
                    if (screen == PdaScreen.Home) "${store.operatorName} · $day · $clock" else screen.label,
                    color = PdaColors.muted,
                    fontSize = 10.sp,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }

            Box(
                modifier = Modifier
                    .size(36.dp)
                    .clip(RoundedCornerShape(11.dp))
                    .background(Color.White)
                    .border(1.dp, PdaColors.border, RoundedCornerShape(11.dp))
                    .clickable { onSettings() },
                contentAlignment = Alignment.Center,
            ) {
                Icon(Icons.Filled.Settings, null, tint = PdaColors.navy, modifier = Modifier.size(19.dp))
            }
        }
    }
}

@Composable
private fun SettingsDialog(onDismiss: () -> Unit, onLogout: () -> Unit) {
    val store = App.container.store
    var server by remember { mutableStateOf(store.baseUrl) }

    androidx.compose.material3.AlertDialog(
        onDismissRequest = onDismiss,
        containerColor = Color.White,
        title = { Text("Pengaturan", fontWeight = FontWeight.Bold, fontSize = 16.sp) },
        text = {
            Column {
                Text("Operator: ${store.operatorName}", fontSize = 12.sp, color = PdaColors.muted)
                Spacer(Modifier.height(12.dp))
                Text("Alamat Server", fontSize = 10.sp, fontWeight = FontWeight.Bold, color = PdaColors.muted)
                Spacer(Modifier.height(5.dp))
                OutlinedTextField(
                    value = server,
                    onValueChange = { server = it },
                    modifier = Modifier.fillMaxWidth(),
                    singleLine = true,
                    shape = RoundedCornerShape(12.dp),
                    colors = fieldColors(),
                )
                Spacer(Modifier.height(10.dp))
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .clip(RoundedCornerShape(10.dp))
                        .background(Color(0xFFFEF2F2))
                        .clickable {
                            store.clear()
                            onDismiss()
                        }
                        .padding(12.dp),
                    horizontalArrangement = Arrangement.Center,
                ) {
                    Text("Keluar dari akun", color = PdaColors.danger, fontSize = 12.sp, fontWeight = FontWeight.Bold)
                }
            }
        },
        confirmButton = {
            Button(
                onClick = {
                    val newServer = com.fcl.warehouse.data.SessionStore.normalizeServer(server)
                    if (newServer != store.baseUrl) {
                        store.setServer(newServer)
                        store.clear()
                    }
                    onDismiss()
                },
                colors = ButtonDefaults.buttonColors(containerColor = PdaColors.primary),
            ) {
                Text("Simpan")
            }
        },
        dismissButton = {
            IconButton(onClick = onDismiss) {
                Icon(Icons.Filled.Close, null, tint = PdaColors.muted, modifier = Modifier.size(18.dp))
            }
        },
    )
}
