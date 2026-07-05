-- Schema reconstruido para la base de datos "contabilidad"
-- Generado a partir de las consultas SQL encontradas en main.go, cuentas.go, clientes.go y proveedores.go

CREATE TABLE IF NOT EXISTS clientes (
    id        INT AUTO_INCREMENT PRIMARY KEY,
    nombre    VARCHAR(150) NOT NULL,
    nit       VARCHAR(20),
    direccion VARCHAR(255),
    telefono  VARCHAR(30),
    email     VARCHAR(150)
);

CREATE TABLE IF NOT EXISTS proveedores (
    id        INT AUTO_INCREMENT PRIMARY KEY,
    nombre    VARCHAR(150) NOT NULL,
    nit       VARCHAR(20),
    direccion VARCHAR(255),
    telefono  VARCHAR(30),
    email     VARCHAR(150)
);

CREATE TABLE IF NOT EXISTS cuentas (
    codigo      VARCHAR(20) PRIMARY KEY,
    descripcion VARCHAR(255) NOT NULL,
    tipo        CHAR(1) NOT NULL
);

-- Nota: "cliente" y "proveedor" usan 0 como valor "sin asignar" en el código Go,
-- por eso no se agregan FOREIGN KEY estrictas aqui (romperian los inserts con valor 0).
CREATE TABLE IF NOT EXISTS partidas (
    id          INT AUTO_INCREMENT PRIMARY KEY,
    cliente     INT DEFAULT 0,
    proveedor   INT DEFAULT 0,
    descripcion VARCHAR(255),
    documento   VARCHAR(100)
);

CREATE TABLE IF NOT EXISTS movimientos (
    id          INT AUTO_INCREMENT PRIMARY KEY,
    partida_id  INT NOT NULL,
    cuenta      VARCHAR(20) NOT NULL,
    descripcion VARCHAR(255),
    debe        DECIMAL(15,2) DEFAULT 0,
    haber       DECIMAL(15,2) DEFAULT 0,
    INDEX idx_partida_id (partida_id),
    INDEX idx_cuenta (cuenta)
);
