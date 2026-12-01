# Hospital Middleware API

Go REST API middleware for searching patient records across hospital systems, with JWT auth, PostgreSQL, Docker Compose and Nginx.

> Note: Copy your own .env (not included). Passwords in tests/docs are local demo values.

---

# Hospital Middleware API

Backend service for integrating with Hospital Information Systems (HIS) to authenticate hospital staff and securely search patient information.

The system supports hospital-level access control using JWT authentication and automatically retrieves patient information from an external Hospital Information System (HIS) when the patient does not exist in the local database.

---

# Features

- JWT Authentication
- Hospital-level data isolation
- Staff authentication
- Patient search by National ID
- Patient search by Passport ID
- Patient search by personal information
- External HIS integration
- PostgreSQL persistence
- Docker deployment
- Nginx reverse proxy
- Automated API tests

---

# Tech Stack

- Go 1.26
- Gin Framework
- PostgreSQL 16
- GORM
- JWT Authentication
- Docker & Docker Compose
- Nginx Reverse Proxy

---

# System Architecture

```
                 Client
                   |
                   |
                Nginx
              Port :8081
                   |
                   |
             Golang API
              Gin Server
             Port :8080
                   |
        ---------------------
        |                   |
   PostgreSQL          Hospital HIS
    Database          External API
```

---

# Project Structure

```
hospital-middleware
├── cmd
│   └── main.go
│
├── docs
│   ├── API-Spec.md
│   ├── ER-Diagram.md
│   └── ER-Diagram.png
│
├── internal
│   ├── config
│   │   ├── database.go
│   │   └── env.go
│   │
│   ├── controllers
│   │   ├── patient_controller.go
│   │   └── staff_controller.go
│   │
│   ├── middleware
│   │   └── auth.go
│   │
│   ├── models
│   │   ├── patient.go
│   │   ├── search_request.go
│   │   └── staff.go
│   │
│   ├── repository
│   │   ├── patient_repository.go
│   │   └── staff_repository.go
│   │
│   ├── routes
│   │   └── routes.go
│   │
│   ├── services
│   │   ├── hospitalA_service.go
│   │   ├── patient_service.go
│   │   └── staff_service.go
│   │
│   └── utils
│       ├── hash.go
│       └── jwt.go
│
├── tests
│   └── api_test.go
│
├── .env
├── docker-compose.yml
├── Dockerfile
├── go.mod
├── go.sum
├── nginx.conf
└── README.md
```

---

### Directory Overview

- `cmd` – application entry point
- `internal/config` – database and environment configuration
- `internal/controllers` – HTTP request handlers
- `internal/services` – business logic and HIS integration
- `internal/repository` – database access layer
- `internal/models` – request and database models
- `internal/middleware` – JWT authentication middleware
- `internal/utils` – helper functions (JWT, password hashing)
- `tests` – API integration tests
- `docs` – API specification and ER diagram

---

# Installation

Clone repository

```bash
git clone https://github.com/<your-username>/hospital-middleware.git

cd hospital-middleware
```

Install dependencies

```bash
go mod download
```

---

# Environment Variables

Copy the example file and fill in real values (`.env` is gitignored, never commit it):

```bash
cp .env.example .env
```

```env
DB_HOST=postgres
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=hospital

JWT_SECRET=mysecretkey

HOSPITAL_A_URL=https://hospital-a.api.co.th
```

---

# Database Design

## Staff Table

Stores hospital staff authentication information.

| Column | Type |
|--------|------|
| id | bigint |
| username | varchar |
| password | varchar |
| hospital | varchar |
| created_at | timestamp |
| updated_at | timestamp |
| deleted_at | timestamp |

Rules

- Username must be unique
- Password is stored as a hashed value
- Staff can only access patient records belonging to their own hospital

---

## Patient Table

Stores patient information.

| Column | Type |
|--------|------|
| id | bigint |
| first_name_th | varchar |
| middle_name_th | varchar |
| last_name_th | varchar |
| first_name_en | varchar |
| middle_name_en | varchar |
| last_name_en | varchar |
| date_of_birth | varchar |
| patient_hn | varchar |
| national_id | varchar |
| passport_id | varchar |
| phone_number | varchar |
| email | varchar |
| gender | varchar |
| hospital | varchar |
| created_at | timestamp |
| updated_at | timestamp |
| deleted_at | timestamp |

