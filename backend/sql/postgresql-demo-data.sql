BEGIN;

SET LOCAL search_path = public, pg_catalog;

-- One-time cleanup of related tables and reset of auto-increment (including FK dependencies)
TRUNCATE TABLE public.sys_org_units,
               public.sys_positions,
               public.sys_tasks,
               public.sys_login_policies,
               public.sys_dict_types,
               public.sys_dict_entries,
               public.internal_message_categories,
               public.inv_warehouses,
               public.inv_stock_locations,
               public.inv_stock_quants,
               public.inv_stock_pickings,
               public.inv_stock_moves,
               public.inv_stock_move_lines,
               public.prd_products,
               public.wms_purchases,
               public.wms_purchase_lines,
               public.apr_approval_requests
RESTART IDENTITY CASCADE;

-- ----------------------------
-- Insert sys_tenants (tenants)
-- ----------------------------
INSERT INTO public.sys_tenants(id, name, code, type, audit_status, status, admin_user_id, created_at)
VALUES (1, 'Test Tenant', 'super', 'PAID', 'APPROVED', 'ON', 2, now())
;
SELECT setval('sys_tenants_id_seq', (SELECT MAX(id) FROM sys_tenants));

-- ----------------------------
-- Insert sys_users (tenant administrator user)
-- ----------------------------
INSERT INTO public.sys_users (id, tenant_id, username, nickname, realname, email, gender, created_at)
VALUES
    -- 2. Tenant Administrator (TENANT_ADMIN)
    (2, 1, 'tenant_admin', 'Tenant Management', 'Admin Zhang', 'tenant@company.com', 'MALE', now())
;
SELECT setval('sys_users_id_seq', (SELECT MAX(id) FROM sys_users));

-- ----------------------------
-- Insert sys_user_credentials (password is admin; hash matches original admin for testing)
-- ----------------------------
INSERT INTO public.sys_user_credentials (tenant_id, user_id, identity_type, identifier, credential_type, credential, status,
                                         is_primary, created_at)
VALUES
    -- Tenant administrator (users.id=2, tenant_id=1)
    (1, 2, 'USERNAME', 'tenant_admin', 'PASSWORD_HASH', '$2a$10$yajZDX20Y40FkG0Bu4N19eXNqRizez/S9fK63.JxGkfLq.RoNKR/a', 'ENABLED', true, now()),
    (1, 2, 'EMAIL', 'tenant@company.com', 'PASSWORD_HASH', '$2a$10$yajZDX20Y40FkG0Bu4N19eXNqRizez/S9fK63.JxGkfLq.RoNKR/a', 'ENABLED', false, now())
;
SELECT setval('sys_user_credentials_id_seq', (SELECT MAX(id) FROM sys_user_credentials));

-- ----------------------------
-- Insert tenant administrator role (cloned from template to tenant, aligned with CreateTenantWithAdminUser flow)
--
-- Template role (code='template:tenant:manager', tenant_id=0) is created by system initialization at startup.
-- ent privacy tenant filtering requires permission records to carry the tenant dimension: the tenant admin must hold the cloned
-- tenant role (tenant_id=1) and its permission records; binding the template role directly would fail
-- to find any permission codes (empty accessCodes -> all frontend routes filtered -> no menus).
-- Roles and permissions are referenced by code, independent of auto-increment IDs from system initialization.
-- ----------------------------
INSERT INTO public.sys_roles (tenant_id, name, code, type, is_protected, sort_order, status, description, created_at)
SELECT 1, 'Tenant Administrator', 'tenant:manager', 'TENANT', true, 2, 'ON',
       'Tenant administrator role with access to all features within the tenant', now()
WHERE NOT EXISTS (SELECT 1 FROM public.sys_roles WHERE tenant_id = 1 AND code = 'tenant:manager');
SELECT setval('sys_roles_id_seq', (SELECT MAX(id) FROM sys_roles));

