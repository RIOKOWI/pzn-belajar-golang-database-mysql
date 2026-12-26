-- Active: 1794043272301@@127.0.0.1@3306@go_mysql
use go_mysql

-- buat tabel customer 
CREATE TABLE customer (
    id VARCHAR(100) NOT NULL,
    name VARCHAR(100) NOT NULL,
    PRIMARY KEY (id)
) ENGINE = InnoDB;