CREATE DATABASE IF NOT EXISTS kharkiv_monuments_pr3
    CHARACTER SET utf8mb4
    COLLATE utf8mb4_unicode_ci;

USE kharkiv_monuments_pr3;

CREATE TABLE districts (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT NULL
) ENGINE=InnoDB;

CREATE TABLE styles (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT NULL
) ENGINE=InnoDB;

CREATE TABLE architects (
    id INT AUTO_INCREMENT PRIMARY KEY,
    full_name VARCHAR(150) NOT NULL,
    birth_year SMALLINT UNSIGNED NULL,
    biography TEXT NULL
) ENGINE=InnoDB;

CREATE TABLE monuments (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(150) NOT NULL,
    address VARCHAR(200) NOT NULL,
    built_year SMALLINT UNSIGNED NULL,
    description TEXT NULL,
    district_id INT NOT NULL,
    style_id INT NOT NULL,
    architect_id INT NOT NULL,
    CONSTRAINT fk_monuments_district
        FOREIGN KEY (district_id) REFERENCES districts(id),
    CONSTRAINT fk_monuments_style
        FOREIGN KEY (style_id) REFERENCES styles(id),
    CONSTRAINT fk_monuments_architect
        FOREIGN KEY (architect_id) REFERENCES architects(id)
) ENGINE=InnoDB;

CREATE TABLE visits (
    id INT AUTO_INCREMENT PRIMARY KEY,
    monument_id INT NOT NULL,
    visit_date DATE NOT NULL,
    notes TEXT NULL,
    CONSTRAINT fk_visits_monument
        FOREIGN KEY (monument_id) REFERENCES monuments(id)
) ENGINE=InnoDB;
