INSERT INTO boards (id, title) VALUES ('board-1', 'Tablero Principal');

INSERT INTO columns (id, board_id, title, wip_limit, position) VALUES
('col-1', 'board-1', 'Backlog', 3, 0),
('col-2', 'board-1', 'En progreso', 2, 1),
('col-3', 'board-1', 'En revisión', 2, 2),
('col-4', 'board-1', 'Hecho', 0, 3);
