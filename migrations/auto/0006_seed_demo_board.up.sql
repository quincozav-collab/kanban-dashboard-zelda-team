UPDATE columns
SET wip_limit = 5
WHERE board_id = 'board-1'
  AND NOT EXISTS (
      SELECT 1
      FROM cards
      WHERE column_id IN ('col-1', 'col-2', 'col-3', 'col-4', 'col-5')
  );

INSERT INTO cards (
    id, column_id, title, description, priority, position,
    created_at, started_at, completed_at
)
SELECT
    demo.id, demo.column_id, demo.title, demo.description, demo.priority,
    demo.position, demo.created_at, demo.started_at, demo.completed_at
FROM (
    SELECT 'demo-seed-001' AS id, 'col-1' AS column_id,
        'Dimensionar capacidad mensual de cilindros GLP' AS title,
        'Cliente ficticio Envases Atlas: levantar meta mensual, turnos, diámetros y espesores de lámina, comparar escenarios de capacidad y definir el alcance preliminar de maquinaria.' AS description,
        'Alta' AS priority, 1 AS position, CURRENT_TIMESTAMP AS created_at,
        NULL AS started_at, NULL AS completed_at
    UNION ALL SELECT 'demo-seed-002', 'col-1',
        'Definir requisitos de corte y preparación de lámina',
        'Documentar formato de bobina, tolerancias, alimentación y espacio disponible, confirmar interfaces entre desenrollador, nivelador y cortadora antes de solicitar cotizaciones.',
        'Media', 2, CURRENT_TIMESTAMP, NULL, NULL
    UNION ALL SELECT 'demo-seed-003', 'col-1',
        'Diseñar layout de rolado y conformado',
        'Distribuir roladora, prensas, zonas de operador y manejo de material, revisar flujo, resguardos, mantenimiento y requerimientos eléctricos del sitio.',
        'Alta', 3, CURRENT_TIMESTAMP, NULL, NULL
    UNION ALL SELECT 'demo-seed-004', 'col-1',
        'Especificar trazabilidad y controles del proceso',
        'Definir identificación de lotes, parámetros a registrar y puntos de inspección de la línea, acordar formatos de entrega y responsables con el cliente ficticio.',
        'Media', 4, CURRENT_TIMESTAMP, NULL, NULL
    UNION ALL SELECT 'demo-seed-005', 'col-1',
        'Seleccionar equipos auxiliares de manejo de materiales',
        'Evaluar mesas de rodillos, volteadores y dispositivos de traslado para lámina y cuerpos de cilindro, documentar cargas, seguridad e integración con el layout.',
        'Media', 5, CURRENT_TIMESTAMP, NULL, NULL
    UNION ALL SELECT 'demo-seed-006', 'col-2',
        'Cotización de línea de corte y nivelado',
        'Preparar oferta con rango de espesores, ancho útil, velocidad, automatización, instalación, capacitación, garantía, plazo de entrega y exclusiones claramente indicados.',
        'Alta', 1, DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 8 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 6 DAY), NULL
    UNION ALL SELECT 'demo-seed-007', 'col-2',
        'Oferta de roladora CNC y herramental',
        'Proponer rango de diámetros y espesores por confirmar, separar costo de máquina, juego de rodillos, puesta en marcha, repuestos y mantenimiento preventivo.',
        'Media', 2, DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 8 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 6 DAY), NULL
    UNION ALL SELECT 'demo-seed-008', 'col-2',
        'Propuesta de prensa hidráulica para cabezales',
        'Cotizar prensa de capacidad preliminar de 250 toneladas con troqueles intercambiables, resguardos, requisitos de energía y pruebas de aceptación sujetos a ingeniería final.',
        'Alta', 3, DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 8 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 6 DAY), NULL
    UNION ALL SELECT 'demo-seed-009', 'col-2',
        'Cotización de sistema de soldadura circunferencial',
        'Comparar posicionador, control de velocidad y soporte de antorcha MIG/MAG, incluir integración, consumibles iniciales, instalación y capacitación del operador.',
        'Media', 4, DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 8 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 6 DAY), NULL
    UNION ALL SELECT 'demo-seed-010', 'col-2',
        'Oferta de banco de prueba hidrostática',
        'Detallar bomba, sujeción, instrumentación, contención, calibración, resguardos y documentación de pruebas, especificaciones finales por validar con el cliente.',
        'Alta', 5, DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 8 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 6 DAY), NULL
    UNION ALL SELECT 'demo-seed-011', 'col-3',
        'Validar especificación técnica de la prensa',
        'Revisar tonelaje, carrera, matrices, resguardos, potencia y criterios de aceptación, registrar cambios aprobados antes de liberar la orden de fabricación.',
        'Alta', 1, DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 9 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 6 DAY), NULL
    UNION ALL SELECT 'demo-seed-012', 'col-3',
        'Aprobar pruebas de soldadura circunferencial',
        'Evaluar muestras, apariencia, repetibilidad y parámetros propuestos, documentar criterios de aceptación y responsables antes de iniciar la fabricación del equipo.',
        'Alta', 2, DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 9 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 6 DAY), NULL
    UNION ALL SELECT 'demo-seed-013', 'col-3',
        'Confirmar alcance comercial y calendario de entrega',
        'Cerrar precio, anticipo, hitos, garantía, instalación, capacitación y logística, documentar la aprobación del cliente ficticio Envases Atlas.',
        'Media', 3, DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 9 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 6 DAY), NULL
    UNION ALL SELECT 'demo-seed-014', 'col-3',
        'Aprobar layout de la línea automatizada',
        'Revisar flujo de material, espacio, accesos de mantenimiento, conexiones y zonas de seguridad, registrar comentarios y obtener aprobación del plano de implantación.',
        'Media', 4, DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 9 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 6 DAY), NULL
    UNION ALL SELECT 'demo-seed-015', 'col-3',
        'Liberar orden de fabricación de roladora CNC',
        'Confirmar configuración, accesorios, planos, fechas de entrega y pruebas acordadas, liberar documentación controlada para compras y producción.',
        'Alta', 5, DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 9 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 6 DAY), NULL
    UNION ALL SELECT 'demo-seed-016', 'col-4',
        'Fabricar módulo de corte y nivelado',
        'Preparar bastidor, instalar nivelador y accionamiento, verificar alineación, resguardos e interconexiones y ejecutar pruebas en vacío antes de integrar la línea.',
        'Alta', 1, DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 7 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 3 DAY), NULL
    UNION ALL SELECT 'demo-seed-017', 'col-4',
        'Mecanizar troqueles para conformado de cabezales',
        'Fabricar el juego de troqueles conforme al plano aprobado, inspeccionar dimensiones, acabado y ajuste con la prensa antes de las pruebas de aceptación.',
        'Alta', 2, DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 7 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 3 DAY), NULL
    UNION ALL SELECT 'demo-seed-018', 'col-4',
        'Integrar estación de soldadura circunferencial',
        'Ensamblar posicionador, accionamiento, soporte de antorcha y controles, probar giro, repetibilidad, paro de emergencia y resguardos antes de la puesta en marcha.',
        'Alta', 3, DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 7 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 3 DAY), NULL
    UNION ALL SELECT 'demo-seed-019', 'col-4',
        'Montar banco de prueba hidrostática',
        'Integrar bastidor, bomba, sujeción, instrumentación y contención, revisar calibración y procedimiento seguro de prueba antes del envío al cliente.',
        'Alta', 4, DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 7 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 3 DAY), NULL
    UNION ALL SELECT 'demo-seed-020', 'col-4',
        'Construir celda de rolado de lámina',
        'Ensamblar rodillos, accionamiento, guías y controles conforme al diseño liberado, verificar dimensiones, protecciones y funcionamiento con material de prueba.',
        'Media', 5, DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 7 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 3 DAY), NULL
    UNION ALL SELECT 'demo-seed-021', 'col-5',
        'Ejecutar prueba de aceptación de fábrica FAT',
        'Aplicar el protocolo acordado, verificar funciones de seguridad, repetibilidad y documentación, registrar pendientes y obtener evidencia de aceptación del cliente.',
        'Alta', 1, DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 12 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 10 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 5 DAY)
    UNION ALL SELECT 'demo-seed-022', 'col-5',
        'Instalar y poner en marcha equipos en planta',
        'Coordinar recepción, nivelación, conexiones y pruebas en sitio, revisar condiciones seguras de operación y documentar desviaciones con responsables y fechas.',
        'Alta', 2, DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 12 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 10 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 4 DAY)
    UNION ALL SELECT 'demo-seed-023', 'col-5',
        'Capacitar operadores y personal de mantenimiento',
        'Impartir capacitación sobre operación segura, ajustes, limpieza y mantenimiento preventivo, entregar material de apoyo y registrar asistencia y dudas pendientes.',
        'Media', 3, DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 12 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 10 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 3 DAY)
    UNION ALL SELECT 'demo-seed-024', 'col-5',
        'Entregar manuales, planos y lista de refacciones',
        'Preparar paquete final con manual de operación, planos aprobados, lista de repuestos, registros de calibración aplicables, garantía y acta de entrega.',
        'Media', 4, DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 12 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 10 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 2 DAY)
    UNION ALL SELECT 'demo-seed-025', 'col-5',
        'Cerrar observaciones y documentar aceptación final',
        'Confirmar resolución de pendientes, recepción de entregables y aceptación del cliente ficticio, completar acta de cierre y transferir el equipo a operación.',
        'Alta', 5, DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 12 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 10 DAY),
        DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 1 DAY)
) AS demo
WHERE NOT EXISTS (
    SELECT 1
    FROM cards
    WHERE column_id IN ('col-1', 'col-2', 'col-3', 'col-4', 'col-5')
);
