# Lab Management System — Requirements Specification

## 1. Overview

A Lab Management System designed to run as a desktop application on Windows, fully offline (no internet connectivity required for core operation).

## 2. Platform & Deployment

- **Target platform:** Windows (desktop).
- **Connectivity:** Fully offline. All functionality must work without an internet connection.

## 3. Technology Stack

### 3.1 Frontend

- **Framework:** React Native
- **State management:** Redux (industry-standard patterns — actions, reducers, store, middleware)

### 3.2 Backend

- **Language:** Go (Golang)
- **Architecture:** Three-layer architecture
  - **Transport layer** — handles incoming requests/responses (API surface, serialization, routing).
  - **Service layer** — business logic and orchestration.
  - **Repository layer** — data access and persistence abstraction.

### 3.3 Database

- **Database:** PostgreSQL
- **Migrations:** Goose migration tool (versioned, up/down SQL migrations).

## 4. Functional Requirements

_To be defined._

## 5. Database Schema

_To be defined._
