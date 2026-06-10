SET NAMES utf8mb4;

-- outbound id 2: simulate two-step material return history
UPDATE material_outbounds
SET production_order_no = 'PN260520001',
    receiver_name = 'ZFL',
    receiver_department = 'PROD',
    outbound_by = 'WH-A',
    outbound_date = '2026-05-19 09:00:00',
    return_qty = 300,
    line_side_qty = 50,
    return_by = 'ZFL',
    return_date = '2026-06-09 10:30:00',
    remark = 'test data: two-step material return history',
    updated_at = NOW(3)
WHERE id = 2;

-- outbound id 1: keep as a comparison row with no return history
UPDATE material_outbounds
SET production_order_no = 'PN20260530002',
    receiver_name = 'ZFL',
    receiver_department = 'PROD',
    outbound_by = 'WH-B',
    outbound_date = '2026-05-30 15:00:00',
    return_qty = 0,
    line_side_qty = 0,
    return_by = '',
    return_date = NULL,
    remark = 'test data: comparison row without return',
    updated_at = NOW(3)
WHERE id = 1;

DELETE FROM material_return_records
WHERE outbound_id = 2;

INSERT INTO material_return_records (
    outbound_id,
    task_id,
    return_qty,
    line_side_qty,
    returned_total_after,
    line_side_balance_after,
    returnable_qty_after,
    return_by,
    return_date,
    remark,
    created_at,
    updated_at
) VALUES
(
    2,
    NULL,
    100,
    200,
    100,
    200,
    450,
    'ZFL',
    '2026-06-08 15:20:00',
    'step 1: return 100, line-side 200',
    '2026-06-08 15:20:00',
    '2026-06-08 15:20:00'
),
(
    2,
    NULL,
    200,
    50,
    300,
    50,
    250,
    'ZFL',
    '2026-06-09 10:30:00',
    'step 2: return 200, add line-side 50',
    '2026-06-09 10:30:00',
    '2026-06-09 10:30:00'
);
