package com.fcl.warehouse.ui.components

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.LocationOn
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.fcl.warehouse.ui.theme.PdaColors
import kotlin.math.floor

/** Hasil satu kali scan / aksi, ditampilkan sebagai banner. */
data class ScanResult(val ok: Boolean, val title: String, val detail: String = "")

/** Permintaan konfirmasi (pengganti Modal.confirm milik web). */
data class ConfirmRequest(
    val title: String,
    val message: String,
    val confirmText: String = "Ya",
    val danger: Boolean = false,
    val onConfirm: () -> Unit,
)

/** Format jumlah tanpa desimal bila bulat. */
fun qtyText(v: Double): String =
    if (v == floor(v) && !v.isInfinite()) v.toLong().toString() else v.toString()

@Composable
fun ViewHead(
    title: String,
    subtitle: String,
    onRefresh: (() -> Unit)? = null,
    trailing: (@Composable () -> Unit)? = null,
) {
    Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
        Column(Modifier.weight(1f)) {
            Text(title, fontSize = 17.sp, fontWeight = FontWeight.ExtraBold, color = PdaColors.text)
            if (subtitle.isNotBlank()) {
                Text(subtitle, fontSize = 11.sp, color = PdaColors.muted)
            }
        }
        trailing?.invoke()
        if (onRefresh != null) {
            Spacer(Modifier.width(8.dp))
            GhostIconButton(Icons.Filled.Refresh, onClick = onRefresh)
        }
    }
}

@Composable
fun SubHead(
    title: String,
    subtitle: String,
    onBack: () -> Unit,
    badge: (@Composable () -> Unit)? = null,
) {
    Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
        Box(
            modifier = Modifier
                .size(34.dp)
                .clip(RoundedCornerShape(10.dp))
                .background(Color.White)
                .border(1.dp, PdaColors.border, RoundedCornerShape(10.dp))
                .clickable { onBack() },
            contentAlignment = Alignment.Center,
        ) {
            Icon(
                Icons.AutoMirrored.Filled.ArrowBack,
                null,
                tint = PdaColors.muted,
                modifier = Modifier.size(17.dp),
            )
        }
        Spacer(Modifier.width(10.dp))
        Column(Modifier.weight(1f)) {
            Text(
                title,
                fontSize = 15.sp,
                fontWeight = FontWeight.ExtraBold,
                color = PdaColors.text,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            if (subtitle.isNotBlank()) {
                Text(
                    subtitle,
                    fontSize = 10.sp,
                    color = PdaColors.muted,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
        }
        badge?.invoke()
    }
}

@Composable
fun ConfirmDialog(request: ConfirmRequest, onDismiss: () -> Unit) {
    AlertDialog(
        onDismissRequest = onDismiss,
        containerColor = Color.White,
        title = { Text(request.title, fontSize = 16.sp, fontWeight = FontWeight.Bold) },
        text = { Text(request.message, fontSize = 12.sp, color = PdaColors.muted) },
        confirmButton = {
            Button(
                onClick = {
                    onDismiss()
                    request.onConfirm()
                },
                shape = RoundedCornerShape(10.dp),
                colors = ButtonDefaults.buttonColors(
                    containerColor = if (request.danger) PdaColors.danger else PdaColors.primary,
                ),
            ) {
                Text(request.confirmText, fontSize = 12.sp, fontWeight = FontWeight.Bold)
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
fun ChipRow(items: List<Triple<String, Int?, Boolean>>, onSelect: (String) -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .horizontalScroll(rememberScrollState()),
        horizontalArrangement = Arrangement.spacedBy(6.dp),
    ) {
        items.forEach { (label, count, active) ->
            Chip(text = label, active = active, count = count, onClick = { onSelect(label) })
        }
    }
}

@Composable
fun ProgressCard(
    percent: Int,
    valueText: String,
    labelText: String,
    restValue: String,
    restLabel: String,
) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(16.dp))
            .background(Color.White)
            .border(1.dp, PdaColors.border, RoundedCornerShape(16.dp))
            .padding(14.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Column(Modifier.weight(1f)) {
                Text(
                    "$percent%",
                    fontSize = 24.sp,
                    fontWeight = FontWeight.ExtraBold,
                    color = PdaColors.primary,
                )
                Text(labelText, fontSize = 10.sp, color = PdaColors.muted)
            }
            Column(horizontalAlignment = Alignment.End) {
                Text(
                    restValue,
                    fontSize = 20.sp,
                    fontWeight = FontWeight.ExtraBold,
                    color = PdaColors.text,
                )
                Text(restLabel, fontSize = 10.sp, color = PdaColors.muted)
            }
        }
        Spacer(Modifier.height(10.dp))
        ProgressBar(percent, height = 8)
    }
}

@Composable
fun FilterChipBar(text: String, onClear: () -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(10.dp))
            .background(PdaColors.primarySoft)
            .padding(horizontal = 10.dp, vertical = 7.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Icon(Icons.Filled.LocationOn, null, tint = PdaColors.primary, modifier = Modifier.size(14.dp))
        Spacer(Modifier.width(5.dp))
        Text(
            text,
            fontSize = 11.sp,
            fontWeight = FontWeight.SemiBold,
            color = PdaColors.primary,
            modifier = Modifier.weight(1f),
        )
        Box(Modifier.size(18.dp).clickable { onClear() }, contentAlignment = Alignment.Center) {
            Icon(Icons.Filled.Close, null, tint = PdaColors.primary, modifier = Modifier.size(14.dp))
        }
    }
}

@Composable
fun MetaItem(icon: androidx.compose.ui.graphics.vector.ImageVector, text: String) {
    Row(verticalAlignment = Alignment.CenterVertically) {
        Icon(icon, null, tint = PdaColors.muted, modifier = Modifier.size(12.dp))
        Spacer(Modifier.width(3.dp))
        Text(text, fontSize = 10.sp, color = PdaColors.muted, maxLines = 1)
    }
}
