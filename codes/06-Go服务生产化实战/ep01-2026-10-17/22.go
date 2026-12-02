// tenantlint:allow-cross-tenant 运营月度盘点，需要全量口径，只聚合不返回明细
sc, err := store.AllTenants("月度运营盘点：全租户单量聚合，只输出计数")
