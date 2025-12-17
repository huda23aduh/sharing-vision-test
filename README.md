# Sharing Vision -- Article App

This repository contains **two applications**:

-   **BE** → REST API built with **Go (Gin)**
-   **FE** → Web application built with **Next.js (App Router)**

```{=html}
<!-- -->
```
    .
    ├── be   # Backend (Gin)
    └── fe   # Frontend (Next.js)

------------------------------------------------------------------------

## 🚀 Tech Stack

### Backend

-   Go
-   Gin
-   GORM
-   PostgreSQL
-   Swagger (swaggo)

### Frontend

-   Next.js (App Router)
-   TypeScript
-   Tailwind CSS

------------------------------------------------------------------------

## 📦 Prerequisites

-   Go ≥ 1.21
-   Node.js ≥ 18
-   Docker & Docker Compose
-   PostgreSQL

------------------------------------------------------------------------

# 🔧 Backend (Gin)

## Run Backend

``` bash
cd be
go mod tidy
docker-compose up -d
swag init -g main.go -o ./docs
go run .
```

Backend runs on:

    http://localhost:8080

Swagger:

    http://localhost:8080/swagger/index.html

------------------------------------------------------------------------

# 🎨 Frontend (Next.js)

``` bash
cd fe
npm install
npm run dev
```

Frontend:

    http://localhost:3000

------------------------------------------------------------------------

## 📘 Features

-   Article CRUD
-   Pagination
-   Status filter (publish, draft, trash)
-   Preview published articles
-   Swagger API Docs


------------------------------------------------------------------------

