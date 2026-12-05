START TRANSACTION;

DELETE FROM cards;
DELETE FROM columns WHERE board_id = 'board-1';

INSERT INTO columns (id, board_id, title, wip_limit, position)
VALUES
    ('col-1', 'board-1', 'Planeación', 0, 1),
    ('col-2', 'board-1', 'Cotización', 0, 2),
    ('col-3', 'board-1', 'Confirmación', 0, 3),
    ('col-4', 'board-1', 'Producción', 0, 4),
    ('col-5', 'board-1', 'Terminación', 0, 5);

COMMIT;
