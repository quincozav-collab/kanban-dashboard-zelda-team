# Tablero Kanban — Zelda Team (`kanban-dashboard-zelda-team`)

Aplicación web full-stack para gestionar el ciclo de vida de proyectos mediante tableros Kanban, control estricto de límites de trabajo en progreso (**WIP**), movimiento de tarjetas entre etapas y métricas de flujo en tiempo real (**Lead Time**, **Cycle Time** y conteo por columna).

El sistema se construye bajo principios de **Domain-Driven Design (DDD)** y metodología ágil **Kanban + MoSCoW**, sirviendo tanto como herramienta funcional de gestión como evidencia técnica de la asignatura *Procesos y Modelos Arquitectónicos de Software*.

> **Regla central del dominio:** el sistema impide crear o mover una tarjeta hacia una columna que ya alcanzó su límite WIP configurado, devolviendo un error de negocio controlado y alertando en la interfaz web para evitar cuellos de botella.

## Pila tecnológica

| Capa | Tecnología | Descripción | 
| ----- | ----- | ----- | 
| **Backend / API** | **Go (`net/http`)** | API REST nativa y servidor de archivos estáticos sin dependencias pesadas | 
| **Base de datos** | **MySQL 8** | Persistencia relacional de tableros, columnas, tarjetas y marcas de tiempo | 
| **Contenedores** | **Docker & Docker Compose** | Despliegue reproducible de MySQL 8 y la API Go |
| **Frontend** | **HTML5 + CSS3 + JavaScript (ES6)** | Interfaz web reactiva conectada vía `fetch` y servida desde el mismo servidor Go | 
| **Arquitectura** | **Domain-Driven Design (DDD)** | Separación limpia entre dominio, aplicación e infraestructura | 

## Arquitectura DDD y estructura del proyecto

El código está organizado para mantener las reglas del negocio desacopladas de la infraestructura HTTP y de MySQL:

```
kanban-dashboard-zelda-team/
├── cmd/
│   └── api/
│       └── main.go                       # Punto de entrada: conexión a MySQL, rutas REST y servidor estático
├── internal/
│   ├── domain/                           # Núcleo: entidades, objetos de valor y reglas de negocio (WIP)
│   ├── application/                      # Casos de uso y orquestación del flujo Kanban
│   └── infrastructure/
│       ├── mysql_board_repository.go     # Persistencia MySQL, conteo WIP, movimiento y cálculo de métricas
│       └── http_handler.go               # Manejadores HTTP REST (JSON, validación y códigos de estado)
├── frontend/
│   └── index.html                        # Dashboard visual: métricas, formulario de creación y tablero WIP
├── migrations/                           # Scripts SQL de inicialización y esquema de tablas
├── docker-compose.yml                    # Configuración del servicio MySQL 8 en Docker
├── go.mod                                # Dependencias del módulo Go
└── README.md                             # Documentación técnica del proyecto

```

### Responsabilidad de cada capa

* **Dominio (`internal/domain/`):** Define las entidades principales (`Board`, `Column`, `Card`) y los invariantes del negocio, como la validación de capacidad máxima por columna.

* **Aplicación (`internal/application/`):** Coordina las operaciones de consulta, creación y traslado de tarjetas entre etapas.

* **Infraestructura (`internal/infrastructure/`):** Implementa el acceso a datos en MySQL 8 (`MySQLBoardRepository`) y expone los endpoints HTTP (`BoardHandler`).

* **Presentación (`frontend/index.html`):** Renderiza las columnas del flujo, WIP y métricas; permite administrar tableros, columnas y tarjetas desde la interfaz.

## Flujo Kanban y límites WIP

El tablero modela el ciclo de vida del trabajo con límites explícitos de **Trabajo en Progreso (WIP)** para mantener un flujo continuo y detectar cuellos de botella de inmediato:

| Columna ID | Etapa del flujo | Límite WIP | Propósito | 
| ----- | ----- | ----- | ----- | 
| `col-1` | **Planeación** | 5 | Preparación y organización del trabajo |
| `col-2` | **Cotización** | 5 | Estimación de costos y recursos |
| `col-3` | **Confirmación** | 5 | Aprobación de la propuesta |
| `col-4` | **Producción** | 5 | Ejecución del trabajo |
| `col-5` | **Terminación** | 5 | Entrega y cierre |

En una instalación nueva, la API configura el tablero inicial con límite WIP de 5
y crea 25 tarjetas de demostración con información ficticia sobre maquinaria para
fabricar cilindros de gas. La migración solo agrega esos ejemplos cuando el tablero
inicial no tiene tarjetas; no borra ni reemplaza datos existentes. Los tiempos de
las tarjetas completadas son datos sintéticos para ilustrar las métricas.

## Cómo ejecutar el proyecto

### 1. Levantar la base de datos MySQL 8 en Docker

Desde la raíz del proyecto, copia `.env.example` a `.env` si quieres personalizar
las credenciales y puertos. Después inicia la base de datos y la API con un solo
comando:

```
docker compose up -d --build

```

En una instalación nueva, MySQL crea el esquema inicial y la API aplica
automáticamente las migraciones pendientes al arrancar. El volumen `mysql_data`
se conserva entre reinicios; las migraciones no borran las tarjetas existentes.
En un volumen nuevo, el tablero de demostración se carga automáticamente; los
tableros adicionales se pueden crear desde la aplicación.
El script histórico `0002_replace_board_workflow.up.sql` no se ejecuta al iniciar:
borra tarjetas y solo debe usarse deliberadamente para reemplazar el flujo.
Puedes verificar ambos servicios con:

```
docker compose ps

```

*(Opcional)* Si deseas conectarte directamente a la consola de MySQL para inspeccionar las tablas:

```
docker compose exec db mysql -u kanban_user -pkanban_password kanban_db

```

### 2. Abrir el Dashboard

La API sirve también el frontend. Abre:

```
http://localhost:8080/
```

Si cambias `API_PORT` en `.env`, usa ese puerto en la dirección.

Para ejecutar solo la API fuera de Docker, configura `DB_DSN` antes de iniciar Go:

```powershell
$env:DB_DSN = "kanban_user:kanban_password@tcp(127.0.0.1:3306)/kanban_db?parseTime=true"
go run ./cmd/api
```

## Acceso de demostración

Al abrir el dashboard, usa uno de estos perfiles:

| Perfil | Usuario | Contraseña | Permisos |
| --- | --- | --- | --- |
| Administrativo | `administrativo` | `admin123` | Acceso a las funciones del tablero |
| Operativo | `operativo` | `operativo123` | Solo lectura de las tarjetas; puede salir |

Este inicio de sesión es solo demostrativo y se valida en el frontend. No protege los
endpoints de la API y no debe usarse como mecanismo de seguridad en producción.

## Endpoints de la API REST

| Método | Ruta | Descripción | Respuesta esperada | 
| ----- | ----- | ----- | ----- | 
| `GET` | `/boards` | Lista los tableros disponibles | `200 OK` (JSON) |
| `POST` | `/boards` | Crea un tablero (`id`, `title`, `description`) | `201 Created` |
| `GET` | `/boards/{id}` | Obtiene un tablero con columnas y tarjetas anidadas | `200 OK` (JSON) |
| `PUT` / `DELETE` | `/boards/{id}` | Edita o elimina un tablero | `200 OK` / `204 No Content` |
| `POST` | `/boards/{id}/columns` | Crea una columna con nombre, posición y límite WIP | `201 Created` |
| `PUT` / `DELETE` | `/columns/{id}` | Edita o elimina una columna vacía | `200 OK` / `204 No Content` |
| `POST` | `/columns/{id}/cards` | Crea una tarjeta en la columna indicada | `201 Created` / `409 Conflict` |
| `POST` | `/cards` | Crea una tarjeta usando `column_id` en el cuerpo | `201 Created` / `409 Conflict` |
| `GET` | `/cards` | Lista las tarjetas del sistema (ruta compatible) | `200 OK` (JSON) |
| `PUT` / `DELETE` | `/cards/{id}` | Edita o elimina una tarjeta | `200 OK` / `204 No Content` |
| `POST` | `/cards/{id}/move` | Mueve una tarjeta y valida el límite WIP | `200 OK` / `409 Conflict` |
| `GET` | `/boards/{id}/metrics` | Devuelve WIP, conteo por columna, tarjetas completadas y tiempos promedio | `200 OK` (JSON) |

### Ejemplo de respuesta de `GET /boards/{id}/metrics`

```
{
  "avg_lead_time_hours": 4.98,
  "avg_cycle_time_hours": 1.98,
  "completed_cards": 1,
  "cards_by_column": {
    "col-1": 3,
    "col-3": 1
  },
  "wip_by_column": {
    "col-1": { "current": 3, "limit": 0 },
    "col-3": { "current": 1, "limit": 2 }
  }
}

```

## Cálculo de métricas de flujo

Para medir el desempeño real del equipo sin valores simulados, la tabla `cards` registra marcas de tiempo automáticas durante el recorrido de cada tarjeta:

* **`created_at`:** Marca el momento en que la tarjeta entra al tablero.

* **`started_at`:** Se registra automáticamente la primera vez que la tarjeta avanza a una etapa activa (`col-2` a `col-5`).

* **`completed_at`:** Se registra cuando la tarjeta alcanza la etapa de finalización (`col-5`).

* **Lead Time promedio:** Tiempo total transcurrido desde `created_at` hasta `completed_at` (en horas).

* **Cycle Time promedio:** Tiempo efectivo de ejecución desde `started_at` hasta `completed_at` (en horas).

## Equipo y contexto académico

* **Proyecto:** Kanban Dashboard (`kanban-dashboard-zelda-team`)

* **Asignatura:** Procesos y Modelos Arquitectónicos de Software (`IOC-2405`)

* **Institución:** Instituto Tecnológico Superior de Uruapan (TecNM)