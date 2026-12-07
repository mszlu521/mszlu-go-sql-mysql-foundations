INSERT INTO customers (customer_id, display_name, email) VALUES
  (1, '林同学', 'lin@example.test'),
  (2, '陈同学', 'chen@example.test'),
  (3, '赵同学', 'zhao@example.test'),
  (4, '周同学', 'zhou@example.test');

INSERT INTO tickets (ticket_id, customer_id, title, status, created_at, resolved_at) VALUES
  (101, 1, 'SQL课程尚未开通', 'done', '2026-12-07 09:30:00', '2026-12-07 11:00:00'),
  (102, 2, '补开发票', 'doing', '2026-12-07 10:00:00', NULL),
  (103, 1, 'Go资料无法下载', 'doing', '2026-12-07 10:00:00', NULL),
  (104, 1, 'O''Reilly; DELETE FROM tickets; -- 课程无法访问', 'new', '2026-12-07 10:00:00', NULL),
  (105, 1, '需要100%发票', 'new', '2026-12-07 10:00:00', NULL),
  (106, 1, 'file_name无法下载', 'new', '2026-12-07 10:00:00', NULL);

INSERT INTO course_orders (order_id, order_no, customer_id, status, placed_at) VALUES
  (1001, 'O1001', 1, 'paid', '2026-12-07 09:00:00'),
  (1002, 'O1002', 2, 'unpaid', '2026-12-07 09:00:00'),
  (1003, 'O1003', 1, 'paid', '2026-12-07 11:00:00'),
  (1004, 'O1004', 3, 'unpaid', '2026-12-07 11:10:00');

INSERT INTO order_items (order_id, line_no, course_title, unit_price, quantity) VALUES
  (1001, 1, 'Go入门', 99.00, 1),
  (1001, 2, 'SQL入门', 59.00, 2),
  (1001, 3, '数量已修正', 40.00, 1),
  (1002, 1, 'Go入门', 99.00, 1),
  (1002, 2, '补充资料', 20.00, 1),
  (1004, 1, 'HTTP接口练习', 29.00, 1);
