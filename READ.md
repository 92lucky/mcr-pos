# MCR-POS (Microservices Point of Sale)

MCR-POS is a **microservices-based system** consisting of three main
services connected through **RabbitMQ** for event-driven communication.
The system includes caching, rate limiting, blocking mechanisms, and an
API Gateway powered by **Kong**.

The architecture follows a clean and modular design by applying interface-based abstraction. Core business logic is decoupled from infrastructure layers through interfaces, making each service easier to test, extend, and maintain. This abstraction also enables swapping implementations (e.g., different storage, messaging, or caching backends) without changing the core logic.

## Service Architecture

### 1. Auth Service --- Port 7000

Handles authentication and authorization with features:

- JWT Authentication
- Rate Limiter using **Redis**
- User Blocking system via **Redis**
- Logging & Centralized Error Handling

### 2. Order Service --- Port 7001

Responsible for order management with event-driven capabilities:

- **Create Order**
- Publishes events to RabbitMQ
- API documentation using **Swagger**
- Redis caching for optimized read performance

### 3. Product Service --- Port 7002

Manages product-related operations:

- Product CRUD
- Redis-based caching
- Internal communication via RabbitMQ

## 📡 Inter-Service Communication

- **RabbitMQ** → Event-driven message broker
- **Kong Gateway** → Routing, authentication, and rate limiting at the
  gateway layer

## ⚙️ Core Technologies

- Golang
- PostgreSQL
- RabbitMQ
- Redis (Caching, Limiter, Blocking System)
- Kong API Gateway
- Swagger API Documentation

## 🛠️ Project Goals

- Modular and scalable microservices architecture
- Measurable and reliable inter-service communication
- Improved system reliability with caching, limiting, and blocking
  mechanisms
- Standardized API documentation
- Docker HealthChecker,Retry & DependsOn

## Basic Baseline Test Docker Connect Service

- docker compose up -d --build
