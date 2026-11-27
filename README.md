# Tribal Learning

Plataforma interna de e-learning para inducciones y capacitaciones sobre herramientas y tecnologias de la empresa.

La definicion funcional base vive en [definicion-proyecto-elearning.md](./definicion-proyecto-elearning.md). Este scaffold prepara la base tecnica sin implementar todavia la logica especifica de usuarios, cursos, evaluaciones o metricas.

## Stack

Backend:

- Go
- Arquitectura hexagonal
- API REST
- PostgreSQL
- Logto

Frontend:

- React
- Next.js
- TypeScript

## Estructura

```text
.
├── backend/
│   ├── cmd/api/                  # Punto de entrada HTTP
│   ├── internal/
│   │   ├── adapters/             # Adaptadores inbound/outbound
│   │   ├── application/          # Casos de uso y servicios de aplicacion
│   │   ├── domain/               # Modelo y reglas de dominio
│   │   ├── platform/             # Config, logging, auth, servidor
│   │   └── ports/                # Puertos inbound/outbound
│   └── migrations/               # Migraciones SQL versionadas
├── frontend/
│   ├── src/
│   │   ├── api/                  # Cliente HTTP
│   │   ├── auth/                 # Integracion base con Logto
│   │   ├── pages/                # Pantallas base
│   │   └── routes/               # Routing del frontend
│   └── ...
└── definicion-proyecto-elearning.md
```

## Requisitos locales

- Docker Desktop con Docker Compose
- Una aplicacion configurada en Logto

## Ejecucion con Docker

1. Copiar el archivo de variables:

```powershell
Copy-Item .env.example .env
```

2. Para desarrollo local sin credenciales de Logto, dejar `AUTH_DISABLED=true`. El backend usara un usuario local `dev-user` con roles de administrador, engineer manager y developer.

   Para usar Logto real, cambiar `AUTH_DISABLED=false` y reemplazar `LOGTO_ISSUER`, `LOGTO_AUDIENCE`, `NEXT_PUBLIC_LOGTO_ENDPOINT`, `NEXT_PUBLIC_LOGTO_APP_ID` y `NEXT_PUBLIC_LOGTO_API_RESOURCE` por los valores reales.

3. Iniciar base de datos, backend y frontend:

```powershell
docker compose up --build
```

La primera ejecucion crea el volumen de PostgreSQL y aplica los scripts de `database/init`. Los servicios quedan disponibles en:

- Frontend: `http://localhost:3000`
- Backend: `http://localhost:8080`
- Health check: `http://localhost:8080/healthz`

Para ejecutar en segundo plano:

```powershell
docker compose up --build -d
```

Para ver logs:

```powershell
docker compose logs -f backend frontend database
```

Para detener los servicios:

```powershell
docker compose down
```

Para eliminar tambien los datos locales de PostgreSQL:

```powershell
docker compose down -v
```

La carpeta `database/` contiene los scripts que PostgreSQL ejecuta automaticamente solo al crear el volumen por primera vez.

El servicio `migrate` aplica de forma idempotente la tabla de avance antes de iniciar el backend. Esto también actualiza volúmenes de PostgreSQL creados antes de incorporar las métricas de progreso, sin borrar los datos existentes.

## Métricas

La sección **Métricas** está separada de **Administrar cursos**. Por curso muestra inscritos, avance promedio, intentos y calificaciones. Al abrir un usuario se ven sus intentos y notas por evaluación.

El avance de cada usuario se calcula como `(recursos marcados como completados + evaluaciones con al menos un intento) / (recursos + evaluaciones) × 100`. Los recursos se marcan como completados desde la vista de aprendizaje; las evaluaciones cuentan al enviar el primer intento. En cursos sin contenido, el avance es 0 %. La calificación promedio del curso usa la mejor nota de cada usuario en cada evaluación con intentos; si no hay intentos, se muestra «Sin datos».

Para cargar nuevamente la base local con datos demo desde cero:

```powershell
docker compose down -v
docker compose up --build
```

Si el volumen ya existe y no quieres borrarlo, puedes aplicar el seed manualmente:

```powershell
docker compose exec -T database psql -U tribal_user -d tribal_learning -f /docker-entrypoint-initdb.d/004_seed_dev_data.sql
```

## Backend

1. Copiar variables de entorno:

```bash
cp backend/.env.example backend/.env
```

2. Ajustar `backend/.env` con la conexion a PostgreSQL y datos de Logto.

3. Instalar dependencias:

```bash
cd backend
go mod tidy
```

4. Ejecutar:

```bash
go run ./cmd/api
```

El servidor expone:

- `GET /healthz`
- `GET /api/v1/health`

## Migraciones

Las migraciones viven en `backend/migrations` con pares `*.up.sql` y `*.down.sql`.

Estrategia propuesta:

- Una migracion versionada por cambio atomico del esquema.
- Nombres descriptivos: `000002_create_courses.up.sql`.
- No editar migraciones ya aplicadas en ambientes compartidos; crear una nueva.
- Ejecutarlas con `golang-migrate` o la herramienta acordada por el equipo.

Ejemplo con `golang-migrate`:

```bash
migrate -path backend/migrations -database "$DATABASE_URL" up
```

## Frontend

1. Copiar variables de entorno:

```bash
cp frontend/.env.example frontend/.env
```

2. Ajustar `frontend/.env` con los datos de Logto y URL del backend.

3. Instalar dependencias:

```bash
cd frontend
npm install
```

4. Ejecutar:

```bash
npm run dev
```

## Variables de entorno

Backend:

- `APP_ENV`
- `HTTP_HOST`
- `HTTP_PORT`
- `DATABASE_URL`
- `LOGTO_ISSUER`
- `LOGTO_AUDIENCE`
- `LOG_LEVEL`

Frontend:

- `VITE_API_BASE_URL`
- `VITE_LOGTO_ENDPOINT`
- `VITE_LOGTO_APP_ID`
- `VITE_LOGTO_API_RESOURCE`

## Dependencias incorporadas

Backend:

- `github.com/jackc/pgx/v5`: driver PostgreSQL y pool de conexiones.
- `github.com/lestrrat-go/jwx/v3`: validacion JWT/JWKS para tokens emitidos por Logto.

Frontend:

- `@logto/react`: SDK oficial de Logto para React.
- `react-router-dom`: routing cliente.
- `@vitejs/plugin-react`: integracion React para Vite.
- `eslint`, `typescript-eslint`, `prettier`: linting y formatting.

## Decisiones arquitectonicas

- El backend usa arquitectura hexagonal para separar dominio, aplicacion, puertos y adaptadores.
- Se usa `net/http` de la libreria estandar para routing inicial, evitando dependencias prematuras.
- La autenticacion queda preparada mediante middleware JWT/JWKS, pero solo se aplica cuando futuros endpoints protegidos lo requieran.
- La conexion PostgreSQL se inicializa y valida al arrancar para detectar configuracion incorrecta temprano.
- Las migraciones se versionan como SQL plano para mantener transparencia y compatibilidad con herramientas externas.
- El frontend centraliza autenticacion en `AuthProvider` y consumo HTTP en un cliente simple.

## Pendientes para siguientes tickets

- Definir alcance exacto de permisos de Engineer Manager.
- Definir estados y disponibilidad de cursos.
- Definir calculo de progreso y completitud.
- Definir modelo detallado de usuarios/roles frente a claims de Logto.
- Implementar modulo de usuarios y autenticacion aplicada.
- Implementar modulo de cursos.
- Implementar modulo de evaluaciones.
- Implementar modulo de metricas.
- Definir migraciones reales cuando se cierre el modelo de datos.
