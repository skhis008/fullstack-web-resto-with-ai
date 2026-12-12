# SmartResto AI — Full-Stack Self-Order & Restaurant Management System

A full-stack restaurant self-ordering and kitchen/cashier management web application powered by **Go (Gin)**, **Nuxt 4 (Vue 3 & Tailwind CSS v4)**, and **Google Gemini AI**. Customers can browse menus, receive personalized AI meal recommendations and real-time cart upsells, place table orders, and track order progress live—while staff manage menus, tables, kitchen workflows, and payments from a dedicated dashboard.

---

## Key Features

### Customer Experience
- **Table Selection & Order Tracking:** Instant table-based ordering flow with live order status tracking (`/track/[kode]`).
- **SmartMenu AI Assistant:** Natural-language meal recommendations tailored to customer preferences, mood, and budget (`POST /ai/rekomendasi`), grounded strictly in available database items.
- **Automated Cart Upselling:** Dynamic AI-driven add-on suggestions triggered automatically as items are added to the cart (`POST /ai/upsell`).

### Staff & Admin Dashboard
- **Kitchen & Cashier Workflow:** Real-time order queue management (Pending -> Cooking -> Ready -> Completed) and payment confirmation.
- **Menu & Table Management:** Full CRUD operations for restaurant tables and menu items.
- **AI Menu Copywriter:** One-click appetizing menu descriptions and flavor tags generated via Gemini AI (`POST /ai/deskripsi`).
- **Interactive API Docs:** Built-in Swagger UI available at `/swagger/index.html`.

---

## Tech Stack

| Layer | Technology |
| :--- | :--- |
| **Backend** | Go 1.26, Gin Web Framework, GORM, SQLite, JWT Auth, Swaggo |
| **Frontend** | Nuxt 4, Vue 3, TypeScript, Tailwind CSS v4, Bun |
| **AI Integration** | Google GenAI SDK (`gemini-3.5-flash-lite`, `gemini-3.5-flash`, `gemini-3-flash-preview` with automatic retry & fallback) |
| **Infrastructure** | Docker, Docker Compose (Multi-stage Alpine & Bun builds) |

---

## Project Structure

```text
fullstack-ai/
├── docker-compose.yml       # Multi-container orchestration (Backend + Frontend)
├── backend/                 # Go Gin REST API & Gemini AI service
│   ├── config/              # Database & environment setup
│   ├── controllers/         # Auth, Menu, Order, and AI handlers
│   ├── docs/                # Auto-generated Swagger documentation
│   ├── middleware/          # JWT authentication middleware
│   ├── models/              # GORM database schemas
│   ├── Dockerfile           # Multi-stage CGO SQLite Go build
│   └── main.go              # Entry point & CORS/route configuration
└── frontend/                # Nuxt 4 web application
    ├── app/
    │   ├── assets/css/      # Tailwind CSS v4 entry point
    │   ├── components/      # MenuCard, SmartAiBox, CartPanel
    │   ├── composables/     # useApi, useCart (global state)
    │   ├── pages/           # index, order, track/[kode], staff
    │   ├── services/        # Typed API service layer
    │   └── types/           # TypeScript interfaces
    └── Dockerfile           # Multi-stage Bun production build
```

---

## Getting Started

### Prerequisites
- [Docker](https://docs.docker.com/get-docker/) & Docker Compose
- A valid **Google Gemini API Key** from [Google AI Studio](https://aistudio.google.com/)

### 1. Clone the Repository
```bash
git clone [https://github.com/skhis008/fullstack-ai.git](https://github.com/skhis008/fullstack-ai.git)
cd fullstack-ai
```

### 2. Configure Environment Variables
Create a `.env` file inside `backend/` based on `backend/.env.example`:
```bash
cp backend/.env.example backend/.env
```
Update `backend/.env` with your credentials:
```env
PORT=8080
JWT_SECRET=your_super_secret_jwt_key
GEMINI_API_KEY=your_google_gemini_api_key
```

*(Optional)* Configure `frontend/.env` if running outside Docker:
```env
NUXT_PUBLIC_API_BASE=http://localhost:8080
```

### 3. Run with Docker Compose (Recommended)
Initialize an empty SQLite database file and launch both containers:
```bash
touch backend/resto.db
docker compose up -d --build
```

Once running, access the services at:
- **Frontend App:** `http://localhost:3000`
- **Backend API:** `http://localhost:8080`
- **Swagger UI:** `http://localhost:8080/swagger/index.html`

---

## Local Development (Without Docker)

**Start the Go Backend:**
```bash
cd backend
go mod download
go run main.go
```

**Start the Nuxt Frontend:**
```bash
cd frontend
bun install
bun run dev
```

---

## API Overview

| Method | Endpoint | Access | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/menu` | Public | Retrieve all menu items |
| `GET` | `/meja` | Public | Retrieve all restaurant tables |
| `POST` | `/pesanan` | Public | Submit a new customer order |
| `GET` | `/pesanan/track/:kode` | Public | Track order status by order code |
| `POST` | `/ai/rekomendasi` | Public | Get AI menu recommendations by preference |
| `POST` | `/ai/upsell` | Public | Get AI add-on suggestion for current cart |
| `POST` | `/auth/login` | Public | Staff login (returns JWT token) |
| `GET` | `/pesanan` | Protected | View all incoming orders |
| `PATCH` | `/pesanan/:id/status` | Protected | Update kitchen preparation status |
| `PATCH` | `/pesanan/:id/bayar` | Protected | Mark order as paid |
| `POST` | `/ai/deskripsi` | Protected | Generate AI menu description & flavor tags |

---

## Author

**Alif Fahri Octavianto** ([@skhis008](https://github.com/skhis008))