INSERT INTO public.sys_role_metadata (tenant_id, role_id, is_template, template_version, sync_policy, scope, custom_overrides, created_at)
SELECT 1, r.id, false, 1, 'AUTO', 'TENANT', '{}'::jsonb, now()
FROM public.sys_roles r
WHERE r.tenant_id = 1 AND r.code = 'tenant:manager'
  AND NOT EXISTS (SELECT 1 FROM public.sys_role_metadata m WHERE m.role_id = r.id);
SELECT setval('sys_role_metadata_id_seq', (SELECT MAX(id) FROM sys_role_metadata));

INSERT INTO public.sys_role_permissions (tenant_id, role_id, permission_id, effect, priority, status, created_at)
SELECT 1, r.id, p.id, 'ALLOW', 0, 'ON', now()
FROM public.sys_roles r
JOIN public.sys_permissions p ON p.code IN ('sys:access_backend', 'sys:tenant_manager')
WHERE r.tenant_id = 1 AND r.code = 'tenant:manager'
  AND NOT EXISTS (
      SELECT 1 FROM public.sys_role_permissions rp
      WHERE rp.role_id = r.id AND rp.permission_id = p.id
  );
SELECT setval('sys_role_permissions_id_seq', (SELECT MAX(id) FROM sys_role_permissions));

INSERT INTO public.sys_user_roles (tenant_id, user_id, role_id, is_primary, status, assigned_at, created_at)
SELECT 1, 2, r.id, true, 'ACTIVE', now(), now()
FROM public.sys_roles r
WHERE r.tenant_id = 1 AND r.code = 'tenant:manager'
  AND NOT EXISTS (
      SELECT 1 FROM public.sys_user_roles ur
      WHERE ur.user_id = 2 AND ur.role_id = r.id
  );
SELECT setval('sys_user_roles_id_seq', (SELECT MAX(id) FROM sys_user_roles));

-- ----------------------------
-- Insert sys_org_units (organization units)
-- ----------------------------
INSERT INTO public.sys_org_units (id, tenant_id, parent_id, type, name, code, description, path, sort_order, leader_id, status, created_at)
VALUES
    (1, 1, NULL, 'COMPANY', 'XX Group HQ', 'HEADQUARTERS', 'Core group management body overseeing strategy, business control and resource allocation', '/1', 1, 1, 'ON', now()),
    (2, 1, 1, 'DIVISION', 'Technical Department', 'TECH', 'Group-wide tech architecture planning, R&D management, system operations and innovation', '/1/2', 2, 5, 'ON', now()),
    (3, 1, 1, 'DIVISION', 'Finance Department', 'FIN', 'Group financial accounting, treasury, tax planning, budgeting and financial risk control', '/1/3', 3, 8, 'ON', now()),
    (4, 1, 1, 'DIVISION', 'HR Department', 'HR', 'HR planning, recruitment, compensation, employee training and organizational development', '/1/4', 4, 9, 'ON', now()),
    (5, 1, 2, 'DEPARTMENT', 'R&D Department 1', 'DEV-1', 'New energy product R&D, technology iteration and core module development', '/1/2/5', 1, 6, 'ON', now()),
    (6, 1, 1, 'REGION', 'North China Region', 'NORTH', 'North China market operations, customer maintenance, sales management and local service delivery', '/1/6', 3, 12, 'ON', now()),
    (7, 1, 1, 'SUBSIDIARY', 'Guangzhou Branch', 'GZ', 'South China (Guangzhou and surrounding) business development, customer service and local operations', '/1/7', 5, 2, 'ON', now()),
    (8, 1, 1, 'SUBSIDIARY', 'Shenzhen Subsidiary', 'SZ', 'Shenzhen market development, tech innovation and high-end client relations', '/1/8', 6, 4, 'ON', now()),
    (9, 1, 1, 'DIVISION', 'Warehouse Operations', 'WMS-OPS', 'Warehouse operations: receiving, putaway, inventory, counting and outbound coordination', '/1/9', 7, 16, 'ON', now()),
    (10, 1, 9, 'DEPARTMENT', 'In-house Operations', 'WMS-INHOUSE', 'In-house operations: putaway, transfers, counting and inventory maintenance', '/1/9/10', 1, 17, 'ON', now()),
    (11, 1, 10, 'TEAM', 'Inventory Counting Team', 'WMS-COUNT-1', 'Cycle counting and stock verification, discrepancy review and adjustments', '/1/9/10/11', 1, 18, 'ON', now()),
    (12, 1, 5, 'PROJECT', 'New Energy Project Team', 'NEO-PROJ', 'New energy project R&D, delivery, operations and commercialization', '/1/2/5/12', 1, 6, 'ON', now()),
    (13, 1, 1, 'COMMITTEE', 'Audit Committee', 'AUDIT', 'Independent group internal audit, risk checks, compliance oversight and issue remediation', '/1/13', 8, 12, 'ON', now()),
    (14, 1, 1, 'DEPARTMENT', 'Customer Service', 'CS', 'Group-wide customer inquiries, complaints, after-sales service and satisfaction improvement', '/1/14', 9, 11, 'ON', now()),
    (15, 1, 14, 'TEAM', 'Customer Service Team 1', 'CS-1', 'South China customer service, after-sales issue handling and client relations', '/1/14/15', 1, 20, 'ON', now())
