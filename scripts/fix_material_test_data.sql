SET NAMES utf8mb4;

INSERT INTO suppliers (supplier_code, supplier_name, remark, is_enabled, created_at, updated_at)
SELECT 'SUP-STEEL', '上海钢材供应', '', 1, NOW(3), NOW(3)
WHERE NOT EXISTS (
    SELECT 1 FROM suppliers WHERE supplier_code = 'SUP-STEEL'
);

UPDATE suppliers
SET supplier_name = '苏州铜材供应',
    is_enabled = 1,
    updated_at = NOW(3)
WHERE supplier_code = 'SUP-COPPER';

UPDATE suppliers
SET supplier_name = '宁波紧固件',
    is_enabled = 1,
    updated_at = NOW(3)
WHERE supplier_code = 'SUP-FAST';

UPDATE materials
SET supplier_id = (SELECT id FROM suppliers WHERE supplier_code = 'SUP-STEEL' LIMIT 1),
    supplier_name = '上海钢材供应',
    product_type = '门板',
    material_name = '冷轧钢板',
    remark = '联调测试数据A',
    updated_at = NOW(3)
WHERE material_code = 'MAT-AL-0329160346';

UPDATE materials
SET supplier_id = (SELECT id FROM suppliers WHERE supplier_code = 'SUP-COPPER' LIMIT 1),
    supplier_name = '苏州铜材供应',
    product_type = '线束',
    material_name = '紫铜端子',
    remark = '联调测试数据B',
    updated_at = NOW(3)
WHERE material_code = 'MAT-CU-0329160346';

UPDATE materials
SET supplier_id = (SELECT id FROM suppliers WHERE supplier_code = 'SUP-FAST' LIMIT 1),
    supplier_name = '宁波紧固件',
    product_type = '机柜',
    material_name = '不锈钢螺丝',
    remark = '联调测试数据C',
    updated_at = NOW(3)
WHERE material_code = 'MAT-SS-0329160346';

UPDATE material_inbounds
SET supplier_id = (SELECT id FROM suppliers WHERE supplier_code = 'SUP-STEEL' LIMIT 1),
    supplier_name = '上海钢材供应',
    product_type = '门板',
    material_name = '冷轧钢板',
    inbound_by = '测试入库员',
    remark = CASE inbound_no
        WHEN 'RK0329160346-01' THEN '联调测试数据A1'
        WHEN 'RK0329160346-02' THEN '联调测试数据A2'
        ELSE remark
    END,
    updated_at = NOW(3)
WHERE material_code = 'MAT-AL-0329160346';

UPDATE material_inbounds
SET supplier_id = (SELECT id FROM suppliers WHERE supplier_code = 'SUP-COPPER' LIMIT 1),
    supplier_name = '苏州铜材供应',
    product_type = '线束',
    material_name = '紫铜端子',
    inbound_by = '测试入库员',
    remark = '联调测试数据B',
    updated_at = NOW(3)
WHERE material_code = 'MAT-CU-0329160346';

UPDATE material_inbounds
SET supplier_id = (SELECT id FROM suppliers WHERE supplier_code = 'SUP-FAST' LIMIT 1),
    supplier_name = '宁波紧固件',
    product_type = '机柜',
    material_name = '不锈钢螺丝',
    inbound_by = '测试入库员',
    remark = '联调测试数据C',
    updated_at = NOW(3)
WHERE material_code = 'MAT-SS-0329160346';

UPDATE material_outbounds
SET product_type = '门板',
    material_name = '冷轧钢板',
    receiver_name = '张三',
    receiver_department = '生产一部',
    outbound_by = '仓管员A',
    remark = '测试领用A',
    return_by = '张三',
    updated_at = NOW(3)
WHERE material_code = 'MAT-AL-0329160346';

UPDATE material_outbounds
SET product_type = '机柜',
    material_name = '不锈钢螺丝',
    receiver_name = '李四',
    receiver_department = '装配部',
    outbound_by = '仓管员B',
    remark = '测试领用C',
    updated_at = NOW(3)
WHERE material_code = 'MAT-SS-0329160346';
