CREATE TABLE customers (
  customer_id BIGINT UNSIGNED NOT NULL,
  display_name VARCHAR(80) NOT NULL,
  email VARCHAR(120) NOT NULL,
  PRIMARY KEY (customer_id),
  UNIQUE KEY uq_customer_email (email)
) ENGINE=InnoDB;

CREATE TABLE tickets (
  ticket_id BIGINT UNSIGNED NOT NULL,
  customer_id BIGINT UNSIGNED NOT NULL,
  title VARCHAR(120) NOT NULL,
  status VARCHAR(12) NOT NULL DEFAULT 'new',
  created_at DATETIME(6) NOT NULL,
  resolved_at DATETIME(6) NULL,
  PRIMARY KEY (ticket_id),
  CONSTRAINT fk_ticket_customer FOREIGN KEY (customer_id)
    REFERENCES customers (customer_id),
  CONSTRAINT chk_ticket_status CHECK (status IN ('new', 'doing', 'done')),
  CONSTRAINT chk_ticket_title CHECK (CHAR_LENGTH(TRIM(title)) > 0)
) ENGINE=InnoDB;

CREATE TABLE course_orders (
  order_id BIGINT UNSIGNED NOT NULL,
  order_no VARCHAR(32) NOT NULL,
  customer_id BIGINT UNSIGNED NOT NULL,
  status VARCHAR(12) NOT NULL DEFAULT 'unpaid',
  placed_at DATETIME(6) NOT NULL,
  PRIMARY KEY (order_id),
  UNIQUE KEY uq_order_no (order_no),
  CONSTRAINT fk_order_customer FOREIGN KEY (customer_id)
    REFERENCES customers (customer_id),
  CONSTRAINT chk_order_status CHECK (status IN ('unpaid', 'paid', 'cancelled'))
) ENGINE=InnoDB;

CREATE TABLE order_items (
  order_id BIGINT UNSIGNED NOT NULL,
  line_no INT UNSIGNED NOT NULL,
  course_title VARCHAR(120) NOT NULL,
  unit_price DECIMAL(10,2) NOT NULL,
  quantity INT UNSIGNED NOT NULL,
  PRIMARY KEY (order_id, line_no),
  CONSTRAINT fk_item_order FOREIGN KEY (order_id)
    REFERENCES course_orders (order_id),
  CONSTRAINT chk_item_price CHECK (unit_price >= 0),
  CONSTRAINT chk_item_quantity CHECK (quantity > 0)
) ENGINE=InnoDB;