;
SELECT setval('sys_org_units_id_seq', (SELECT MAX(id) FROM sys_org_units));

-- ----------------------------
-- Insert sys_positions (positions)
-- ----------------------------
INSERT INTO public.sys_positions (id, tenant_id, type, name, code, org_unit_id, reports_to_position_id, description, job_family, job_grade, level, headcount, is_key_position, status, sort_order, created_at)
VALUES
    (1, 1, 'LEADER', 'Technical Director', 'TECH-DIRECTOR-001', 2, NULL, 'Overall tech strategy, team management and core technology decisions', 'TECH', 1, 1, 1, true, 'ON', 1, now()),
    (2, 1, 'MANAGER', 'Technical Department Manager', 'TECH-MANAGER-001', 2, 1, 'Daily tech department management, project scheduling and team collaboration', 'TECH', 2, 2, 1, true, 'ON', 2, now()),
    (3, 1, 'MANAGER', 'Frontend Lead', 'TECH-FE-LEADER-001', 2, 2, 'Frontend team dev management, technical solution review and requirement delivery', 'TECH', 3, 3, 3, false, 'ON', 3, now()),
    (4, 1, 'MANAGER', 'Backend Lead', 'TECH-BE-LEADER-001', 2, 2, 'Backend service architecture, database optimization and API development', 'TECH', 4, 3, 3, false, 'ON', 4, now()),
    (5, 1, 'REGULAR', 'Frontend Developer', 'TECH-FE-DEV-001', 2, 3, 'Web/mobile frontend development, interaction implementation and compatibility', 'TECH', 5, 4, 5, false, 'ON', 5, now()),
    (6, 1, 'REGULAR', 'Backend Developer', 'TECH-BE-DEV-001', 2, 4, 'Backend API development, business logic and system stability', 'TECH', 6, 4, 5, false, 'ON', 6, now()),
    (7, 1, 'REGULAR', 'Test Engineer', 'TECH-TEST-001', 2, 2, 'Functional testing, performance testing and automation script development', 'TECH', 3, 4, 3, false, 'ON', 7, now()),
    (8, 1, 'LEADER', 'HR Director', 'HR-DIRECTOR-001', 2, NULL, 'HR strategy, organizational design and talent pipeline development', 'HR', 1, 1, 1, true, 'ON', 1, now()),
    (9, 1, 'MANAGER', 'Recruitment Lead', 'HR-RECRUIT-LEADER-001', 2, 8, 'Recruitment needs coordination, resume screening and interview scheduling', 'HR', 2, 2, 1, false, 'ON', 2, now()),
    (10, 1, 'REGULAR', 'Compensation Specialist', 'HR-C&P-001', 2, 8, 'Payroll, performance appraisal and social insurance/housing fund management', 'HR', 3, 2, 1, false, 'ON', 3, now()),
    (11, 1, 'REGULAR', 'HRBP', 'HR-BP-001', 2, 8, 'HR support for business units (onboarding/offboarding, employee relations, etc.)', 'HR', 4, 2, 1, false, 'ON', 4, now()),
    (12, 1, 'LEADER', 'Warehouse Director', 'WH-DIRECTOR-001', 2, NULL, 'Warehouse strategy, capacity planning and operational risk control', 'WH', 1, 1, 1, true, 'ON', 1, now()),
    (13, 1, 'MANAGER', 'Warehouse Supervisor', 'WH-SUPERVISOR-001', 2, 12, 'Daily warehouse task scheduling, site management and KPI delivery', 'WH', 2, 2, 1, false, 'ON', 2, now()),
    (14, 1, 'REGULAR', 'Receiving Lead', 'WH-RECV-LEADER-001', 2, 13, 'Inbound appointment, unloading/receiving and QC coordination', 'WH', 3, 3, 1, false, 'ON', 3, now()),
    (15, 1, 'REGULAR', 'Inventory Clerk', 'WH-STOCK-CLERK-001', 2, 13, 'Stock verification, batch expiry management and discrepancy handling', 'WH', 4, 3, 1, false, 'ON', 4, now()),
    (16, 1, 'LEADER', 'Marketing Director', 'MKT-DIRECTOR-001', 4, NULL, 'Marketing strategy, brand building and campaign planning', 'MKT', 1, 1, 1, true, 'ON', 1, now()),
    (17, 1, 'MANAGER', 'New Media Lead', 'MKT-NEWS-LEADER-001', 4, 16, 'New media content operations and user growth', 'MKT', 2, 2, 1, false, 'ON', 2, now()),
    (18, 1, 'REGULAR', 'Event Planning Specialist', 'MKT-EVENT-001', 4, 16, 'Offline event planning, execution and review', 'MKT', 3, 3, 1, false, 'ON', 3, now()),
    (19, 1, 'REGULAR', 'Market Research Specialist', 'MKT-RESEARCH-001', 4, 16, 'Industry research, competitor analysis and market trend reporting', 'MKT', 4, 3, 1, false, 'ON', 4, now()),
    (20, 1, 'REGULAR', 'Administrative Assistant', 'ADMIN-ASSIST-001', 2, 8, 'Office supplies procurement, meeting arrangements and admin work (merged into HRBP)', 'ADMIN', 5, 5, 1, false, 'OFF', 5, now())
