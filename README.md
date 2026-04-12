# Doctor Appointment (Microservices via gRPC)


## Project Overview
The system consists of two decoupled microservices communicating via **gRPC**:
1.  **Doctor Service**: Manages medical staff data and serves as a gRPC Server.
2.  **Appointment Service**: Orchestrates booking logic and validates doctor existence by acting as a gRPC Client to the Doctor Service.


## Clean Architecture
-   **Cmd**: Entry point.
-   **App**: Composition root for dependency injection.
-   **Transport (gRPC)**: Generated code from `.proto` files and implementation of Service Servers.
-   **UseCase**: Core business logic (e.g., status transition rules).
-   **Repository**: In-memory storage with `sync.RWMutex`.
-   **Client**: gRPC Client implementation for inter-service communication.


## Key Features
-   **gRPC Communication**: High-performance interaction using Protocol Buffers.
-   **Cross-Service Validation**: Appointment Service checks `DoctorID` via a gRPC call before creating a record.
-   **Protobuf Contracts**: Strict API definition in `.proto` files.
-   **Business Rules**: Immutable status transitions (preventing `Done` -> `New`).
    

### 1. Run Doctor Service (Port 50051)
```bash
cd doctor-service
go mod tidy
go run cmd/doctor-service/main.go
```

### 2. Run Appointment Service (Port 50052)
```bash
cd appointment-service
go mod tidy
go run cmd/appointment-service/main.go
```

## Screenshots & Evidence

**1. Create Doctor (Doctor Service)**
![img.png](images/img.png)

**2. Create Appointment - Success (Appointment Service)**
![img_1.png](images/img_1.png)

**3. Create Appointment - Doctor Not Found (Validation Check)**
![img_2.png](images/img_2.png)

**4. Update Appointment Status**
![img_3.png](images/img_3.png)

**5. Update Appointment Status (done -> new) (Error Handling)**
![img_4.png](images/img_4.png)

**6. List All Appointments**
![img_5.png](images/img_5.png)