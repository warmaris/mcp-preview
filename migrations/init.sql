create table orders (
    id bigint not null auto_increment primary key,
    customer_id bigint not null,
    status varchar(255) not null,
    created_at timestamp not null,
    estimated_delivery_date timestamp
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

insert into orders (customer_id, status, created_at, estimated_delivery_date) values (1, 'DELIVERED', '2019-04-01 00:00:00', '2019-04-03 12:00:00');
insert into orders (customer_id, status, created_at, estimated_delivery_date) values (1, 'AWAITING_PICK_UP', '2019-04-02 00:00:00', '2019-04-05 12:00:00');
insert into orders (customer_id, status, created_at, estimated_delivery_date) values (1, 'SHIPPING', '2019-04-03 00:00:00', '2019-04-06 12:00:00');
insert into orders (customer_id, status, created_at, estimated_delivery_date) values (1, 'PACKING', '2019-04-04 00:00:00', '2019-04-07 12:00:00');