;
SELECT setval('sys_positions_id_seq', (SELECT COALESCE(MAX(id), 1) FROM sys_positions));

-- ----------------------------
-- Insert sys_tasks (scheduled tasks)
-- ----------------------------
INSERT INTO public.sys_tasks(type, type_name, task_payload, cron_spec, enable, created_at)
VALUES
    ('PERIODIC', 'backup', '{ "name": "test"}', '0 * * * *', true, now())
;
SELECT setval('sys_tasks_id_seq', (SELECT MAX(id) FROM sys_tasks));

-- ----------------------------
-- Insert sys_login_policies (login policies)
-- ----------------------------
INSERT INTO public.sys_login_policies(id, target_id, type, method, value, reason, created_at)
VALUES
    (1, 1, 'BLACKLIST', 'IP', '127.0.0.1', 'No reason', now()),
    (2, 1, 'WHITELIST', 'MAC', '00:1B:44:11:3A:B7 ', 'No reason', now())
;
SELECT setval('sys_login_policies_id_seq', (SELECT MAX(id) FROM sys_login_policies));

-- ----------------------------
-- Insert sys_dict_types (dictionary types)
-- ----------------------------
INSERT INTO public.sys_dict_types (
    id, type_code, type_name, sort_order, is_enabled, created_at, updated_at
) VALUES
      (1, 'USER_STATUS', 'User Status', 10, true, now(), now()),
      (2, 'DEVICE_TYPE', 'Device Type', 20, true, now(), now()),
      (3, 'ORDER_STATUS', 'Order Status', 30, true, now(), now()),
      (4, 'GENDER', 'Gender', 40, true, now(), now()),
      (6, 'APPROVAL_BIZ_TYPE', 'Approval Business Type', 60, true, now(), now())