---

# API Specification

## Create Staff

### Endpoint

```
POST /staff/create
```

### Request

```json
{
  "username":"admin",
  "password":"123456",
  "hospital":"HospitalA"
}
```

### Response

```json
{
  "message":"Staff created successfully"
}
```

---

## Staff Login

### Endpoint

```
POST /staff/login
```

### Request

```json
{
  "username":"admin",
  "password":"123456",
  "hospital":"HospitalA"
}
```

### Response

```json
{
  "token":"JWT_TOKEN"
}
```

---

## Search Patient

### Endpoint

```
POST /patient/search
```

Authentication

```
Authorization: Bearer <JWT_TOKEN>
```

### Request Body

At least one search field should be provided.

```json
{
  "national_id":"1234567890123",
  "passport_id":"AB123456",
  "first_name":"John",
  "middle_name":"",
  "last_name":"Smith",
  "date_of_birth":"2000-01-01",
  "phone_number":"",
  "email":""
}
```

### Response

```json
[
  {
    "first_name_th":"ชวัลลักษณ์",
    "last_name_th":"เกษตรสิน",
    "patient_hn":"HN001",
    "national_id":"1234567890123",
    "hospital":"HospitalA"
  }
]
```

---

# Hospital HIS Integration

If the patient is not found in the local PostgreSQL database, the system automatically requests patient information from Hospital A HIS.

Hospital A API

```
GET https://hospital-a.api.co.th/patient/search/{id}
```

Parameter

```
id = national_id or passport_id
```

Flow

```
Search Patient
      |
      |
Check PostgreSQL
      |
      |
   Found?
   /    \
 Yes     No
  |       |
Return    Call Hospital A API
          |
          |
Receive Patient Data
          |
          |
Save to PostgreSQL
          |
          |
Return Response
```

---

# Authentication & Authorization

The system uses JWT authentication.

JWT Payload

```json
{
  "username":"admin",
  "hospital":"HospitalA",
  "exp":1234567890
}
```

The hospital claim is used to restrict staff access to patient records belonging to the same hospital.

Example

```
Hospital A Staff

        |

Can Access

Hospital A Patients


Cannot Access

Hospital B Patients
```

---

# Docker Setup

Start services

```bash
docker compose up --build
```

Run in background

```bash
docker compose up -d
```

Stop services

```bash
docker compose down
```

---

# Environment

Database

```
PostgreSQL 16

User:
postgres

Password:
postgres

Database:
hospital

Port:
5432
```

Application

```
API
http://localhost:8080

Nginx
http://localhost:8081
```

---

# Testing

Run all tests

```bash
go test ./tests -v
```

Current automated tests

- Create staff successfully
- Login successfully
- Login with wrong password
- Search patient with valid token
- Search patient without token
- Search patient with invalid token
- Hospital data isolation

Example result

```
PASS

ok      hospital-middleware/tests
```

---

# Example API Testing

## Login

```bash
curl -X POST http://localhost:8080/staff/login \
-H "Content-Type: application/json" \
-d '{
  "username":"admin",
  "password":"123456",
  "hospital":"HospitalA"
}'
```

---

## Search Patient

```bash
curl -X POST http://localhost:8080/patient/search \
-H "Authorization: Bearer JWT_TOKEN" \
-H "Content-Type: application/json" \
-d '{
  "national_id":"1234567890123"
}'
```

---

# Documentation

- API Specification: [docs/API-Spec.md](docs/API-Spec.md)

## ER Diagram

![ER Diagram](docs/ER-Diagram.png)

---

# Future Improvements

- Support multiple HIS providers
- Add Swagger / OpenAPI documentation
- Add refresh token support
- Improve logging and monitoring
- Add database migration tool
- Add CI/CD pipeline

---

# Author

**Chawanlak Kasetsin**

Backend Developer Assignment

---

# License

This project was developed for educational purposes and technical assessment.