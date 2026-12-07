package com.fcl.warehouse

import android.app.Application
import android.content.Context
import com.fcl.warehouse.data.ApiClient
import com.fcl.warehouse.data.Repo
import com.fcl.warehouse.data.SessionStore

class AppContainer(context: Context) {
    val context: Context = context.applicationContext
    val store = SessionStore(context)
    val api = ApiClient(store, context)
    val repo = Repo(api)
}

object App {
    lateinit var container: AppContainer
        private set

    fun init(context: Context) {
        if (!::container.isInitialized) {
            container = AppContainer(context.applicationContext)
        }
    }
}

class FclApp : Application() {
    override fun onCreate() {
        super.onCreate()
        App.init(this)
    }
}