;
SELECT setval('sys_dict_types_id_seq', (SELECT MAX(id) FROM sys_dict_types));

-- ----------------------------
-- Insert sys_dict_entries (dictionary entries)
-- ----------------------------
INSERT INTO public.sys_dict_entries (
    id, type_id, entry_value, numeric_value, sort_order, is_enabled, created_at, updated_at, tenant_id
) VALUES
      -- User Status
      (1, 1, 'NORMAL', 1, 1, true, now(), now(), 0),
      (2, 1, 'FROZEN', 2, 2, true, now(), now(), 0),
      (3, 1, 'CANCELED', 3, 3, true, now(), now(), 0),
      -- Device Type
      (4, 2, 'TEMP_SENSOR', 101, 1, true, now(), now(), 0),
      (5, 2, 'CURRENT_METER', 102, 2, true, now(), now(), 0),
      (6, 2, 'GAS_DETECTOR', 103, 3, false, now(), now(), 0),
      -- Order Status
      (7, 3, 'PENDING', 1, 1, true, now(), now(), 0),
      (8, 3, 'PAID', 2, 2, true, now(), now(), 0),
      (9, 3, 'SHIPPED', 3, 3, true, now(), now(), 0),
      (10, 3, 'COMPLETED', 4, 4, true, now(), now(), 0),
      (11, 3, 'CANCELED', 5, 5, true, now(), now(), 0),
      -- Gender
      (12, 4, 'MALE', 1, 1, true, now(), now(), 0),
      (13, 4, 'FEMALE', 2, 2, true, now(), now(), 0),
      (14, 4, 'UNKNOWN', 0, 3, true, now(), now(), 0);
SELECT setval('sys_dict_entries_id_seq', (SELECT MAX(id) FROM sys_dict_entries));

-- ----------------------------
-- Insert sys_dict_entry_i18n (dictionary entry i18n)
-- ----------------------------
INSERT INTO public.sys_dict_entry_i18n (
    entry_id, language_code, entry_label, description, sort_order, tenant_id, created_at, updated_at
) VALUES
      -- User Status
      (1, 'en-US', 'Normal', 'User can log in and operate normally', 1, 0, now(), now()),
      (2, 'en-US', 'Frozen', 'Temporarily frozen due to violation; requires admin unfreeze', 2, 0, now(), now()),
      (3, 'en-US', 'Deactivated', 'Voluntarily deactivated; data retained but login disabled', 3, 0, now(), now()),
      -- Device Type
      (4, 'en-US', 'Temperature/Humidity Sensor', 'Supports temperature (-20~80 C) and humidity (0~100%RH) collection', 1, 0, now(), now()),
      (5, 'en-US', 'Current Meter', 'AC/DC current measurement, 0.5 accuracy class', 2, 0, now(), now()),
      (6, 'en-US', 'Gas Detector', 'Not yet supported; pending hardware adaptation (planned Q4 2025)', 3, 0, now(), now()),
      -- Order Status
      (7, 'en-US', 'Pending Payment', 'Unpaid after ordering; auto-cancelled on timeout', 1, 0, now(), now()),
      (8, 'en-US', 'Paid', 'Payment successful, awaiting shipment', 2, 0, now(), now()),
      (9, 'en-US', 'Shipped', 'Goods dispatched, in transit', 3, 0, now(), now()),
      (10, 'en-US', 'Completed', 'User confirmed receipt; order closed', 4, 0, now(), now()),
      (11, 'en-US', 'Cancelled', 'Order cancelled by user or system', 5, 0, now(), now()),
      -- Gender
      (12, 'en-US', 'Male', '', 1, 0, now(), now()),
      (13, 'en-US', 'Female', '', 2, 0, now(), now()),
      (14, 'en-US', 'Unknown', 'Default when user left it blank', 3, 0, now(), now()),
      -- Payment Method now()), now()), now()), now()),

      -- User Status
      (1, 'en-US', 'Normal', 'User can log in and operate normally', 1, 0, now(), now()),
      (2, 'en-US', 'Frozen', 'Temporarily frozen due to violation; requires admin to unfreeze', 2, 0, now(), now()),
      (3, 'en-US', 'Canceled', 'User voluntarily canceled; data retained but login disabled', 3, 0, now(), now()),

      -- Device Type
      (4, 'en-US', 'Temperature & Humidity Sensor', 'Supports temperature (-20~80°C) and humidity (0~100% RH) measurement', 1, 0, now(), now()),
      (5, 'en-US', 'Current Meter', 'Measures AC/DC current with 0.5-class accuracy', 2, 0, now(), now()),
      (6, 'en-US', 'Gas Detector', 'Not supported yet; hardware integration planned for Q4 2025', 3, 0, now(), now()),

      -- Order Status
      (7, 'en-US', 'Pending Payment', 'Order placed but not paid; auto-canceled if timeout', 1, 0, now(), now()),
      (8, 'en-US', 'Paid', 'Payment successful; awaiting shipment', 2, 0, now(), now()),
      (9, 'en-US', 'Shipped', 'Item has left warehouse; in transit', 3, 0, now(), now()),
      (10, 'en-US', 'Completed', 'User confirmed receipt; order closed', 4, 0, now(), now()),
      (11, 'en-US', 'Canceled', 'Order canceled by user or system', 5, 0, now(), now()),

      -- Gender
      (12, 'en-US', 'Male', '', 1, 0, now(), now()),
      (13, 'en-US', 'Female', '', 2, 0, now(), now()),
      (14, 'en-US', 'Unknown', 'Default value when user does not specify', 3, 0, now(), now())

      -- Payment Method now()), now()), now()), now()),

      -- Approval Business Type
