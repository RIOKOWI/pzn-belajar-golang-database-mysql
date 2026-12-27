-- Active: 1794043272301@@127.0.0.1@3306@go_mysql
use go_mysql

-- buat tabel customer 
CREATE TABLE customer (
    id VARCHAR(100) NOT NULL,
    name VARCHAR(100) NOT NULL,
    PRIMARY KEY (id)
) ENGINE = InnoDB;

-- hapus semua data di tabel
DELETE from customer

select * FROM customer;

-- tambah kolum baru
ALTER Table customer
    add column email VARCHAR(100),
    add column balance INTEGER DEFAULT 0,
    add column rating DOUBLE DEFAULT 0.0,
    add column created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    add column birth_date DATE,
    add column married BOOLEAN DEFAULT false;


-- lihat semua kolom dan tipe data
desc customer;

-- nambahin data
insert into customer(id, name, email, balance, rating, birth_date, married)
VALUES(
    '1',
    'rio',
    'rio@gauu.com',
    100000000,
    4.9,
    '2004-11-23'
),
(
    '2',
    'achyar',
    'bob@gauu.com',
    1000000000,
    4,
    '2000-11-11'
);

insert into customer(id, name, email, balance, rating, birth_date, married)
VALUES(
    '3',
    'mo',
    NULL,
    1000,
    5.0,
    '2002-11-23',
    true
);


-- membuat tabel user
create table user(
    username VARCHAR(100),
    password VARCHAR(100),
    PRIMARY KEY(username)
) ENGINE = InnoDB;

select * from user

INSERT INTO user (username, password)
VALUES("admin", "admin")



-- buat tabel comment
create Table comments(
    id int NOT null AUTO_INCREMENT,
    email VARCHAR(100) not NULL,
    comment TEXT,
    PRIMARY KEY(id)

) engine = innodb;

desc comments


