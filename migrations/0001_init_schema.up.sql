CREATE TABLE IF NOT EXISTS boards (
    id VARCHAR(36) PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS columns (
    id VARCHAR(36) PRIMARY KEY,
    board_id VARCHAR(36) NOT NULL,
    title VARCHAR(255) NOT NULL,
    wip_limit INT NOT NULL DEFAULT 0,
    position INT NOT NULL,
    FOREIGN KEY (board_id) REFERENCES boards(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS cards (
    id VARCHAR(36) PRIMARY KEY,
    column_id VARCHAR(36) NOT NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    priority VARCHAR(50),
    due_date TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (column_id) REFERENCES columns(id) ON DELETE CASCADE
);

INSERT IGNORE INTO boards (id, title)
VALUES ('board-1', 'Tablero Zelda Team');

INSERT IGNORE INTO columns (id, board_id, title, wip_limit, position)
VALUES
    ('col-1', 'board-1', 'Planeación', 0, 1),
    ('col-2', 'board-1', 'Cotización', 0, 2),
    ('col-3', 'board-1', 'Confirmación', 0, 3),
    ('col-4', 'board-1', 'Producción', 0, 4),
    ('col-5', 'board-1', 'Terminación', 0, 5);