;
SELECT setval('sys_dict_entry_i18n_id_seq', (SELECT MAX(id) FROM sys_dict_entry_i18n));

-- ----------------------------
-- Insert internal_message_categories (internal message categories)
-- ----------------------------
INSERT INTO public.internal_message_categories (id, code, name, remark, sort_order, is_enabled, created_at)
VALUES
    -- Order-related categories (main and subcategories shown at the same level)
    (1, 'order', 'Order Notifications', 'Notifications for payment, shipment, refunds and full order lifecycle', 1, true, NOW()),
    (101, 'order_paid', 'Payment Successful', 'Triggered when order payment completes', 2, true, NOW()),
    (102, 'order_unpaid', 'Payment Timeout', 'Reminder when order is not paid in time', 3, true, NOW()),
    (103, 'order_shipped', 'Shipped', 'Notifies user after merchant ships the order', 4, true, NOW()),
    (104, 'order_refunded', 'Refunded', 'Notification when the refund process completes', 5, true, NOW()),

    -- System-related categories
    (2, 'system', 'System Notifications', 'Platform-level notices: announcements, maintenance, version updates', 6, true, NOW()),
    (201, 'system_announcement', 'System Announcement', 'Platform rule updates and important notices', 7, true, NOW()),
    (202, 'system_maintenance', 'Maintenance Notice', 'Planned maintenance time reminder', 8, true, NOW()),
    (203, 'system_upgrade', 'Version Update', 'Client or feature upgrade notice', 9, true, NOW()),

    -- Activity-related categories
    (3, 'activity', 'Activity Notifications', 'Marketing event signup, start and end reminders', 10, true, NOW()),
    (301, 'activity_signup', 'Signup Successful', 'Confirmation after user signs up for an event', 11, true, NOW()),
    (302, 'activity_start', 'Event Started', 'Countdown reminder before an event starts', 12, true, NOW()),
    (303, 'activity_end', 'Event Ended', 'Event end and results announcement', 13, true, NOW()),

    -- User-related categories
    (4, 'user', 'User Notifications', 'Personal notices: account security, info changes, permission changes', 14, true, NOW()),
    (401, 'user_login_abnormal', 'Unusual Login', 'Security alert for login from an unrecognized device', 15, true, NOW()),
    (402, 'user_profile_updated', 'Profile Changed', 'Notice after phone/email and other info changes', 16, true, NOW()),
    (403, 'user_permission_changed', 'Permission Changed', 'Notice after account role or feature permission changes', 17, true, NOW())
