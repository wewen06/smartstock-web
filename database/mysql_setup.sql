-- Jalankan sekali sebagai root:  mysql -u root -p < database/mysql_setup.sql
-- Sesuaikan nama user/password dengan isi .env (DB_USER / DB_PASSWORD / DB_NAME).

CREATE DATABASE IF NOT EXISTS smartstock
  CHARACTER SET utf8mb4;

CREATE USER IF NOT EXISTS 'smartstock'@'localhost' IDENTIFIED BY 'smartstock123';
GRANT ALL PRIVILEGES ON smartstock.* TO 'smartstock'@'localhost';
FLUSH PRIVILEGES;
