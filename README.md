# MCQ Backend System Documentation

## 1. Overview

This document provides a full overview of the MCQ Generator Backend System built using Golang, following Clean Architecture principles. The backend exposes REST APIs to create and retrieve multiple-choice questions stored locally in JSON format. The system is modular, scalable, and ready for production enhancements.

---

## 2. Architecture Summary

The system is built with **Clean Architecture** which separates concerns into distinct layers:

### **Layers**

* **Controller Layer** – Handles HTTP requests and responses.
* **Service Layer** – Contains business logic.
* **Repository Layer** – Manages data save/load from JSON storage.
* **Model Layer** – Defines core data structures.
* **DTO Layer** – Defines input/output structures for APIs.
* **Router Layer** – Binds API routes to controllers.
* **Config Layer** – Handles application configuration.
* **Utils Layer** – Common helpers for responses.

This architecture ensures:

* Maintainability
* Testability
* Clear separation between layers
* Easy future migration to PostgreSQL/MySQL

---

## 3. Folder Structure

```
mcq-backend/
│
├── cmd/
│   └── server/
│       └── main.go
│
├── internal/
│   ├── config/
│   ├── controller/
│   ├── dto/
│   ├── models/
│   ├── repository/
│   ├── router/
│   ├── service/
│   ├── storage/
│   └── utils/
│
├── go.mod
└── go.sum
```

---

## 4. Core Components

### 4.1 **Main Entry Point**

Runs the server and loads configuration.

```
cmd/server/main.go
```

### 4.2 **Router**

Initializes routes using Gin.

### 4.3 **Controller**

Handles API endpoints for:

* Creating questions
* Getting all questions

### 4.4 **Service**

Implements business logic:

* Validation
* ID assignment
* Transforming DTOs into models

### 4.5 **Repository**

Handles persistent storage in:

```
internal/storage/questions.json
```

### 4.6 **DTO Layer**

Defines expected API request bodies.

### 4.7 **Models**

Defines system-level entity structure.

### 4.8 **Utils**

Standardized success/error JSON responses.

---

## 5. API Endpoints

### **GET /api/v1/questions**

Returns all stored MCQ questions.

### Response Example:

```json
{
  "status": "success",
  "data": []
}
```

### **POST /api/v1/questions**

Creates a new question.

### Body Example:

```json
{
  "text": "What is Go?",
  "options": ["Language", "Framework", "Database"],
  "answer": 0,
  "tags": ["golang", "backend"]
}
```

---

## 6. How to Run the Project

### Step 1: Initialize module (if not done)

```
go mod init mcq-backend
go mod tidy
```

### Step 2: Run server

```
go run ./cmd/server
```

### Server Output:

```
Server running on port 8080...
```

### Base URL

```
http://localhost:8080
```

---

## 7. Data Storage

Questions persist inside:

```
internal/storage/questions.json
```

This file stores all MCQ entries as JSON.

---

## 8. Future Improvements

The system is fully extendable. Upcoming features can be added easily:

### **1. Database Support**

* PostgreSQL/MySQL/MongoDB
* Repository abstraction already ready

### **2. User Authentication**

* JWT tokens
* Admin vs normal users

### **3. MCQ Quiz Generator**

* Random questions
* Difficulty-based filtering
* Category/tags

### **4. Admin Panel**

* React/Flutter frontend

### **5. Docker Support**

* Dockerfile
* Docker-compose for DB + server

### **6. Cloud Deployment**

* Render
* Railway
* AWS EC2

---

## 9. Conclusion

This MCQ backend is built with clean architecture and scalable design. You can now extend it into a full exam/quiz platform with user accounts, leaderboards, and analytics.

If you want, I can generate:

* Swagger documentation
* Docker setup
* PostgreSQL version
* Complete frontend (Flutter/Next.js)

Just tell me! 😊