;
SELECT setval('internal_message_categories_id_seq', (SELECT MAX(id) FROM internal_message_categories));


-- ============================================================
-- ERP demo data (warehouses/locations/stock/pickings/moves + purchases/payables/payments/approvals)
-- ============================================================
-- ----------------------------
-- inv_warehouses - warehouses (including receiving location soft reference)
-- ----------------------------
INSERT INTO inv_warehouses (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, remark, tenant_id, code, name, location, enable, receiving_location_id) VALUES
    (1, now(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'WH-BJ', 'Beijing Central Warehouse', 'Chaoyang District, Beijing', true, 1),
    (2, now(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'WH-SH', 'Shanghai Regional Warehouse', 'Pudong New Area, Shanghai', true, 2)
;
SELECT setval(pg_get_serial_sequence('public.inv_warehouses','id'), COALESCE((SELECT MAX(id) FROM inv_warehouses),1), true);
-- ----------------------------
-- inv_stock_locations - locations (INTERNAL inside warehouse / SUPPLIER|CUSTOMER tenant-level virtual locations)
-- Note: service-layer GetLocationID/GetSupplierLocationID/GetCustomerLocationID all use
-- Only() to fetch a single row (Odoo-style dual-track inventory boundary): one INTERNAL receiving location per warehouse
-- (created automatically with the warehouse); one SUPPLIER/CUSTOMER per tenant, no duplicates allowed.
-- ----------------------------
INSERT INTO inv_stock_locations (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, remark, tenant_id, name, parent_id, path, usage, warehouse_code) VALUES
    (1, now(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'Beijing Central Warehouse - Receiving Staging', NULL, '/1/', 'INTERNAL', 'WH-BJ'),
    (2, now(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'Shanghai Regional Warehouse - Receiving Staging', NULL, '/2/', 'INTERNAL', 'WH-SH'),
    (3, now(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'supplier location', NULL, '/3/', 'SUPPLIER', NULL),
    (4, now(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'customer location', NULL, '/4/', 'CUSTOMER', NULL),
    (5, now(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'inventory loss location', NULL, '/5/', 'INVENTORY_LOSS', NULL)
;
SELECT setval(pg_get_serial_sequence('public.inv_stock_locations','id'), COALESCE((SELECT MAX(id) FROM inv_stock_locations),1), true);
-- ----------------------------
-- inv_stock_quants - stock quantities (unique per location x product)
-- ----------------------------
INSERT INTO inv_stock_quants (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, remark, tenant_id, location_id, product_code, quantity) VALUES
    (1, now() - interval '9 days', NULL, NULL, NULL, NULL, NULL, NULL, 1, 1, 'SKU-A001', 1000),
    (2, now() - interval '30 days', NULL, NULL, NULL, NULL, NULL, NULL, 1, 2, 'SKU-A003', 50),
    (3, now() - interval '30 days', NULL, NULL, NULL, NULL, NULL, NULL, 1, 1, 'SKU-A002', 200)
;
SELECT setval(pg_get_serial_sequence('public.inv_stock_quants','id'), COALESCE((SELECT MAX(id) FROM inv_stock_quants),1), true);
-- ----------------------------
-- inv_stock_pickings - pickings (INCOMING receipt / INTERNAL transfer)
-- ----------------------------
INSERT INTO inv_stock_pickings (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, remark, tenant_id, picking_number, picking_type, source_location_id, destination_location_id, partner_code) VALUES
    (1, now() - interval '9 days', NULL, NULL, NULL, NULL, NULL, NULL, 1, 'PK-IN-2026-0001', 'INCOMING', 3, 1, 'SUP-001'),
    (2, now() - interval '6 days', NULL, NULL, NULL, NULL, NULL, NULL, 1, 'PK-TR-2026-0002', 'INTERNAL', 1, 2, NULL)
;
SELECT setval(pg_get_serial_sequence('public.inv_stock_pickings','id'), COALESCE((SELECT MAX(id) FROM inv_stock_pickings),1), true);
-- ----------------------------
-- inv_stock_moves - stock move plans (DONE/DRAFT and other states)
-- ----------------------------
INSERT INTO inv_stock_moves (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, remark, tenant_id, picking_id, product_code, source_location_id, destination_location_id, planned_quantity, state) VALUES
    (1, now() - interval '9 days', NULL, NULL, NULL, NULL, NULL, NULL, 1, 1, 'SKU-A001', 3, 1, 1000, 'DONE'),
    (2, now() - interval '6 days', NULL, NULL, NULL, NULL, NULL, NULL, 1, 2, 'SKU-A001', 1, 2, 1000, 'DRAFT')
;
SELECT setval(pg_get_serial_sequence('public.inv_stock_moves','id'), COALESCE((SELECT MAX(id) FROM inv_stock_moves),1), true);
-- ----------------------------
-- inv_stock_move_lines - stock move execution records (only for DONE moves)
-- ----------------------------
INSERT INTO inv_stock_move_lines (id, created_at, created_by, updated_by, deleted_by, remark, tenant_id, move_id, picking_id, product_code, source_location_id, destination_location_id, executed_quantity) VALUES
    (1, now() - interval '9 days', NULL, NULL, NULL, NULL, 1, 1, 1, 'SKU-A001', 3, 1, 1000)
;
SELECT setval(pg_get_serial_sequence('public.inv_stock_move_lines','id'), COALESCE((SELECT MAX(id) FROM inv_stock_move_lines),1), true);
-- ----------------------------
-- prd_products - products (SKU)
-- ----------------------------
INSERT INTO prd_products (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, remark, tenant_id, code, name, spec, unit, enable) VALUES
    (1, now(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'SKU-A001', 'M8 Stainless Steel Hex Socket Bolt', 'M8×30mm', 'pcs', true),
    (2, now(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'SKU-A002', 'SMD Resistor 10kΩ', '0805 1% tolerance', 'pcs', true),
    (3, now(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'SKU-A003', 'PVC Insulated Conduit', 'DN20', 'm', true)
;
SELECT setval(pg_get_serial_sequence('public.prd_products','id'), COALESCE((SELECT MAX(id) FROM prd_products),1), true);
-- ----------------------------
-- wms_purchases - purchase orders (ANNOUNCED, can be received)
-- ----------------------------
INSERT INTO wms_purchases (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, remark, tenant_id, purchase_number, warehouse_code, partner_code, status, expected_date) VALUES
    (1, now(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 'Purchase2026000001', 'WH-BJ', 'SUP-001', 'ANNOUNCED', now() + interval '1 day')
;
SELECT setval(pg_get_serial_sequence('public.wms_purchases','id'), COALESCE((SELECT MAX(id) FROM wms_purchases),1), true);
-- ----------------------------
-- wms_purchase_lines - purchase lines (expected/received/putaway + QC status)
-- ----------------------------
INSERT INTO wms_purchase_lines (id, created_at, updated_at, deleted_at, created_by, updated_by, deleted_by, remark, tenant_id, purchase_id, sku_code, expected_qty, received_qty, putaway_qty, qc_status, lot_name) VALUES
    (1, now(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 1, 'SKU-A001', 500, 0, 0, 'QC_PENDING', NULL),
    (2, now(), NULL, NULL, NULL, NULL, NULL, NULL, 1, 1, 'SKU-A002', 200, 0, 0, 'QC_PENDING', NULL)
;
SELECT setval(pg_get_serial_sequence('public.wms_purchase_lines','id'), COALESCE((SELECT MAX(id) FROM wms_purchase_lines),1), true);
SELECT setval(pg_get_serial_sequence('public.apr_approval_requests','id'), COALESCE((SELECT MAX(id) FROM apr_approval_requests),1), true);

COMMIT;
