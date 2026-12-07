package com.fcl.warehouse.ui.components

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.Info
import androidx.compose.material.icons.filled.QrCodeScanner
import androidx.compose.material.icons.filled.Warning
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.fcl.warehouse.ui.theme.PdaColors
import kotlinx.coroutines.delay

enum class BadgeTone { Ok, Warn, Danger, Info, Neutral }

@Composable
fun Badge(
    text: String,
    tone: BadgeTone,
    modifier: Modifier = Modifier,
    onDark: Boolean = false,
) {
    val bg: Color
    val fg: Color
    if (onDark) {
        fg = when (tone) {
            BadgeTone.Ok -> Color(0xFFBBF7D0)
            BadgeTone.Warn -> Color(0xFFFDE68A)
            BadgeTone.Danger -> Color(0xFFFECACA)
            BadgeTone.Info -> Color(0xFFDBEAFE)
            BadgeTone.Neutral -> Color.White
        }
        bg = when (tone) {
            BadgeTone.Ok -> Color(0x384ADE80)
            BadgeTone.Warn -> Color(0x3DFBBF24)
            BadgeTone.Danger -> Color(0x3DF87171)
            BadgeTone.Info -> Color(0x3D93C5FD)
            BadgeTone.Neutral -> Color(0x2EFFFFFF)
        }
    } else {
        bg = when (tone) {
            BadgeTone.Ok -> PdaColors.okBg
            BadgeTone.Warn -> PdaColors.warnBg
            BadgeTone.Danger -> PdaColors.dangerBg
            BadgeTone.Info -> PdaColors.infoBg
            BadgeTone.Neutral -> PdaColors.slateBg
        }
        fg = when (tone) {
            BadgeTone.Ok -> PdaColors.ok
            BadgeTone.Warn -> PdaColors.warn
            BadgeTone.Danger -> PdaColors.danger
            BadgeTone.Info -> PdaColors.primary
            BadgeTone.Neutral -> PdaColors.slate
        }
    }
    Text(
        text = text,
        color = fg,
        fontSize = 10.sp,
        fontWeight = FontWeight.Bold,
        maxLines = 1,
        modifier = modifier
            .clip(RoundedCornerShape(999.dp))
            .background(bg)
            .padding(horizontal = 8.dp, vertical = 3.dp),
    )
}

@Composable
fun PdaCard(
    modifier: Modifier = Modifier,
    onClick: (() -> Unit)? = null,
    background: Color = PdaColors.card,
    borderColor: Color = PdaColors.border,
    padding: Int = 12,
    content: @Composable ColumnScope.() -> Unit,
) {
    var m = modifier
        .fillMaxWidth()
        .clip(RoundedCornerShape(14.dp))
        .background(background)
        .border(1.dp, borderColor, RoundedCornerShape(14.dp))
    if (onClick != null) m = m.clickable { onClick() }
    Column(modifier = m.padding(padding.dp), content = content)
}

