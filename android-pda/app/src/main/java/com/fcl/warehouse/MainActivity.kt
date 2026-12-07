package com.fcl.warehouse

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import com.fcl.warehouse.ui.AppRoot
import com.fcl.warehouse.ui.theme.FclTheme

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContent {
            FclTheme {
                AppRoot()
            }
        }
    }
}
