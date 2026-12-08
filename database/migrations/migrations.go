package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_07_000000_create_products_table", Run: createProductsTable},
	{Name: "2026_12_08_000000_create_product_barcodes_table", Run: createProductBarcodesTable},
	{Name: "2026_12_08_000001_add_soft_deletes_to_products_table", Run: addSoftDeletesToProductsTable},
	{Name: "2026_12_08_000002_create_locations_table", Run: createLocationsTable},
	{Name: "2026_12_08_000003_create_inventory_balances_table", Run: createInventoryBalancesTable},
	{Name: "2026_12_08_000004_create_stock_movements_table", Run: createStockMovementsTable},
	{Name: "2026_12_08_000005_create_suppliers_table", Run: createSuppliersTable},
	{Name: "2026_12_08_000006_create_inbound_receipts_table", Run: createInboundReceiptsTable},
	{Name: "2026_12_08_000007_create_inbound_items_table", Run: createInboundItemsTable},
	{Name: "2026_12_08_000008_create_inbound_scans_table", Run: createInboundScansTable},
	{Name: "2026_12_08_000009_create_outbound_orders_table", Run: createOutboundOrdersTable},
	{Name: "2026_12_08_000010_create_outbound_items_table", Run: createOutboundItemsTable},
	{Name: "2026_12_08_000011_create_outbound_scans_table", Run: createOutboundScansTable},
	{Name: "2026_12_08_000012_create_couriers_table", Run: createCouriersTable},
	{Name: "2026_12_08_000013_create_shipments_table", Run: createShipmentsTable},
	{Name: "2026_12_08_000014_add_role_and_active_to_users_table", Run: addRoleAndActiveToUsersTable},
	{Name: "2026_12_08_000015_add_audit_user_columns", Run: addAuditUserColumns},
	{Name: "2026_12_08_000016_create_blocked_ips_table", Run: createBlockedIPsTable},
	{Name: "2026_12_08_000017_create_security_events_table", Run: createSecurityEventsTable},
	{Name: "2026_12_08_000018_create_error_logs_table", Run: createErrorLogsTable},
	{Name: "2026_12_08_000019_add_image_columns", Run: addImageColumns},
}