@Composable
fun SectionHead(title: String, count: Int? = null, modifier: Modifier = Modifier) {
    Row(
        modifier = modifier
            .fillMaxWidth()
            .padding(horizontal = 4.dp, vertical = 2.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.SpaceBetween,
    ) {
        Text(title, fontSize = 13.sp, fontWeight = FontWeight.ExtraBold, color = PdaColors.text)
        if (count != null) {
            Text(
                count.toString(),
                fontSize = 10.sp,
                color = PdaColors.muted,
                modifier = Modifier
                    .clip(RoundedCornerShape(999.dp))
                    .background(Color(0xFFE2E8F0))
                    .padding(horizontal = 7.dp, vertical = 2.dp),
            )
        }
    }
}

@Composable
fun StatTile(
    label: String,
    value: String,
    modifier: Modifier = Modifier,
    valueColor: Color = PdaColors.text,
) {
    Column(
        modifier = modifier
            .clip(RoundedCornerShape(12.dp))
            .background(PdaColors.card)
            .border(1.dp, PdaColors.border, RoundedCornerShape(12.dp))
            .padding(10.dp),
    ) {
        Text(
            label.uppercase(),
            color = PdaColors.muted,
            fontSize = 9.sp,
            fontWeight = FontWeight.Bold,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
        )
        Spacer(Modifier.height(3.dp))
        Text(value, color = valueColor, fontSize = 19.sp, fontWeight = FontWeight.ExtraBold)
    }
}

@Composable
fun Chip(
    text: String,
    active: Boolean = false,
    count: Int? = null,
    onClick: (() -> Unit)? = null,
) {
    val m = Modifier
        .clip(RoundedCornerShape(999.dp))
        .background(if (active) PdaColors.primary else Color.White)
        .border(1.dp, if (active) PdaColors.primary else PdaColors.border, RoundedCornerShape(999.dp))
        .then(if (onClick != null) Modifier.clickable { onClick() } else Modifier)
        .padding(horizontal = 10.dp, vertical = 6.dp)
    Row(modifier = m, verticalAlignment = Alignment.CenterVertically) {
        Text(
            text,
            color = if (active) Color.White else Color(0xFF334155),
            fontSize = 11.sp,
            fontWeight = FontWeight.SemiBold,
        )
        if (count != null) {
            Spacer(Modifier.width(5.dp))
            Text(
                count.toString(),
                color = if (active) Color.White else PdaColors.muted,
                fontSize = 9.sp,
                fontWeight = FontWeight.Bold,
                modifier = Modifier
                    .clip(RoundedCornerShape(999.dp))
                    .background(if (active) Color(0x38FFFFFF) else Color(0x2464748B))
                    .padding(horizontal = 5.dp, vertical = 1.dp),
            )
        }
    }
}

@Composable
fun ProgressBar(percent: Int, modifier: Modifier = Modifier, height: Int = 7) {
    val p = percent.coerceIn(0, 100)
    Box(
        modifier = modifier
            .fillMaxWidth()
            .height(height.dp)
            .clip(RoundedCornerShape(999.dp))
            .background(Color(0xFFE2E8F0)),
    ) {
        Box(
            Modifier
                .fillMaxWidth(p / 100f)
                .height(height.dp)
                .clip(RoundedCornerShape(999.dp))
                .background(PdaColors.primary),
        )
    }
}

@Composable
fun EmptyState(icon: ImageVector, text: String, modifier: Modifier = Modifier, action: (@Composable () -> Unit)? = null) {
    Column(
        modifier = modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(14.dp))
            .background(Color(0xB3FFFFFF))
            .border(1.dp, Color(0xFFCBD5E1), RoundedCornerShape(14.dp))
            .padding(horizontal = 20.dp, vertical = 36.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Icon(icon, null, tint = PdaColors.muted, modifier = Modifier.size(34.dp))
        Spacer(Modifier.height(8.dp))
        Text(text, color = PdaColors.muted, fontSize = 12.sp, textAlign = TextAlign.Center)
        if (action != null) {
            Spacer(Modifier.height(10.dp))
            action()
        }
    }
}

@Composable
fun LoadingRow(text: String, modifier: Modifier = Modifier) {
    Column(
        modifier = modifier
            .fillMaxWidth()
            .padding(vertical = 40.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        CircularProgressIndicator(color = PdaColors.primary, strokeWidth = 3.dp, modifier = Modifier.size(34.dp))
        Spacer(Modifier.height(10.dp))
        Text(text, color = PdaColors.muted, fontSize = 12.sp)
    }
}

@Composable
fun ResultBanner(ok: Boolean, title: String, detail: String, modifier: Modifier = Modifier) {
    Row(
        modifier = modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(12.dp))
            .background(if (ok) Color(0xFFF0FDF4) else Color(0xFFFEF2F2))
            .border(1.dp, if (ok) Color(0xFFBBF7D0) else Color(0xFFFECACA), RoundedCornerShape(12.dp))
            .padding(horizontal = 12.dp, vertical = 10.dp),
        verticalAlignment = Alignment.Top,
    ) {
        Icon(
            imageVector = if (ok) Icons.Filled.CheckCircle else Icons.Filled.Warning,
            contentDescription = null,
            tint = if (ok) PdaColors.ok else PdaColors.danger,
            modifier = Modifier.size(18.dp),
        )
        Spacer(Modifier.width(8.dp))
        Column {
            Text(
                title,
                color = if (ok) Color(0xFF166534) else Color(0xFF991B1B),
                fontSize = 12.sp,
                fontWeight = FontWeight.Bold,
            )
            if (detail.isNotBlank()) {
                Text(
                    detail,
                    color = if (ok) Color(0xFF166534) else Color(0xFF991B1B),
                    fontSize = 11.sp,
                )
            }
        }
    }
}

@Composable
fun InfoNote(text: String, modifier: Modifier = Modifier, centered: Boolean = false) {
    Row(
        modifier = modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(12.dp))
            .background(Color(0xFFF8FAFC))
            .border(1.dp, Color(0xFFE2E8F0), RoundedCornerShape(12.dp))
            .padding(horizontal = 12.dp, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = if (centered) Arrangement.Center else Arrangement.Start,
    ) {
        Icon(
            Icons.Filled.Info,
            null,
            tint = PdaColors.muted,
            modifier = Modifier.size(14.dp),
        )
        Spacer(Modifier.width(6.dp))
        Text(text, color = PdaColors.muted, fontSize = 11.sp)
    }
}

@Composable
fun ScreenTitle(title: String, subtitle: String, trailing: (@Composable () -> Unit)? = null) {
    Row(
        modifier = Modifier.fillMaxWidth(),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Column(Modifier.weight(1f)) {
            Text(title, fontSize = 18.sp, fontWeight = FontWeight.ExtraBold, color = PdaColors.text)
            if (subtitle.isNotBlank()) {
                Text(subtitle, fontSize = 11.sp, color = PdaColors.muted)
            }
        }
        trailing?.invoke()
    }
}

@Composable
fun GhostIconButton(icon: ImageVector, onClick: () -> Unit, enabled: Boolean = true) {
    Box(
        modifier = Modifier
            .size(36.dp)
            .clip(RoundedCornerShape(10.dp))
            .background(Color.White)
            .border(1.dp, PdaColors.border, RoundedCornerShape(10.dp))
            .clickable(enabled = enabled) { onClick() },
        contentAlignment = Alignment.Center,
    ) {
        Icon(icon, null, tint = PdaColors.muted, modifier = Modifier.size(18.dp))
    }
}

@Composable
fun ScanField(
    value: String,
    onValueChange: (String) -> Unit,
    onSubmit: (String) -> Unit,
    placeholder: String,
    modifier: Modifier = Modifier,
    buttonText: String = "Scan",
    enabled: Boolean = true,
    autoFocus: Boolean = true,
    refocusKey: Any? = null,
) {
    val focusRequester = remember { FocusRequester() }
    val keyboard = LocalSoftwareKeyboardController.current

    LaunchedEffect(Unit) {
        if (autoFocus) {
            delay(180)
            runCatching { focusRequester.requestFocus() }
            keyboard?.hide()
        }
    }

    // Setelah satu scan selesai, kembalikan fokus ke kolom agar kode berikutnya
    // bisa langsung di-scan tanpa mengetuk kolom lagi.
    LaunchedEffect(refocusKey) {
        if (refocusKey == null) return@LaunchedEffect
        delay(80)
        runCatching { focusRequester.requestFocus() }
        keyboard?.hide()
    }

    Row(modifier = modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
        OutlinedTextField(
            value = value,
            onValueChange = onValueChange,
            modifier = Modifier
                .weight(1f)
                .focusRequester(focusRequester),
            enabled = enabled,
            singleLine = true,
            placeholder = { Text(placeholder, fontSize = 13.sp, color = Color(0xFF94A3B8)) },
            leadingIcon = {
                Icon(
                    Icons.Filled.QrCodeScanner,
                    null,
                    tint = PdaColors.primary,
                    modifier = Modifier.size(20.dp),
                )
            },
            shape = RoundedCornerShape(12.dp),
            colors = OutlinedTextFieldDefaults.colors(
                focusedBorderColor = PdaColors.primary,
                unfocusedBorderColor = Color(0xFFBFDBFE),
                focusedContainerColor = Color.White,
                unfocusedContainerColor = Color.White,
                disabledContainerColor = Color(0xFFF8FAFC),
            ),
            keyboardOptions = KeyboardOptions(imeAction = ImeAction.Done),
            keyboardActions = KeyboardActions(onDone = {
                val v = value.trim()
                if (v.isNotEmpty()) {
                    onSubmit(v)
                    keyboard?.hide()
                }
            }),
        )
        Spacer(Modifier.width(8.dp))
        Button(
            onClick = {
                val v = value.trim()
                if (v.isNotEmpty()) {
                    onSubmit(v)
                    keyboard?.hide()
                }
            },
            enabled = enabled,
            shape = RoundedCornerShape(12.dp),
            colors = ButtonDefaults.buttonColors(containerColor = PdaColors.primary),
            modifier = Modifier.height(54.dp),
        ) {
            Text(buttonText, fontSize = 12.sp, fontWeight = FontWeight.Bold)
        }
    }
}
