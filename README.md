# Doctor Appointment


## Project Overview

The system consists of two decoupled microservices:
1.  **Doctor Service**: for medical staff data.
2.  **Appointment Service**: orchestrates the booking logic and ensures data integrity by validating doctor availability via synchronous HTTP calls.


## Clean Architecture
-   **Cmd**: Entry point of the application.
-   **App**: Composition root where all dependencies (Repository, UseCase, Handler) are injected.
-   **Transport (HTTP)**: Handlers and routing logic using the **Gin Gonic** framework.
-   **UseCase**: Core business logic and validation rules.
-   **Repository**: Data abstraction layer (In-memory implementation with `RWMutex` for thread safety).
-   **Model**: Domain entities and DTOs.

## Key Features & Business Rules
-   **Service Discovery/Validation**: The Appointment Service performs a "Pre-flight check" to verify the `DoctorID` existence before persisting a booking.
-   **Fault Tolerance**: Implemented error handling for scenarios where the Doctor Service is unreachable (503 Service Unavailable simulation).
-   **Data Consistency**: Strict email uniqueness for doctors and immutable status transitions (e.g., preventing `Done` -> `New` status reverts).
-   **Concurrency**: Thread-safe in-memory storage using Go's synchronization primitives.


### 1. Run Doctor Service (Port 8084)
```bash
cd doctor-service
go mod tidy
go run cmd/doctor-service/main.go
```

### 2. Run Appointment Service (Port 8085)
```bash
cd appointment-service
go mod tidy
go run cmd/appointment-service/main.go
```

## Screenshots & Evidence

### 1. Project Structure
![img.png](images/img.png)

### 2. Inter-service Communication (The "Success" Case)
![img_1.png](images/img_1.png)

### 3. Error Handling (The "Service Down" Case)
![img_2.png](images/img_2.png)