package com.fcl.warehouse.data

/** Kumpulan operasi baca tabel yang dipakai Mode PDA. */
class Repo(val api: ApiClient) {

    suspend fun loadKaryawan(): List<Karyawan> =
        api.query("karyawan", order = "nama.asc", limit = 5000).objects().map { it.toKaryawan() }

    suspend fun loadAbsen(): List<Absen> =
        api.query("absensikaryawan", order = "tanggal.desc,jam.desc", limit = 30000)
            .objects().map { it.toAbsen() }

    suspend fun loadShiftSettings(): List<ShiftSetting> =
        api.query("jadwalshift", limit = 1000).objects().map { it.toShiftSetting() }

    suspend fun loadRoster(): List<RosterRow> =
        api.query("jadwalroster", limit = 20000).objects().map { it.toRoster() }

    suspend fun loadAssets(): List<AssetRow> =
        api.query("assetwarehouse", order = "createdAt.desc", limit = 10000)
            .objects().map { it.toAssetRow() }

    suspend fun loadAssetTasks(): List<AssetTask> =
        api.query("assettask", order = "createdAt.desc", limit = 1000)
            .objects().map { it.toAssetTask() }

    suspend fun loadOpnameSessions(): List<OpnameSession> =
        api.query("assetopnamesession", order = "createdAt.desc", limit = 1000)
            .objects().map { it.toOpnameSession() }

    suspend fun loadOpnameLogs(): List<OpnameLog> =
        api.query("assetopnamelog", order = "scannedAt.desc", limit = 20000)
            .objects().map { it.toOpnameLog() }

    suspend fun loadStock(): List<StockRow> =
        api.query("stock", order = "sku.asc", limit = 20000).objects().map { it.toStockRow() }

    suspend fun loadStockOpname(): List<StockOpnameRow> =
        api.query("stockopname", order = "createdAt.desc", limit = 20000)
            .objects().map { it.toStockOpnameRow() }

    // ── Petty Cash ──────────────────────────────────────────────────────────
    suspend fun loadPcPeriods(): List<PcPeriod> =
        api.query("pettycashperiod", order = "createdAt.desc", limit = 500)
            .objects().map { it.toPcPeriod() }

    suspend fun loadPcTrx(): List<PcTrx> =
        api.query("pettycash", order = "tanggal.asc,createdAt.asc", limit = 5000)
            .objects().map { it.toPcTrx() }

    suspend fun loadPcKategori(): List<PcKategori> =
        api.query("pettycashkategori", order = "urutan.asc", limit = 500)
            .objects().map { it.toPcKategori() }
}
