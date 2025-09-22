# Golang Financial API Documentation

## Overview

This API is designed to manage financial operations and transactions. It is built using:

- **Golang Fiber**: A web framework for fast and scalable APIs.
- **GORM**: An ORM library for database operations.
- **Database Migration and Seeding**: Tools to handle database schema and seed initial data.

## Features

- User authentication and authorization.
- CRUD operations for financial entities (e.g., accounts, transactions).
- Middleware for request validation.
- Centralized response handling for consistent API responses.

## Installation

1. Clone the repository:

   ```bash
   git clone <repository-url>
   cd <repository-folder>
   ```

2. Install dependencies:

   ```bash
   go mod tidy
   ```

3. Set up the environment file:
   Create a `.env` file with the following variables:

   ```env
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=your_user
   DB_PASSWORD=your_password
   DB_NAME=financial_db
   JWT_SECRET=your_jwt_secret
   ```

4. Run database migration:

   ```bash
   go run main.go migrate
   ```

5. Seed the database:

   ```bash
   go run main.go seed
   ```

6. Start the server:
   ```bash
   go run main.go
   ```

## API Endpoints

### Authentication

#### Register

- **POST** `/api/v1/auth/register`
- **Request Body**:
  ```json
  {
    "username": "example_user",
    "email": "example@mail.com",
    "password": "secure_password"
  }
  ```
- **Response**:
  ```json
  {
    "status": "success",
    "message": "User registered successfully"
  }
  ```

#### Login

- **POST** `/api/v1/auth/login`
- **Request Body**:
  ```json
  {
    "email": "example@mail.com",
    "password": "secure_password"
  }
  ```
- **Response**:
  ```json
  {
    "status": "success",
    "data": {
      "token": "jwt_token"
    }
  }
  ```

### Financial Accounts

#### Create Account

- **POST** `/api/v1/accounts`
- **Request Body**:
  ```json
  {
    "name": "Savings Account",
    "balance": 1000.0
  }
  ```
- **Response**:
  ```json
  {
    "status": "success",
    "data": {
      "id": 1,
      "name": "Savings Account",
      "balance": 1000.0
    }
  }
  ```

#### Get All Accounts

- **GET** `/api/v1/accounts`
- **Response**:
  ```json
  {
    "status": "success",
    "data": [
      {
        "id": 1,
        "name": "Savings Account",
        "balance": 1000.0
      }
    ]
  }
  ```

### Transactions

#### Create Transaction

- **POST** `/api/v1/transactions`
- **Request Body**:
  ```json
  {
    "account_id": 1,
    "amount": 200.0,
    "type": "credit"
  }
  ```
- **Response**:
  ```json
  {
    "status": "success",
    "data": {
      "id": 1,
      "account_id": 1,
      "amount": 200.0,
      "type": "credit",
      "timestamp": "2025-01-14T12:00:00Z"
    }
  }
  ```

#### Get Transactions for an Account

- **GET** `/api/v1/accounts/:id/transactions`
- **Response**:
  ```json
  {
    "status": "success",
    "data": [
      {
        "id": 1,
        "amount": 200.0,
        "type": "credit",
        "timestamp": "2025-01-14T12:00:00Z"
      }
    ]
  }
  ```

## Middleware

### Request Validation

Middleware ensures the request body contains valid and complete data for API operations.

### JWT Authentication

Secures endpoints and ensures only authenticated users can access certain routes.

## Database Migration and Seeder

### Migration

Define migrations in the `migrations` folder. Use GORM to create schema definitions.

- Example migration file:
  ```go
  func migrate(db *gorm.DB) {
      db.AutoMigrate(&User{}, &Account{}, &Transaction{})
  }
  ```

### Seeder

Define seeders in the `seeds` folder to populate the database with initial data.

- Example seed file:
  ```go
  func seed(db *gorm.DB) {
      db.Create(&User{Username: "admin", Email: "admin@mail.com", Password: "hashed_password"})
  }
  ```

## Centralized Response Handler

Responses are wrapped in a consistent format:

- **Success Response**:
  ```json
  {
    "status": "success",
    "data": {...}
  }
  ```
- **Error Response**:
  ```json
  {
    "status": "error",
    "message": "Error message"
  }
  ```
