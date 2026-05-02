# AP2 Assignment 3 – Message Queue & Database Migrations


## Project Overview
In Assignment 3 the Medical Scheduling Platform was extended in two directions compared to Assignment 2:
- In-memory storage was replaced with PostgreSQL in both services. Each service has its own isolated database managed exclusively through `golang-migrate` migration files.
- After every successful write operation, the responsible service publishes a domain event to NATS. A new Notification Service subscribes to those events and logs them to stdout.

Domain models, use-case logic, gRPC contracts, and Clean Architecture layering are unchanged.


## Broker Choice
**NATS (Core)** was chosen because the Notification Service only needs to log events - no persistence or guaranteed delivery is required. NATS is simpler to set up (one Docker container, one env variable) and fire-and-forget delivery is sufficient for this use case.
Durable delivery (JetStream or RabbitMQ queues) would be necessary if the Notification Service sent real emails or SMS messages where losing an event would have business impact.


## Environment Variables
| Service | Variable | Example |
|---------|----------|---------|
| Doctor Service | `DATABASE_URL` | `postgres://postgres:postgres@localhost:5432/doctor_db?sslmode=disable` |
| Doctor Service | `NATS_URL` | `nats://localhost:4222` |
| Appointment Service | `DATABASE_URL` | `postgres://postgres:postgres@localhost:5433/appointment_db?sslmode=disable` |
| Appointment Service | `NATS_URL` | `nats://localhost:4222` |
| Notification Service | `NATS_URL` | `nats://localhost:4222` |


## Infrastructure Setup
```bash
docker-compose up -d
```
Starts: `postgres-doctor` (port 5432), `postgres-appointment` (port 5433), `nats` (port 4222).


## Migration Instructions
Migrations run automatically on service startup before gRPC server starts. To roll back manually:
```bash
migrate -path doctor-service/migrations -database "postgres://postgres:postgres@localhost:5432/doctor_db?sslmode=disable" down 1
migrate -path appointment-service/migrations -database "postgres://postgres:postgres@localhost:5433/appointment_db?sslmode=disable" down 1
```


## Service Startup Order
**1. Infrastructure** (docker-compose), **2. Doctor Service**, **3. Appointment Service**, **4. Notification Service**

Appointment Service must start after Doctor Service because it connects to it via gRPC.
```bash
# Doctor Service (from doctor-service/)
$env:DATABASE_URL="postgres://postgres:postgres@localhost:5432/doctor_db?sslmode=disable"; $env:NATS_URL="nats://localhost:4222"; go run ./cmd/doctor-service/

# Appointment Service (from appointment-service/)
$env:DATABASE_URL="postgres://postgres:postgres@localhost:5433/appointment_db?sslmode=disable"; $env:NATS_URL="nats://localhost:4222"; go run ./cmd/appointment-service/

# Notification Service (from notification-service/)
$env:NATS_URL="nats://localhost:4222"; go run ./cmd/notification-service/
```


## Event Contract
| Subject | Published by | Trigger | Required Fields |
|---------|-------------|---------|-----------------|
| `doctors.created` | Doctor Service | CreateDoctor succeeds | event_type, occurred_at, id, full_name, specialization, email |
| `appointments.created` | Appointment Service | CreateAppointment succeeds | event_type, occurred_at, id, title, doctor_id, status |
| `appointments.status_updated` | Appointment Service | UpdateAppointmentStatus succeeds | event_type, occurred_at, id, old_status, new_status |

Example payloads:
```json
{"event_type":"doctors.created","occurred_at":"2026-05-02T09:48:01Z","id":"44af7a23-...","full_name":"Dr. Nurlan Bekov","specialization":"Neurology","email":"n.bekov@clinic.kz"}
{"event_type":"appointments.created","occurred_at":"2026-05-02T09:49:45Z","id":"8954d331-...","title":"Initial consultation","doctor_id":"44af7a23-...","status":"new"}
{"event_type":"appointments.status_updated","occurred_at":"2026-05-02T09:50:39Z","id":"8954d331-...","old_status":"new","new_status":"in_progress"}
```


## Notification Service
Subscribes to all three NATS subjects and prints one structured JSON log line per event to stdout.

Example log output:
```json
{"time":"2026-05-02T09:48:01Z","subject":"doctors.created","event":{"event_type":"doctors.created","full_name":"Dr. Nurlan Bekov",...}}
{"time":"2026-05-02T09:49:45Z","subject":"appointments.created","event":{"event_type":"appointments.created","title":"Initial consultation",...}}
{"time":"2026-05-02T09:50:39Z","subject":"appointments.status_updated","event":{"event_type":"appointments.status_updated","old_status":"new","new_status":"in_progress",...}}
```


## Consistency Trade-offs
Publishing is best-effort  it happens after the DB commit. A crash between commit and publish causes the event to be lost permanently. The DB record exists but the Notification Service never receives the event.

Solutions: **Outbox Pattern** (write event to DB in the same transaction, relay process publishes it), **NATS JetStream** (persistent streams with replay), **RabbitMQ publisher confirms** (broker acknowledges receipt before publisher continues).


## Screenshots

### Infrastructure
![img.png](images/img.png)

### Notification Service logs
![img_1.png](images/img_1.png)

